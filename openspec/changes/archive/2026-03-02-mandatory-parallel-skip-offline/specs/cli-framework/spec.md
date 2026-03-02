## REMOVED Requirements

### Requirement: 手动控制跳过离线主机
**Reason**: `skip_offline` 选项已被移除，该行为已重构为系统的默认内置并发行为，以消除单线程探测带来的性能瓶颈。
**Migration**: 移除命令行参数 `--skip-offline` 及配置文件中的相应字段。系统现在会自动且并发地执行该探测。
