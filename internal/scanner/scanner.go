package scanner

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/honghaier/proxyprobe/internal/config"
	"github.com/honghaier/proxyprobe/pkg/models"
)

type Scanner struct {
	cfg *config.Config
}

func NewScanner(cfg *config.Config) *Scanner {
	return &Scanner{cfg: cfg}
}

// Start spawns workers and processes incoming targets from the engine.
// It returns a channel emitting open ports.
func (s *Scanner) Start(ctx context.Context, in <-chan models.Target, progressChan chan<- struct{}) <-chan models.Target {
	out := make(chan models.Target, s.cfg.Concurrency)
	var wg sync.WaitGroup

	for i := 0; i < s.cfg.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case t, ok := <-in:
					if !ok {
						return // Channel closed
					}
					if s.tcpConnect(t.IP, t.Port) {
						select {
						case out <- t:
						case <-ctx.Done():
							return
						}
					} else {
						if progressChan != nil {
							progressChan <- struct{}{}
						}
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func (s *Scanner) tcpConnect(ip string, port int) bool {
	address := fmt.Sprintf("%s:%d", ip, port)
	// Hardcoded 2s timeout for tcp connect (can be configurable later if needed)
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
