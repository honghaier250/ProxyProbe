package engine

import (
	"context"
	"math/rand"
	"time"

	"github.com/honghaier/proxyprobe/internal/config"
	"github.com/honghaier/proxyprobe/pkg/models"
	"golang.org/x/time/rate"
)

type Scheduler struct {
	cfg     *config.Config
	targets []models.Target
	limiter *rate.Limiter
	rng     *rand.Rand
}

func NewScheduler(cfg *config.Config, gatheredTargets []models.Target) *Scheduler {
	s := &Scheduler{
		cfg: cfg,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	s.prepareTargets(gatheredTargets)

	if !cfg.FastMode && (cfg.SlowMode || cfg.RateLimit > 0) {
		limit := rate.Limit(cfg.RateLimit)
		if limit <= 0 {
			limit = rate.Inf
		}
		s.limiter = rate.NewLimiter(limit, 1) // burst of 1
	}

	return s
}

func (s *Scheduler) GetTargets() []models.Target {
	return s.targets
}

func (s *Scheduler) prepareTargets(gatheredTargets []models.Target) {
	seen := make(map[string]bool)

	// In the new architecture, gatheredTargets already contains both 
	// historical proxies (at the head) and new ones.
	// We just need to deduplicate and preserve order for non-slow mode.
	for _, t := range gatheredTargets {
		key := t.String()
		if !seen[key] {
			s.targets = append(s.targets, t)
			seen[key] = true
		}
	}

	// Only shuffle if slow mode is on.
	// Note: Shuffle will disrupt the 'Priority' of historical proxies.
	// If the user wants SlowMode, they probably care more about evasion than priority.
	if s.cfg.SlowMode {
		s.rng.Shuffle(len(s.targets), func(i, j int) {
			s.targets[i], s.targets[j] = s.targets[j], s.targets[i]
		})
	}
}
func (s *Scheduler) shuffleTargets() {
	s.rng.Shuffle(len(s.targets), func(i, j int) {
		s.targets[i], s.targets[j] = s.targets[j], s.targets[i]
	})
}

// Next waits for rate limiter and jitter, then returns the next target channel
func (s *Scheduler) Dispatch(ctx context.Context) <-chan models.Target {
	out := make(chan models.Target, 1000)

	go func() {
		defer close(out)
		for _, t := range s.targets {
			if s.limiter != nil {
				if err := s.limiter.Wait(ctx); err != nil {
					return
				}
			}

			if s.cfg.SlowMode && s.cfg.Jitter > 0 {
				delay := time.Duration(s.rng.Intn(s.cfg.Jitter)) * time.Millisecond
				select {
				case <-time.After(delay):
				case <-ctx.Done():
					return
				}
			}

			select {
			case out <- t:
			case <-ctx.Done():
				return
			}
		}
	}()

	return out
}
