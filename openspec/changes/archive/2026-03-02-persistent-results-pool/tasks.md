## 1. 基础模型与 Provider 实现

- [x] 1.1 修改 `pkg/models/target.go`，在 `Target` 结构体中增加 `ProtocolHint string` 字段。
- [x] 1.2 在 `internal/provider` 下创建 `file.go`，实现 `FileProvider`。支持解析 `[protocol] ip:port` 行。
- [x] 1.3 在 `internal/prober/prober.go` 中优化验证逻辑：如果 `Target` 有 `ProtocolHint`，优先测试该协议。

## 2. 集成与优先级保证

- [x] 2.1 修改 `cmd/proxyprobe/main.go`，移除旧的 `cfg.LoadPreviousProxies()` 调用及其在 `config.go` 中的实现。
- [x] 2.2 在 `main.go` 中，先独立 Gather 并过滤 `FileProvider` 的目标，再 Gather 普通 Provider 的目标，将两者按序拼接。
- [x] 2.3 修改文件打开时机，确保在 Provider 加载完成后再打开 `OutputFile` 进行写入。

## 3. 验证

- [x] 3.1 编写单元测试验证 `FileProvider` 能够正确提取协议提示。
- [x] 3.2 模拟一个 `results.txt`，运行程序验证其中失效的代理被移除，有效的代理保留在文件顶部，新发现的代理追加在后。
