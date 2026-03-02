## 1. 基础接口与模型定义

- [x] 1.1 在 `internal/provider` 包中定义 `TargetProvider` 接口，包含 `Name()` 和 `Fetch(ctx, out, errs)` 方法。
- [x] 1.2 更新 `internal/config.go` 中的 `Config` 结构体，增加 `Discovery` 配置块（包含 `Timeout` 和 `Sources` 切片）。

## 2. 重构现有 Provider (RangeProvider)

- [x] 2.1 在 `internal/provider` 下创建 `range.go`，将原先在 `config.go` 或 `scheduler.go` 中的解析 CIDR 和 Ports 生成目标的逻辑封装为 `RangeProvider` 实现。

## 3. 实现 Discovery Provider (ScraperProvider)

- [x] 3.1 在 `internal/provider` 下创建 `scraper.go`，实现 `ScraperProvider` 接口。
- [x] 3.2 在 `scraper.go` 中实现基于全局正则表达式提取 `IP:Port` 字符串的提取器函数。
- [x] 3.3 在 `scraper.go` 中实现带超时的 HTTP 客户端，并发请求配置中的所有 URL，提取内容后发送到 `out` channel。

## 4. 目标收集与集成

- [x] 4.1 在 `internal/provider` 下创建 `manager.go` 或在适合的地方实现 `GatherTargets` 函数：接收一个 `[]TargetProvider`，并发执行它们的 `Fetch` 方法。
- [x] 4.2 在 `GatherTargets` 函数中实现基于字典 (`map[string]bool`) 的合并与去重逻辑。
- [x] 4.3 修改 `internal/engine/scheduler.go` 和 `cmd/proxyprobe/main.go`：在启动时调 用 `GatherTargets`，收集所有生成的和发现的目标，然后传递给现有的 `Scheduler`。

## 5. 测试与验证

- [x] 5.1 编写 `ScraperProvider` 的单元测试，利用本地模拟的 HTTP Server 验证正则提取和超时逻辑。
- [x] 5.2 编写 `GatherTargets` 的单元测试，验证多个 Provider 的结果是否被正确合并与去重。
- [x] 5.3 运行集成测试，验证通过 `config.yaml` 自动拉取的源能成功被 `Scanner` 和 `Prober` 消费。
