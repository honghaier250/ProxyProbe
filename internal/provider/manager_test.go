package provider

import (
	"context"
	"testing"
	"time"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// mockProvider implements TargetProvider for testing
type mockProvider struct {
	name    string
	targets []models.Target
}

func (m *mockProvider) Name() string {
	return m.name
}

func (m *mockProvider) Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error) {
	for _, t := range m.targets {
		out <- t
	}
}

func TestGatherTargets(t *testing.T) {
	p1 := &mockProvider{
		name: "p1",
		targets: []models.Target{
			{IP: "1.1.1.1", Port: 80},
			{IP: "2.2.2.2", Port: 8080},
		},
	}
	p2 := &mockProvider{
		name: "p2",
		targets: []models.Target{
			{IP: "2.2.2.2", Port: 8080}, // duplicate
			{IP: "3.3.3.3", Port: 3128},
		},
	}

	providers := []TargetProvider{p1, p2}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	targets := GatherTargets(ctx, providers)

	if len(targets) != 3 {
		t.Fatalf("expected 3 unique targets, got %d", len(targets))
	}

	expected := map[string]bool{
		"1.1.1.1:80":   true,
		"2.2.2.2:8080": true,
		"3.3.3.3:3128": true,
	}

	for _, tgt := range targets {
		if !expected[tgt.String()] {
			t.Errorf("unexpected target: %s", tgt.String())
		}
	}
}
