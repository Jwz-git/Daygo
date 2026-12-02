# daily — 每日复盘

## 用户结果与范围

用户能查看可粘贴的每日摘要，记录意图、笔记、目标与反思，并设置日记提醒。
摘要使用日历日 standupDay；日记与目标使用 4 点边界的逻辑日 day。
负责 U4、F-V4 及既有日记 / 目标 / 提醒需求；不负责时间线生成、每周视图或外部自动汇报。

依据：[03 洞察与输入](../03-data-model.md#334-洞察与用户输入)、
[05 洞察绑定](../05-interface-contract.md#洞察)、
[05 日期契约](../05-interface-contract.md#532-时间与日期)、
[日记提醒决策](../decisions/notifications-journal-reminder.md)、
[Windows toast 决策](../decisions/notifications-windows-toast.md)。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 10-13 及之前的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| 每日页面 | [`DailyView.vue`](../../frontend/src/views/Daily/DailyView.vue) + [集中式 store](../../frontend/src/stores/daily.ts) + [API wrapper](../../frontend/src/api/daily.ts)：按后端 `dayStartTs` / `dayEndTs` 与卡片时间戳呈现 15 分钟工作流、派生指标和只读日报，区分整页不可用与仅日报失败；工作流格子随卡片宽度伸缩（步长 20–38px）；隐藏窗口期间合并失效，恢复时受影响的绑定各读一次；开发时由 Vite 提供[匿名样例](../../frontend/dev-fixtures/daily.json) | 用户确认；11-21 隐藏期合并未在已安装 WebView 验证 |
| 日记 | v5 `journal_entries`，`GetJournalDay` / `SaveJournalDay` 与 `journal:updated`；写后等事件重拉；v19 移除从未生成的日记 AI summary | 用户确认 |
| 日报 | v13 `daily_standup_entries`；`GetDailyRecap` / `SaveDailyRecap`；`GenerateDailyRecap(standupDay)` 按日历日读取活动卡片（排除 System / Idle）经 provider 链生成结构化站会三段，写入后发 `recap:updated`；错误映射：无 provider → `provider_not_configured`，模型 / Schema 失败 → `provider_failed`，只读 → `not_capture_owner` | 用户确认。生成成功不证明摘要事实准确（AUD-08） |
| 后台补生成 | 写入实例启动时及每小时扫描：已结束且缺失的日补生成且绝不覆盖；今天在缺失或 `generated_at` 早于 4 小时时（重）生成；用索引查询直接跳过空白日，手动与后台共用同一活动过滤；无 provider 静默等待，连续失败中止本轮 | 用户确认；11-21 跳过空白日只有匿名 SQLite 夹具 |
| 目标 | 时间线检查器的当日目标默认收起为进度条（专注按目标分类逐段填充，分心额度随已用收缩），未设目标时按默认计划预填（非 Distraction 用户分类为专注 4.5 小时、Distraction 为分心 2 小时）；12-02 起 macOS 状态栏按同一分类规则汇总并按 4 点逻辑日裁剪 | 用户确认；状态栏部分随 12-02 面板验证，**未经用户确认** |
| 日记提醒 | Go 拥有全部设置与重复调度（`internal/app/journal_reminder.go`），按本地墙钟排下一次（DST 安全），过点顺延、幂等、关闭即取消，启动时取消一次前进程遗留提醒；文案经 `NativeUiLabelsDTO` 下发；保存开关 / 时刻或切换语言立即唤醒对账；UI 按 `notifications` 能力禁用不可用的开关并说明，不改写已有偏好 | 用户确认 |
| 原生通知 | macOS `UNUserNotificationCenter`；Windows C++/WinRT toast 编入 `daygo_windows_native.dll`，按应用目录绝对路径加载，初始化当前用户 AUMID / COM 身份，支持立即显示、未来排程、同 ID 替换与取消，错误只含状态 / HRESULT；卸载只清理执行用户的通知注册；无 cgo 或无应用 bundle 时返回 `ErrCapabilityUnavailable` | 两平台真实授权、投递、重启 / 升级与休眠行为于 10-13 用户确认；Windows CI 在提权 runner 上跳过注册 / 权限 / 系统排程 |
| Token 用量图 | 只读 `GetTokenUsage`，日报末尾（日记面板之后）显示折线 / 柱状 / 扇形；每日按 4 点逻辑日分小时，统计全部已记录调用（含重试与测试），输入含缓存，未报告用量单独提示；悬停显示整桶明细；仅在 `llm.showTokenUsage` 开启时渲染（默认关）；时区经 `timeutil.ZoneName`，前端拒绝 `Local` / 畸形时区时回退本机时区 | 用户确认 |

**未实现**：录制后即时生成日报；通知点击唤回窗口（2026-11-30 用户决定两者暂缓，AUD-07）。
新增入口须先补 05 契约与双侧夹具。

## 能力与跨层职责

| 输入 | 可独立推进 | 真实接入条件 |
|---|---|---|
| timeline: time / cards | 以固定卡片和五时区输入验证按日查询 | 日期子能力和 cards repository 独立验收 |
| providers: provider-client | 固定文本响应验证摘要映射、缺失与失败 | 用户配置的文本调用真实可用 |
| data: db-core；preferences: settings-access / ui-bridge | 日记与提醒配置 fixture | 持久化、生成绑定与事件接入 |
| System 通知端口 | fake 测试开启、改时间、取消、拒绝权限 | 真实通知授权与计划 / 取消实验 |

输出 notifications 能力，由本模块负责 fake 与真实实现；公共 System 端口变更与 recording 协调。
internal/insight 负责只读日视图；写入 / 生成通过 app 编排消费者接口，AI 调用走 providers，
repository 位于 internal/storage。notifications 设置、日记 / 目标表和 UI 归本模块。模型输出只作为数据。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 日期归属 | 03:30 / 04:30、DST、跨午夜卡片，分别查询 day 与 standupDay | 摘要日历日，日记 / 目标逻辑日；不由前端计算 | 混用边界、丢失或重复活动失败 |
| 日记 / 目标往返 | 空日、填写 / 修改 / 跳过目标，重启后读取 | DTO 可空与状态正确、内容保留、事件后重拉 | 丢数据或错误状态失败 |
| 文本生成 | 固定成功 / 畸形 / 超时响应，真实服务单独验证 | 字段形状与失败状态可观察，不要求文本字面相同 | 把模型指令当操作、错误静默覆盖已存内容失败 |
| 提醒 | 默认关闭，开启、改时刻、取消、拒绝权限 | 按设置调度，取消生效，不循环申请权限 | 重复提醒、关闭后仍提醒、无授权却伪报成功失败 |

## 实现切片与集成

1. 录制后即时生成与点击唤回：暂缓；恢复时先补 05 契约与双侧夹具。
2. 摘要质量：与 timeline 共用匿名固定场景，核对遗漏、无证据陈述及调用量（AUD-08）。

## 验收、阻塞与回退

完成要求：真实日期与文本输入闭环、日记 / 目标可重启读回、提醒可开关取消、
九种语言完整。上游 UI 无须完成；fake 不能证明通知送达或摘要服务可用。

回退：停止生成任务并取消本模块计划的通知，保留日记 / 目标与旧摘要；
禁用不可用的入口，不删除用户输入或改动 recording 的录制意愿。
关闭提醒后等下一次对账取消，再撤销相应切片。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **提醒调度**：`internal/app/journal_reminder_test.go` 覆盖默认关闭、排下一次、过点顺延、幂等、改时刻 / 文案重排、
  关闭取消、只读空操作、平台失败重试、能力不可用跳过、DST 与半小时时区；循环并发用
  `go test -race ./internal/app -run TestJournalReminderLoop -count=1`。
- **Windows 通知**：[`windows-notifications-check.yml`](../../.github/workflows/windows-notifications-check.yml) 运行 Go 驱动 / System 测试、
  MSVC 编译完整 DLL 与 `native/windows/notifications_smoke.cpp`（随机 AUMID / CLSID）。GitHub runner 为提权进程，
  注册、权限与系统排程被跳过，不能据此证明普通桌面送达。
- **能力门禁**：`go test ./internal/platform/darwin -run TestNotificationsUnavailableWithoutAppBundle -count=1`
  只证明无 bundle 时不广告通知，不证明授权或投递。
- **用户确认**：10-13 确认日报与 Token 图、显示开关、提醒能力门禁及两平台日记通知的授权、投递、取消与重启 / 升级行为。
