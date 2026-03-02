package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/honghaier/proxyprobe/pkg/models"
)

func TestScraperProvider_Fetch(t *testing.T) {
	// Create a test server returning fake proxy lists
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Some text 1.1.1.1:80 and 2.2.2.2:8080. Invalid 3.3.3.3:999999."))
	}))
	defer ts.Close()

	sources := []ScraperSource{
		{Name: "test", URL: ts.URL},
	}

	p := NewScraperProvider(sources, 2*time.Second)

	out := make(chan models.Target, 10)
	errs := make(chan error, 10)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		p.Fetch(ctx, out, errs)
		close(out)
		close(errs)
	}()

	var targets []models.Target
	for tgt := range out {
		targets = append(targets, tgt)
	}

	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}
	
	expected := map[string]bool{
		"1.1.1.1:80":   true,
		"2.2.2.2:8080": true,
	}

	for _, tgt := range targets {
		if !expected[tgt.String()] {
			t.Errorf("unexpected target: %s", tgt.String())
		}
	}
}

func TestScraperProvider_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // Sleep longer than timeout
		w.Write([]byte("1.1.1.1:80"))
	}))
	defer ts.Close()

	sources := []ScraperSource{
		{Name: "test", URL: ts.URL},
	}

	p := NewScraperProvider(sources, 100*time.Millisecond) // Short timeout

	out := make(chan models.Target, 10)
	errs := make(chan error, 10)

	ctx := context.Background()
	p.Fetch(ctx, out, errs)
	close(out)
	close(errs)

	var targets []models.Target
	for tgt := range out {
		targets = append(targets, tgt)
	}

	if len(targets) != 0 {
		t.Fatalf("expected 0 targets due to timeout, got %d", len(targets))
	}

	// We should get a timeout error
	var errList []error
	for err := range errs {
		errList = append(errList, err)
	}

	if len(errList) == 0 {
		t.Fatalf("expected an error, got none")
	}
}
