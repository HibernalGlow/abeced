# Capability: search

## Purpose

定义 Abeced 的实时搜索框、模糊匹配、与 A–Z 字母索引的状态分离及键盘快捷流程。

## Requirements

### Requirement: Independent Search State Separated from A–Z Prefix
Abeced SHALL 将实时搜索输入状态与 A–Z 字母 Scrubbing 前缀状态解耦管理，同时在结果展示与字母轨道上保持视觉协同。

#### Scenario: Entering search preserves previous browse state
- **WHEN** 用户正在浏览某个 A–Z 前缀或分组视图，随后按下 `⌘F`（或点击搜索框）并输入搜索词
- **THEN** 启动器切换至实时搜索结果模式，并在后台保留进入搜索前的浏览状态。

#### Scenario: Clearing search restores previous browse state
- **WHEN** 用户清空搜索框或按一次 `Escape` 清除当前搜索词
- **THEN** 启动器立即恢复到搜索之前的 A–Z 前缀或视图状态，而不是丢失上下文。

#### Scenario: Two-step Escape behavior
- **WHEN** 搜索框有内容时用户按下 `Escape`
- **THEN** 第一次 `Escape` 仅清空搜索词并恢复浏览状态；在搜索框为空且无激活前缀时再次按下 `Escape`，才关闭/隐藏启动器窗口。

### Requirement: Real-Time Fuzzy Matching with Aliases and Pinyin/Initials
Abeced SHALL 支持零延迟实时模糊匹配，覆盖应用显示名、自定义别名、缩写首字母及拼音/拼音首字母。

#### Scenario: Subsequence fuzzy match
- **WHEN** 用户在搜索框中输入缩写序列（例如 `adps`）
- **THEN** 列表实时匹配并高权重排布 `Adobe Photoshop` 等符合字符子序列的应用。

#### Scenario: Alias and Pinyin match
- **WHEN** 用户输入为应用配置的自定义别名或中文应用的拼音/首字母
- **THEN** 对应应用实时出现在匹配结果中并可按 `Enter` 直接启动首位命中项。

### Requirement: Search-Aware Letter Rail Feedback
Abeced SHALL 在搜索激活期间动态反馈右侧 A–Z 字母轨道的命中分布。

#### Scenario: Non-matching letters dimmed or hidden during search
- **WHEN** 搜索框包含非空查询词
- **THEN** 右侧 A–Z 轨道自动弱化或隐藏当前搜索结果中无命中应用的首字母，仅突出有命中的字母位置。
