# CLI 框架规格

## Requirements

### Requirement: 复杂的参数解析
系统 SHALL 支持通过命令行参数和配置文件 (YAML) 进行配置。

#### Scenario: 解析目标网段和端口
- **WHEN** 用户输入 `proxyprobe 192.168.1.0/24 -p 80,8080`
- **THEN** 系统应能正确识别出待扫描的 IP 范围和端口列表。

### Requirement: 配置加载优先级必须严格遵循 CLI > File > Default
系统在加载和初始化配置时，对于同一个配置项，必须严格按照“命令行参数 > YAML 配置文件 > 默认值”的优先级进行覆盖合并。如果用户在命令行中显式声明了某项标志（无论该值是什么），该项设置绝对不能被配置文件中的值覆盖。

#### Scenario: 命令行优先级高于文件
- **WHEN** 用户在 `config.yaml` 中设置了 `fast_mode: false`，但在运行命令时输入了 `--fast`
- **THEN** 最终系统的 `FastMode` 必须为 `true`。

#### Scenario: 文件补全命令行未声明的配置
- **WHEN** 用户的命令行中只指定了 `--config config.yaml`，而 `config.yaml` 中设置了 `concurrency: 50`（非默认零值或默认值）
- **THEN** 最终系统的 `Concurrency` 必须为 `50`。

### Requirement: 守护进程模式启动
系统 MUST 支持以常驻进程的方式运行，以提供持续的服务（如健康检查）。

#### Scenario: 开启 Daemon 模式
- **WHEN** 配置文件设置了 `daemon_mode: true` 或命令行传入 `--daemon`
- **THEN** 系统在完成一次完整的收集、扫描流水线后，不会直接 `os.Exit`，而是进入 `select {}` 等待操作系统的中断信号，同时后台定时任务继续执行。

## Deprecated/Removed Requirements

### Requirement: 手动控制跳过离线主机
**Reason**: `skip_offline` 选项已被移除，该行为已重构为系统的默认内置并发行为，以消除单线程探测带来的性能瓶颈。
**Migration**: 移除命令行参数 `--skip-offline` 及配置文件中的相应字段。系统现在会自动且并发地执行该探测。
