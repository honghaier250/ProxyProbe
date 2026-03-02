## Context

目前 ProxyProbe 的 `Scheduler.Dispatch` 是一个单线程的循环，负责按限速要求分发目标。在这个循环中嵌入了 `isHostAlive` 逻辑：

```go
for _, t := range s.targets {
    // ...
    if s.cfg.SkipOffline && !s.isHostAlive(ctx, t.IP) {
        continue
    }
    // ...
}
```

`isHostAlive` 内部执行多个 TCP `DialTimeout`。当 `SkipOffline` 为 `true` 时，每一条不通的 IP 都会让这个分发循环停顿数秒。这在 `FastMode`（本意是最高速扫描）下是不可接受的性能瓶颈。

## Goals / Non-Goals

**Goals:**
- 让 `FastMode` 自动跳过 `SkipOffline` 检查。
- 优化启动日志，使其能反映出通过 Discovery 获得的目标总数。

## Decisions

1.  **在配置验证层禁用 `SkipOffline`**
    *   **Decision**: 在 `internal/config/config.go` 的 `validateAndParse` 函数中，加入 `if cfg.FastMode { cfg.SkipOffline = false }`。
    *   **Rationale**: 这是最快速且符合语义的修复。如果用户选择了快速扫描，他们通常不在乎是否对离线主机多做了一次 TCP 扫描（反正 Scanner 阶段本身就是并发的 TCP 连接，比顺序的存活探测快得多）。

2.  **日志时序调整**
    *   **Decision**: 在 `main.go` 中，将打印“Starting scan with X targets”的逻辑移动到 `allTargets := provider.GatherTargets(...)` 之后。
    *   **Rationale**: 之前的日志在 Discovery 抓取前打印，导致显示的目标数始终是 0（如果用户没传 CLI 参数），具有误导性。

## Risks / Trade-offs

-   **[Risk] 扫描带宽增加** → **Mitigation**: 既然是 `FastMode`，用户已经预期了高带宽占用。
