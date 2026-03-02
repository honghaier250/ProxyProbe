# 目标提供者抽象规格

## Requirements

### Requirement: 统一的目标提供者接口
系统 MUST 定义一个统一的 `TargetProvider` 接口，以便解耦不同的目标生成逻辑（例如网段扫描或在线抓取）。

#### Scenario: 不同的提供者接入调度器
- **WHEN** 系统配置了网段扫描和代理发现两类任务
- **THEN** 它们都能通过实现 `TargetProvider` 接口，将生成的目标无缝传递给调度器 (`Scheduler`)。

### Requirement: 收集并去重目标
在进入主扫描流程前，系统 MUST 收集所有 Provider 提供的目标，并剔除重复的 `IP:Port` 组合。

#### Scenario: 合并并去重不同来源的目标
- **WHEN** 多个 Provider 返回了包含相同 `IP:Port` 的目标列表
- **THEN** 最终传递给调度器的目标列表中，该 `IP:Port` 只保留一份。

### Requirement: 并发存活探测过滤
系统 SHALL 在目标分发前，并发地检测所有的目标的存活状态。系统 MUST 使用目标自身的 IP 和目标端口 (`Target.IP:Target.Port`) 进行探测（TCP Ping），而不能仅仅依赖一组硬编码的常用端口。 只有该目标端口能成功建立连接的主机，才被视为“该代理服务存活”，并下发给扫描引擎。

#### Scenario: 探测非常规端口的可用代理
- **WHEN** 用户或抓取源提供了一个非常规端口的目标（例如 `1.2.3.4:2048`），且该主机关闭了所有其他常规端口（如 80, 443）
- **THEN** 系统通过对 `2048` 端口进行探测，正确识别其为存活，并将其加入后续队列，避免被误杀。

### Requirement: 基于文件的历史目标加载 (FileProvider)
系统 SHALL 支持从现有的输出文件中加载曾经验证成功的代理记录。加载时 MUST 保留该记录中的协议类型信息（如 http, socks5）。

#### Scenario: 成功加载历史代理
- **WHEN** 指定的 `output_file` 存在且包含 `[socks5] 1.1.1.1:1080`
- **THEN** 系统生成一个 `ProtocolHint` 为 `socks5` 的目标。

### Requirement: 历史目标优先验证
系统 MUST 确保来自文件的历史目标在分发时排在普通扫描目标之前，以便用户能最快得到现有代理池的更新状态。

#### Scenario: 历史目标在首位
- **WHEN** 同时存在发现源和历史文件源
- **THEN** 调度器首先发送历史文件中的 IP 给扫描引擎。
