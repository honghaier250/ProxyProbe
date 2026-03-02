## MODIFIED Requirements

### Requirement: 守护进程模式启动
系统 MUST 支持以常驻进程的方式运行，以提供持续的服务（如健康检查）。

#### Scenario: 开启 Daemon 模式
- **WHEN** 配置文件设置了 `daemon_mode: true` 或命令行传入 `--daemon`
- **THEN** 系统在完成一次完整的收集、扫描流水线后，不会直接 `os.Exit`，而是进入 `select {}` 等待操作系统的中断信号，同时后台定时任务继续执行。
