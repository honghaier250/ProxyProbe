## Context

ProxyProbe 目前通过解析命令行传入的网段（CIDR）和端口（Ports）来生成扫描目标。为了支持从公共代理列表（如公开的 HTTP/SOCKS 代理 txt 文件）自动拉取潜在代理，我们需要引入一个前置的“发现（Discovery）”模块。

该模块需要在现有的 `config` 解析和 `scheduler` 调度之间插入，在不破坏现有两阶段（TCP 握手 -> 协议验证）流水线的前提下，将在线抓取的目标与本地计算的目标进行合并。

## Goals / Non-Goals

**Goals:**
- 提供基于 `config.yaml` 的自动发现源配置机制。
- 实现并发下载多个来源，并在设定的超时时间内完成。
- 实现简单的基于正则表达式的提取器，能够从网页或文本响应体中提取出 `IP:Port` 格式的代理。
- 定义 `TargetProvider` 接口，解耦目标生成逻辑（目前有 `RangeProvider`，新增 `ScraperProvider`）。
- 将发现的有效目标透明地注入到现有的限速和打乱机制中。

**Non-Goals:**
- 本次变更**不包含**实现 HTML DOM 解析或 JSON 解析逻辑。仅支持正则表达式提取 (Raw)。
- 本次变更**不包含**实现代理池持久化或在运行中重复拉取。Discovery 只在程序启动时前置运行一次。
- 本次变更**不跳过**发现代理的 TCP 握手阶段。所有代理一视同仁。

## Decisions

1.  **引入 `TargetProvider` 抽象**
    *   **Decision**: 定义一个接口 `TargetProvider` 包含 `Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error)` 方法。现有的 CIDR 解析将被重构为 `RangeProvider`，而新增的发现逻辑将被封装为 `ScraperProvider`。
    *   **Rationale**: 这样做可以将“如何获得目标”与“如何调度扫描目标”完全解耦，为未来添加各种不同类型的数据源（例如基于 API 或者特定文件格式）提供扩展性。

2.  **前置并发加载 (Pre-fetch Concurrency)**
    *   **Decision**: 在进入主扫描流程前，并发拉取所有的 `ScraperProvider`。所有的 Provider 执行完毕后（或者超时后），将所有的目标收集并去重，再生成包含所有唯一目标的切片 `[]models.Target`，最后传递给 `Scheduler` 现有的 `targets` 数组以供 Global Shuffle 使用。
    *   **Rationale**: 确保所有的目标在开始调度前都可用，这样 `Scheduler` 可以继续它的全局洗牌 (Global Shuffle) 策略，而不必重写复杂的调度器逻辑来适配流式的乱序分发。

3.  **使用 `sync.Map` 或 Map 进行临时去重**
    *   **Decision**: 不引入布隆过滤器 (Bloom Filter)。只使用一个临时的字典来实现 `O(1)` 时间复杂度的去重。
    *   **Rationale**: 考虑到单次运行获取的公开代理数量在十万级别，内存占用可以接受（几十 MB），可以避免引入外部依赖库并保持逻辑简单。现有的 `internal/engine/scheduler.go` 的 `prepareTargets` 中的 map 去重逻辑稍微修改即可复用。

4.  **配置文件扩展**
    *   **Decision**: 在 `config.yaml` 根级别加入 `discovery` 块，其中包含 `timeout` 以及一个 `sources` 列表（`name`, `url`）。

## Risks / Trade-offs

-   **[Risk] 抓取源超时阻塞主流程启动** → **Mitigation**: 必须为抓取操作设置严格的超时限制（默认为例如 10 秒）。如果某个源在超时未返回，则只记录错误并继续处理其他已抓取的数据。
-   **[Risk] 正则表达式导致高 CPU 使用率** → **Mitigation**: 预编译正则表达式一次并在所有提取器中共享使用。
