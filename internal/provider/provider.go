package provider

import (
	"context"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// TargetProvider is the interface for all target sources.
type TargetProvider interface {
	// Name returns a unique identifier for the provider instance (useful for logging/errors)
	Name() string

	// Fetch runs the provider logic and sends discovered targets to the out channel.
	// It should close the out channel when it's done or if ctx is canceled.
	// We pass an error channel to report any fatal issues during fetching.
	Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error)
}
