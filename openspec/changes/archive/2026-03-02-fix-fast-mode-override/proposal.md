## Why

目前在 ProxyProbe 中，如果用户启用了 `fast_mode` (`--fast`)，期望程序能够“火力全开”地进行扫描以追求最高速度。但由于内部配置解析逻辑的遗留问题，即使在 `fast_mode` 下，默认的 `RateLimit` (1000 PPS) 依然会生效并初始化限速器，导致实际上 `--fast` 依然被隐藏的全局速率限制所束缚。为了让 `fast_mode` 真正达到不限速、无延迟、不打乱的“狂暴模式”，我们需要明确 `fast_mode` 对其他隐蔽性参数的覆盖关系。

## What Changes

- **明确 FastMode 优先级**: 修改配置验证阶段，当 `FastMode` 为 `true` 时，显式地禁用 `SlowMode`，并将 `RateLimit` 和 `Jitter` 强制重置为 0（代表无限速/无延迟）。
- **完善限速器初始化逻辑**: 确保在 `internal/engine/scheduler.go` 中，当且仅当不是 `FastMode` 且 `RateLimit > 0` 或 `SlowMode` 时，才初始化限速器。

## Capabilities

### New Capabilities
<!-- 空 -->

### Modified Capabilities
- `evasion-scheduler`: 明确并强化 `fast_mode` 对限速器和调度器行为的绝对覆盖，使其成为一个真正的无限制直通模式。

## Impact

- 使用 `--fast` 命令的用户将体验到扫描速度的显著提升（仅受限于 `--concurrency`），之前隐藏的 1000 PPS 限制将被彻底解除。
- 配置验证逻辑（`internal/config.go`）和调度器初始化逻辑（`internal/engine/scheduler.go`）将被轻微修改。