## Why

当前 `skip_offline`（跳过离线主机）作为一个可选配置项，且在调度器（Scheduler）中是单线程顺序执行的。这在处理大量目标（尤其是开启自动发现时）会导致严重的性能瓶颈，特别是在 `fast_mode` 下，顺序的存活探测会极大延缓扫描启动速度。为了简化用户配置并显著提升性能，我们决定将“跳过离线主机”做成系统的默认内置行为，并采用并发探测机制来彻底消除这一瓶颈。

## What Changes

- **移除 skip_offline 选项**: 从 `config.yaml` 示例、命令行参数以及内部 `Config` 结构体中移除 `skip_offline`。
- **新增并发过滤层**: 在目标收集（Gather）之后、调度（Schedule）之前，新增一个并发的存活探测过滤层。
- **重构调度器**: 移除 `Scheduler` 内部的 `isHostAlive` 顺序探测逻辑，使其专注于打乱和限速分发。
- **自动存活探测**: 无论何种扫描模式，系统都会并发检测主机的存活状态，并自动跳过不响应的主机。

## Capabilities

### Modified Capabilities
- `cli-framework`: 移除 `skip-offline` 参数及相关配置。
- `evasion-scheduler`: 移除内部顺序探测逻辑，改为接收已经过存活过滤的目标列表。
- `target-provider-abstraction`: 增强目标管理器，引入并发过滤能力。

## Impact

- 所有的扫描任务（无论是网段还是爬虫源）都将获得并发存活探测的加速效果。
- 代码逻辑更清晰，分工更明确：Provider 负责找，Manager 负责滤，Scheduler 负责发。
- 用户不再需要手动调整 `skip_offline`，系统将始终以最高效的方式运行。
