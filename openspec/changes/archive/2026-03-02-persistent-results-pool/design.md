## Context

当前架构：
1. `cfg.LoadPreviousProxies()` 读取文件内容到 `cfg.PreviousProxies` 字符串切片。
2. `main.go` 立即 `os.Create(cfg.OutputFile)` 截断文件。
3. `Scheduler` 将 `PreviousProxies` 加入目标列表（仅包含 IP:Port，丢失了原有的协议信息）。
4. `Prober` 验证成功后写回文件。

存在的问题：
- 丢失协议信息导致重校验速度慢。
- 一启动就删文件，中途崩溃会导致数据全失。
- 缺乏明确的优先级保证（虽然目前是 Head Insertion，但缺乏结构化保证）。

## Goals / Non-Goals

**Goals:**
- 将 `results.txt` 视作一个特殊的输入源。
- 优先验证 `results.txt` 中的代理。
- 自动剔除 `results.txt` 中失效的代理。
- 保留并利用历史记录中的协议信息。

**Non-Goals:**
- 实现复杂的数据库存储。依然保持纯文本文件的简洁性。

## Decisions

1.  **实现 `FileProvider` 替代 `LoadPreviousProxies`**
    *   **Decision**: 编写 `internal/provider/file.go`。它解析 `[protocol] ip:port` 格式，并填充 `models.Target` 的 `ProtocolHint`。
    *   **Rationale**: 将旧结果整合进 `Provider` 抽象，使得逻辑统一。

2.  **增强 `models.Target` 结构**
    *   **Decision**: 增加 `Protocol string` 字段（hint）。
    *   **Rationale**: 让 `Prober` 在看到 `hint == "socks5"` 时优先（或仅）测试 SOCKS5，极大提升存量代理的刷新速度。

3.  **分批次收集保证优先级**
    *   **Decision**: 在 `main.go` 中，不只是简单的 `GatherTargets`（并发无序），而是先 `Gather` 来自 `FileProvider` 的目标，再 `Gather` 其他 Providers 的。或者修改 `GatherTargets` 支持排序。
    *   **Refined Decision**: 在 `main.go` 中手动分两次调用 `Gather` 并合并，以保证 `results.txt` 里的目标排在数组最前面。

4.  **文件写入策略**
    *   **Decision**: 仍然使用流式写入以获得实时反馈。为了满足“移除失效值”，我们必须重写文件。
    *   **Safety**: 程序启动时先将 `results.txt` 读取到内存，然后以 `os.O_CREATE|os.O_WRONLY|os.O_TRUNC` 打开文件（在此时截断是安全的，因为旧数据已在 Provider 中缓存）。

## Risks / Trade-offs

-   **[Risk] 内存占用** → **Mitigation**: `results.txt` 通常不会太大（几万行），内存压力可控。
