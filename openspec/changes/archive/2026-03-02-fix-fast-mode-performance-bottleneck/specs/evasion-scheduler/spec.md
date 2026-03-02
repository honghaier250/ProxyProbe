## MODIFIED Requirements

### Requirement: FastMode 必须禁用阻塞性的存活探测
为了保证最高吞吐量，当启用 `FastMode` 时，系统必须自动禁用 `SkipOffline` 功能，避免顺序的 TCP 探测阻塞并发流水线。

#### Scenario: 验证 FastMode 禁用了 SkipOffline
- **WHEN** 用户启用 `--fast` 选项
- **THEN** 即使 `config.yaml` 设置了 `skip_offline: true`，最终配置中的 `SkipOffline` 必须被重置为 `false`。
