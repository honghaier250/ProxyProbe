# 验证引擎规格

## Requirements

### Requirement: 两阶段并发扫描
系统 SHALL 使用两阶段扫描架构：第一阶段通过并发连接探测端口是否开放，第二阶段仅对开放端口进行应用层代理协议验证。

#### Scenario: 跳过关闭的端口
- **WHEN** 扫描器检测到某端口拒绝连接时
- **THEN** 该目标不应进入第二阶段的验证逻辑。

### Requirement: 支持多种代理协议
系统 SHALL 至少支持 HTTP 和 SOCKS5 代理协议的验证。

#### Scenario: 成功验证 HTTP 代理
- **WHEN** 某端口能够响应标准的 HTTP GET 代理请求时
- **THEN** 记录其为 HTTP 协议并输出结果。

### Requirement: 代理连通性验证必须排除伪造响应
系统 SHALL 通过发起真实的请求，并比对预期的状态码及响应体内容，以确认目标代理服务器是否真实可用。对于配置为 `https://` 的验证目标，系统 SHALL 显式地验证底层 HTTP CONNECT 隧道是否成功建立并成功完成 TLS 握手，且必须将握手后的安全连接正确暴露给上层应用层以进行加密 HTTP 传输，以排除直接返回伪造 200 响应的蜜罐或透明劫持代理，同时防止自身因连接状态混淆导致的内部解析失败。

#### Scenario: 正常的 HTTP 代理验证 (HTTPS 目标)
- **WHEN** 验证目标配置为 `https://` 网站，代理成功响应 HTTP CONNECT 请求并在隧道上完成了后续的 TLS 和 HTTP 通信，且返回的内容匹配期望值
- **THEN** 代理被判定为有效，并记录协议类型。

#### Scenario: 成功挂载 TLS 隧道
- **WHEN** `Prober` 尝试通过配置了严格握手的 Transport 发起 HTTPS 请求时
- **THEN** 内部构建的 TLS 隧道连接应通过 `DialTLSContext` 接口暴露，确保 `net/http` 库在该连接上发起加密的 HTTP/1.1 或 HTTP/2 会话，最终成功获取目标网页。

### Requirement: 使用协议提示加速验证
当一个目标携带 `ProtocolHint` 时，验证引擎 SHOULD 首先尝试该特定协议。如果该特定协议验证成功，SHOULD 跳过其他协议的测试。

#### Scenario: 定向协议验证
- **WHEN** 收到一个 `ProtocolHint` 为 `socks5` 的目标
- **THEN** 系统优先进行 SOCKS5 握手测试。
