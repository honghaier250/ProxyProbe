## ADDED Requirements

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
