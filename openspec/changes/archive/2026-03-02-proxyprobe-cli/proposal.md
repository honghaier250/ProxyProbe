## Why

需要一个高效、隐蔽且高度可定制的代理扫描工具，用于自动发现和验证网络中的可用代理服务。现有的工具要么过于笨重，要么缺乏针对防火墙和 IPS 的慢速隐蔽探测能力。ProxyProbe 旨在填补这一空白，提供类似 nmap 脚本的灵活性，同时利用 Go 的高并发特性实现极速的网段覆盖。

## What Changes

- **新增 CLI 框架**: 实现 ProxyProbe 的命令行入口，支持复杂的参数解析（目标网段、端口选择、扫描模式、验证规则）。
- **新增 Two-Phase 扫描架构**: 实现“端口发现 (Port Discovery)”和“代理验证 (Proxy Verification)”两阶段的 Pipeline 核心工作流。
- **新增 Fast/Slow 扫描模式**: 实现基于全局目标洗牌 (Global Shuffle) 和自适应令牌桶限速 (Rate Limit with Jitter) 的防拦截扫描机制。
- **新增验证引擎 (Verification Engine)**: 实现支持自定义目标 URL、期望状态码和正则匹配的代理可用性验证逻辑。

## Capabilities

### New Capabilities

- `cli-framework`: 定义命令行输入参数、帮助信息和执行入口。
- `two-phase-scanner`: 定义全端口发现与协议验证的流水线调度机制。
- `evasion-scheduler`: 定义快速并发扫描与慢速隐蔽扫描（限速、抖动、乱序）的控制逻辑。
- `verification-engine`: 定义基于 HTTP/SOCKS 协议的自定义可用性检查规则。

### Modified Capabilities

- 空 (这是一个全新项目)

## Impact

这是一个全新的项目。它将确立 `cmd/proxyprobe` 作为程序入口，并在 `internal/` 下建立核心的扫描、调度和验证模块。将依赖 `golang.org/x/time/rate` 用于限速控制。