## Context

在目前的生命周期中，`main.go` 中有这样的逻辑：
```go
// 拦截 Ctrl+C
c := make(chan os.Signal, 1)
signal.Notify(c, os.Interrupt, syscall.SIGTERM)
go func() {
    <-c
    cancel() // 取消 ctx
}()
...
// 主扫描循环
for res := range resultsChan {
    poolManager.Add(res)
}
// 循环结束（正常结束或 ctx 被取消导致 channel 关闭）
poolManager.DumpToFile()
```

当 `ctx` 被取消时，`Scanner` 和 `Prober` 会由于 select 到 `<-ctx.Done()` 而提前返回并关闭 channel。此时 `resultsChan` 循环会快速结束。
接着代码会无条件执行 `poolManager.DumpToFile()`。此时 `poolManager` 可能只收集到了少数几个刚刚被验证成功的代理。如果旧的有效代理还没来得及经过 `Prober` 的验证并重新加入 `poolManager`，它们就会在这次 `DumpToFile` 时被完全丢弃。

## Goals / Non-Goals

**Goals:**
- 在不完整的扫描阶段（被外部中断）结束时，**不要**将不完整的内存状态 Dump 到文件中。
- 保留完整的守护进程模式（Daemon Mode）逻辑，即初始扫描正常完成且进入守护模式后，正常的健康检查更新依然要写文件。

**Non-Goals:**
- 不涉及增量写入，保持现有的原子重写逻辑。

## Decisions

1.  **根据上下文错误跳过文件转储**
    *   **Decision**: 在 `poolManager.DumpToFile()` 调用前，检查 `ctx.Err()`。如果 `ctx.Err() == context.Canceled` 或 `context.DeadlineExceeded`，说明扫描是被中断的。此时我们应该跳过初次扫描后的 Dump。
    *   **Rationale**: 这是最安全的做法。中断意味着用户主动放弃了当前的扫描结果更新。宁可不更新这次新发现的少数代理，也绝不能弄丢积攒的历史代理。

2.  **优雅提示**
    *   **Decision**: 增加对应的日志输出。如果因为中断而跳过，打印 `Scan interrupted. Skipping file dump to prevent data loss.`

## Risks / Trade-offs

-   **[Risk] 中断时已经扫描出的新代理不会被保存** → **Mitigation**: 这是符合预期的。中断扫描本来就是不完整操作，保持磁盘状态与扫描前一致是最符合“不损坏数据”原则的。