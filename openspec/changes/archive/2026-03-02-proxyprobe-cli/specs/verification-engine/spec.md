## ADDED Requirements

### Requirement: HTTP/SOCKS Proxy Protocol Detection
The system MUST be able to determine if an open port is acting as an HTTP, SOCKS4, or SOCKS5 proxy.

#### Scenario: HTTP Proxy Detection
- **WHEN** the system sends an HTTP CONNECT request to an open port
- **THEN** it receives a 200 Connection Established response.

#### Scenario: SOCKS5 Proxy Detection
- **WHEN** the system sends a SOCKS5 greeting (version 5, 1 authentication method, NO AUTHENTICATION REQUIRED)
- **THEN** it receives a successful SOCKS5 response.

### Requirement: Custom Verification Parameters
The system MUST allow users to verify a proxy by making a request through it to a custom target URL and expecting specific conditions.

#### Scenario: Status Code Verification
- **WHEN** the user configures the system to expect a 403 Forbidden status
- **THEN** the proxy is considered valid only if the target URL returns a 403 status.

#### Scenario: Regex Body Verification
- **WHEN** the user configures the system to expect the string `Example Domain` in the response body
- **THEN** the proxy is considered valid only if the target URL's response body contains `Example Domain`.

### Requirement: Output Formatting
The system MUST be able to output valid proxies to `stdout` in real-time.

#### Scenario: Valid Proxy Found
- **WHEN** a proxy successfully passes all verification checks
- **THEN** its IP:Port is immediately printed to standard output in text or JSON format.