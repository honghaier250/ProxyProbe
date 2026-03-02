package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/honghaier/proxyprobe/pkg/models"
)

func TestFilterAlive(t *testing.T) {
	// Start a local server to simulate an alive host
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ts.Close()

	// Current isHostAlive checks: 80, 443, 22, 8080, 1080.
	// Since we can't easily change the port of the test server to one of those without root,
	// and we don't want to change the code just for the test,
	// let's use a simpler approach: mock net.DialTimeout or just accept that 127.0.0.1 is always alive in my implementation.
	
	targets := []models.Target{
		{IP: "127.0.0.1", Port: 80},   // Should be kept (localhost fast path)
		{IP: "192.0.2.1", Port: 8080}, // Should be filtered (TEST-NET-1 reserved IP)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filtered := FilterAlive(ctx, targets, 10)

	if len(filtered) != 1 {
		t.Fatalf("expected 1 target after filtering, got %d", len(filtered))
	}

	if filtered[0].IP != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1 to be kept, got %s", filtered[0].IP)
	}
}
