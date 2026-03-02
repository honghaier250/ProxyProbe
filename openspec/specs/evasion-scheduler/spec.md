# 隐蔽调度器规格

## Requirements

### Requirement: 频率限制与抖动控制
系统 SHALL 支持对探测请求进行频率限制 (Rate Limit) 和随机抖动 (Jitter) 的注入。

#### Scenario: 应用限速配置
- **WHEN** 速率限制设为 100 且开启了慢速模式
- **THEN** 探测器发出请求的平均速率不应超过每秒 100 次。

### Requirement: 全局目标打乱 (Global Shuffle)
系统 SHALL 能够在扫描前将所有的 IP 和端口组合打乱，以防止在扫描过程中触发基于序列的防火墙规则。

#### Scenario: 随机分发目标
- **WHEN** 启用 `slow_mode` 进行网段扫描时
- **THEN** 系统分发目标的顺序应为随机，而非顺序增长。

### Requirement: FastMode 必须绝对覆盖所有慢速配置
系统在配置初始化阶段，如果检测到用户启用了 `FastMode`（无论通过命令行还是配置文件），必须强制重置或忽略所有的慢速及隐蔽性配置（包括 `SlowMode`, `RateLimit`, `Jitter` 等），确保系统以最高性能的无延迟模式运行。

#### Scenario: 显式开启 FastMode
- **WHEN** 用户使用 `--fast` 选项启动扫描
- **THEN** 即使默认配置或配置文件中设置了 `rate_limit = 1000`，调度器也绝不能初始化限速器，扫描必须无延迟地尽最大并发能力进行。

#### Scenario: 解决配置冲突
- **WHEN** 用户在命令行中同时输入了 `--fast` 和 `--rate 500`
- **THEN** 系统优先保证 `--fast` 语义，自动忽略限速配置，不进行频率限制。

### Requirement: FastMode 必须禁用阻塞性的存活探测
为了保证最高吞吐量，当启用 `FastMode` 时，系统必须自动禁用内置的阻塞性环节，确保并发流水线火力全开。
