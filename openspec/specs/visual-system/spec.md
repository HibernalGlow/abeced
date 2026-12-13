# Capability: visual-system

## Purpose

定义 Abeced 产品级的视觉层级、排版秩序、动效克制边界与浅色/深色适配规范；具体设计 token、组件属性与美学约束以仓库根 `.design`（AgentsORG/DESIGN）为唯一真源。

## Requirements

### Requirement: Single Living Visual Contract in Root .design
Abeced SHALL 以仓库根 `.design` 作为唯一视觉契约真源，并将所有颜色、字号、间距、圆角与分隔线规则集中映射到 `theme.go`，禁止另建平行 `DESIGN.md` 或在组件代码中散落硬编码视觉常量。

#### Scenario: Prototype evolution while contract is Draft
- **WHEN** `.design` 处于 `status: bootstrap`（未锁定草案）且正在进行视觉方向原型验证
- **THEN** 样式改动须同步反映在 `.design` 与 `theme.go` 之间，并保持 `locked` 为空，直到用户确认最终视觉方向后再执行锁定。

### Requirement: Typography-Led Order and Grid Discipline
Abeced SHALL 以大号字母排印、1px 结构细线（`{tokens.color.surface.hairline}`）、紧凑行密度与等宽数字行号建立启动器视觉秩序，而非依赖大圆角卡片、厚重阴影或高饱和装饰色块。

#### Scenario: Active index and list rendering
- **WHEN** 启动器呈现应用列表与当前字母前缀
- **THEN** 顶部前缀标题以 `{tokens.typography.scale.hero-index}` 承担视觉主角，应用行采用 `components.app_row` 紧凑行高与等宽序号（`01`, `02`），单一强调色 `{tokens.color.accent.signal}` 仅用于当前选中项、激活字母或运行状态指示。

### Requirement: Crisp Mechanical Scrub Feedback Without Layout Shift
Abeced SHALL 在 A–Z Scrubbing 期间提供零弹跳、即时响应的视觉反馈，并确保主轨道几何位置始终固定。

#### Scenario: Scrubbing bubble and rail highlight
- **WHEN** 用户在右侧 A–Z 轨道按住拖动或切换层级
- **THEN** 主轨道保持固定锚点，当前激活字母以 `{tokens.color.accent.signal}` 标识，指针浮层使用 `components.scrub_bubble` 与 `{tokens.motion.duration.fast}` 利落切换，不产生弹簧过冲或轨道抖动。

### Requirement: Independent Light and Dark Mode Legibility
Abeced SHALL 同时提供独立调校的浅色（`themes.light`）与深色（`themes.dark`）配色方案，确保主文字与辅助信息在两种模式下均满足 `.design` 中 `policy.a11y` 的可读性要求。

#### Scenario: System appearance switch
- **WHEN** 系统在浅色模式与深色模式之间切换
- **THEN** 启动器表面、细线、文字墨色与信号强调色切换至对应 `themes.light` 或 `themes.dark` 定义，而非简单反色。
