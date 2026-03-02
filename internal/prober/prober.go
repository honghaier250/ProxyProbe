package prober

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"

	"github.com/honghaier/proxyprobe/internal/config"
	"github.com/honghaier/proxyprobe/pkg/models"
	"golang.org/x/net/proxy"
)

type Prober struct {
	cfg *config.Config
}

func NewProber(cfg *config.Config) *Prober {
	return &Prober{cfg: cfg}
}

func (p *Prober) Start(ctx context.Context, in <-chan models.Target, progressChan chan<- struct{}) <-chan models.ProxyResult {
	out := make(chan models.ProxyResult, p.cfg.Concurrency)
	var wg sync.WaitGroup

	for i := 0; i < p.cfg.Concurrency; i++ {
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

					func() {
						if progressChan != nil {
							defer func() { progressChan <- struct{}{} }()
						}

						// If we have a hint, try that protocol first
						if t.ProtocolHint != "" {
							if t.ProtocolHint == "http" {
								if p.verifyHTTP(t) {
									out <- models.ProxyResult{Target: t, Protocol: "http"}
									return
								}
							} else if t.ProtocolHint == "socks5" {
								if p.verifySOCKS5(t) {
									out <- models.ProxyResult{Target: t, Protocol: "socks5"}
									return
								}
							}
							// If hint failed, we don't fall back to other protocols? 
							// Usually if it was http, it won't suddenly become socks5.
							// But for robustness, let's fall through if hint fails?
							// Actually, the user said "priority verify", so let's fall through
							// if it's an old value that might have changed or if hint was wrong.
						}

						// Try HTTP proxy
						if p.verifyHTTP(t) {
							select {
							case out <- models.ProxyResult{Target: t, Protocol: "http"}:
							case <-ctx.Done():
							}
							return
						}

						// Try SOCKS5 proxy
						if p.verifySOCKS5(t) {
							select {
							case out <- models.ProxyResult{Target: t, Protocol: "socks5"}:
							case <-ctx.Done():
							}
							return
						}
					}()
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

// VerifySingle performs a synchronous verification for a single target and known protocol.
func (p *Prober) VerifySingle(t models.Target, protocol string) bool {
	if protocol == "http" {
		return p.verifyHTTP(t)
	} else if protocol == "socks5" {
		return p.verifySOCKS5(t)
	}
	return false
}

func (p *Prober) verifyHTTP(t models.Target) bool {
	proxyURL, err := url.Parse(fmt.Sprintf("http://%s:%d", t.IP, t.Port))
	if err != nil {
		return false
	}
	
	transport := newStrictHTTPTransport(proxyURL, p.cfg.VerifyURL, p.cfg.VerifyTimeout)
	
	client := &http.Client{
		Transport: transport,
		Timeout:   p.cfg.VerifyTimeout,
	}

	return p.verifyClient(client)
}

func (p *Prober) verifySOCKS5(t models.Target) bool {
	proxyAddr := fmt.Sprintf("%s:%d", t.IP, t.Port)
	dialer, err := proxy.SOCKS5("tcp", proxyAddr, nil, proxy.Direct)
	if err != nil {
		return false
	}
	
	transport := newStrictSOCKS5Transport(dialer, p.cfg.VerifyURL, p.cfg.VerifyTimeout)
	
	client := &http.Client{
		Transport: transport,
		Timeout:   p.cfg.VerifyTimeout,
	}

	return p.verifyClient(client)
}

func (p *Prober) verifyClient(client *http.Client) bool {
	req, err := http.NewRequest("GET", p.cfg.VerifyURL, nil)
	if err != nil {
		return false
	}
	// Use an explicit user agent
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/100.0")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != p.cfg.VerifyStatus {
		return false
	}

	if p.cfg.CompiledRegex != nil {
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return false
		}
		if !p.cfg.CompiledRegex.Match(bodyBytes) {
			return false
		}
	}

	return true
}
