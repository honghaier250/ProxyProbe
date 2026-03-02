package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
)

func TestConfigMergePriority(t *testing.T) {
	// 1. Create a dummy config file
	yamlContent := `
fast_mode: false
concurrency: 50
rate_limit: 500
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	os.WriteFile(configPath, []byte(yamlContent), 0644)

	// 2. Mock command line arguments
	os.Args = []string{
		"proxyprobe",
		"--config", configPath,
		"--fast=false",
		"--rate", "200",
		"192.168.1.1",
	}

	// Reset pflag state
	pflag.CommandLine = pflag.NewFlagSet(os.Args[0], pflag.ExitOnError)

	cfg, err := ParseConfig()
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	// 3. Assertions
	if cfg.FastMode != false {
		t.Errorf("Expected FastMode=false, got %v", cfg.FastMode)
	}

	if cfg.Concurrency != 50 {
		t.Errorf("Expected Concurrency=50, got %v", cfg.Concurrency)
	}

	if cfg.RateLimit != 200 {
		t.Errorf("Expected RateLimit=200, got %v", cfg.RateLimit)
	}
}

func TestConfigFastModeOverride(t *testing.T) {
	os.Args = []string{
		"proxyprobe",
		"--fast",
		"--rate", "500",
		"--jitter", "100",
		"1.1.1.1",
	}
	pflag.CommandLine = pflag.NewFlagSet(os.Args[0], pflag.ExitOnError)

	cfg, err := ParseConfig()
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	if cfg.FastMode != true {
		t.Errorf("expected FastMode to be true")
	}
	if cfg.SlowMode != false {
		t.Errorf("expected SlowMode to be false under fast_mode")
	}
	if cfg.RateLimit != 0 {
		t.Errorf("expected RateLimit to be 0 under fast_mode, got %d", cfg.RateLimit)
	}
}
