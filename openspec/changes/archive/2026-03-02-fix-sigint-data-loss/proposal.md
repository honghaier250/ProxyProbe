## Why

在目前的实现中，`main.go` 会在启动时通过 `FileProvider` 加载现有的 `results.txt` 并存放到内存中的 `poolManager` 中，然后在初始扫描完成后调用 `poolManager.DumpToFile()` 将验证成功的结果持久化。
但是，如果用户在“初始扫描阶段”按下 `Ctrl+C` 提前终止程序，或者由于外部因素导致 `ctx` 被取消，扫描流水线会立即退出，并在收集不到完整结果的情况下过早调用 `DumpToFile()`。这会导致 `poolManager` 用不完整的甚至是空的内存状态覆盖 `results.txt`，从而造成旧有有效代理数据的灾难性丢失。我们需要修复这一优雅退出（Graceful Shutdown）时的状态保护逻辑。

## What Changes

- **保护中断下的文件覆写**: 修改 `main.go`，在执行 `poolManager.DumpToFile()` 之前检查上下文（`ctx.Err()`）。如果发现程序是被中断信号取消的，可以选择跳过覆写或者提供更好的退出逻辑。
- **改进历史代理处理**: 事实上，既然 `FileProvider` 已经将旧代理加到了 `targets` 列表中，只要验证成功它就会被即时加入 `poolManager`。但如果在它被验证之前程序就退出了，那它就丢失了。因此我们应该修改合并逻辑，防止不完整状态污染硬盘。

## Capabilities

### Modified Capabilities
- `continuous-health-monitor`: 修复与守护进程及池管理集成时的优雅退出逻辑。

## Impact

- 用户的历史代理数据在强制中断时将得到保护，不会再出现“跑一半退出导致整个代理池清空”的问题。
