## Context

目前 ProxyProbe 的流程是：`GatherTargets` -> `Scheduler.Dispatch` (顺序进行 `isHostAlive`) -> `Scanner`。
由于 `isHostAlive` 在 `Dispatch` 的单协程循环中顺序执行，遇到大量离线 IP 时，整个 Pipeline 都会停滞。

## Goals / Non-Goals

**Goals:**
- 将 `skip_offline` 提升为系统默认行为。
- 通过并发（Worker Pool）执行存活探测，确保即使面对数千个离线 IP，也能在秒级完成过滤。
- 简化 `Scheduler` 逻辑。

**Non-Goals:**
- 不改变存活探测的具体方法（目前依然尝试常见端口如 80, 443 等）。

## Decisions

1.  **在 Provider 层增加 `FilterAlive` 函数**
    *   **Decision**: 在 `internal/provider/manager.go` 中实现 `FilterAlive(ctx context.Context, targets []models.Target, concurrency int) []models.Target`。
    *   **Rationale**: 在目标收集完毕后立即进行并发过滤，可以保证传递给 `Scheduler` 的列表是精简且有效的。

2.  **存活探测并发控制**
    *   **Decision**: 使用一个独立的 Worker Pool 来并发执行 `net.DialTimeout`。为了防止对单一 IP 的多次探测，内部维护一个 `aliveCache (map[string]bool)`。
    *   *   **Rationale**: 合理控制并发数（复用配置中的 `concurrency` 或设定一个合理默认值，如 500），平衡过滤速度与系统资源。

3.  **移除 Config 中的配置项**
    *   **Decision**: 彻底清理所有涉及 `skip_offline` 的代码，包括 `pflag` 定义和 YAML 映射。

## Risks / Trade-offs

-   **[Risk] 对活跃主机造成短暂的网络冲击** → **Mitigation**: 存活探测只尝试 5 个常用端口，且使用了 1 秒的超时时间，相比后续的全端口扫描，这种冲击微乎其微。
