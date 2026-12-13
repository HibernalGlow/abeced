# Abeced Agent 协作与工程规范

本仓库是 **Abeced** —— 基于 **MyGo 1.0** 纯 Go (`CGO_ENABLED=0`) 构建的轻量原生应用启动中心。核心差异化聚焦于：**A–Z 连续多级字母 Scrubbing + 智能实时搜索 + 可组合使用感知排序 + 轻量应用分组（Collections）**。

## 1. 规格与视觉真源（强制发现）

本仓库采用 **OpenSpec（功能/行为规格） + AgentsORG/DESIGN（视觉契约）** 双轨制，不另建平行 `DESIGN.md` 或重复设计文档：

- **功能/行为规格**：`openspec/specs/`（当前包含 `app-discovery/`、`search/`、`visual-system/`）与进行中变更 `openspec/changes/`。
- **视觉契约（唯一真源）**：仓库根 `.design`（`schema: design.v1`）。
- **工作流技能**：`.agents/skills/design/` 与 `.agents/skills/openspec*`。

执行任何非平凡功能改动、重构或 UI/视觉调整前：
1. 先检查 `openspec/specs/` 与 `openspec/changes/` 中相关的规格和未归档变更。
2. 涉及 UI、主题、排版、布局、动效或组件样式时，**必须先读取仓库根 `.design`**，严格遵循 `READ → FOLLOW → UPDATE → VERIFY` 流程：
   - 若 `.design` 处于 `status: bootstrap`（Draft，未锁定），允许在原型验证阶段按用户反馈就地演进，但不得擅自将其改为 `lock`。
   - 任何写入 `locked` 的点路径在修改前必须先征得用户确认。
   - 已有 token 时禁止在 Go 代码中散落裸色值/间距/圆角常量；统一收口到 `theme.go` 并与 `.design` 保持映射。
3. 规格同步：变更应用完成后同步更新受影响的 `openspec/specs/`；未实机跑通的视觉或测试验证不得标为 `verified`。

## 2. 产品边界（Anti-Bloat Guardrails）

Abeced 是**轻量应用启动中心**，不是全能命令面板：
- **做**：A–Z 连续多级字母索引、模糊实时搜索、收藏/最近启动/使用频率排序、分类过滤（系统工具/隐藏应用）、轻量应用分组（Collections）、右键快捷操作与运行状态指示。
- **不做**：剪贴板历史、AI 对话、网页搜索、复杂插件商店、全盘文件搜索。

## 3. Go / MyGo 1.0 工程约束

- 纯 Go 构建：`CGO_ENABLED=0`，主应用直接依赖 `github.com/egoist/mygo`（MyGo 1.0 API）。
- `third_party/mygo-md3e` 仅作历史/上游参考子模块；不再默认将 Material 3 Expressive 作为 Abeced 的主视觉语言。
- 改动 Go 代码后至少运行 `gofmt` 检查语法，并提醒或执行 `CGO_ENABLED=0 go test -v ./...` 验证单测与 `ui.NewTester` 界面测试。

## 4. 技能目录规范

- 本项目**唯一**技能目录为 `.agents/skills/`。
- 严禁创建或复制 `.claude/skills/`、`.cursor/skills/`、`.codebuddy/skills/` 等冗余镜像目录。

## 5. Git 身份与提交规范

- 严禁修改 Git `user.name` 或 `user.email`，始终沿用仓库/全局已配置的用户身份。
- 严禁在 commit message 中添加 `Co-authored-by:` 或任何 Agent/AI 署名 trailer。
