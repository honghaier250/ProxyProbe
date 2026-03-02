## Why

目前 ProxyProbe 的目标主要来源于命令行参数（如指定的网段 CIDR 和端口），需要使用者事先知道潜在的代理所在范围。为了提升工具的自动化程度和实用性，需要使其能够自动从互联网上公开的代理列表源（如 Github 上的纯文本列表）抓取潜在代理。通过提供即插即用的代理发现机制，进一步将 ProxyProbe 打造成一个集“自动发现”与“隐蔽验证”于一体的代理工具。

## What Changes

- **新增配置项**: 在 `config.yaml` 中新增 `discovery` 配置块，支持定义多个爬虫源（目前首发支持类型为基于正则的直接网页内容提取），包括抓取源的名称和 URL。
- **新增 Discovery 模块**: 新增内部包实现前置并发加载功能，在启动主扫描流水线前，并发请求配置的抓取源。
- **新增正则解析器**: 通过全局正则表达式，从网页或文本响应体中提取出 `IP:Port` 格式的目标。
- **新增去重与合并**: 引入一个临时过滤结构，将自动发现的目标与 CLI 中传入的目标进行合并去重。
- **抽象 TargetProvider 接口**: 重构现有的目标生成逻辑，抽象出 Provider 概念，以便统一管理 Range（网段生成）和 Scraper（在线抓取）生成的目标，无缝接入现有的 Scheduler 队列。

## Capabilities

### New Capabilities

- `proxy-discovery-engine`: 定义自动从配置的在线来源（如 HTTP txt）并发抓取内容并使用正则表达式提取 `IP:Port` 列表的前置收集能力。
- `target-provider-abstraction`: 定义 `TargetProvider` 接口以解耦目标生成方式，使得 CLI CIDR 生成和在线发现的目标可以统一推送到现有的打乱及限速分发器。

### Modified Capabilities

- 空 (现有能力没有本质的规格变化，主要是输入源的扩展)

## Impact

- 核心流水线 (`Scanner` 和 `Prober`) 及其隐蔽特性 (`Rate Limit` 和 `Shuffle`) 完全不受影响且无需改动。
- 启动流程会有轻微变化，在扫描开始前会有短时间的“前置抓取”阶段（受超时控制）。
- 需要修改并重构 `internal/config.go` 中的目标收集和 `internal/engine/scheduler.go` 的分发接入逻辑，以适配新抽象的 `TargetProvider` 模式。
