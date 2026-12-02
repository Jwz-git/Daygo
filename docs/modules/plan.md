# plan — 计划与提醒

> 公共执行规则和门禁见 [09](../09-roadmap.md)，字段级契约唯一出处是 [05](../05-interface-contract.md)。

## 用户结果与范围

用户把一天要做的事排成**计划块**（时段 + 可自由编辑的标题与备注 + 可选分类），在时间线
检查器的「今日计划」中新增、编辑、标记完成 / 跳过、删除；计划块不进入卡片轨道，只画圆头虚线——
日时间线在时间栏、周时间线在各列右缘，重叠计划并排分道；点击线条弹出详情（完成 / 跳过 / 编辑，
编辑转到检查器表单）。计划块开始时、计划进行中分心过多、当日分心超过目标上限时，Daygo 发系统通知。
外部 AI 与终端经 CLI / MCP / agent.sock 读取当天计划并在完成后标记（受「允许外部工具修改」
门禁），应用内对话同样可用。

非目标：重复计划、跨天计划块、日历导入、AI 自动排程、点击通知唤回窗口（AUD-07，2026-11-30 用户决定暂缓）、
计划与实际的周汇总图。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 10-13 的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| 存储 | 迁移 v20 `plan_blocks`（[03](../03-data-model.md)）、`storage.PlanRepo`；v19 → v20 匿名夹具 `internal/storage/testdata/v19-journal-no-summary.db`（生成器 `writeV19`） | 迁移夹具；用户确认 |
| 时间 | `timeutil.ResolveDayClock` / `ResolveDayRange`：`HH:mm` 落入逻辑日（00:00–03:59 属次日日历日，结束 `04:00` = 当日结束，DST 跳过的时刻向前顺延，起止相同视为零长拒绝） | 时区 / DST / 跨午夜夹具 |
| 派生分钟 | `insight.PlanReviews` / `PlanBlockCoverage` / `DistractionMinutes`：块内同分类卡片分钟与分心分钟（Distraction 分类卡片 ∪ 卡片内嵌分心区间 ∪ 当日目标的分心分类，并集去重，截至此刻）；同次复盘或提醒共享已合并的分心区间并按窗口裁剪；绑定、chat 与 CLI / MCP 共用同一函数 | 手算夹具；用户确认。11-21 合并区间优化（匿名 144 卡 / 48 块基准中位数 6.63 ms → 0.166 ms）只测本机基准 |
| 绑定与外部 | `GetPlanDay` / `SavePlanBlock` / `SetPlanBlockStatus` / `DeletePlanBlock`，事件 `plan:updated`（[05 §5.5.1](../05-interface-contract.md#551-绑定方法目录)）；CLI `daygo plan [day]`；`agent.sock` / MCP / chat 写操作 `plan_add` `plan_update` `plan_complete` `plan_delete`，读工具 `plan`（[05 §5.9](../05-interface-contract.md#59-b6对外接口)） | 共享执行器与 socket 夹具；真实 Wails 与外部客户端往返用户确认 |
| 提醒 | `internal/app/plan_reminder.go`：读写实例上的对账循环（2 分钟 + 写入后立即唤醒）；开始通知 `plan-start-*`；进行中分心 ≥ `planDistractionMinMinutes`（10）且 ≥ 已过时长 `planDistractionShare`（25%）弹一次；当日分心超目标上限当天弹一次；提醒状态只在进程内，重启后已发的分心提醒可能再出现一次；分心来自已分析卡片，滞后一个分析批次 | 开始 / 取消 / 幂等 / 阈值 / 当日上限夹具；用户确认 |
| 通知能力 | `GetCapabilities.features.notifications` 区分实现与授权，仅数据库已打开且平台 / 构建有原生投递时广告；不可用时禁用提醒编辑并显示九语言说明，新计划默认不提醒，既有偏好保留；投递端口与 daily 共用（macOS `UNUserNotificationCenter`，Windows C++/WinRT toast，见 [通知决策](../decisions/notifications-journal-reminder.md)、[Windows 决策](../decisions/notifications-windows-toast.md)） | 两平台真实授权与送达 10-13 用户确认 |
| 前端 | `api/plan.ts`、`stores/plan.ts`（当日 + 周视图各日，订阅 `plan:updated` / `timeline:updated` / `goal:updated`，周请求按周与日版本隔离，迟到响应不覆盖较新事件；隐藏窗口时合并同日失效，恢复只补读受影响日期）、`PlanPanel.vue` / `PlanBlockForm.vue` / `PlanBlockPopover.vue`、`planLayout.ts`（`planLanes` 分道、`planPhase` 阶段，夹具 `frontend/tests/plan.test.ts`）、九语言 `timeline.plan` / `native.plan` | 前端夹具；用户确认。11-21 隐藏期合并只有匿名 Wails 夹具 |
| macOS 状态栏 | 12-02 起状态栏面板最多显示三条今日计划并可勾选；写入在同一 SQL 更新中核对计划所属逻辑日与原状态；已完成项按实际完成时间倒序，折叠入口定位时间线计划区 | 见 [recording](recording.md#当前状态与证据) 状态栏行，**未经用户确认** |

**已知局限**：派生分钟与分心提醒依赖已分析卡片，上游空闲采样与模型识别误差不由聚合夹具消除（AUD-01 / 08）。

## 能力与跨层职责

| 输入能力 / 契约 | 负责模块 | 可独立推进 / fake 可证明什么 | 真实接入前置条件 |
|---|---|---|---|
| 逻辑日与 `HH:mm` 换算 | timeline（timeutil） | 时区 / DST / 半小时区 / 跨午夜夹具 | — |
| 卡片与分心区间 | timeline | 派生分钟的手算夹具 | 真实卡片由分析批次产出，分心随批次延迟 |
| 当日目标的分心分类与上限 | daily | 当日分心提醒夹具 | — |
| 系统通知端口 | recording / daily（notifications） | fake 记录排程 / 取消 / 立即投递 | 真机授权弹窗与投递 |
| agent 写门禁 | agent | 共享执行器与 socket 夹具 | `agentEditsEnabled` 开启 |

## 实验与失败条件

| 实验 / 风险 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 开始通知 | 新建 5 分钟后开始、勾选提醒的计划块 | 到点弹出「开始：标题」 | 不弹 / 弹两次 / 改时间后仍按旧时间弹 |
| 进行中分心提醒 | 计划块进行中分心 ≥10 分钟且 ≥ 已过时长 25% | 弹一次，不重复 | 未达阈值即弹、或同一块反复弹 |
| 当日分心上限 | 当日目标设分心上限，分心超过 | 当天弹一次 | 无上限时弹、或重复弹 |
| 授权 | 首次投递 | 系统授权弹窗一次；拒绝后不再追问 | 循环申请权限 |
| 外部标记 | `daygo write plan_complete '{"blockId":N}'` | 界面立即显示已完成 | 界面不刷新 / 绕过门禁 |

## 验收、阻塞与回退

- 门禁：Go `CGO_ENABLED=0` 测试、前端 typecheck / unit / build；原生投递须在真实宿主（签名 `.app` / 安装版）观察，
  属 G-native 同类门禁，fake 通过不等于通知送达。
- 回退：停止 `runPlanReminder` 并取消 `plan-start-*` 通知；`plan_blocks` 为新增表，不影响其它数据，
  降级迁移不做破坏性删除。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **Go**：`CGO_ENABLED=0 go test ./internal/storage ./internal/timeutil ./internal/insight ./internal/agentread ./internal/app`
  覆盖 v19 → v20 迁移、日内时刻 / DST / 跨午夜、派生分钟手算夹具、绑定 / 校验 / 只读实例 / 共享执行器 / socket、
  提醒开始 / 取消 / 幂等 / 分心阈值 / 当日上限及通知能力支持 / 不支持 / 拒绝 / 无数据库分支。
- **能力门禁**：`go test ./internal/platform/darwin -run TestNotificationsUnavailableWithoutAppBundle -count=1`
  只证明无 bundle 时不广告通知，不证明授权或投递。
- **前端**：`npm --prefix frontend run test:unit` 含 `plan.test.ts`、store 事件 / 迟到响应 / 隐藏合并夹具与 `PlanBlockForm` SSR 夹具（SSR 不证明真实视觉）。
- **用户确认**：10-13 确认计划增删改、完成 / 跳过、派生分钟与日 / 周时间线、真实 Wails 写入、CLI / MCP / socket / chat 往返及两平台通知授权与送达。
- **未验证**：12-02 状态栏计划勾选的真实宿主表现；拖放在 WKWebView 中的行为；实际通知投递耗时。
