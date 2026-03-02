## 1. 配置扩展

- [x] 1.1 修改 `internal/config/config.go`，在 `Config` 结构体中添加 `DaemonMode bool` 和 `MonitorInterval time.Duration`。
- [x] 1.2 在 `ParseConfig` 中添加 `--daemon` 和 `--monitor-interval` 参数的解析与合并逻辑。
- [x] 1.3 更新 `config.example.yaml` 和当前的 `config.yaml`。

## 2. 实现 Pool Manager

- [x] 2.1 创建 `internal/pool/manager.go`。
- [x] 2.2 实现 `Manager` 结构体，内部包含一把读写锁 `sync.RWMutex`，和一个存储 `models.ProxyResult` 的切片。
- [x] 2.3 实现 `Add(result models.ProxyResult)` 方法用于收集初次扫描的结果，并去重。
- [x] 2.4 实现安全的原子文件写入函数 `dumpToFile(filename string, jsonFormat bool)`，确保写临时文件后 `os.Rename` 替换。

## 3. 实现后台健康检查循环

- [x] 3.1 在 `Manager` 中实现 `StartHealthMonitor(ctx context.Context, prober *prober.Prober, interval time.Duration)`。
- [x] 3.2 在循环中，定时拷贝出当前的所有代理，使用工作池并发地调用 `prober.verifyHTTP` 或 `prober.verifySOCKS5`。
- [x] 3.3 对于验证失败的代理，从主结构切片中删除；如果状态有变动，调用 `dumpToFile` 更新 `results.txt`。

## 4. 主流程集成

- [x] 4.1 修改 `cmd/proxyprobe/main.go`。移除原来的文件循环写入逻辑（`for res := range resultsChan`），改为将其喂给 `poolManager.Add(res)`。
- [x] 4.2 初次扫描结束后，调用 `poolManager.dumpToFile()` 立即保存结果。
- [x] 4.3 如果 `cfg.DaemonMode` 为 `true`，则启动 `poolManager.StartHealthMonitor`，并使用 `<-c` 或类似机制挂起主协程，阻止程序退出。
