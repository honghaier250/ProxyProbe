## MODIFIED Requirements

### Requirement: FastMode 必须绝对覆盖所有慢速配置
系统在配置初始化阶段，如果检测到用户启用了 `FastMode`（无论通过命令行还是配置文件），必须强制重置或忽略所有的慢速及隐蔽性配置（包括 `SlowMode`, `RateLimit`, `Jitter` 等），确保系统以最高性能的无延迟模式运行。

#### Scenario: 显式开启 FastMode
- **WHEN** 用户使用 `--fast` 选项启动扫描
- **THEN** 即使默认配置或配置文件中设置了 `rate_limit = 1000`，调度器也绝不能初始化限速器，扫描必须无延迟地尽最大并发能力进行。

#### Scenario: 解决配置冲突
- **WHEN** 用户在命令行中同时输入了 `--fast` 和 `--rate 500`
- **THEN** 系统优先保证 `--fast` 语义，自动忽略限速配置，不进行频率限制。