## 1. 完善配置解析层的状态清洗

- [x] 1.1 修改 `internal/config/config.go`，在 `validateAndParse` 方法中（或者在合并逻辑结束后），添加强制清洗逻辑：如果 `cfg.FastMode == true`，则将 `cfg.SlowMode` 设为 `false`，将 `cfg.RateLimit` 设为 `0`，将 `cfg.Jitter` 设为 `0`。

## 2. 优化调度器防御逻辑

- [x] 2.1 修改 `internal/engine/scheduler.go` 中的 `NewScheduler` 函数，将限速器初始化的条件更新为 `if !cfg.FastMode && (cfg.SlowMode || cfg.RateLimit > 0)`，以确保只有在非快速模式且确实需要限速时才创建 `limiter`。

## 3. 测试与验证

- [x] 3.1 编写单元测试验证当同时配置 `fast_mode` 和 `rate_limit` 时，`validateAndParse` 是否能正确将 `rate_limit` 归零。
- [x] 3.2 运行程序验证 `--fast` 下的扫描速度是否真正放开。