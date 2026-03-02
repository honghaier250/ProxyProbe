## Context

之前我们在 `strict_transport.go` 中实现的自定义 `http.Transport`，重写了 `DialContext` 来手动发送 `CONNECT` 并执行 `tls.Client(...).HandshakeContext(...)`。
由于我们把这个包裹了 TLS 的连接返回给了 `DialContext`，Go 的 `http.Transport` 在看到它来自 `DialContext` 并且我们要访问的是 `https://` 时，它会期望在这个连接上**再**进行一次 TLS 握手，或者它会被内部状态机混淆，最终导致发送的加密/非加密状态错乱，抛出 `http: server gave HTTP response to HTTPS client`。

正确的方式是：如果我们要接管 HTTPS 的 TLS 握手，必须将返回 TLS 连接的函数赋值给 `Transport.DialTLSContext`。

## Goals / Non-Goals

**Goals:**
- 修复 `newStrictHTTPTransport` 和 `newStrictSOCKS5Transport` 中的挂载点错误。
- 保证 HTTPS 验证不仅能握手成功，还能成功拉取到网页。

## Decisions

1.  **分离 DialContext 和 DialTLSContext**
    *   **Decision**: 
        - 对于 HTTP 代理：我们不需要拦截 `DialContext`（对于普通的 `http://` 验证，依然完全依赖自带的 `Proxy: http.ProxyURL` 即可）。我们只需设置 `DialTLSContext`，在这里面手动拨号代理、发 CONNECT、并执行 TLS 握手。
        - 对于 SOCKS5 代理：同样的，普通 HTTP 请求交给普通的 `DialContext`（直接返回 socks 拨号的连接），HTTPS 请求交给 `DialTLSContext`（在 socks 拨号后包裹 TLS 握手）。

## Risks / Trade-offs
- 无明显风险。这是修正标准库调用的标准解法。