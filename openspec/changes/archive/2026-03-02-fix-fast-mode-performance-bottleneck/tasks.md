## 1. 消除性能瓶颈

- [x] 1.1 修改 `internal/config/config.go` 中的 `validateAndParse` 函数，添加逻辑：如果 `cfg.FastMode` 为真，则将 `cfg.SkipOffline` 设为 `false`。

## 2. 优化日志体验

- [x] 2.1 修改 `cmd/proxyprobe/main.go`，将“Starting scan...”日志块移动到 `GatherTargets` 调用之后，并更新其输出内容，直接打印总的 unique targets 数量。

## 3. 验证

- [x] 3.1 运行 `./proxyprobe --fast --config config.yaml --verbose`，验证日志显示的目标总数正确，且扫描开始后立即有大量并发产出（不再长时间挂起）。
