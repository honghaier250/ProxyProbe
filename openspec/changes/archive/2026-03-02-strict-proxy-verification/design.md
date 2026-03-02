## Context

目前，当目标代理被传递给 `Prober` 阶段时，如果它是 HTTP 代理，代码仅仅构造一个带 `Proxy: http.ProxyURL(...)` 的 `http.Transport`，然后调用 `client.Do(req)` 发出请求。

如果 `verify_url` 是 HTTPS，Go 的 `http.Client` 在底层会自动发起 HTTP `CONNECT` 方法来建立隧道。但这带来一个巨大的问题：部分伪劣或劫持代理在收到 `CONNECT` 后，并不返回错误，而是立刻“伪造”一个 `HTTP/1.1 200 OK` 响应，紧接着甚至返回了一个伪造的含有预期内容的 HTML 页面，但它并没有真的连通目标 HTTPS 服务器，或者它本身就不支持隧道代理，只是做了简单的透明缓存或劫持。

因此，单凭上层 HTTP 请求的响应并不能完全代表隧道的成功建立，且这掩盖了 `curl -x` 在底层因 TLS 握手失败或连接重置而暴露的真实错误。

## Goals / Non-Goals

**Goals:**
- 加强对代理连通性的底层验证，确保如果用户配置了 `https://` 的 `verify_url`，代理必须真实地建立起 HTTPS 隧道并完成后续通信。
- 从根源上消除因代理返回虚假 200 状态码或缓存页面而导致的“假阳性”。
- 在现有验证流水线中平滑引入隧道建立测试。

**Non-Goals:**
- 不改变当前基于状态码和正则匹配的核心业务逻辑。只是在这个逻辑之前/之中引入更底层的 `CONNECT` 真实性检测。
- 不增加外部的指纹验证服务（例如请求特定的 IP 回显 API）。

## Decisions

1.  **改变 HTTP 代理的验证逻辑，自己处理 CONNECT**
    *   **Decision**: 如果验证的是 `HTTPS` URL，我们不再完全依赖 Go 的上层 `http.Client` 自动处理代理，而是：
        1. 先手动向代理服务器发送 `CONNECT host:port HTTP/1.1` 请求。
        2. 必须等待并验证代理服务器返回 `HTTP/1.1 200 Connection established`。
        3. 然后，在这个接管的 TCP 连接之上，手动发起 TLS 握手 (`tls.Client`)。
        4. 最后，在这个 TLS 连接上执行真正的 HTTP 验证请求。
    *   **Rationale**: 这样做能够彻底剥离“假代理”的伪装。因为劫持代理虽然能伪造 200 页面，但它如果不支持底层 TLS 隧道，在第三步的手动 `tls.Client` 握手阶段就会因为证书错误、或者根本没有返回 TLS 握手包而直接崩溃。这完美模拟了 `curl -x` 的底层行为。

2.  **SOCKS5 代理验证保持原样**
    *   **Decision**: 对于 SOCKS5，目前使用的 `golang.org/x/net/proxy` 库已经处理了底层的握手协议，SOCKS5 代理通常较少进行应用层劫持（它们处于四层）。且 `curl -x socks5h://` 报的也是底层的版本/握手错误，这说明现有的错误能在更下层被捕获。如果有必要，可以检查 SOCKS5 的配置是否正确（如域名解析是在本地还是远端）。但目前核心的“假阳性”重灾区是公开 HTTP 代理。

## Risks / Trade-offs

-   **[Risk] 手动实现 CONNECT 和 TLS 增加了代码复杂度** → **Mitigation**: Go 的 `net/http` 和 `crypto/tls` 标准库足够强大。可以将这部分逻辑封装成一个专用的自定义 `http.RoundTripper`（即实现自定义的 `DialTLSContext` 方法）。这样就可以继续使用高层的 `http.Client` 进行状态码和正则验证，而底层的连接和握手被我们严格控制。
-   **[Risk] 部分良性代理建立连接很慢** → **Mitigation**: 严格遵守 `verify_timeout`，在自定义拨号器中传递 Context，保证不产生悬挂的 Goroutine。