# Proposal: redesign-visual-language

- **变更分类**：`VISUAL`
- **状态**：`Draft`（原型验证前不锁定最终视觉方向）
- **受影响 Capability**：`visual-system`（以及 `app-discovery` / `search` 的界面呈现层）

## Why

Abeced 早期原型沿用了 Material You Expressive（`MD3E`）风格（大圆角卡片、胶囊按钮、高弹性动效、偏装饰性的 Bento 容器感）。随着产品定位演进为「**轻量原生应用启动中心**」（A–Z 连续多级 Scrubbing + 实时搜索 + 可组合使用感知排序 + 轻量应用分组），Expressive 视觉语言暴露出明显错配：

1. **视觉噪音高于信息密度**：启动器追求 0.3 秒内的扫描与锁定，大圆角卡片和柔和色块稀释了行与行之间的秩序感，降低了单屏有效信息密度。
2. **动效气质与高频工具冲突**：弹性弹簧与大形变按钮适合消费级移动端浏览，但在桌面高频键盘/鼠标 Scrubbing 场景下显得拖沓、缺乏精密仪器感。
3. **缺少独特识别度**：如果只做通用毛玻璃或通用圆角卡片，Abeced 会退化为普通 macOS 弹窗工具，无法放大「A–Z 排印索引」这一核心特征。

## Candidate Directions

本变更先将 **Swiss Modernism × Editorial × subtle Industrial** 作为第一候选方向写入 `.design`（`status: bootstrap` 草案，**未锁定**），并通过真实启动器原型验证，同时保留备选演进空间：

1. **Swiss Modernism × Editorial × subtle Industrial（当前草案优先验证）**
   - 严格网格、1px 细线分隔、0–4px 锐利微圆角。
   - 大号字母索引作为视觉主角（Hero Index），列表行带等宽数字序号（`01`、`02`）。
   - 单色纸墨基底（暖白纸面 / 深炭黑）+ 唯一信号强调色（瑞士朱红 `{tokens.color.accent.signal}`），仅用于激活态、焦点条与运行指示。
   - 利落机械感反馈，零弹跳。
2. **备选对比方向（若原型验证后需调整）**
   - **纯 Editorial 出版物索引风**：更强调衬线/无衬线混排与留白呼吸感，弱化工业仪表元素。
   - **冷调 Industrial 硬件仪表风**：更偏向等宽字体、微网格刻度与低对比度灰阶仪器感。

## What Changes

- 建立仓库根 `.design`（`schema: design.v1`, `status: bootstrap`, `locked: []`）记录初步瑞士现代主义 × 编辑部 × 轻微工业风视觉契约。
- 将 `theme.go` 从 MD3E 风格 token 重构为与 `.design` 一一对应的瑞士排印 token（同时支持 `themes.light` 与 `themes.dark`）。
- 在 `main.go` 中构建真实可运行的启动器原型：置顶实时搜索栏、紧凑工具筛选条、带等宽序号的瑞士网格应用行、大号字母前缀区以及利落的 A–Z Scrubbing 轨道与浮层。
- 经用户真机体验并确认方向后，再将 `.design` 从 `bootstrap` 推进至 `refine`/`lock`。

## Out of Scope

- 本变更**不**在此阶段锁定 `.design` 的任何 `locked` 路径。
- 本变更**不**引入剪贴板、AI 对话、网页搜索、插件商店或全盘文件搜索功能。
- 本变更**不**删除 `third_party/mygo-md3e` 子模块（保留作上游参考）。
