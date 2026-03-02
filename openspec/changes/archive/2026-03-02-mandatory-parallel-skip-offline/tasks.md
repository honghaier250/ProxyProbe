## 1. 清理配置与标志

- [x] 1.1 从 `internal/config/config.go` 的 `Config` 结构体和 YAML 标签中移除 `SkipOffline`。
- [x] 1.2 从 `ParseConfig` 的 `pflag` 定义中移除 `skip-offline` 标志。
- [x] 1.3 从 `validateAndParse` 和 `mergeWithFile` 中移除对 `SkipOffline` 的逻辑处理。
- [x] 1.4 更新 `config.example.yaml` 移除该配置项。

## 2. 实现并发过滤逻辑

- [x] 2.1 在 `internal/provider/manager.go` 中实现 `FilterAlive` 函数，使用 Worker Pool 并发探测 IP 存活状态。
- [x] 2.2 确保 `FilterAlive` 使用内部缓存，防止对同一 IP 的重复探测。

## 3. 重构调度器与主流程集成

- [x] 3.1 从 `internal/engine/scheduler.go` 中移除 `isHostAlive` 方法及 `aliveHosts sync.Map`。
- [x] 3.2 移除 `Scheduler.Dispatch` 循环中的顺序存活检测逻辑。
- [x] 3.3 修改 `cmd/proxyprobe/main.go`，在调用 `GatherTargets` 之后立即调用 `FilterAlive`。

## 4. 验证与性能测试

- [x] 4.1 编写单元测试验证 `FilterAlive` 能正确过滤掉离线 IP。
- [x] 4.2 实际运行，验证在大量离线 IP 存在时，扫描是否能迅速启动。
