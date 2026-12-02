# daily — 每日复盘

2026-12-02 macOS 状态栏的当日目标与时间线按同一规则汇总用户选中的分类，按凌晨 4 点逻辑日裁剪卡片。计划提醒仍使用自己的分心区间规则。

## 用户结果与范围

用户能查看可粘贴的每日摘要，记录意图、笔记、目标与反思，并设置日记提醒。
摘要使用日历日 standupDay；日记与目标使用 4 点边界的逻辑日 day。
负责 U4、F-V4 及既有日记 / 目标 / 提醒需求；不负责时间线生成、每周视图或外部自动汇报。

依据：[03 洞察与输入](../03-data-model.md#334-洞察与用户输入)、
[05 洞察绑定](../05-interface-contract.md#洞察)、
[05 日期契约](../05-interface-contract.md#532-时间与日期)。

## 当前状态与证据

2026-11-21 日报补生成（基于 `57fa84f` 前后的 `test` 工作树，macOS arm64）：使用索引查询下一段有效活动，直接跳过空白日。手动与后台共用同一条活动过滤查询，排除系统和空闲分类。匿名 SQLite 夹具验证 45 分钟时区、跨午夜左右都保留活动、软删和空闲卡片跳过；日报与存储相关 Go 测试通过。真实历史库与 Provider 耗时待测。回退为撤销提交。

2026-11-21 隐藏窗口更新（基于 `95cb746` 的 `test` 工作树，macOS arm64）：显示恢复后合并处理时间线、日记、摘要事件。只有日记失效时只读日记；整页失效包含日记和摘要读回。匿名 Wails 夹具验证隐藏零读取，恢复时各受影响的绑定只读取一次。前端 311 项单测及类型检查通过。已安装 WebView 待验证。回退为撤销提交。

2026-10-13 审查补充：后台补生成与周期刷新已实现，录制后即时生成未实现；两平台通知
投递已实现并由用户确认验收，点击通知唤回窗口仍未实现（AUD-07）；
2026-11-30 用户决定录制后即时生成与点击唤回暂缓。日报生成成功不证明
摘要事实准确；后续匿名固定场景应核对遗漏、无证据陈述及调用量（AUD-08），新增即时触发
或点击行为先补契约 / 夹具，不改写历史验收。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：部分实现。已落盘可接入的 [每日页面](../../frontend/src/views/Daily/DailyView.vue)、
[集中式 store](../../frontend/src/stores/daily.ts) 与薄
[API wrapper](../../frontend/src/api/daily.ts)：按后端 `dayStartTs/dayEndTs` 和卡片时间戳呈现
15 分钟工作流、派生指标及只读日报，并区分整页不可用与仅日报不可用 / 失败。
[开发专用匿名样例](../../frontend/dev-fixtures/daily.json) 由 Vite dev middleware 提供，生产构建
无该数据路径。

**2026-09-12**：日记切片已落盘——迁移 v5（`journal_entries`）、`storage.JournalRepo`
（用户 upsert 不触碰 AI summary 列）、绑定 `GetJournalDay` / `SaveJournalDay`
（`journal:updated` 事件）、前端 DailyJournalPanel（写后不乐观更新，等事件重拉）。

**2026-09-15**：`GetDailyRecap` / `SaveDailyRecap` 绑定已落盘——迁移 v13
（`daily_standup_entries`）、`storage.StandupRepo`（JSON 存储 highlights/tasks 数组）、
后端绑定 `GetDailyRecap`（读取已有日报或返回空结构）与 `SaveDailyRecap`
（只提供日报存储入口）。前端 DailyRecapPanel 支持真实日报和日记草稿两种视图。

**2026-09-15（生成触发）**：`GenerateDailyRecap(standupDay)` 绑定落盘——按日历日窗口读取
当日活动卡片（排除 System / Idle 分类），经 `insight.StandupPrompt` /
`insight.StandupOutput`（结构化输出 schema）调用 provider 链生成站会三段，校验后写入
`daily_standup_entries` 并发 `recap:updated` 失效事件。`SaveDailyRecap` 也开始发同一事件。
错误映射：无 provider → `provider_not_configured`，模型 / schema 失败 → `provider_failed`；
只读实例 → `not_capture_owner`。前端「重新生成」按钮接通（生成中禁用、失败提示、
事件后重拉）。Go 侧有 httptest 全链路断言；真实 provider 与 `wails dev` 真机往返已于 2026-09-22 经用户实测验收（无逐项运行记录）。

**2026-09-22（后台补生成）**：读写实例启动时 + 此后每小时后台扫描，从最早活动卡片日历日到
今天逐日检查 `daily_standup_entries`：已结束完整日缺失即生成且绝不覆盖；今天在缺失或
`generated_at` 早于 4 小时时(重)生成。契约见 `docs/05-interface-contract.md §5.5.1`
「日报补生成触发」。存储新增 `CardRepo.EarliestCardStart` 与 `StandupRepo.ExistingDays`；
`GenerateDailyRecap` 拆出 `dayActivityCards` / `generateRecapFromCards`（接收 ctx，供补生成
复用）；runner 在 `internal/app/standup_backfill.go`，经 app.go RW-only 启动块
`go runStandupBackfill(ctx)` 接入。空活动日跳过、无 provider 静默等待、连续失败中止本轮。
Go 侧 httptest 全链路 + 存储夹具断言（补历史、空活动跳过、不覆盖已存、今天生成 / 刷新 /
新鲜跳过、只读实例空操作、取消即停）；真实 provider 与隔夜真机往返已于 2026-09-22 经用户实测验收（无逐项运行记录）。

**2026-09-22（移除日记 AI 摘要）**：日记的 AI summary 从未生成，且概念上就是站会日报，故全栈移除：
迁移 v19 重建 `journal_entries`（去掉 summary 列，夹具 `v18-card-ratings.db` + DB-2 验证保数据、
去列）、`storage.JournalEntry` 与 `app.JournalDayDTO` 去掉 Summary 字段、前端 DailyJournalPanel
删除「AI 摘要」块与 i18n。

文本生成录制后即时触发仍未实现（补生成已覆盖"隔日自动出日报"与"当天每 4 小时刷新"，
录制后的即时触发仍缺）。

**2026-09-28（日记提醒调度）**：日记提醒的 Go 侧调度落盘——决策
[notifications-journal-reminder](../decisions/notifications-journal-reminder.md)、
调度器 `internal/app/journal_reminder.go` 的 `runJournalReminder` / `journalReminderSync`
（ctx 持有、经 app.go RW-only 启动块接入，与 `runStandupBackfill` 同构）、
`nextReminderAt` 墙钟时刻（本地 `time.Location`，DST 安全）；`fake.System` 记录
`ScheduleNotification` / `CancelNotifications` 供夹具断言；设置 UI（通用区开关 + 时刻输入）、
`NativeUiLabelsDTO` 的 `journalReminderTitle` / `journalReminderBody` 文案通路与九语言文案。
Go 侧夹具覆盖：默认关闭不排、按时刻排下一次、过点顺延次日、幂等不重排、改时刻 / 改文案重排、
关闭取消、只读实例空操作、平台失败可重试、能力不可用则静默跳过、文案未下发则等待、DST 与半小时时区。
**macOS `UNUserNotificationCenter` 已实现**（`4dac8b7`），真实授权与投递于 10-13 用户确认已验收，未附逐项记录；
该日期的 Windows toast、无 cgo 或无应用 bundle 环境仍返回 `platform.ErrCapabilityUnavailable`，
调度器静默跳过。10-07 起 UI 根据 `notifications` 能力禁用不可用的提醒开关并显示说明，
不改写已有偏好；fake 通过不等于通知送达。

**2026-10-09（Windows toast）**：新增 C++/WinRT 通知 C ABI，与既有捕获代码一起编入
`daygo_windows_native.dll`；Windows System 通过应用目录绝对路径加载、校验入口并初始化当前用户
AUMID / COM 身份。能力为初始化成功的缓存，不混同授权；`ToastNotifier.Setting` 查询与投递前校验、
立即 `Show`、未来 `AddToSchedule`、同 ID 替换、取消排程与历史、关闭后 MTA 线程回收已接入。
Go 拥有全部提醒设置与重复调度，九语言文案沿用现有通路；原生用 DOM 构造 XML、校验 token 碰撞，
错误只含状态 / HRESULT。保存开关 / 时刻、切换语言立即唤醒现有对账循环；关闭状态启动时
也取消一次前进程遗留的 OS 提醒，随后幂等。卸载只清理执行用户的通知注册，不访问其它用户配置。
决策见 [notifications-windows-toast](../decisions/notifications-windows-toast.md)。
真实 Windows 桌面送达、重启 / 升级身份与休眠行为于 10-13 用户确认已验收，未附逐项记录；点击恢复窗口仍未实现。

## 能力与跨层职责

| 输入 | 可独立推进 | 真实接入条件 |
|---|---|---|
| timeline: time / cards | 以固定卡片和五时区输入验证按日查询 | 日期子能力和 cards repository 独立验收 |
| providers: provider-client | 固定文本响应验证摘要映射、缺失与失败 | 用户配置的文本调用真实可用 |
| data: db-core；preferences: settings-access / ui-bridge | 日记与提醒配置 fixture | 持久化、生成绑定与事件接入；G-host |
| System 通知端口 | fake 测试开启、改时间、取消、拒绝权限 | 真实 macOS 通知授权与计划 / 取消实验 |

输出 notifications 能力，由本模块负责 fake 与真实实现；公共 System 端口变更与 recording 协调。
internal/insight 负责只读日视图；写入 / 生成通过 app 编排消费者接口，AI 调用走 providers，
repository 位于 internal/storage。notifications 设置、日记 / 目标表和 UI 归本模块。
模型输出只作为数据；站会日报 AI 生成后可读回，日记不再有 AI summary。手动生成与后台补生成
触发 / 刷新语义已经落在 05；录制后即时触发仍未实现，新增入口须先补契约与双侧夹具。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 日期归属 | 03:30 / 04:30、DST、跨午夜卡片，分别查询 day 与 standupDay | 摘要日历日，日记 / 目标逻辑日；不由前端计算 | 混用边界、丢失或重复活动失败 |
| 日记 / 目标往返 | 空日、填写 / 修改 / 跳过目标，重启后读取 | DTO 可空与状态正确、内容保留、事件后重拉 | 丢数据、覆盖 AI 只读字段或错误状态失败 |
| 文本生成 | 固定成功 / 畸形 / 超时响应，真实服务单独验证 | 字段形状与失败状态可观察，不要求文本字面相同 | 把模型指令当操作、错误静默覆盖已存内容失败 |
| 提醒 | 默认关闭，开启、改时刻、取消、拒绝权限 | 按设置调度，取消生效，不循环申请权限 | 重复提醒、关闭后仍提醒、无授权却伪报成功失败 |
| 提醒调度（Go） | 开启 / 改时刻 / 改文案 / 关闭各跑一次 `journalReminderSync` | 排一次、幂等不重排、过点顺延次日、关闭即取消、只读空操作 | 重复排、关闭后仍排、未授权仍记已排（夹具 `journal_reminder_test.go`） |

## 实现切片与集成

1. **已实现**：日期 / 卡片 / 日报夹具、工作流与指标、日记 / 目标持久化、手动生成、后台补生成 / 刷新及错误交互；录制后即时触发仍缺。
2. 在 storage 加所需迁移与 repository，独立验证保存、查询和重启；复用 time / cards。
3. 通过客户端接口生成并存储摘要，保持 insight 只读；fixture 后接真实服务。
4. **部分实现**：System 通知 fake 已记录调度 / 取消，提醒设置、文案通路与九语言 UI 已落盘；
   macOS 与 Windows 原生排程已实现（Windows 增量见 [决策](../decisions/notifications-windows-toast.md)），
   真实投递于 10-13 用户确认已验收（无逐项记录）；点击唤回仍缺。
5. 用真实卡片与持久化日记验收用户闭环，并在真实 macOS 验证提醒；可独立于 weekly 完成。

## 验收、阻塞与回退

完成要求：真实日期与文本输入闭环、日记 / 目标可重启读回、提醒可开关取消、
九种语言完整。上游 UI 无须完成；fake 不能证明通知送达或摘要服务可用。
生成触发与刷新细节由 daily 在实现前补齐 05；通知实现方式已由
[日记提醒决策](../decisions/notifications-journal-reminder.md) 落定（重复归 Go、一次性端口、
墙钟时刻、文案经 `NativeUiLabelsDTO` 下发），原生投递仍受 G-native 门禁。
G-host 限制大规模 UI，其他缺口只阻塞相应文本 / 通知能力。G-host 已于 2026-09-22 经用户实测验收（无逐项运行记录）。

回退：停止生成任务并取消本模块计划的通知，保留日记 / 目标与旧摘要；
禁用不可用的入口，不删除用户输入或改动 recording 的录制意愿。

## 验证记录

2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
日报与 Token 图、持久化显示开关、提醒能力门禁以及 macOS / Windows 日记通知授权、投递、取消与重启 / 升级行为，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

2026-10-09（`test`，基于 `e28953e` 工作树，macOS arm64）：先写匿名驱动夹具，桩实现的
能力、请求透传与 context 取消三项失败；实现后 `CGO_ENABLED=0 go test ./internal/platform/windows
-count=1` 通过，`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./internal/platform/windows`
通过。`python3 scripts/windows-installer/test_installer.py` 16 项中 6 项通过、10 项因需 Windows
而跳过；新增卸载身份契约与匿名身份覆盖，避免夹具触及真实 Daygo 注册。
原生夹具 `native/windows/notifications_smoke.cpp` 使用随机 AUMID / CLSID：XML 注入 / UTF-16 /
ABI / 初始化 / 退出；系统允许时仅排 30 分钟后的匿名通知、替换 / 碰撞拒绝 / 幂等取消，不弹通知。
Windows CI 入口 `windows-notifications-check.yml` 已加入，实际结果见后续记录。
新增两项循环夹具先失败，再验证设置 / 文案变更即时重排；前进程残留夹具先失败，
明确将旧「关闭且进程未排过则不调用取消」期望改为「首次取消一次、随后不重复」。
完整 `./scripts/gate.sh` 通过：Go 构建 / 内部测试 / vet、三平台无 cgo 核心构建，
前端 265 项通过、typecheck / build，文档 61 篇 0 问题，安装器 16 项中 10 项跳过；
`gofmt -l .` 无输出。提醒循环的 `go test -race ./internal/app -run TestJournalReminderLoop -count=1`
通过（macOS 链接器另有 LC_DYSYMTAB 警告，无测试失败）。首次完整门禁在新决策尚未链接时
因孤立文档失败，补齐入口后重跑通过；不把首次失败改写为通过。跨构建和 CI 不替代 G-native
桌面送达，Windows 真机集成仍未运行。
回退：关闭提醒并等下一次对账取消，再撤销本切片；无 schema 或日记数据变更。

2026-10-09（`075ae73`，Windows Server 2025 GitHub runner）：首次
[原生 CI](https://github.com/Jwz-git/Daygo/actions/runs/37878228287) 的 Go 驱动 / System 测试、
MSVC 完整 DLL 编译、C++ 夹具编译通过；夹具权限查询失败，整项 CI 失败，不记录排程 / 送达通过。
新增提权运行能力门禁（官方通知限制），夹具在提权主机明确验证 unavailable 后跳过注册 / 权限 /
系统排程；非提权主机保持原有严格断言，并输出失败 HRESULT。该期望调整为显式平台边界决定，
不能用它证明普通 Windows 桌面投递。复跑结果见后续记录。
[安装器 CI](https://github.com/Jwz-git/Daygo/actions/runs/37878228338) 16 项中 15 项通过、1 项失败：
新增卸载夹具发现 64 位 CLSID 注册未清理；NSIS 默认 32 位视图，新增显式 `SetRegView 64`，
保留原断言与匿名身份，复跑结果见后续记录。
同一提交 `075ae73` 的独立临时检出运行完整 `./scripts/gate.sh` 通过，排除共享工作区同期改动的影响。

2026-10-09（`f27c8ec`，Windows Server 2025 GitHub runner）：
[原生复跑](https://github.com/Jwz-git/Daygo/actions/runs/37878767088) 通过：Go 驱动 / System 测试与
vet、MSVC 完整 DLL / C++ 夹具编译、匿名 ABI / XML 文本与 UTF-16 验证、提权进程 capability
不可用断言通过。日志明确 `SKIP native registration/permission/OS schedule: elevated runner`；
注册、权限、系统排程 / 替换 / 取消没有在本次非提权宿主执行，不能记为通过。
[安装器复跑](https://github.com/Jwz-git/Daygo/actions/runs/37878768044) 全部 16 项通过、0 跳过，
含卸载删除匿名 AUMID / 64 位 CLSID 并保留无关注册与文件；无头 updater 契约也通过。
普通用户的 Windows 10/11 桌面送达、真实 Wails 设置往返 / 重启读回、升级身份与休眠行为仍未运行，
G-native 不升级验收状态；原生 DLL 与 Go 适配器需要一起进入后续安装包，本轮未生成 / 发布 release。

2026-10-07（`test`，基于 `5b6d903` 的工作树，macOS arm64）：新增无授权副作用的
`NotificationAvailability`，仅数据库已打开且当前平台 / 构建有原生投递时广告 `notifications`。
日记与计划提醒 UI 缺能力时禁用并显示九语言说明；新计划默认不提醒，既有偏好不清除。
先写支持 / 不支持 / 权限拒绝 / 无数据库的匿名 Go 夹具，旧代码支持分支失败；前端 capability
失败重试与真实 PlanBlockForm SSR 夹具通过（SSR 不证明真实窗口视觉）。完整 `./scripts/gate.sh`
通过，前端 259 项 / 0 失败 / 跳过；`gofmt -l .` 无输出，文档检查 60 篇 / 0 处问题。
`go test ./internal/platform/darwin -run TestNotificationsUnavailableWithoutAppBundle -count=1`
通过，只证明无 bundle 时不广告原生通知；新增 cgo 查询初次编译发现 BOOL 类型差异，统一通过
C int 返回值后通过。不证明授权或投递；真实 macOS bundle、Windows 主机与点击唤回未运行。
Windows 安装器 15 项中 10 项需 Windows 主机而跳过。回退：撤销本次能力门禁提交，无 schema 变更。

2026-10-03（test 分支未提交工作树）：日报末尾的 Token 用量卡片改为按 `llm.showTokenUsage`
（设置「AI 服务」分区，默认关）决定是否渲染，卡片读取与失败态不变。前端 store 夹具五项、
匿名浏览器预览（卡片随开关出现 / 消失，pageerror 0）与 `./scripts/gate.sh` 通过；
开关本身的实现、夹具与验证证据见 [providers](providers.md)。未运行：真实 Wails 窗口内的切换与重启读回。

2026-10-02（`frontend-lab` 分支）：工作流概览格子随卡片宽度伸缩——每格步长 20–38px、格与间隙保持 Dayflow 的 9:1，
标签与坐标轴字号随之放大至多 1.2 倍，窄于最小步长时仍横向滚动；尺寸由观察卡片宽度（不随内部格子变化）并延后一帧
更新得出，避免 ResizeObserver 循环告警被全局错误处理弹窗。验证：typecheck、unit、build 通过；内置浏览器 1600px
宽匿名夹具下格子 28px、网格铺到卡片右侧内边距、无横向溢出且无错误弹窗。限制：未在真实 Wails 窗口全屏下检查。

2026-09-11—12：Go 绑定测试、前端 typecheck / build 与 Vite 匿名卡片预览覆盖日记编辑、日报展示、目标和日期路由。真实 Wails 保存、重启读回及长期表现由用户于 2026-09-22 确认验收，未附逐项运行记录。

2026-09-28（日记提醒，macOS arm64，未提交工作树）：`./scripts/gate.sh` 通过——`CGO_ENABLED=0 go test ./internal/...`（24 包 ok，含 `journal_reminder_test.go` 14 项夹具）、`go vet`、`gofmt -l` 无输出、前端 `typecheck` 与 `build`、三平台核心交叉构建、`check-docs`（56 篇 0 处问题）与 Windows 安装器匿名夹具（9 项，5 项 skip 因需 Windows 主机的运行与卸载仍按 skip 记录，不倒填为通过）；前端 `test:unit` 178 项通过、0 失败 / 跳过。**这是 fake 与无头门禁证据**：不证明原生通知送达、授权弹窗或点击唤回，后者仍按下文 G-native 门禁单独验收。

2026-10-02（test 分支，Token 用量增量）：新增只读 `GetTokenUsage` 与报告后用量卡片，
默认折线，可切柱状/扇形。每日按凌晨 4 点逻辑日分小时，每周分七个逻辑日；
统计全部已记录调用（含重试/测试），输入统一含缓存，未报告用量单独提示。
无 schema 或 AI 调用变更。契约见 [05](../05-interface-contract.md)。
夹具覆盖左右边界、缓存语义、未知调用、空数据、绑定参数与图表求和。
本次增量真实 Wails/Provider、DST 图表显示尚未验收，历史确认不覆盖。
回退：撤销本次提交即可，原始 `llm_calls` 数据保留。

验证证据（2026-10-02，test 未提交工作树，macOS arm64）：`./scripts/gate.sh` 通过，
`gofmt -l .` 无输出，Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建通过，
前端 unit 209 项通过、typecheck / build 通过；文档 57 篇无问题。
Windows 安装器 9 项中 5 项因需 Windows 主机跳过，未记为通过。
首次门禁仅因新增方法尚未进入绑定白名单失败；本次显式扩充
`contractBindings` 为允许 `GetTokenUsage`，与 05 方法表同步，随后重跑通过。
匿名浏览器夹具（Chrome headless，1300px / 760px）检查日报 / 周报三种图表、
深色、空数据、读取失败和重试入口，截图无裁切，pageerror 为 0；
输入/输出总数与夹具相符。夹具不是生产样例，不读取真实用户数据库。
DST、半小时 / 45 分钟时区由 Go 夹具验证；目标平台真实 Wails / Provider 对照未运行。


2026-10-02（test 分支，Token 图时区修复）：用户真实 Wails 报告
`invalid time zone: Local`。前次匿名浏览器只使用 Asia/Shanghai，未覆盖宿主的
Go `Local`；因此前次检查不能证明该输入可渲染。新增 Go 绑定回归夹具在修复前
复现失败（Local / 期望 Asia/Shanghai），后端改用 `timeutil.ZoneName`；
前端日期 formatter 复用 `safeTimeZone`，拒绝 Local / 畸形时区时回退本机时区。
新增前端夹具覆盖日 / 周标签的 Local、无效、空、缺失及合法 IANA 值，保持同一时间戳。
这是格式化修复，统计边界和数据不变；无既有夹具期望修改。

修复验证（2026-10-02，macOS arm64，test 工作树）：`./scripts/gate.sh` 通过
（Go 测试 / vet / 无 cgo 构建、三平台核心交叉构建、gofmt 无输出、前端 210 项 unit /
typecheck / build、文档检查）；Windows 安装器 5 项仍跳过。
Chrome headless 用后端 timeZone=Local 的匿名夹具检查日报 / 周报三种图表、
深色 / 760px、空 / 失败状态，pageerror 为 0。这不是修复后真实 Wails 验收，
真实窗口仍需重看。回退本次修复会重新暴露 Local 崩溃，不涉及数据迁移。


2026-10-02（test 工作树，Token 图位置）：按用户要求将 Token 用量卡片放到
日记面板之后，成为每日页面最后一项；周报原已在末尾。
验证环境 macOS arm64：前端 typecheck / build、文档检查、git diff --check 通过；
Chrome headless 匿名 Local 时区夹具断言 daily / weekly 的 Token 卡片均为
内容容器最后一个元素，pageerror 为 0。真实 Wails 位置未单独验收。
回退本次提交即可恢复原顺序，无数据影响。


2026-10-02（test 工作树，Token 图悬停）：折线 / 柱状按横向时段选中一桶，
显示不随 SVG 缩放增粗的 1px 竖线与悬浮明细，折线同时突出两个数值点。
明细为完整起止时间和时区、输入 / 输出 / 合计 / 调用次数，缺失用量仍显示提示；
不将桶汇总描述成瞬时值。复用既有 SVG 坐标映射与周报 tooltip；
离开绘图区、图表切换 / 数据替换时清除，不新增后端请求。
新增九语言「合计」文案；选点夹具覆盖日 / 周、首末边界、标签区域、空数据与 NaN。
回退：撤销本次提交，仅取消悬停交互，不影响统计数据。

悬停验证（2026-10-02，macOS arm64，test 工作树）：`./scripts/gate.sh` 通过，
含 Go 核心 / 三平台交叉构建、gofmt 无输出、前端 unit 211 项、typecheck / build
与文档检查；Windows 安装器仍 5 项跳过。首次前端类型检查发现共享 pointer 返回的
hovered 类型不能在模板直接充当数组下标，已改为 computed 选中点后重跑通过。
Chrome headless 匿名 Local 时区夹具验证日报 / 周报的折线和柱状图：
第 5 桶输入 3,724、输出 1,252、合计 4,976、调用 3、用量不完整 1，与提示一致；
竖线位于该桶中心，移出后竖线 / 提示清除，切扇形无残留。
1300px 浅色、760px 深色截图检查通过，窄窗口提示在卡片内，pageerror 为 0。
真实 Wails 鼠标交互未单独验收；既有真实验收不覆盖本次增量。

2026-10-03（`feature/plan` 工作树，未提交，前端增量）：时间线检查器的「当日目标」默认收起为 Dayflow 式进度条
（`views/Timeline/GoalProgress.vue`；专注按目标分类逐段填充、达成时发光，分心额度随已用分心从左收缩，未设目标 /
跳过时显示灰色轨道），点「设置目标」/ 编辑后展开编辑器，保存落地后自动收起。进度数值由
`views/Timeline/goalProgress.ts` 从当天卡片按目标分类求和（排除 System；分类先按 id 解析现名，已删除时退回目标保存的名称），
手算夹具见 `frontend/tests/goalProgress.test.ts`。尚未保存目标的日子，编辑器按 Dayflow `DayGoalPlan.defaultPlan` 预填：除 Distraction 外的全部用户分类（排除 System / Idle，按排序）为专注、Distraction 为分心，专注 4.5 小时、分心 2 小时，未改动也可直接保存（`defaultGoalCategories`，同一夹具文件）。日报工作流热力图的分类标签列改为按最宽分类名实测宽度（44–150px），
不再固定 112px。前端 typecheck、unit（214 项）通过；无头 Chrome 截图核对 Vite 匿名预览（注入目标的达成 / 超额状态）与
运行中的 wails dev 实例（只读：未设目标的收起态、展开编辑器、日报热力图左右留白）。**未运行**：真实保存后自动收起的往返。
