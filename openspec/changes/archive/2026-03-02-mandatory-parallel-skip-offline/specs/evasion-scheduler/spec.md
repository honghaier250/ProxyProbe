## MODIFIED Requirements

### Requirement: 移除手动存活检查控制
系统 MUST 移除 `skip_offline` 配置项。存活检测不再作为可选项，而是作为分发流水线中的必经并发环节。

#### Scenario: 验证配置项移除
- **WHEN** 用户尝试在命令行或配置文件中使用 `--skip-offline`
- **THEN** 系统应忽略或报错提示该项不存在，且默认执行存活探测。
