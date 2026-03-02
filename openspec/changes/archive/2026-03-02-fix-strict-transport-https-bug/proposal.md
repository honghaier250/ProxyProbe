## Why

你发现了一个预期的可用代理 `1.2.3.4:2048` （在终端中 `curl -x` 可用）被 ProxyProbe 错误地清理出了 `results.txt`。

经过诊断，问题出在之前引入的“严格 HTTPS 隧道验证”逻辑（`newStrictHTTPTransport` 和 `newStrictSOCKS5Transport`）中。我们在 `DialContext` 中手动执行了 TCP 连接、发送 HTTP `CONNECT` 并完成了 `tls.Client` 的握手。由于我们返回的是一个已经包裹了 TLS 的连接，当 Go 的 `http.Client` 尝试通过这个连接发送 `https://` 请求时，如果我们将这个 TLS 连接返回给 `DialContext` 而不是 `DialTLSContext`，Go 标准库会认为这只是一个普通 TCP 连接，并尝试在上面发送纯文本的 HTTP 流量。这就导致了底层报错：`http: server gave HTTP response to HTTPS client`。

因为这个底层错误，所有支持 HTTPS 的优质代理实际上都在严格验证阶段被误判为不可用了！

## What Changes

- **修复 TLS 拨号器挂载点**: 将原来在 `newStrictHTTPTransport` 和 `newStrictSOCKS5Transport` 中定义的 `DialContext` 的逻辑（仅针对 `isHTTPS` 为 true 的分支），正确地挂载到 `http.Transport` 的 `DialTLSContext` 属性上。或者更简单地，在 `DialTLSContext` 中调用返回 TLS 连接的逻辑。

## Capabilities

### Modified Capabilities
- `verification-engine`: 修复由于 TLS 挂载点错误导致的优质 HTTPS 代理被大规模误杀的 Bug。

## Impact

- 这将彻底修复之前引入严格验证后导致“代理全军覆没”的假阴性（False Negative）问题。像 `1.2.3.4:2048` 这样真正优秀的代理将被正确识别并保存在结果中。
