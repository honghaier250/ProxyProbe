package provider

import (
	"context"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// RangeProvider generates targets from a list of IP addresses and ports.
type RangeProvider struct {
	ips   []string
	ports []int
}

// NewRangeProvider creates a new RangeProvider.
func NewRangeProvider(ips []string, ports []int) *RangeProvider {
	return &RangeProvider{
		ips:   ips,
		ports: ports,
	}
}

// Name returns the name of the provider.
func (r *RangeProvider) Name() string {
	return "RangeProvider"
}

// Fetch generates all combinations of IP:Port and sends them to the out channel.
func (r *RangeProvider) Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error) {
	for _, ip := range r.ips {
		for _, port := range r.ports {
			select {
			case <-ctx.Done():
				return
			case out <- models.Target{IP: ip, Port: port}:
			}
		}
	}
}
