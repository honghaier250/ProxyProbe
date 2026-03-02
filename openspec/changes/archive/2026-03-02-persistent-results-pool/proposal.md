## Why

目前 ProxyProbe 的 `results.txt` 处理方式较为简单：启动时读取旧结果，但随后会立即截断（Truncate）该文件以写入新结果。这种方式存在风险，且对旧代理的重复利用不够高效。我们需要实现一个“持久化代理池”管理机制：程序启动时优先加载并校验已存在的代理，自动剔除其中已失效的节点，并将新发现的可用代理追加或同步到结果文件中，确保 `results.txt` 始终维护着一份最新且有效的代理资产。

## What Changes

- **新增 FileProvider**: 实现一个专门读取 `output_file` 的 Provider，能够解析 `[protocol] ip:port` 格式。
- **增强 Target 模型**: 在 `models.Target` 中增加 `ProtocolHint` 字段，允许 Provider 提示已知的协议，从而加速 Prober 的验证过程（跳过盲测）。
- **重构启动流程**: 
    - 修改 `main.go`，将 `output_file` 作为一个优先的 `FileProvider` 加入收集列表。
    - 确保 `GatherTargets` 能够保证来自 `FileProvider` 的目标被首先分发。
- **安全的文件更新**: 修改文件写入逻辑，不再一启动就截断文件，而是通过内存去重和流式写入，确保失效的旧代理不会出现在新文件中，而有效的旧代理和新代理能有序保存。

## Capabilities

### Modified Capabilities
- `target-provider-abstraction`: 新增 `FileProvider` 支持，并支持目标优先级或顺序控制。
- `verification-engine`: 支持根据 `Target` 携带的协议提示进行定向验证。

## Impact

- `results.txt` 将变成一个“活”的代理池，每次运行都会自动完成“去残存、留精华、添新品”的过程。
- 提高了验证效率，已标记协议的代理不再需要重复尝试所有协议。
- 增强了数据安全性，防止因中途停止程序导致旧结果全部丢失。
