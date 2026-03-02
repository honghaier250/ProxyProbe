## 1. 修复 HTTP 代理的严格验证层

- [x] 1.1 在 `internal/prober/strict_transport.go` 的 `newStrictHTTPTransport` 中，恢复默认的 `Proxy: http.ProxyURL(...)` 设置。
- [x] 1.2 将手动 TCP Dial + CONNECT + TLS 握手的逻辑，从 `DialContext` 移动到 `DialTLSContext` 中。
- [x] 1.3 移除对 `isHTTPS` 的判断逻辑（因为 `DialTLSContext` 只在 HTTPS 请求时被调用）。

## 2. 修复 SOCKS5 代理的严格验证层

- [x] 2.1 在 `newStrictSOCKS5Transport` 中，将直接返回 SOCKS 拨号连接的逻辑放到 `DialContext`。
- [x] 2.2 将 SOCKS 拨号 + 包装 TLS 握手的逻辑放到 `DialTLSContext` 中。

## 3. 测试与验证

- [x] 3.1 运行测试服务器（如果有）。
- [x] 3.2 使用 `./proxyprobe --fast -v 1.2.3.4 -p 2048` 验证其能够成功被纳入 `results.txt`。