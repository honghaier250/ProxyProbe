## Context

目前 ProxyProbe 的生命周期是：收集目标 -> 过滤存活 -> 排队调度 -> 端口扫描 -> 协议验证 -> 写入文件 -> 程序结束。
要实现“定时探测”，程序必须转变为一个常驻服务。对于已经在 `results.txt` 中的代理，它们需要以指定的间隔重新进入验证流水线。

## Goals / Non-Goals

**Goals:**
- 提供 `--daemon` 标志，开启常驻模式。
- 在 Daemon 模式下，系统维护一个内存中的“存活代理池”。
- 后台循环定期将该池中的代理扔进 `Prober` 进行重新验证。如果失败，则踢出池子。
- 每次池子状态变更，自动覆盖更新 `results.txt`，确保其他工具读取时始终获取高质量的最新代理。

**Non-Goals:**
- 不涉及后台重复抓取新目标（Discovery 依然可以配置为定时抓取，但为了保持简单，本期仅针对**已发现的可用代理**进行频繁的存活健康检查）。

## Decisions

1.  **架构演进：引入 PoolManager**
    *   **Decision**: 在 `internal` 下新建 `pool` 包，包含一个 `Manager`。这个管理器负责接收 `Prober` 首次验证成功的结果，并将它们存入内存 `[]models.ProxyResult`。
    *   **Rationale**: 之前验证成功后直接向文件中写（Append）。现在因为需要支持“删除（踢出）”，我们必须在内存中维护全量状态，每次变更后全量覆写文件。

2.  **健康监测循环 (Health Loop)**
    *   **Decision**: `PoolManager` 启动一个 `time.Ticker`。每隔 `MonitorInterval`（如 1 分钟），它将当前池子里的所有代理提取出来，并发地使用 `Prober.verifyHTTP/SOCKS5` 再次进行检查。如果失败，从池子中删除并重写文件。
    *   **Rationale**: 这样设计与初次扫描（Discovery -> Scanner -> Prober）的重管线分离。健康检查不需要经历 `Scanner` (TCP 握手探测)，直接进行深度的 HTTP/HTTPS 验证即可，效率极高。

3.  **配置更新**
    *   **Decision**: 增加 `daemon_mode` (bool, default: false) 和 `monitor_interval` (time.Duration, default: 1m)。

## Risks / Trade-offs

-   **[Risk] 频繁覆写 `results.txt` 可能导致读取端拿到空文件** → **Mitigation**: 采用临时文件写入然后 `os.Rename` 替换的原子操作 (Atomic Write)，保证其他工具任何时候读取都不会遇到损坏的文件。