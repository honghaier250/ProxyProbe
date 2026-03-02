## MODIFIED Requirements

### Requirement: 使用协议提示加速验证
当一个目标携带 `ProtocolHint` 时，验证引擎 SHOULD 首先尝试该特定协议。如果该特定协议验证成功，SHOULD 跳过其他协议的测试。

#### Scenario: 定向协议验证
- **WHEN** 收到一个 `ProtocolHint` 为 `socks5` 的目标
- **THEN** 系统优先进行 SOCKS5 握手测试。
