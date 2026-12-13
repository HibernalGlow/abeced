# Delta Spec: visual-system (redesign-visual-language)

## ADDED Requirements

### Requirement: Swiss Modernism × Editorial Prototype Baseline (Draft)
Abeced SHALL 在 `redesign-visual-language` 原型阶段以瑞士现代主义 × 编辑部 × 轻微工业风作为默认视觉基线，在 `.design` 未锁定前供真机启动器原型验证。

#### Scenario: Sharp micro-radius and hairline structure
- **WHEN** 启动器渲染搜索栏、筛选条、应用行与右侧字母轨道
- **THEN** 所有容器圆角不超过 `{tokens.radius.sm}`（`<= 4px`），区域分隔采用 `{tokens.border.hairline}` 细线而非大圆角悬浮卡片或厚重阴影。

#### Scenario: Single restrained signal accent
- **WHEN** 用户在列表中移动焦点或按住拖拽 A–Z 轨道
- **THEN** 仅激活项（2px 左强调条、当前激活字母块或运行指示点）使用 `{tokens.color.accent.signal}`，其余界面保持单色纸墨层级。
