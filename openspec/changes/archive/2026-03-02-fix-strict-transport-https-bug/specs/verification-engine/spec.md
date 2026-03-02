## MODIFIED Requirements

### Requirement: 代理连通性验证必须排除伪造响应
系统 SHALL 通过发起真实的请求，并比对预期的状态码及响应体内容，以确认目标代理服务器是否真实可用。对于配置为 `https://` 的验证目标，系统 SHALL 显式地验证底层 HTTP CONNECT 隧道是否成功建立并成功完成 TLS 握手，**且必须将握手后的安全连接正确暴露给上层应用层以进行加密 HTTP 传输**，以排除直接返回伪造 200 响应的蜜罐或透明劫持代理，同时防止自身因连接状态混淆导致的内部解析失败。

#### Scenario: 成功挂载 TLS 隧道
- **WHEN** `Prober` 尝试通过配置了严格握手的 Transport 发起 HTTPS 请求时
- **THEN** 内部构建的 TLS 隧道连接应通过 `DialTLSContext` 接口暴露，而不是普通的 `DialContext`，确保 `net/http` 库在该连接上发起加密的 HTTP/1.1 或 HTTP/2 会话，最终成功获取目标网页。