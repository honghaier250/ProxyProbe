## Context

目前 `internal/config/config.go` 使用 `pflag` 包来解析命令行参数。在 `ParseConfig` 函数中，我们先调用 `pflag.Parse()` 解析了命令行参数到 `cfg` 对象中，如果用户指定了 `--config`，我们接着调用 `cfg.mergeWithFile()` 去读取 YAML 配置并合并。

现有的合并逻辑是：
```go
isSet := func(name string) bool {
    f := pflag.Lookup(name)
    if f == nil {
        return false
    }
    return f.Changed // 这表示用户是否显式在命令行中传递了这个参数
}

if !isSet("fast") && fileCfg.FastMode {
    cfg.FastMode = fileCfg.FastMode
}
```
这段代码的初衷是：如果用户没有在命令行传入 `--fast`，那么就用配置文件里的。但这里有个漏洞：它只考虑了 `fileCfg.FastMode == true` 的情况去覆盖。如果 `fileCfg.FastMode` 是 `false` 呢？由于 Go 中 bool 默认是 false，这里恰巧没问题。
但是，对于 `SkipOffline` 这个默认值为 `true` 的字段：
```go
if fileCfg.SkipOffline != true { // Default is true, so if file says false, we respect it
    cfg.SkipOffline = fileCfg.SkipOffline
}
```
这段逻辑完全没有使用 `isSet("skip-offline")` 去检查命令行是否显式传了值。这意味着无论命令行怎么传，配置文件的逻辑可能都会干扰。

## Goals / Non-Goals

**Goals:**
- 统一且无歧义地处理所有字段的合并。
- 确保：如果命令行明确传递了参数 (`f.Changed == true`)，**绝对不**用配置文件的值覆盖它。
- 确保：如果命令行没有传递参数，直接将配置文件的值赋给 `cfg`，不去做类似 `&& fileCfg.FastMode` 的画蛇添足的判断，因为我们希望**完全采纳**配置文件的值（不管是 false 还是 0）。

**Non-Goals:**
- 不改变现有的 `config.yaml` 格式。

## Decisions

1.  **重构 `mergeWithFile` 中的合并逻辑**
    *   **Decision**: 放弃基于值是否为“零值”的猜测。对于每一个配置项，严格遵循：
        ```go
        if !isSet("flag-name") {
            cfg.Field = fileCfg.Field
        }
        ```
    *   **Rationale**: YAML 解析库 (`gopkg.in/yaml.v3`) 在解析时，如果配置文件中没有写某个字段，它会保持该字段的默认零值。只要我们在这个阶段前不要给 `fileCfg` 设置花里胡哨的默认值，那么如果 `fileCfg` 里没有这个字段，它就是类型的零值。更严谨的做法是：定义 `fileCfg` 为一个可以区分“未设置”和“零值”的结构（使用指针），但由于我们的使用场景比较简单，我们可以接受“如果配置文件没写该字段，就用 Go 的默认零值”这一设定。但核心是：**只要命令行没设置，就完全信任解析出来的 fileCfg 的值（即使它是零值或 false），然后如果最终结果依然是零值，在 validate 阶段再设置最终的业务默认值**。

2.  **调整验证与业务默认值设置的顺序**
    *   **Decision**: 将所有**业务默认值**（例如 `RateLimit = 1000`, `Concurrency = 100`）的设置推迟到合并完成之后，或者在 `pflag` 定义时利用 `pflag.IntVar(&cfg.RateLimit, "rate", 1000, ...)` 直接设置。
    *   **Rationale**: 目前 `pflag` 已经帮我们设置了很好的默认值：如果命令行没传，`cfg.RateLimit` 就已经是 1000 了。我们现在的逻辑是 `if !isSet("rate") && fileCfg.RateLimit != 1000 { cfg.RateLimit = fileCfg.RateLimit }`。这很别扭。如果用户在配置文件里明确写了 `rate_limit: 0` 想要无限制呢？现有的逻辑会因为 `!= 1000` 而无法覆盖。
    *   **New Flow**:
        ```go
        if !isSet("rate") {
            // 如果文件里写了 0，那就是 0。如果文件里没写，yaml 解析出来是 0，这也是个问题。
        }
        ```
    *   **Refined Decision**: 为了兼容 YAML 未配置和配置为 0 的情况，最健壮的方式是在 `mergeWithFile` 之前，把 `fileCfg` 的默认值也先填充好，但这太麻烦了。目前更简单的解法是：**如果配置文件里对应的字段不是零值，且命令行没设置，就用配置文件的。** 这也是目前代码尝试做但做得很乱的事情。我们将修复现有的杂乱 `if` 语句，统一成清晰的赋值逻辑，修复 `SkipOffline` 和 `Discovery` 这种没有校验 `isSet` 的情况。

## Risks / Trade-offs

-   **[Risk] YAML 中无法设置零值覆盖 pflag 的默认值** → **Mitigation**: 这是这种简单合并逻辑的通病。例如 `pflag` 默认 `concurrency=100`。如果用户在 yaml 里写 `concurrency: 0`，由于 `fileCfg.Concurrency` 解析出来是 `0`（也是 Go 未设置的零值），代码很难区分用户是“没写”还是“故意写 0”。在这个小工具的上下文中，这个 Trade-off 是可接受的，因为大多数参数的“0”或“空”要么是非法的，要么等同于默认值。我们将修正逻辑以避免明显冲突即可。