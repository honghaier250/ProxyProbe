## Context

ProxyProbe 是一个新的用 Go 编写的高性能代理扫描 CLI 工具。它的目标是快速发现网络中的可用代理服务器，并且特别强调在恶劣网络环境（有防火墙或 IPS/IDS）下的隐蔽探测能力。

目前的网络扫描工具通常分为两类：一类是像 Nmap 这样大而全的网络探测工具，但在特定的 HTTP/SOCKS 代理验证上相对较重；另一类是像 httpx 这样的专用 HTTP 探测工具，但它们不具备代理扫描的特定场景优化（比如混合端口发现和代理握手）。

为了实现“防拦截扫描”，我们需要在这个新工具的架构中深深植入“流量乱序”和“精确控速”的理念。

## Goals / Non-Goals

**Goals:**
- 实现全端口（1-65535）的自动发现。
- 实现一个“两阶段扫描架构” (Two-Phase Pipeline)：`TCP Connect Scan -> Proxy Verification`。
- 实现防拦截的慢速模式（Slow Mode），支持全局 IP:Port 目标洗牌（Shuffle）、固定限速（PPS 控制）和每次请求间的随机抖动（Jitter）。
- 支持用户自定义代理验证的期望值（目标 URL、HTTP Status Code、Body Regex Match）。
- 输出格式支持 Stdout（流式文本）和 JSON 格式，方便与其它 Pipeline 工具集成。

**Non-Goals:**
- TCP SYN Scan (Raw Socket 扫描)。为了跨平台兼容性和避免 root 权限要求，首个版本仅实现 TCP Connect 扫描。
- 代理指纹识别（如识别目标是 Squid 还是 V2Ray）。目前只关注代理协议层面的握手和连通性。

## Decisions

1.  **扫描架构：Pipeline 模式（Go Channels）**
    *   **Decision**: 不采用 Batch 模式（扫完所有开放端口后再进行验证），而是使用 Pipeline 模式。
    *   **Rationale**: 默认扫描 1-65535 全端口时，任务量巨大。如果采用 Batch 模式，用户可能需要等待几十分钟才能看到第一个验证结果。使用 Pipeline 模式（通过 Channel 传递发现的开放端口），可以在发现开放端口的瞬间立即进行第二阶段验证，实现结果的流式输出，提升用户体验。

2.  **并发模型与限速控制**
    *   **Decision**: 使用定长的 Worker Pool 限制并发 Goroutine 数量，防止 FD（文件描述符）耗尽。同时，在任务分发层（而不是 Worker 层）使用 `golang.org/x/time/rate` 加上自定义的 Jitter 逻辑来实现全局限速。
    *   **Rationale**: 系统默认的 `ulimit -n` 较小，无限制的 Goroutine 会导致 `too many open files` 错误。全局的 Token Bucket 算法能最精确地控制每秒发包数 (PPS)。

3.  **目标打乱 (Global Shuffle)**
    *   **Decision**: 在生成所有扫描目标（例如 256 个 IP × 65535 个端口 = 1600 万个组合）后，在内存中进行完全的洗牌。
    *   **Rationale**: 这是隐蔽模式的核心。顺序扫描一个 IP 的连续端口或连续扫描多个 IP 的同一端口极易被 IDS 识别。完全洗牌能将探测流量分散成类似网络背景噪声的状态。需要注意的是，生成 1600 万个内存对象可能占用一定的内存，但对于现代机器来说是可以接受的（约几十到上百 MB），可以通过紧凑的数据结构来优化。

4.  **去重机制**
    *   **Decision**: 仅使用 `IP:Port` 字符串进行简单的线程安全 Set（`sync.Map` 或带 Mutex 的 Map）去重。
    *   **Rationale**: 保持逻辑简单，防止用户输入重叠的网段（如 `10.0.0.0/24` 和 `10.0.0.5`）导致重复扫描。

## Risks / Trade-offs

-   **[Risk] File Descriptor 耗尽** → 默认 Worker 数量设置不宜过大（例如 1000 以内），并在文档中明确提示用户可能需要调整系统 `ulimit`。
-   **[Risk] 内存占用过高（Global Shuffle）** → 如果扫描一个 `/16` 网段的 65535 端口（42亿个组合），将其全部加载到内存中进行洗牌会导致 OOM。
    *   *Mitigation*: 在首个版本中，可以限制单次扫描的 IP 数量上限（如最多支持 `/24` 或 `/16` 但不包含全端口）。或者，未来可以实现一个基于加密算法（如 Feistel Cipher 或 LCG）的 O(1) 空间复杂度的伪随机序列生成器来代替内存洗牌。首版先实现内存数组洗牌，并设定合理的并发网段上限。