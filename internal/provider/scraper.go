package provider

import (
	"context"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// Regex to match IP:Port patterns.
var ipPortRegex = regexp.MustCompile(`\b((?:[0-9]{1,3}\.){3}[0-9]{1,3}):([0-9]{1,5})\b`)

type ScraperSource struct {
	Name string
	URL  string
}

// ScraperProvider fetches proxy lists from URLs and extracts IP:Port targets.
type ScraperProvider struct {
	sources []ScraperSource
	timeout time.Duration
}

// NewScraperProvider creates a new ScraperProvider.
func NewScraperProvider(sources []ScraperSource, timeout time.Duration) *ScraperProvider {
	if timeout == 0 {
		timeout = 10 * time.Second
	}
	return &ScraperProvider{
		sources: sources,
		timeout: timeout,
	}
}

// Name returns the name of the provider.
func (s *ScraperProvider) Name() string {
	return "ScraperProvider"
}

// Fetch concurrently downloads from all configured sources and extracts targets.
func (s *ScraperProvider) Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error) {
	client := &http.Client{
		Timeout: s.timeout,
	}

	var wg sync.WaitGroup

	for _, source := range s.sources {
		wg.Add(1)
		go func(src ScraperSource) {
			defer wg.Done()
			s.fetchAndExtract(ctx, client, src, out, errs)
		}(source)
	}

	wg.Wait()
}

func (s *ScraperProvider) fetchAndExtract(ctx context.Context, client *http.Client, source ScraperSource, out chan<- models.Target, errs chan<- error) {
	req, err := http.NewRequestWithContext(ctx, "GET", source.URL, nil)
	if err != nil {
		if errs != nil {
			errs <- err
		}
		return
	}

	// Use a common user agent to avoid basic blocks
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/100.0")

	resp, err := client.Do(req)
	if err != nil {
		if errs != nil {
			errs <- err
		}
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Just skip on non-200, or send an error if we prefer
		return
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		if errs != nil {
			errs <- err
		}
		return
	}

	s.extractTargets(string(bodyBytes), ctx, out)
}

func (s *ScraperProvider) extractTargets(content string, ctx context.Context, out chan<- models.Target) {
	matches := ipPortRegex.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) == 3 {
			ip := match[1]
			portStr := match[2]
			port, err := strconv.Atoi(portStr)
			if err == nil && port > 0 && port <= 65535 {
				select {
				case <-ctx.Done():
					return
				case out <- models.Target{IP: ip, Port: port}:
				}
			}
		}
	}
}
