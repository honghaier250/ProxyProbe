package provider

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// FilterAlive checks each target's aliveness in parallel,
// and returns only targets whose specific IP:Port is reachable via TCP.
func FilterAlive(ctx context.Context, targets []models.Target, concurrency int) []models.Target {
	if len(targets) == 0 {
		return nil
	}

	var mu sync.Mutex
	var filtered []models.Target
	var wg sync.WaitGroup

	targetChan := make(chan models.Target, len(targets))
	if concurrency <= 0 {
		concurrency = 100
	}
	// Don't spawn more workers than needed
	if concurrency > len(targets) {
		concurrency = len(targets)
	}

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range targetChan {
				alive := false
				
				// Fast path for localhost
				if t.IP == "127.0.0.1" || t.IP == "localhost" {
					alive = true
				} else {
					select {
					case <-ctx.Done():
						return // Context cancelled, exit worker
					default:
						address := fmt.Sprintf("%s:%d", t.IP, t.Port)
						d := net.Dialer{Timeout: 1 * time.Second}
						conn, err := d.DialContext(ctx, "tcp", address)
						if err == nil {
							conn.Close()
							alive = true
						}
					}
				}

				if alive {
					mu.Lock()
					filtered = append(filtered, t)
					mu.Unlock()
				}
			}
		}()
	}

	for _, t := range targets {
		targetChan <- t
	}
	close(targetChan)
	wg.Wait()

	return filtered
}

// GatherTargets runs all provided TargetProviders concurrently,
// collects their outputs, deduplicates them, and returns a combined slice of Targets.
func GatherTargets(ctx context.Context, providers []TargetProvider) []models.Target {
	outChan := make(chan models.Target, 10000)
	errChan := make(chan error, 100)
	var wg sync.WaitGroup

	for _, p := range providers {
		wg.Add(1)
		go func(prov TargetProvider) {
			defer wg.Done()
			prov.Fetch(ctx, outChan, errChan)
		}(p)
	}

	// Close channels when all providers are done.
	go func() {
		wg.Wait()
		close(outChan)
		close(errChan)
	}()

	// Optionally log errors in a separate goroutine
	go func() {
		for err := range errChan {
			log.Printf("Provider error: %v", err)
		}
	}()

	var finalTargets []models.Target
	seen := make(map[string]bool)

	for t := range outChan {
		key := t.String()
		if !seen[key] {
			seen[key] = true
			finalTargets = append(finalTargets, t)
		}
	}

	return finalTargets
}
