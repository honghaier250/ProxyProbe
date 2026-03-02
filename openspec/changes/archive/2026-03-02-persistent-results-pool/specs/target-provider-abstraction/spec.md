## MODIFIED Requirements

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
