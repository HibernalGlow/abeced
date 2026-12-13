# Tasks: redesign-visual-language

- [x] **1. 建立规范与视觉契约基线（Draft）**
  - 创建 `AGENTS.md`、`.agents/skills/design/`、`openspec/specs/` 与 `.design`（`status: bootstrap`, `locked: []`）。
  - 验证：检查文件结构完整且 `.design` 符合 `schema: design.v1`，未锁定任何 token。

- [x] **2. 重构 `theme.go` 对接 `.design` 草案 Token**
  - 实现 `themes.light` 与 `themes.dark` 两套独立调色板及字号/间距/微圆角常量，移除 MD3E 大圆角与弹性风格残留。
  - 验证：`gofmt -e theme.go` 无报错，且 `theme.go` 与 `.design` token 组一一对应。

- [x] **3. 实现瑞士现代主义 × 编辑部启动器原型（`main.go` + `scrubber.go` + `apps.go`）**
  - 落地 `components.search_bar`（独立搜索状态 + 模糊匹配）、`components.filter_strip`、`components.index_header`、`components.app_row`（等宽序号 `01`/`02` + `1px` 细线 + 选中左强调条）以及 `components.scrub_rail` / `components.scrub_bubble`。
  - 保留既有 `Show Keyboard Viewer` 菜单项与连续多级 Scrubbing 状态机。
  - 验证：本机执行 `CGO_ENABLED=0 go test -v ./...` 全部通过（Needs Verification — 沙盒离线无模块缓存，待本机执行）。

- [ ] **4. 实机原型视觉验收与方向决策**
  - 本机运行 `CGO_ENABLED=0 go run .`，在浅色与深色模式下分别检查排版层次、密度、1px 细线锐度、信号色克制程度与 A–Z Scrubbing 手感。
  - 验证：用户确认方向（保留 Swiss / 微调 Editorial / 切换 Industrial）后，再决定是否将 `.design` 推进至 `refine` 或 `lock`（Needs Verification）。
