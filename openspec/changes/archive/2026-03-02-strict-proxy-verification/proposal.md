## Why

目前 ProxyProbe 的协议验证 (`Prober`) 存在明显的“假阳性” (False Positive) 漏洞。当验证目标（如 `https://www.google.com`）时，Go 语言的 `http.Client` 虽然会隐式使用 HTTP `CONNECT` 方法尝试建立安全隧道，但如果遇到某些配置不当或恶意的缓存/劫持代理，它们可能会直接拦截请求并返回含有验证关键词（如 "Google"）的伪造 200 页面。这会导致代理被误判为“可用”，但在实际使用诸如 `curl` 或浏览器进行 HTTPS 代理访问时，会遭遇 `Connection reset by peer` (不支持 CONNECT 方法) 或 403 Forbidden 错误。为了保证代理池的纯度，我们需要强化代理连通性验证机制。

## What Changes

- **新增显式 HTTPS CONNECT 测试**: 修改目前的 HTTP 代理验证逻辑，如果验证 URL 是 `https://` 开头，在发送真正的 HTTP GET 请求之前，先显式地测试底层的 TCP 连接能否成功建立 HTTP CONNECT 隧道。
- **配置支持（可选）**: （在未来的迭代中）可能需要区分 `verify_method` 是简单的 GET 还是必须支持 CONNECT 隧道。目前阶段优先增强对 HTTPS URL 的隐式 CONNECT 支持。

## Capabilities

### New Capabilities
<!-- 空 -->

### Modified Capabilities
- `verification-engine`: 修改代理可用性验证规则，增加对于 HTTPS 目标的严格隧道建立验证要求。

## Impact

- `internal/prober/prober.go` 中的 HTTP 验证逻辑需要大幅修改，不再仅仅依赖 `http.Client` 的一次性调用，而是可能需要拆分为底层隧道拨号测试和上层内容验证。
- 能够过滤掉大量虚假的透明代理或蜜罐代理，输出的有效代理数量可能大幅减少，但质量（真实可用性）将显著提高。