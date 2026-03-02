## 1. 修复配置合并优先级

- [x] 1.1 审查 `internal/config/config.go` 中的 `mergeWithFile` 函数。
- [x] 1.2 统一重写所有的合并判断逻辑：确保仅仅当 `!isSet(flagName)` 为真，并且 `fileCfg.Field` （文件解析值）包含有效/非零设置时，才将 `fileCfg.Field` 的值赋给 `cfg.Field`。彻底移除 `cfg.Field = fileCfg.Field` 右侧那些“画蛇添足”的 `&& fileCfg.FastMode` 等判断。
- [x] 1.3 修复 `SkipOffline` （没有 flag 时也可能被错误覆盖）的逻辑。

## 2. 验证与清理

- [x] 2.1 编写单元测试 `TestConfigMergePriority`，分别测试“仅 CLI”、“仅 File” 和 “CLI 与 File 冲突” 三种情况下，各种类型参数（布尔、整数、字符串）的最终值是否符合预期。