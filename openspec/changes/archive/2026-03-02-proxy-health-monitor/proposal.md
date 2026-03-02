## Why

代理服务器的可用性通常是非常短暂的（尤其是免费公开代理）。目前 ProxyProbe 采用的是一次性扫描模式：扫完即输出，然后程序退出（或等待下一次手动运行）。这会导致即使输出了 `results.txt`，如果用户过几分钟再去使用，代理可能已经失效。

为了维护一个始终可用的高优代理池，我们需要引入“健康监测 (Health Monitor)”或“守护进程 (Daemon)”模式。在此模式下，系统在完成初次发现扫描后不退出，而是对 `results.txt` 中已标记为可用的代理进行定时轮回探测（例如每 1 分钟一次），一旦发现不可用立即将其移出可用池。

## What Changes

- **新增运行模式配置**: 在 `config.yaml` 增加 `daemon_mode` 和 `monitor_interval`（例如 `1m`）配置。
- **引入主循环与后台守护**: 当开启 `daemon_mode` 时，`main.go` 不再扫描结束后退出，而是启动一个后台 Goroutine 专门负责定时验证当前的存量代理池。
- **动态结果更新**: 持久化结果文件需要在探测失败时动态更新（或只在内存中维护，定期 Dump）。

## Capabilities

### New Capabilities
- `continuous-health-monitor`: 允许系统以常驻进程的方式运行，定时对已知可用代理发起验证，以维持代理池的高可用状态。

### Modified Capabilities
- `cli-framework`: 新增守护进程模式的配置和生命周期管理。

## Impact

- ProxyProbe 从一个单纯的“扫描器”演进为一个真正的“代理池管理器”。
- `results.txt` 将变成一个动态更新的视图，始终反映当前秒级可用的代理列表。
