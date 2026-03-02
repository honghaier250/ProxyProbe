package pool

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/honghaier/proxyprobe/internal/config"
	"github.com/honghaier/proxyprobe/internal/prober"
	"github.com/honghaier/proxyprobe/pkg/models"
)

type Manager struct {
	cfg     *config.Config
	mu      sync.RWMutex
	proxies []models.ProxyResult
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		cfg:     cfg,
		proxies: make([]models.ProxyResult, 0),
	}
}

// Add safely adds a new proxy result to the pool, deduplicating by IP:Port
func (m *Manager) Add(res models.ProxyResult) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := res.Target.String()
	for _, p := range m.proxies {
		if p.Target.String() == key {
			return // Already exists
		}
	}
	m.proxies = append(m.proxies, res)
}

// remove removes a proxy from the pool by its IP:Port string
func (m *Manager) remove(targetStr string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for i, p := range m.proxies {
		if p.Target.String() == targetStr {
			m.proxies = append(m.proxies[:i], m.proxies[i+1:]...)
			return
		}
	}
}

// GetSnapshot returns a copy of the current proxies
func (m *Manager) GetSnapshot() []models.ProxyResult {
	m.mu.RLock()
	defer m.mu.RUnlock()

	snapshot := make([]models.ProxyResult, len(m.proxies))
	copy(snapshot, m.proxies)
	return snapshot
}

// DumpToFile atomically writes the current pool to the output file
func (m *Manager) DumpToFile() error {
	if m.cfg.OutputFile == "" {
		return nil
	}

	snapshot := m.GetSnapshot()

	// Write to temporary file first
	tmpFile := m.cfg.OutputFile + ".tmp"
	f, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	for _, res := range snapshot {
		var outStr string
		if m.cfg.JSONOutput {
			b, _ := json.Marshal(res)
			outStr = string(b)
		} else {
			outStr = res.String()
		}
		fmt.Fprintln(f, outStr)
	}

	f.Close()

	// Atomic rename
	return os.Rename(tmpFile, m.cfg.OutputFile)
}

// StartHealthMonitor starts a background loop to continuously verify proxies
func (m *Manager) StartHealthMonitor(ctx context.Context, prob *prober.Prober) {
	ticker := time.NewTicker(m.cfg.MonitorInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.runHealthCheck(ctx, prob)
		}
	}
}

func (m *Manager) runHealthCheck(ctx context.Context, prob *prober.Prober) {
	snapshot := m.GetSnapshot()
	if len(snapshot) == 0 {
		return
	}

	if m.cfg.Verbose {
		log.Printf("[Monitor] Starting health check for %d proxies...", len(snapshot))
	}

	var wg sync.WaitGroup
	changed := false
	var changedMu sync.Mutex

	// We use a simple semaphore to limit concurrency during health checks
	// to avoid overwhelming the system or the verify URL.
	sem := make(chan struct{}, m.cfg.Concurrency)

	for _, res := range snapshot {
		wg.Add(1)
		go func(r models.ProxyResult) {
			defer wg.Done()
			
			sem <- struct{}{}
			defer func() { <-sem }()

			alive := false
			// To check aliveness, we need to bypass the standard queue and use Prober's public methods if they existed.
			// Currently Prober only exposes Start(). We need to expose verify methods or create a single check.
			// Let's assume we can add a VerifySingle method to Prober.
			if prob.VerifySingle(r.Target, r.Protocol) {
				alive = true
			}

			if !alive {
				if m.cfg.Verbose {
					log.Printf("[Monitor] Proxy died, removing: %s", r.Target.String())
				}
				m.remove(r.Target.String())
				
				changedMu.Lock()
				changed = true
				changedMu.Unlock()
			}
		}(res)
	}

	wg.Wait()

	if changed {
		if m.cfg.Verbose {
			log.Printf("[Monitor] Pool changed, updating %s", m.cfg.OutputFile)
		}
		if err := m.DumpToFile(); err != nil {
			log.Printf("[Monitor] Failed to dump file: %v", err)
		}
	} else if m.cfg.Verbose {
		log.Printf("[Monitor] All %d proxies are healthy.", len(snapshot))
	}
}
