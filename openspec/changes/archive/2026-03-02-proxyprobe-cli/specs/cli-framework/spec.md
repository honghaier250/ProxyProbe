## ADDED Requirements

### Requirement: CLI Target Input Parsing
The system MUST support parsing targets from positional arguments, supporting single IPs and CIDR notation.

#### Scenario: Parse single IP from command line
- **WHEN** user runs `proxyprobe 192.168.1.1`
- **THEN** the system parses the target as `192.168.1.1`

#### Scenario: Parse CIDR from command line
- **WHEN** user runs `proxyprobe 10.0.0.0/24`
- **THEN** the system generates all IPs within the `10.0.0.0/24` subnet

### Requirement: CLI Target Exclusion
The system MUST support excluding specific IPs or IP ranges (CIDR) from the scan range via command line flags.

#### Scenario: Exclude IPs from command line
- **WHEN** user runs `proxyprobe 192.168.1.0/24 -e 192.168.1.1,192.168.1.10`
- **THEN** the system scans `192.168.1.0/24` but skips `192.168.1.1` and `192.168.1.10`

#### Scenario: Exclude CIDR from command line
- **WHEN** user runs `proxyprobe 10.0.0.0/16 -e 10.0.1.0/24`
- **THEN** the system scans the entire `10.0.0.0/16` network except for the `10.0.1.0/24` subnet

### Requirement: CLI Port Configuration
The system MUST allow users to specify single ports, port ranges, and default behaviors for port scanning.

#### Scenario: Specific port list
- **WHEN** user provides `-p 8080,3128,1080`
- **THEN** the system only scans those three specific ports

#### Scenario: Port range
- **WHEN** user provides `-p 8000-8010`
- **THEN** the system expands the range to include all ports from 8000 to 8010 inclusive

#### Scenario: Default all ports
- **WHEN** user does not provide a `-p` flag
- **THEN** the system defaults to scanning all ports (1-65535)

### Requirement: CLI Scanning Modes
The system MUST support configuration flags for fast and slow scanning modes.

#### Scenario: Fast mode selection
- **WHEN** user provides the `--fast` flag
- **THEN** the system configures high concurrency and disables rate limiting and jitter

#### Scenario: Slow mode selection
- **WHEN** user provides the `--slow` flag
- **THEN** the system enables target shuffling, enforces rate limits, and applies jitter

### Requirement: CLI Configuration File
The system MUST support loading configuration from a YAML file, with command-line flags taking precedence over file values.

#### Scenario: Load configuration from YAML
- **WHEN** user provides `--config config.yaml`
- **THEN** the system loads all scanning parameters from the file

#### Scenario: Flag override
- **WHEN** user provides `--config config.yaml` AND `--concurrency 200`
- **THEN** the system uses the concurrency value of 200, even if the config file specifies a different value

### Requirement: CLI Verification Configuration
The system MUST allow users to specify verification criteria for discovered proxies.

#### Scenario: Default verification
- **WHEN** user provides no verification flags
- **THEN** the system uses a default verification URL (e.g., https://www.google.com) and expects a 200 OK status.

#### Scenario: Custom URL and Regex
- **WHEN** user provides `--verify-url http://example.com` and `--verify-regex "Example Domain"`
- **THEN** the system uses those specific parameters to validate the proxy connection.