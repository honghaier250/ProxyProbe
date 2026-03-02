## MODIFIED Requirements

### Requirement: 配置加载优先级必须严格遵循 CLI > File > Default
系统在加载和初始化配置时，对于同一个配置项，必须严格按照“命令行参数 > YAML 配置文件 > 默认值”的优先级进行覆盖合并。如果用户在命令行中显式声明了某项标志（无论该值是什么），该项设置绝对不能被配置文件中的值覆盖。

#### Scenario: 命令行优先级高于文件
- **WHEN** 用户在 `config.yaml` 中设置了 `fast_mode: false`，但在运行命令时输入了 `--fast`
- **THEN** 最终系统的 `FastMode` 必须为 `true`。

#### Scenario: 文件补全命令行未声明的配置
- **WHEN** 用户的命令行中只指定了 `--config config.yaml`，而 `config.yaml` 中设置了 `concurrency: 50`（非默认零值或默认值）
- **THEN** 最终系统的 `Concurrency` 必须为 `50`。

#### Scenario: 特殊布尔值和结构的正确判断
- **WHEN** 系统处理如 `SkipOffline`（默认 true）以及 `Discovery` 嵌套结构时
- **THEN** 合并逻辑必须优先检查对应的 CLI 参数或结构体状态，防止文件逻辑无条件覆盖已生效的默认值或 CLI 输入。