## Context

在当前的 `internal/config/config.go` 中，虽然 `FastMode` 和 `SlowMode` 作为布尔标志暴露给了用户，但在解析参数后并没有做严格的互斥和状态清洗。由于 `rate_limit` 的默认值是 1000，当用户指定 `--fast` 时，`RateLimit` 的值仍然是 1000（如果用户没有显式修改）。

在 `internal/engine/scheduler.go` 的 `NewScheduler` 初始化逻辑中：
```go
if cfg.SlowMode || cfg.RateLimit > 0 {
    limit := rate.Limit(cfg.RateLimit)
    // ...
    s.limiter = rate.NewLimiter(limit, 1)
}
```
这导致只要 `cfg.RateLimit > 0`（这是默认情况），不管 `cfg.FastMode` 是真是假，限速器都会被初始化，使得 `--fast` 的语义（无延迟、不限速）被破坏。

## Goals / Non-Goals

**Goals:**
- 在配置验证层（`validateAndParse`）强制执行 `FastMode` 的语义：当开启快速模式时，其他所有与隐蔽、减速相关的配置必须被重置或忽略。

**Non-Goals:**
- 不修改现有的 `FastMode` 之外的限速算法，只处理其“是否被启用”的开关。

## Decisions

1.  **在配置解析阶段进行状态清洗**
    *   **Decision**: 在 `config.go` 的 `validateAndParse` 方法中加入以下逻辑：
        ```go
        if cfg.FastMode {
            cfg.SlowMode = false
            cfg.RateLimit = 0
            cfg.Jitter = 0
        }
        ```
    *   **Rationale**: 将逻辑集中在配置解析阶段是最干净的做法。这不仅能修复调度器，还能确保任何读取该 `cfg` 的其他模块（如果有的话）都能得到一致的状态。即：`FastMode` 是绝对的老大，一旦开启，所有缓慢属性归零。

2.  **调度器逻辑的轻微防御**
    *   **Decision**: 尽管在配置层已经清零了 `RateLimit`，但在 `scheduler.go` 的判断条件中可以增加一层显式语义检查，以增强代码可读性：
        ```go
        if !cfg.FastMode && (cfg.SlowMode || cfg.RateLimit > 0) { ... }
        ```
    *   **Rationale**: 防御性编程，明确告诉看代码的人：FastMode 下绝对没有限速器。

## Risks / Trade-offs

-   **[Trade-off] FastMode 会覆盖用户故意设置的限速** → **Mitigation**: 这是符合语义的。如果用户输入了 `--fast --rate 500`，`--fast` 应该忽略 `--rate`，因为这两个选项本身就是矛盾的。将这一点明确后，工具的行为反而更可预测。