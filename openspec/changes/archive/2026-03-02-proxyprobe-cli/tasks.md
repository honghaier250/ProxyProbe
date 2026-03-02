## 1. Project Initialization

- [x] 1.1 Initialize go module (`go mod init github.com/honghaier/proxyprobe`)
- [x] 1.2 Setup project directory structure (`cmd/proxyprobe`, `internal/`)
- [x] 1.3 Add dependencies (e.g., `golang.org/x/time/rate`)

## 2. CLI Framework and Config

- [x] 2.1 Implement CLI flag parsing in `cmd/proxyprobe/main.go`
- [x] 2.2 Parse target inputs (IPs, CIDRs, file input) into a unified list
- [x] 2.3 Parse port configurations (ranges, lists, default 1-65535)
- [x] 2.4 Parse validation options (URL, status code, regex body)
- [x] 2.5 Implement target exclusion (IP, CIDR, file input) via `-e` and `--exclude-list`
- [x] 2.6 Implement YAML configuration file support via `--config`

## 3. Target Orchestration & Scheduler

- [x] 3.1 Implement target combination and deduplication logic (IP:Port pairs)
- [x] 3.2 Implement `Global Shuffle` logic for the target list
- [x] 3.3 Implement `Adaptive Rate Limiter` and `Jitter` (Slow Mode features)

## 4. Phase 1: TCP Port Discovery

- [x] 4.1 Implement `TCP Connect` worker logic (`internal/scanner`)
- [x] 4.2 Setup the Worker Pool and channels for target distribution
- [x] 4.3 Integrate Rate Limiter and Jitter into the discovery worker dispatch

## 5. Phase 2: Proxy Verification Engine

- [x] 5.1 Implement HTTP Connect proxy test logic
- [x] 5.2 Implement SOCKS4/SOCKS5 proxy test logic
- [x] 5.3 Implement Custom URL fetching and status/regex validation

## 6. Pipeline Integration & Output

- [x] 6.1 Connect Phase 1 (open port channel) to Phase 2 (verification workers)
- [x] 6.2 Implement JSON and standard text stdout formatting for valid proxies
- [x] 6.3 Final end-to-end testing of `fast` and `slow` scanning modes