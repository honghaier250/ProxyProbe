## Context

在 `internal/provider/manager.go` 中，目前的 `FilterAlive` 实现是：
1. 提取出所有 `targets` 中的不重复 `IP`。
2. 对这些 `IP` 并发进行探测：依次尝试 `net.Dial` 端口 `80, 443, 22, 8080, 1080`。
3. 如果这几个端口都不通，就认为该 IP 死了（返回 `false`）。
4. 随后过滤掉所有死 IP 对应的 `Target`。

这个逻辑在应对公开爬虫源时非常有效，因为它们几乎都是 HTTP/HTTPS 代理。但当用户使用 CLI 参数手动指定了一个特定的、非标准端口的代理（如 `1.2.3.4:2048`）时，该 IP 可能并没开放 `80` 或 `22` 端口，只开放了 `2048`。于是该 IP 被判定为离线，它的所有 Target 被丢弃。

## Goals / Non-Goals

**Goals:**
- 修复因端口硬编码导致的特定可用代理被误杀。
- 保持 `FilterAlive` 作为“清道夫”的角色，防止大量死 IP 进入单线程分发队列造成的阻塞。

**Non-Goals:**
- 不引入需要 root 权限的 ICMP Ping（虽然标题带了 ping，但考虑到跨平台无特权执行的需求，基于目标端口的 TCP Connect 更加现实和可靠，可以被视作一种 "TCP Ping"）。

## Decisions

1.  **改变探测粒度：从 IP 级别到 Target (IP:Port) 级别**
    *   **Decision**: 不再将 Targets 聚合为 IP 并探测“常用端口”。改为：直接将每一个 `models.Target` 作为任务丢入 Worker Pool，尝试对其自身的 `t.IP:t.Port` 执行 `net.DialTimeout`。
    *   **Rationale**: 这和后面 `Scanner` 的逻辑几乎一致！既然目标就是看这个端口通不通，我们为什么要在前置阶段去试别的端口呢？如果该端口通了，不仅证明主机活着，还证明这个代理**极有可能**是可用的。
    *   **架构影响**: 这意味着 `FilterAlive` 几乎替代了 `Scanner` 的 `tcpConnect` 环节。这其实是一件好事。在 `FastMode` 解除了顺序阻塞之后，并发的 TCP 探测（TCP Ping）是最准确的存活指标。

2.  **重构 `FilterAlive`**
    *   **Decision**: 
        ```go
        func FilterAlive(ctx context.Context, targets []models.Target, concurrency int) []models.Target {
            // 使用 Worker Pool 并发对每个 target.IP:target.Port 执行 DialTimeout(1s)
            // 返回通了的 Targets
        }
        ```
    *   **Rationale**: 这样绝对不会漏掉任何一个特定端口的优质代理，同时也达到了过滤死代理的目的。

## Risks / Trade-offs

-   **[Trade-off] 重复的 TCP 握手** → **Mitigation**: `FilterAlive` 成功后，目标会进入 `Scheduler`，然后再进入 `Scanner`，此时 `Scanner` 会再对这个端口进行一次 `TCP Connect`。虽然这多了一次握手（消耗约几十毫秒和一点点带宽），但换来的是架构上的解耦：`Manager` 负责粗筛垃圾，`Scheduler` 负责打乱限速，`Scanner` 作为流水线第一步进行确认。这点开销完全可以接受。