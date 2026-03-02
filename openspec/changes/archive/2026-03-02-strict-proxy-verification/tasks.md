## 1. 自定义传输层构建

- [x] 1.1 在 `internal/prober/prober.go` 中，重构 HTTP 客户端的 Transport 初始化逻辑，不再简单地直接使用 `http.ProxyURL` 进行全权委托。
- [x] 1.2 编写一个基于 `DialContext` 的自定义网络拨号器，当验证 URL 是 `https://` 开头时，先执行原始的 TCP 连接到 HTTP 代理服务器。
- [x] 1.3 在该 TCP 连接之上，手动发送 `CONNECT {targetHost}:{targetPort} HTTP/1.1` 请求，并解析代理服务器返回的状态码，确保是 200 系列 (`200 Connection established`)。
- [x] 1.4 如果 CONNECT 握手成功，使用 `tls.Client` 将这个 TCP 连接包装为 TLS 连接，并强制进行 TLS 握手 (`HandshakeContext`)，以提前暴露证书或协议错误。

## 2. 验证流集成

- [x] 2.1 将自定义的、支持严格 CONNECT 的传输层封装为 `http.RoundTripper`，并将其注入到执行验证请求的 `http.Client` 中。
- [x] 2.2 测试并确保：当代理是有效的真实代理时，正常的 HTTP 验证请求（状态码、正则）仍然按预期工作；当代理是拦截 `https://` 的蜜罐（无法建立真正 TLS 连接）时，连接在底层握手阶段失败。
- [x] 2.3 确保非 `https://` 开头的验证 URL 或 SOCKS5 的逻辑不受此新逻辑的破坏性影响（或通过类似结构平滑处理）。

## 3. 测试与清理

- [x] 3.1 编写单元测试模拟一个会“伪造 200 但不支持 CONNECT”的蜜罐 HTTP Server，确保新 Prober 会将其标记为无效。
- [x] 3.2 运行 ProxyProbe 测试公开列表，验证结果中的 HTTP 代理使用 curl 命令时不再出现大规模 `Connection reset by peer` 错误。