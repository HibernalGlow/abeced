# Design: redesign-visual-language

## Overview

本设计文档描述 Abeced 从早期 MD3E 原型向 **Swiss Modernism × Editorial × subtle Industrial（Draft）** 启动器原型的视觉与组件架构映射。所有视觉数值以仓库根 `.design` 为唯一真源，本文件仅引用 `.design` 点路径与组件名。

## Decisions

### 1. Theme Token 映射层（`theme.go`）
- 将 `theme.go` 重构为显式结构 `ThemePalette`，提供 `LightPalette()` 与 `DarkPalette()`，分别对应 `.design` 中的 `themes.light` 与 `themes.dark`。
- 禁止在 `main.go` 或 `scrubber.go` 中硬编码颜色、圆角或间距；所有组件样式统一从 `ThemePalette` 读取：
  - 画布与面板：`{tokens.color.surface.canvas}`、`{tokens.color.surface.panel}`、`{tokens.color.surface.subtle}`
  - 网格细线：`{tokens.color.surface.hairline}`（`{tokens.border.hairline}`）与顶部强分隔线 `{tokens.color.surface.hairline-strong}`
  - 文字层级：`{tokens.color.ink.primary}`、`{tokens.color.ink.secondary}`、`{tokens.color.ink.muted}`、`{tokens.color.ink.inverse}`
  - 唯一信号强调色：`{tokens.color.accent.signal}` 与 `{tokens.color.accent.signal-soft}`

### 2. 启动器骨架布局（`patterns.launcher_frame`）
- **Top（`components.search_bar`）**：全宽实时搜索栏，底部 `1px` 强分隔线 `{tokens.color.surface.hairline-strong}`，支持 `⌘F` 聚焦与两段式 `Escape` 退出（遵循 `openspec/specs/search/spec.md`）。
- **Sub-header（`components.filter_strip`）**：单行紧凑工具条，承载视图切换（全部 / 收藏 / 最近 / 分组）、排序切换与系统工具显隐开关。
- **Main Split**：
  - 左侧主栏：大号字母前缀与计数区（`components.index_header`）+ 紧凑瑞士目录列表（`components.app_row`，含等宽序号 `01`/`02`、20-24px 应用图标、应用名、尾部运行状态点与快捷元信息）。
  - 右侧固定锚点轨道（`components.scrub_rail`）：左侧 `1px` 细线分隔，保留固定几何锚点；拖拽或激活时仅当前字母使用 `{tokens.color.accent.signal}` 标亮，指针浮层采用 `components.scrub_bubble`（微圆角 `{tokens.radius.micro}`、零弹跳）。
- **Footer**：单行 `1px` 细线状态栏，展示当前筛选/总数、排序模式与简洁键盘提示。

### 3. 反膨胀与可逆性
- 原型期 `.design` 保持 `status: bootstrap` 且 `locked: []`。
- 若实机验收发现更偏向纯 Editorial 或更冷峻的 Industrial，只需就地调整 `.design` 与 `theme.go` 映射层，无需推倒 `scrubber.go` / `apps.go` 的核心状态机。
