# preferences — 应用偏好

2026-12-02 macOS 状态栏面板汇总复用九语言的 `common.duration`。前端切换语言时推送时长模板，登录项无窗口启动时从内嵌原生语言资源读取。

## 用户结果与范围

用户可切换浅色 / 深色 / 系统主题和语言，刷新、重启后偏好保持；各设置分区有一致的入口。
负责 F-V6/7、前端外壳与通用设置访问，不等待所有功能设置一次完成。
录制 / 隐私 / 自启 / Dock 归 recording，Provider 归 providers，提醒归 daily，
磁盘 / 遥测归 data，更新归 delivery；本模块不实现这些字段的产品逻辑。

依据：[02 前端约定](../02-architecture.md#25-前端约定)、
[05 设置契约](../05-interface-contract.md#设置与分类)、
[05 前端规则](../05-interface-contract.md#555-前端侧规则)。

## 当前状态与证据

2026-12-02 精简「通用与外观」软件更新分组标题与说明（`test`，macOS arm64）：按用户要求移除 `UpdateSection.vue` 外层的 `SettingGroup` 分组标题与说明，同步删除全部九语言的 `settings.update.title` 与 `settings.update.hint`，并从 `GetSettingsSearchCatalog` 移除 `software-update` 分组条目；保留「自动检查更新」开关、「检查更新」按钮、更新状态 / 不可用 / 失败提示、`automatic-updates` / `check-updates` 搜索条目及容器回退锚点 `data-setting-id="software-update"`。验证见下方记录。

2026-12-01 设置搜索后端（`test`，macOS arm64）：`GetSettingsSearchCatalog` 提供五个设置分区的定位 ID 和现有翻译 key，`SearchSettings` 使用当前界面文案在本机匹配并排序。接口可在无数据库时调用。匿名契约夹具覆盖多语言匹配、排序、空结果 JSON、构建与更新器可用性。`./scripts/gate.sh` 通过，含 macOS 核心测试及 macOS、Linux、Windows 核心构建，Windows 安装器有 10 项仅限目标系统的用例跳过。搜索专项 production 与 race 测试通过，目录的 83 个 key 在九种语言中均解析为无需插值的文案。接口见 [05 设置与分类](../05-interface-contract.md#设置与分类)。

2026-12-01 设置搜索界面（`test`，macOS arm64）：搜索框位于设置分区导航上方。搜索输入防抖，修改查询、切换语言或输入法组字时立即使旧结果失效。失败后可用键盘重试。选中结果后再次点击搜索框可重新展开当前结果。AI 服务列表加载完成后定位到模型顺序，无服务时回退到 AI 服务分区。前端单测覆盖防抖、过期结果与并发等待服务加载。Chrome 使用匿名 Wails 模拟接口，验证了 1060 px / 720 px 布局与点击、诊断区展开、旧结果拒绝、键盘重试、同一查询重新展开，以及慢速、空服务列表和离开分区的定位行为。真实 Wails WebView 与目标平台桌面交互待实测。回退为撤销设置搜索提交。

2026-11-21 隐私应用列表（基于 `25fb00b` 的 `test` 工作树，macOS arm64）：安装应用每页至多 48 项，搜索覆盖整份列表。仅请求当前页尚未解析的图标，页面切换或卸载使后续批次失效。120 项匿名夹具验证第一页只请求 48 个 ID、翻页及全量搜索，卸载夹具验证在途批次返回后不启动下一批。前端 315 项单测及类型检查通过。真实 WebView 布局与 Windows 枚举耗时待测。回退为撤销提交。

2026-11-21 前端快照（基于 `a0448dc` 的 `test` 工作树，macOS arm64）：时间线日与周、日报、周报及 Chat 的只读载荷按整个快照替换，避免遍历时为每条记录创建响应式代理。时间线夹具修正前深层数组仍是代理，修正后通过；前端 313 项单测和类型检查通过。真实 WebView 分配量待测。回退为撤销提交。

2026-11-21 设置快照（基于 `57aa14c` 的 `test` 工作树，macOS arm64）：独占写锁的宿主复用已规范化的设置快照。设置写入成功后同步更新代次，调用者各自持有可变列表。只读实例每次查库，能读到写入方的新值。匿名 SQLite 夹具修正前连续读取查库两次，修正后查库一次；同时验证已提交写入、删除、只读读回、取消和关闭。`go test -race ./internal/settings ./internal/storage ./internal/app` 通过。并发首次读取仍可分别查库。回退为撤销提交。

2026-11-21 前端资产（基于 `fef868e` 的 `test` 工作树，macOS arm64）：18px Windows 标题栏使用 72px 派生图标，五个大图标缩到 128px，正式桌面应用图标不变。模型试用从同源资产读取样图并在内存转换，首次引导按需加载。 `npm --prefix frontend run build` 与 310 项前端单测通过。现有构建前后 `dist/assets` 从 3,662,752 B 降至 2,047,379 B，模型试用 JS 从 126,557 B 降至 8,434 B。未测 Windows 视觉或首次引导实际加载时延。回退为撤销提交。

2026-11-21 隐藏窗口刷新（基于 `b617ede` 的 `test` 工作树，macOS arm64）：录制控件、计时暂停、日 / 周轨道、计划控件与 Token 用量的前端间隔计时器随宿主可见性挂起，重开立即刷新一次。时间线生成动画隐藏时暂停。匿名 Pinia / 宿主事件和计时器夹具覆盖隐藏、重开和卸载，`npm --prefix frontend run test:unit` 307 项及 `npm --prefix frontend run typecheck` 通过。真实宿主持续录制与耗电未测。回退为撤销提交。

2026-11-21 外壳渲染修正（基于 `502513d` 的 `test` 工作树，macOS arm64）：默认主题未呈现指针高光，外壳移除对应的全局指针监听。折射滤镜换强度或卸载时移除原 SVG。匿名 DOM 夹具修正前强度切换未替换节点，修正后切换、关闭及重新挂载均验证通过。`npm --prefix frontend run test:unit` 305 项通过，`npm --prefix frontend run typecheck` 通过。真实 WebView 渲染耗时未测。回退为撤销提交。

2026-10-13：AI 服务的「允许对话修改」与 MCP / CLI 的「允许外部工具修改」说明
明确包含合并卡片，九语言同步；沿用各自既有修改权限，不增加独立合并开关。
设置位置与保存路径沿用当前实现。验证见下方记录。

2026-10-13：MCP / CLI 移除「访问权限」标题与说明，保留「允许外部工具修改」开关；
「通用与外观」在软件更新之后增加「支持 Daygo」说明与 GitHub Star 入口，九语言同步。
固定跳转项目仓库，Wails 使用生成的 `BrowserOpenURL` 在系统浏览器打开，浏览器预览
使用普通新标签链接；不查询 Star 数或登录状态。验证与限制见下方记录。

2026-10-13：将「允许对话修改」从 MCP / CLI 移到 AI 服务，在「显示 Token 用量」之前
呈现；九语言文案迁入 `settings.providers`，删除依赖旧位置的「与上一项互不影响」。
沿用 `chat.editMode` 与既有设置加载、保存和失败读回路径；MCP / CLI 保留外部工具权限。
验证与限制见下方记录。

2026-10-13：按用户要求移除「通用与外观」中的「在 Dock 中显示」开关和说明，
同步删除九语言对应文案。后台 `system.showDockIcon` 设置与已有保存值、原生 Dock 策略
和退出行为保留；此变更仅移除设置页入口，验证见下方记录。

2026-10-13 审查补充：停止录制后的跨重启意图尚无设置持久化；2026-11-30 用户决定保持
现行行为，不新增该设置（AUD-04 关闭）。`GetCapabilities.appVersion` 自 2026-12-01 起由桌面构建脚本
注入，与包元数据同源（开发构建为 `0.0.0`，发布包核对待做，见 AUD-06 与
[delivery 验证记录](delivery.md#验证记录)）；`apiRevision` 的生产检查仍待定。后续分别补重启读回与生产入口夹具。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

2026-09-27：模型测试与试用统一入口，旧固定探针不再由设置页触发。九语言文案、显式成功状态与输入变化清除旧结果已实现；验证与真实闭环边界见 [providers 执行册](providers.md)。

2026-09-26 模型试用增量：设置供应商分区与模型行增加独立 `#/model-tests` 入口，导航仍归设置。
九语言新增 modelPlayground 文案，布局在窄窗口折为单列；浏览器无 Wails 时明确不可发送。
该增量于 10-13 用户确认已验收，不倒填为此前验收；Provider 请求 / 隐私与验证范围见 [providers 执行册](providers.md)。

存储设置页增加 Windows 录制目录选择、确认、取消、中断和恢复入口；路径迁移与文件清理由 recording / data 实现。合并后前端 typecheck / build 与 169 项单测通过，真实 Wails 交互于 10-13 用户确认已验收，未附逐项记录。

2026-09-26 Dock 重新启用报错修复：原生策略改为核对实际值，重复设置视为成功；
非阻塞错误提示补齐 AppKit 布局，移除模板占位控件并使正文完整换行。
设置 false → true → false → true 的匿名库保存 / 读回夹具、独立原生 / 匿名 `.app` smoke
与完整门禁通过；本次增量的真实 Wails 开关 / 重启回归尚未执行，已安装应用未替换。
复现输入、失败到通过的证据、门禁范围和回退见 [recording](recording.md)。

2026-09-26：macOS 外观页新增“在 Dock 中显示 Daygo”开关，沿用既有 settings patch / 事件重拉。
启动与持久化后真实消费者由 recording 宿主策略接入；关窗进入后台与该偏好独立，重开尊重保存值，
菜单栏入口不可用时保留 Dock。新增菜单 / 操作反馈 / 开关文案覆盖全部九种语言，暂停恢复时刻的
vue-i18n 占位符有逐语言夹具。Go 设置与策略夹具通过；真实 Wails 切换 / 重启交互于 09-26 用户确认已验收（无逐项记录），
证据与门禁见 [recording](recording.md)。此前总表把尚未接入的 Dock 消费者列入 09-22 验收，已纠正。

2026-09-26：新增 `GetUIVisibility` / `ui:visibility-changed` 与根组件统一可见性订阅。
快照有事件 / 请求代次保护；普通失焦不隐藏。macOS 原生 hide / unhide 观察者由 System 生命周期
持有，app 的窗口 order-out 独立保存状态，保留原退出策略。播放器隐藏时停时钟、解除预加载、
移除媒体像素元素；路由、父页面、草稿与播放器意图保留。匿名真实 SFC 渲染夹具验证父页面
不重新挂载、草稿 / 进度 / 倍率保留及播放 / 暂停恢复，另有快照竞态、资源所有权和 Go 生命周期夹具。
Go recorder 夹具验证 UI 隐藏后仍产生捕获提交，UI 事件不启动 idle、不恢复 paused；
这是 fake 捕获证据。强制重新链接的原生分段 / 事件映射 smoke、前端单测与类型检查及完整 `./scripts/gate.sh` 通过。
真实 macOS 窗口 / 捕获连续性及长期观察于 09-26 用户确认已验收；未附全进程收益测量值，见 [长期流程](../08-testing-strategy.md#长期内存对照流程2026-09-26)。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：**部分实现**。settings-access、前端外壳、主题 / 语言设置和设置页面已落盘；外观设置已优先通过 `GetSettings` / `UpdateSettings` 接管，浏览器预览仍保留安全的 localStorage 回退。

已交付：

- `internal/settings`：19 个设置键的类型化读写、默认值、规范化与夹取、`Patch` 语义
  （nil = 本次不改）、跨键规则（`appearance.language` 空串保留为"跟随系统"哨兵；
  模型输出语言跟随界面语言，无独立键）。只经 `storage.SettingsRepo` 读写，不含 SQL。
- `internal/app`：`GetSettings` / `UpdateSettings` 绑定与 `SettingsDTO` / `SettingsPatchDTO`；
  `UpdateSettings` 返回生效后的完整设置，`settings:changed` 只带改动键名且仅在提交后发出。
  事件经可注入的 `EventEmitter` 发布，绑定层测试不需要 Wails runtime。
- `frontend`：路由、分组侧栏、浅 / 深 / 跟随系统主题、九语言切换和按用户任务重组的设置分区；
  设置分区写入查询参数，可从其他功能深链进入。界面使用 macOS 系统字体与低饱和蓝色强调层级，
  录制状态及控制已提升至全局外壳，截图测试仅从开发环境的存储与诊断分区进入。
- Windows 外壳仅在该平台启用保留系统 resize / Aero decorations 的 frameless 窗口，并由前端
  提供 36px 顶栏：左侧只显示 Daygo 图标，右侧提供最小化、最大化 / 还原和“关闭即隐藏”控制；
  macOS 的隐藏标题栏和 Linux 原生窗口行为不变。

未交付：统一错误模型、localStorage 全量接管迁移，以及遥测行为接入。
启动项消费者已存在；本轮补齐 macOS Dock 消费者，均由 recording 维护。
`frontend/src/api/dto.ts` 从 Wails v3 生成的 `frontend/bindings/` 中派生 DTO；
`generatedBindings` 从生成函数派生动态桥签名，`normalizeDTO` 校验封闭枚举并统一指针空值，
时间线 / 日报 / 周报 / 计划不再维护独立手写签名。主题 / 语言在 Wails 内以 SQLite 为权威来源，只有无桥预览使用 localStorage。存储上限已通过生成绑定接入设置页（识别增强开关已于 2026-10-02 随功能移除；模型输出语言设置已于 2026-10-03 移除，改为跟随界面语言）。

**绑定面已收口**：`SetEventEmitter` 与 `Store` 原本是包内装配用的导出方法，被 Wails 当成
绑定导出到 `frontend/bindings/github.com/Jwz-git/Daygo/internal/app/backend.ts`（`Store` 还把 `storage.Store` 拉进了生成的
`models.ts`）。两者已改为非导出，正式契约生成产物现在对应 [05 §5.2.1](../05-interface-contract.md#521-按功能能力的可用性)；
临时截图联调绑定另列于 recording，不属于设置页面契约。接 ui-bridge 时沿用这条规则：**绑定对象上的导出方法就是前端 API**，
装配用的入口一律非导出，`internal/app/bindings_test.go` 会在两者不一致时失败。

配置的**产品逻辑**不在本模块：录制 / 隐私 / 自启 / Dock 归 recording，
Provider 归 providers，提醒归 daily，磁盘 / 遥测归 data。
`internal/settings` 只回答"这个设置是什么、什么值有效"。

## 能力与跨层职责

| 输入 | 可独立推进 | 真实接入条件 |
|---|---|---|
| data: settings-store | 已完成；`internal/settings` 在其上做类型化访问 | 已就绪 |
| 05 DTO / 事件 / 错误契约 | 搭前端测试运行器、生成类型消费与 wrapper fixture | 真实绑定存在；不将未实现方法补成假成功 |
| 各功能设置定义 | 页面容器、键级 patch 和事件分发 | 功能负责方的字段规则与真实能力验收 |

输出 settings-access 与 ui-bridge；GetCapabilities 公共接入归本模块协调，
锁状态由 data、功能可用性由真实实现供给，不能按开发模块清单机械增加 feature。
internal/settings 提供类型化读写，底层只调用 data 的 repository；
internal/app 拥有 Get/UpdateSettings 和 DTO；store / api 拥有取数与事件，组件只负责交互。
用户可见文本经 i18n；API key 永不进入通用设置或 localStorage。


## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 主题 / 语言 | 三态主题、系统变化、九种语言 / 跟随系统，刷新 / 重启 | DOM 解析值和保存偏好正确，缺 key 类型失败 | 闪回旧偏好、跟随失效、文案绕过 i18n 失败 |
| settings patch | 未提供、置空、越界值，按 05 调用 | 只改显式键，规范化后的值持久化，事件带键名 | 擅自覆盖其他功能设置或绕过规范失败 |
| localStorage 接管 | 有效旧记录、错误信封、首次入库失败、重启读回 | 按功能切换单一来源，确认新值后停旧写，失败可恢复 | 双写、旧值丢失、密钥落盘失败 |
| DTO / 错误 / 事件 | null、未知枚举、错误码、写操作与失效事件 | 生成 DTO 为类型来源，unknown 显式解析，写后事件重拉 | any 跨界、乐观写入、组件直连绑定失败 |

## 实现切片与集成

1. 为现有主题 / 语言 / localStorage 行为保留最小必要夹具与单元运行器，沿用 npm 与现有锁文件；不为改测试工具链额外创建锁文件。
2. 以 settings-store fake 实现类型化访问与 patch；data repository 已就绪。
3. 接生成绑定与 DTO、薄 wrapper、统一错误和事件消费；设置页已消费生成的 `SettingsDTO`，未实现的功能仍保持占位。
4. 迁移外观 / 语言的存储来源，先通过一次 `UpdateSettings` 成功返回后删除旧 localStorage；数据库不可用时保留本地预览值且停止写入，避免双写。
5. 接入存储上限的设置 UI；启动项 / macOS Dock 消费者已接入，遥测仍须等实际消费者就绪后再开放开关。
6. 验收偏好闭环与九语言状态；新增大规模界面仍受 G-host 约束，该门禁已于 2026-09-22 经用户实测验收（无逐项运行记录），大规模界面扩张已解锁。

## 验收、阻塞与回退

完成要求：外观 / 语言真实持久化、生成绑定和 settings-access / ui-bridge 契约通过，
不需要等所有设置分区完成。单元与类型检查不代替实际重启交互。
apiRevision 的生产检查由 preferences 工程在版本不一致处理实现前决定，保持现有 wire 字段。

db-core 未就绪可推进纯设置和 wrapper fixture；G-host 不阻止维护已有外壳与必要验证界面。
回退：按分区恢复旧 store 接入，保留未清理的旧偏好及新库，明确恢复哪一个单一来源；
不能靠全清 localStorage 或把密钥写到本地偏好恢复状态。

## 验证记录

2026-12-02（`test`，基于 `ee9e218` 工作树，macOS arm64）：移除「通用与外观」`UpdateSection.vue` 外层的 `SettingGroup` 标题与说明，改为 `.update` 容器并保留 `data-setting-id="software-update"` 回退锚点，同步删除全部九语言的 `settings.update.title` 与 `settings.update.hint`，并从 `internal/app/settings_search.go` 移除 `software-update` 分组条目；保留「自动检查更新」开关、「检查更新」按钮、更新状态 / 不可用 / 失败提示以及 `automatic-updates` / `check-updates` 搜索条目。完整 `./scripts/gate.sh` 退出 0：Go 纯核心测试 / build / vet、三平台无 cgo 核心交叉构建、`gofmt: clean (427 files)`、前端 329 项单测 / typecheck / build、`git diff --check`、文档检查（74 篇 / 0 处问题）、入口夹具 7 项与构建参数夹具 4 项通过；Windows 安装器 16 项中 6 项通过、10 项因需 Windows 主机跳过（不记为通过）。本次仅精简分组标题与说明，未运行真实 Wails 桌面视觉与更新器交互回归，不扩大 G-host / G-native 验收范围。回退：撤销本次改动即可恢复，无绑定、数据库或设置值变更。

- 2026-11-20 Wails v3.1.0 迁移（基于 `c07a0cc`，macOS 26.0.1 arm64 / Go 1.26.10）。
  `wails3 generate bindings` 识别一个 service、97 个方法，`npm --prefix frontend run test:unit`
  304 项通过，typecheck 和生产 bundle 通过。独立匿名生产 WebView 用 npm runtime 调用
  能力和设置绑定，保存主题后收到 `settings:changed`，非法窗口颜色返回预期错误码且底层
  cause 未出现在前端。完整 Vue 窗口与九语言菜单中的当前中文退出项通过原生短测。
  浏览器替身、真实 WebView 和跨版本安装属于独立证据。

2026-10-13 合并卡片增量（`test`，基于 `f04a6ef` 工作树，macOS arm64）：两处设置文案在九语言明确包含合并；完整门禁前端 269 项单测、typecheck、build 通过。未运行真实 Wails 设置 / 重启回归，既有开关与持久化实现未变。
完整命令、输入 / 期望 / 实际结果、跳过项与回退边界见 [timeline 本次验证记录](timeline.md#验证记录)。
本次增量由自动化证明上述范围，不沿用此前用户确认作为真实闭环验收。
2026-11-30（对话时 `test` 位于 `2e2438a`，用户未说明所测构建）：用户确认合并卡片在真实客户端与 Wails 中的完整流程
满足需求，记为**用户确认已验收，未附逐项运行记录**。


2026-10-13（`test`，基于 `14b4480` 工作树，macOS arm64）：MCP / CLI 删除访问权限
分组标题和说明，保留外部工具权限开关及错误提示；通用与外观在软件更新之后挂载
`SupportSection`，九语言增加支持说明与按钮，移除旧权限标题 / 说明 key。
入口固定指向 `https://github.com/Jwz-git/Daygo`；Wails 经生成的 `BrowserOpenURL`
调用系统浏览器，无 Wails 的预览保留 `target=_blank` / `noopener noreferrer` 链接。
先添加匿名 runtime 夹具，验证固定仓库调用以及缺失 runtime 时返回普通链接处理；
不查询或修改 Star，不读取 GitHub 登录状态，不发送屏幕数据。
输入为 `#/settings?section=general&testData=1` 与 `section=agentAccess`；Codex 内置
浏览器窄窗口检查支持标题 / 说明 / 按钮显示完整，链接 href 符合预期，MCP / CLI 不再显示
「访问权限」和说明且外部工具开关仍存在。预览截图保存在本机临时路径
`/tmp/daygo-support-preview.jpg`，不进入 Git。
完整 `./scripts/gate.sh` 通过：Go 测试 / build / vet、三平台无 cgo 核心交叉构建、
前端 269 项单测 / typecheck / build、文档检查通过，`gofmt -l .` 无输出；Windows
安装器夹具 6 项通过、10 项因需 Windows 主机跳过，原有 macOS 目标版本警告仍存在。
本次属于 preferences 文案 / 支持入口增量；真实 Wails 到系统浏览器跳转、浅色和
其它语言视觉未复验，匿名 runtime 不等于真实集成，不扩大 G-host / G-native 验收范围。
回退：撤销本次提交，无设置值、数据库或发布产物变更。

2026-10-13（`test`，基于 `140fc97` 工作树，macOS arm64）：将「允许对话修改」从
`AgentAccessSection` 移入 `ProvidersSection`，位于 Token 用量开关之前；沿用
`useSettingsSection` 加载与保存，未就绪时禁用，失败显示错误并重新读取设置。
输入为 `#/settings?section=providers` 和 `#/settings?section=agentAccess`；预期 AI 服务
出现对话权限开关，MCP / CLI 仅有外部工具权限，两者仍各写 `chatEditMode` 与
`agentEditsEnabled`。静态核对模板、事件处理及九语言文案引用符合预期；文案移入
`settings.providers` 并去掉「与上一项互不影响」，不改保存值或后端门禁。
完整 `./scripts/gate.sh` 通过：Go 测试 / build / vet、三平台无 cgo 核心交叉构建、
前端 267 项单测 / typecheck / build、文档检查通过，`gofmt -l .` 无输出；Windows
安装器夹具 6 项通过、10 项因需 Windows 主机跳过。构建仍有原有 macOS 目标版本警告。
本次属于 preferences 布局 / chat 设置入口迁移；真实 Wails 开关操作、重启读回和对话
写入闭环未复验，不扩大 G-host / G-native 验收范围。回退：撤销本次提交，
无数据库迁移或权限值改写。

2026-10-13（`test`，基于 `108f03e` 工作树，macOS arm64）：移除「通用与外观」中的
Dock 显示开关、对应计算状态与平台判断，删除全部九语言的 `settings.general.showDockIcon`
与 `showDockIconHint`。输入为 `#/settings?section=general`；完成标准是该行与说明不再渲染、
无残余文案引用，其余设置保持原接入。组件模板与引用搜索确认满足此标准。
完整 `./scripts/gate.sh` 通过：Go 测试 / build / vet、三平台无 cgo 核心交叉构建、
前端 267 项单测 / typecheck / build、文档检查通过，`gofmt -l .` 无输出；Windows
安装器夹具 6 项通过、10 项因需 Windows 主机跳过。构建保留原有 macOS 链接目标版本警告。
本次属于 preferences 设置入口移除；未运行真实 Wails 窗口或 Dock / 退出行为回归，
不扩大 G-host / G-native 验收范围。保留后台设置、已有保存值和生命周期策略；
回退为撤销本次提交，无数据库迁移或设置值改写。

2026-10-13（`test`，基于 `002960f` 工作树，macOS arm64）：录制存储页补齐
`SettingGroup` 导入，恢复录制质量 / 空间上限 / 目录的分组标题与布局；诊断详情改为原生
`details` / `summary`，默认折叠并显示方向箭头，刷新按钮复用 `dg-button` 底色 / 边框 /
悬停与焦点样式，增加既有刷新图标。备份恢复警示和刷新失败提示置于折叠区外。
沿用九语言现有文案，没有新增设置键或持久化折叠偏好。
输入为 `#/settings?section=storage`；预期首屏隐藏全部十二项诊断，点击后展开，刷新不折叠，
Enter 可收起且重新加载后仍默认收起。Vite + Codex 内置浏览器（无 Wails 桥）人工检查符合预期，
刷新明确显示绑定不可用的失败提示；未连接真实数据库。完整 `./scripts/gate.sh` 通过，
Go 测试 / build / vet、三平台无 cgo 核心交叉构建、前端单测 / typecheck / build、文档检查通过，
`gofmt -l .` 无输出；Windows 安装器夹具 6 项通过、10 项因需 Windows 主机跳过。
本次属于 preferences 设置布局与 data 诊断呈现增量；真实 Wails 窗口、浅色与窄窗口未复验，
不扩大 G-host / G-native 或真实诊断验收范围。回退：撤销本次提交，无绑定 / schema / 数据迁移。

2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
模型试用入口、目录迁移 UI、Dock / 语言 / 外观持久化、DTO 接入及后续九语言界面增量的真实 Wails 交互与重启读回，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

2026-10-12（`test`，基于 `6a1e5bf` 的工作树，macOS arm64）：设置导航中的「隐私」改为
「隐私安全」，同步九语言的 `settings.nav.recording` 与保留的 `settings.nav.privacy` 文案。
输入为既有设置分区，期望是简体中文导航显示「隐私安全」、其它语言显示对应本地化名称；
源文案与实际导航引用已核对。完整 `./scripts/gate.sh` 通过，前端 267 项测试、typecheck / build、
Go 测试 / 构建 / vet、三平台无 cgo 核心交叉构建与文档检查通过，`gofmt -l` 无输出；Windows
安装器夹具 6 项通过、10 项需 Windows 主机而跳过。真实 Wails 窗口及语言偏好重启读回未复验；
本次仅调整标签，属于 preferences 的 i18n 增量，不扩大 G-host / G-native 验收范围。
回退：撤销本次提交，无设置键、路由或数据迁移。

2026-10-07（`test`，基于 `0abca1b` 的工作树，macOS arm64）：删除 `api/dto.ts` 手写字段
副本，改为生成模型的数据字段派生；动态时间线 / daily / weekly / plan 桥签名由生成函数
派生，所有 API 的 `as unknown as` / `as never` 响应与输入逃逸已清除。wrapper 校验主题、
语言、Provider 协议、chat / plan 状态与审阅枚举；Go 指针的缺失值转为 null，保留合法 0。
先写无效枚举 / 缺失指针夹具，旧实现三项失败；审阅非法值夹具旧实现也失败。
显式决定：模型列表请求改为发送生成 Go DTO 的完整字段，无关字符串为零值空串（存储密钥
仍留在 Go）；因此对应匿名请求期望从省略字段改为空字段，改动不改变后端两分支的语义。
`PlanDay` 匿名夹具的 categoryId 校正为空字符串以符合 Go 契约，无期望值变化。
完整 `./scripts/gate.sh` 通过，前端 265 项 / 0 失败 / 跳过，typecheck / build 通过；
文档 60 篇 / 0 处问题，`gofmt -l .` 无输出。Windows 安装器 15 项中 10 项需 Windows 主机
而跳过。未运行真实 Wails / Provider / CLI / MCP 回归；回退：撤销本次前端提交，无 Go 绑定
签名、数据库 schema 或用户设置变更。

2026-10-03：移除「模型输出语言」设置，模型输出语言改为直接跟随界面语言 `appearance.language`。
删除设置键 `llm.outputLanguage`、`Snapshot` / `Patch` 字段、`LLMSettingsDTO` /
`SettingsPatchDTO.outputLanguage` 与设置页 `OutputLanguageSection.vue` 及九语言对应文案；
分析流水线与 chat 的提示词语言改由 `internal/app` 的 `resolveInterfaceLanguage` 从
`appearance.language` 解析（"跟随系统"哨兵落到 `DefaultLanguage`），chat 的 settings 接口方法
随之改名 `Language`。旧库残留的 `llm.outputLanguage` 行按未知键忽略，并入
`TestLegacyRemovedSettingRowsAreIgnored` 夹具。验证：`gofmt -l`、`CGO_ENABLED=0 go build ./...`、
`go vet ./...`、`CGO_ENABLED=0 go test ./internal/...`；前端 `npm run test:unit`（223 项）、
`npm run typecheck`。真实 Wails 内重启读回与卡片语言实际输出未单独复验。

2026-10-02：恢复「模型输出语言」设置入口。`OutputLanguageSection` 在 2026-09-13 的提交 `6a7911a`
（对话界面改动）中被从 `SettingsView` 移除且未在说明中提及；后端仍按 `llm.outputLanguage` 生成卡片，
但用户无法修改，只能跟随界面语言。现重新挂载到「AI 服务」分区。新增前端夹具
`every settings section component is mounted`：要求每个 `*Section.vue` 至少被一个设置视图引用，
撤掉修复时该夹具失败并指出 `OutputLanguageSection.vue`。验证：前端 typecheck、184 项 unit 通过；
Vite 预览（匿名夹具）确认该行出现在 AI 服务分区。真实 Wails 内的保存与重启读回未单独复验。

2026-09-23：补回 Windows 专用 `Frameless` 宿主配置，避免原生黑色标题栏与 Vue 顶栏同时显示。
保留系统缩放边框、阴影及圆角，macOS / Linux 窗口策略不变。新增平台窗口配置回归测试；
`CGO_ENABLED=0 go test ./internal/app`、`go vet ./internal/app`、Windows `go build ./...`、
Linux / macOS `go build ./internal/app` 和 `python scripts/check-docs.py` 通过。
真实窗口视觉、拖动、缩放和 DPI 仍需重启新版应用后验收。

2026-09-10—12：前端 typecheck、unit、build 与 Vite 预览覆盖设置分区、深链、外观 / 语言、录制上限和诊断展示。真实 Wails 写入、重启及浅色 / 英文矩阵由用户于 2026-09-22 确认验收，未附逐项运行记录。

| 日期 / commit / 环境 | 命令或人工步骤 / 输入 | 期望与实际结果 | 限制 / 下一步 |
|---|---|---|---|
| 2026-09-14 / 当前工作树 / Windows 11 amd64 | `CGO_ENABLED=0 go test ./...`、`go vet ./...`、`CGO_ENABLED=0 go build ./...`、`npm --prefix frontend ci`、前端 typecheck / 31 项 unit / build、`git diff --check` | 通过；Windows frameless 配置、平台解析和自绘标题栏均可编译，浏览器生产 bundle 生成成功 | 真实 Wails 窗口的拖动、缩放、DPI 和关闭隐藏仍需人工验收 |
