## 1. 重构 FilterAlive 逻辑

- [x] 1.1 打开 `internal/provider/manager.go`。
- [x] 1.2 将 `FilterAlive` 的粒度从按 IP 过滤改为按 Target 过滤。
- [x] 1.3 移除对 `isHostAlive`（基于硬编码端口）的调用。
- [x] 1.4 在 Worker Pool 中，直接对传入的每个 `models.Target` 的 `IP:Port` 发起 `net.DialTimeout`（例如 1s 或 2s 超时）。
- [x] 1.5 收集并返回成功建立连接的 Targets。

## 2. 测试与验证

- [x] 2.1 运行 `./proxyprobe --fast -v 1.2.3.4 -p 2048`，确认该非标准端口代理能够通过过滤阶段并进入扫描与验证阶段。