## ADDED Requirements

### Requirement: Target Preparation and Deduplication
The system MUST parse all inputs and create a deduplicated list of unique IP:Port combinations before scanning begins.

#### Scenario: Generate target list
- **WHEN** user provides multiple inputs containing overlapping IPs or CIDRs
- **THEN** the system generates a single, deduplicated list of `IP:Port` combinations

### Requirement: Phase 1 Port Discovery
The system MUST perform TCP Connect scans to identify open ports efficiently using a concurrent worker pool.

#### Scenario: TCP Connect success
- **WHEN** the system attempts to connect to `10.0.0.1:8080` and the port is open
- **THEN** the connection succeeds, and the `IP:Port` is immediately sent to Phase 2

#### Scenario: TCP Connect failure
- **WHEN** the system attempts to connect to a closed or filtered port
- **THEN** the connection times out or is refused, and the target is discarded

### Requirement: Pipeline Architecture
The system MUST use channels to immediately pass discovered open ports from Phase 1 to Phase 2 without waiting for Phase 1 to complete.

#### Scenario: Streaming discovery
- **WHEN** Phase 1 finds its first open port
- **THEN** it immediately sends it to the Phase 2 channel, allowing a Phase 2 worker to begin verification while Phase 1 continues.