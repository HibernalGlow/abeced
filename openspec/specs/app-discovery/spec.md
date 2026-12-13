# Capability: app-discovery

## Purpose

定义 Abeced 作为轻量应用启动中心的核心应用发现、分类过滤、A–Z 连续多级字母索引、可组合排序、收藏/最近启动、分组（Collections）与快捷交互行为。

## Requirements

### Requirement: A–Z Continuous Multi-Level Letter Scrubbing & Configurable Index Layout
Abeced SHALL 提供可配置的 A–Z 连续多级字母索引交互（支持横排 Grid 与经典竖排 Rail），支持按住拖动、跨层级递进与回退、滚轮切换、键盘前缀输入，以及内联设置项控制字母显示与中文归类策略。

#### Scenario: Horizontal A–Z grid with downward multi-level scrubbing
- **WHEN** 用户在横排 26+1 字母 Grid 上按下并向下拖动指针
- **THEN** 一级 Grid 下方即时展开对应字母的次级候选索引行（例如 `A › B C D ...`），继续向下滑动可递进至更深层级，向上滑回可平滑退回上一级，松开即提交筛选前缀。

#### Scenario: Configurable grid app display modes (Below / Right / Auto / Rail)
- **WHEN** 用户在设置面板中切换索引布局模式（`BELOW` 满宽 Grid + 下方应用列表、`RIGHT` 左侧 Grid + 右侧应用列表、`AUTO` 满宽 Grid 舞台并在索引后自动显示应用、`RAIL` 经典竖排轨道）
- **THEN** 窗口主体即时按所选模式重排，其中 `BELOW` 与 `AUTO` 模式下字母 Grid 占满窗口宽度。

#### Scenario: Populated-only letters toggle and Chinese Pinyin indexing setting
- **WHEN** 用户在设置面板中切换「仅显示有应用的字母（Populated Only / All A–Z）」或「中文索引方式（`# Symbol` / `A–Z Pinyin`）」
- **THEN** 仅显示有应用字母开关开启时隐藏空字母格、关闭时保留完整 27 格并置灰空字母；中文切换至 `A–Z Pinyin` 后中文应用按拼音首字母归入对应 `A–Z` 分组并支持多级拼音首字母前缀与模糊搜索。

#### Scenario: Press-drag scrubbing on fixed primary rail
- **WHEN** 用户在竖排一级 A–Z 轨道按下并上下拖动指针
- **THEN** 一级轨道几何位置保持固定不跳动，实时预览对应字母下的应用列表，并在指针附近显示当前字母浮层提示，松开时提交该筛选前缀。

#### Scenario: Wheel and keyboard prefix navigation
- **WHEN** 用户在字母网格或轨道悬停滚动滚轮、`Shift+滚轮` 或直接键入字母/数字/`Backspace`/`Escape`
- **THEN** 滚轮切换当前层候选字母，`Shift+滚轮` 进退前缀层级，`Backspace` 删除末位前缀字符，`Escape` 依次清空搜索、收起设置、清空前缀并隐藏窗口。

### Requirement: Structured App Categorization and System-Tools Filtering
Abeced SHALL 基于操作系统元数据（如 macOS LaunchServices / `Info.plist` / Bundle 路径与标识符，而非仅凭应用名称）将已安装应用分类，并允许用户按类别显示或隐藏系统工具与辅助应用。

#### Scenario: Toggle system utilities visibility
- **WHEN** 用户关闭「系统工具（System Utilities）」或「隐藏/辅助应用（Hidden/Helper）」开关
- **THEN** 对应类别的应用从主列表与字母索引计数中过滤，且 A–Z 轨道即时反映剩余可用字母。

#### Scenario: Manual hide and refresh
- **WHEN** 用户在应用右键菜单中选择隐藏某应用，或触发应用列表刷新
- **THEN** 被手动隐藏的应用不再出现在默认浏览列表中，刷新操作重新扫描本机已安装/卸载应用并保留用户隐藏与收藏配置。

### Requirement: Composable Usage-Aware Sorting
Abeced SHALL 支持可组合的排序策略，默认按 `A–Z` 字母顺序排列，并允许切换为使用频率、最近启动、综合使用得分、最近安装、修改时间或收藏优先。

#### Scenario: Hybrid usage and recency scoring
- **WHEN** 用户选择综合使用排序
- **THEN** 系统依据启动次数与带时间衰减的最近启动时间计算综合排序分（基准公式 `Score = 0.6 * Usage + 0.4 * Recency`），将高频且近期常用的应用排在前面。

#### Scenario: Favorites pinned at top with manual ordering
- **WHEN** 用户启用「收藏优先（Favorites First）」或切换至「收藏（Pinned）」视图
- **THEN** 星标应用固定显示在列表顶部区域，并支持用户手动调整收藏项顺序。

### Requirement: Lightweight App Collections and Context Actions
Abeced SHALL 支持用户创建轻量应用分组（Collections，如「开发」「日常办公」「设计」），并在应用项上提供常用右键操作与运行状态指示。

#### Scenario: Batch launch an app collection
- **WHEN** 用户触发某个应用分组的批量启动操作
- **THEN** Abeced 依次启动该分组内配置的应用。

#### Scenario: Running indicator and context menu actions
- **WHEN** 列表中的某个应用当前正在运行，或用户对其右键单击
- **THEN** 该行展示克制的运行状态指示（点击已运行应用将其置前），右键菜单提供收藏/取消收藏、在 Finder 中显示、查看信息、设置快捷键、隐藏以及退出/强制退出操作。
