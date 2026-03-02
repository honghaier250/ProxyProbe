## Why

尽管我们之前修复了 `FastMode` 下的限速覆盖逻辑，但在实际测试中发现，当开启 `FastMode` 且配置文件中启用了 `skip_offline: true`（默认值）时，程序依然表现得极其缓慢甚至像“挂起”了一样。

经过调查发现，原因在于 `Scheduler.Dispatch` 循环中，`isHostAlive`（存活探测）是**顺序执行**的。由于公开代理源包含数千个 IP，其中大量 IP 可能是离线的，每个离线 IP 的探测都会导致 Dispatcher 阻塞数秒（等待超时）。这直接阻塞了整个 Pipeline，使得扫描器（Scanner）的并发能力完全无法发挥。

## What Changes

- **强制禁用 FastMode 下的存活探测**: 在 `internal/config/config.go` 的 `validateAndParse` 逻辑中，当 `FastMode` 为 `true` 时，强制将 `SkipOffline` 设为 `false`。
- **改进日志输出**: 在 `main.go` 中，将“开始扫描”的日志移动到目标收集完成之后，以显示更准确的待扫描目标总数。

## Capabilities

### Modified Capabilities
- `cli-framework`: 确保 `FastMode` 语义包含对所有潜在阻塞性优化的自动禁用。
- `evasion-scheduler`: 修复调度器分发逻辑被顺序 IO 阻塞的问题。

## Impact

- `FastMode` 将真正实现“火力全开”，对于数千个发现的目标，能够利用并发扫描器快速消化，不再受顺序存活探测的阻塞。
- 用户日志将更加清晰准确。
