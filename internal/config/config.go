package config

import (
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

type DiscoverySource struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type DiscoveryConfig struct {
	Timeout time.Duration     `yaml:"timeout"`
	Sources []DiscoverySource `yaml:"sources"`
}

type Config struct {
	Targets         []string        `yaml:"targets"`
	ExcludeTargets  []string        `yaml:"exclude_targets"` // Targets to exclude from scan
	Ports           string          `yaml:"ports"`
	FastMode        bool            `yaml:"fast_mode"`
	SlowMode        bool            `yaml:"slow_mode"`
	RateLimit       int             `yaml:"rate_limit"`
	Jitter          int             `yaml:"jitter"`
	Concurrency     int             `yaml:"concurrency"`
	VerifyURL       string          `yaml:"verify_url"`
	VerifyStatus    int             `yaml:"verify_status"`
	VerifyRegex     string          `yaml:"verify_regex"`
	VerifyTimeout   time.Duration   `yaml:"verify_timeout"`
	OutputFile      string          `yaml:"output_file"`
	JSONOutput      bool            `yaml:"json_output"`
	Verbose         bool            `yaml:"verbose"`
	DaemonMode      bool            `yaml:"daemon_mode"`
	MonitorInterval time.Duration   `yaml:"monitor_interval"`
	Discovery       DiscoveryConfig `yaml:"discovery"`      // Discovery config
	ConfigFile      string          `yaml:"-"`
	ParsedTargets []string       `yaml:"-"`             // IP list
	ParsedPorts     []int          `yaml:"-"`             // Port list
	CompiledRegex   *regexp.Regexp  `yaml:"-"`
}

func ParseConfig() (*Config, error) {
	cfg := &Config{}

	pflag.StringVar(&cfg.ConfigFile, "config", "", "Path to config file (YAML)")
	pflag.StringSliceVarP(&cfg.ExcludeTargets, "exclude", "e", nil, "Exclude targets (IP, CIDR)")
	pflag.StringVarP(&cfg.Ports, "ports", "p", "", "Ports to scan (e.g., 80,8080-8090). Default: Top 1000. Use '-' for 1-65535")
	pflag.BoolVar(&cfg.FastMode, "fast", false, "Fast mode (high concurrency, no delay)")
	pflag.BoolVar(&cfg.SlowMode, "slow", false, "Slow stealth mode (shuffling, rate limit, jitter)")
	pflag.IntVar(&cfg.RateLimit, "rate", 1000, "Global rate limit (PPS)")
	pflag.IntVar(&cfg.Jitter, "jitter", 0, "Max jitter in ms for slow mode")
	pflag.IntVarP(&cfg.Concurrency, "concurrency", "c", 100, "Concurrent workers")
	pflag.StringVar(&cfg.VerifyURL, "verify-url", "https://www.google.com", "URL to verify proxy")
	pflag.IntVar(&cfg.VerifyStatus, "verify-status", 200, "Expected HTTP status code")
	pflag.StringVar(&cfg.VerifyRegex, "verify-regex", "", "Regex to match in response body")
	pflag.DurationVar(&cfg.VerifyTimeout, "verify-timeout", 5*time.Second, "Timeout for proxy verification")
	pflag.StringVarP(&cfg.OutputFile, "output", "o", "", "Output file")
	pflag.BoolVar(&cfg.JSONOutput, "json", false, "Output results in JSON format")
	pflag.BoolVarP(&cfg.Verbose, "verbose", "v", false, "Verbose output")
	pflag.BoolVar(&cfg.DaemonMode, "daemon", false, "Run in daemon mode to continuously monitor proxies")
	pflag.DurationVar(&cfg.MonitorInterval, "monitor-interval", 1*time.Minute, "Interval for proxy health checks in daemon mode")

	pflag.Parse()
	cfg.Targets = pflag.Args()

	if cfg.ConfigFile != "" {
		if err := cfg.mergeWithFile(); err != nil {
			return nil, err
		}
	}

	if err := validateAndParse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (cfg *Config) mergeWithFile() error {
	data, err := os.ReadFile(cfg.ConfigFile)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	fileCfg := &Config{}
	if err := yaml.Unmarshal(data, fileCfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	// Positional arguments (targets)
	if len(cfg.Targets) == 0 && len(fileCfg.Targets) > 0 {
		cfg.Targets = fileCfg.Targets
	}

	// Helper to check if a flag was provided on CLI
	isSet := func(name string) bool {
		f := pflag.Lookup(name)
		if f == nil {
			return false
		}
		return f.Changed
	}

	if !isSet("exclude") && len(fileCfg.ExcludeTargets) > 0 {
		cfg.ExcludeTargets = fileCfg.ExcludeTargets
	}
	if !isSet("ports") && fileCfg.Ports != "" {
		cfg.Ports = fileCfg.Ports
	}
	if !isSet("fast") {
		cfg.FastMode = fileCfg.FastMode
	}
	if !isSet("slow") {
		cfg.SlowMode = fileCfg.SlowMode
	}
	if !isSet("rate") && fileCfg.RateLimit != 0 {
		cfg.RateLimit = fileCfg.RateLimit
	}
	if !isSet("jitter") && fileCfg.Jitter != 0 {
		cfg.Jitter = fileCfg.Jitter
	}
	if !isSet("concurrency") && fileCfg.Concurrency != 0 {
		cfg.Concurrency = fileCfg.Concurrency
	}
	if !isSet("verify-url") && fileCfg.VerifyURL != "" {
		cfg.VerifyURL = fileCfg.VerifyURL
	}
	if !isSet("verify-status") && fileCfg.VerifyStatus != 0 {
		cfg.VerifyStatus = fileCfg.VerifyStatus
	}
	if !isSet("verify-regex") && fileCfg.VerifyRegex != "" {
		cfg.VerifyRegex = fileCfg.VerifyRegex
	}
	if !isSet("verify-timeout") && fileCfg.VerifyTimeout != 0 {
		cfg.VerifyTimeout = fileCfg.VerifyTimeout
	}
	if !isSet("output") && fileCfg.OutputFile != "" {
		cfg.OutputFile = fileCfg.OutputFile
	}
	if !isSet("json") {
		cfg.JSONOutput = fileCfg.JSONOutput
	}
	if !isSet("verbose") {
		cfg.Verbose = fileCfg.Verbose
	}
	if !isSet("daemon") {
		cfg.DaemonMode = fileCfg.DaemonMode
	}
	if !isSet("monitor-interval") && fileCfg.MonitorInterval != 0 {
		cfg.MonitorInterval = fileCfg.MonitorInterval
	}
	
	// Merge Discovery config
	if fileCfg.Discovery.Timeout != 0 {
		cfg.Discovery.Timeout = fileCfg.Discovery.Timeout
	} else if cfg.Discovery.Timeout == 0 {
		cfg.Discovery.Timeout = 10 * time.Second // Default timeout
	}
	if len(fileCfg.Discovery.Sources) > 0 {
		cfg.Discovery.Sources = append(cfg.Discovery.Sources, fileCfg.Discovery.Sources...)
	}

	return nil
}

func validateAndParse(cfg *Config) error {
	// If FastMode is enabled, override other evasion and slow settings
	if cfg.FastMode {
		cfg.SlowMode = false
		cfg.RateLimit = 0
		cfg.Jitter = 0
	}

	// Parse Regex
	if cfg.VerifyRegex != "" {
		re, err := regexp.Compile(cfg.VerifyRegex)
		if err != nil {
			return fmt.Errorf("invalid verify-regex: %w", err)
		}
		cfg.CompiledRegex = re
	}

	// Parse Ports
	ports, err := parsePorts(cfg.Ports)
	if err != nil {
		return err
	}
	cfg.ParsedPorts = ports

	// Parse Targets
	targets, err := parseTargets(cfg.Targets)
	if err != nil {
		return err
	}

	// Parse Excluded Targets
	excluded, err := parseTargets(cfg.ExcludeTargets)
	if err != nil {
		return fmt.Errorf("failed to parse excluded targets: %w", err)
	}

	if len(excluded) > 0 {
		excludeMap := make(map[string]bool)
		for _, ip := range excluded {
			excludeMap[ip] = true
		}

		var filtered []string
		for _, ip := range targets {
			if !excludeMap[ip] {
				filtered = append(filtered, ip)
			}
		}
		targets = filtered
	}

	if len(targets) == 0 && len(cfg.Discovery.Sources) == 0 {
		return fmt.Errorf("no targets specified or all targets excluded")
	}
	cfg.ParsedTargets = targets

	return nil
}

func parsePorts(portStr string) ([]int, error) {
	if portStr == "" {
		// default to top 1000 ports
		ports := make([]int, len(Top1000Ports))
		copy(ports, Top1000Ports)
		return ports, nil
	}

	if portStr == "-" {
		// all 65535 ports
		ports := make([]int, 65535)
		for i := 0; i < 65535; i++ {
			ports[i] = i + 1
		}
		return ports, nil
	}

	var ports []int
	parts := strings.Split(portStr, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			ranges := strings.Split(part, "-")
			if len(ranges) != 2 {
				return nil, fmt.Errorf("invalid port range: %s", part)
			}
			start, err := strconv.Atoi(ranges[0])
			if err != nil {
				return nil, fmt.Errorf("invalid port start: %s", ranges[0])
			}
			end, err := strconv.Atoi(ranges[1])
			if err != nil {
				return nil, fmt.Errorf("invalid port end: %s", ranges[1])
			}
			if start > end || start < 1 || end > 65535 {
				return nil, fmt.Errorf("invalid port range values: %d-%d", start, end)
			}
			for i := start; i <= end; i++ {
				ports = append(ports, i)
			}
		} else {
			p, err := strconv.Atoi(part)
			if err != nil || p < 1 || p > 65535 {
				return nil, fmt.Errorf("invalid port: %s", part)
			}
			ports = append(ports, p)
		}
	}
	return ports, nil
}

func parseTargets(args []string) ([]string, error) {
	var rawTargets []string
	rawTargets = append(rawTargets, args...)

	var ips []string
	for _, raw := range rawTargets {
		if strings.Contains(raw, "/") {
			// CIDR
			parsedIPs, err := parseCIDR(raw)
			if err != nil {
				return nil, fmt.Errorf("invalid CIDR %s: %w", raw, err)
			}
			ips = append(ips, parsedIPs...)
		} else {
			// Single IP
			ip := net.ParseIP(raw)
			if ip == nil {
				return nil, fmt.Errorf("invalid IP: %s", raw)
			}
			ips = append(ips, ip.String())
		}
	}

	// Deduplicate IPs
	ipMap := make(map[string]bool)
	var deduped []string
	for _, ip := range ips {
		if !ipMap[ip] {
			ipMap[ip] = true
			deduped = append(deduped, ip)
		}
	}

	return deduped, nil
}

func parseCIDR(cidr string) ([]string, error) {
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, err
	}

	var ips []string
	for ip := ip.Mask(ipnet.Mask); ipnet.Contains(ip); inc(ip) {
		ips = append(ips, ip.String())
	}
	// Remove network address and broadcast address for IPv4
	if len(ips) > 2 && ip.To4() != nil {
		ips = ips[1 : len(ips)-1]
	}
	return ips, nil
}

func inc(ip net.IP) {
	for j := len(ip) - 1; j >= 0; j-- {
		ip[j]++
		if ip[j] > 0 {
			break
		}
	}
}
