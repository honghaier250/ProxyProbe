## Why

目前 ProxyProbe 的配置加载逻辑（`internal/config.go`）在合并命令行参数 (`pflag`) 和 YAML 配置文件时，存在部分默认值判断或合并逻辑不够严谨的问题。导致在某些情况下，即使命令行显式传递了某个参数（例如 `--fast` 或 `--verbose`），也可能会被配置文件中的错误设置覆盖，或者默认值的覆盖逻辑与用户的直觉期望不符（命令行选项 > 配置文件选项 > 默认值）。为了确保工具的行为符合用户的预期指令，需要修复并固化这一优先级规则。

## What Changes

- **修复配置合并逻辑**: 修改 `internal/config.go` 中的 `mergeWithFile` 函数。
- **完善参数存在性检查**: 确保在使用 `pflag.Lookup(name).Changed` 进行检查时，严格区分“未设置的默认值”与“用户显式输入的值”。
- **统一优先级规则**: 确保所有字段严格遵守 `CLI Argument` > `Config File` > `Default Value` 的优先级。

## Capabilities

### New Capabilities
<!-- 空 -->

### Modified Capabilities
- `cli-framework`: 修复和固化配置加载与参数合并的优先级规则。

## Impact

- 仅影响 `internal/config/config.go` 内部的合并逻辑。
- 用户的现有正常使用习惯不受影响，但之前可能遇到过的“命令行参数不生效”的边界情况将被修复。