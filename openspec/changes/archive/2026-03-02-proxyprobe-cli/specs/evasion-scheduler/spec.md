## ADDED Requirements

### Requirement: Global Target Shuffle
The system MUST shuffle the generated list of target IP:Port combinations entirely in memory before distributing tasks.

#### Scenario: Pre-scan shuffle
- **WHEN** scanning begins with a large list of sequential IP addresses
- **THEN** the system completely randomizes the order of the IP:Port pairs to distribute traffic across the target range.

### Requirement: Adaptive Rate Limiter
The system MUST provide a global token bucket rate limiter to control the overall Requests Per Second (PPS).

#### Scenario: Rate enforcement
- **WHEN** the system is configured for 10 PPS
- **THEN** no more than 10 TCP connect attempts will occur in a single second across all concurrent workers.

### Requirement: Request Jitter
The system MUST allow inserting random delays before each connection attempt in slow mode.

#### Scenario: Jitter application
- **WHEN** the system is configured with a 500ms jitter
- **THEN** each TCP connect attempt will be preceded by a random delay between 0 and 500 milliseconds.