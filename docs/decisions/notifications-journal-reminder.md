# notifications 日记提醒：Go 拥有重复、一次性原生通知、墙钟时刻

> **状态：已决定并实现**（Go 调度、前端、macOS / Windows 原生投递；Linux 无投递实现）。
> Windows 见 [Windows 通知决策](notifications-windows-toast.md)。用户确认的范围与限制见
> [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)；fake / CI 通过不等于真实桌面通知送达。

## 1. 决策

「日记提醒」指用户设定的一个**本地墙钟时刻**（`HH:mm`），到点由系统弹一条通知。默认关闭。

1. **原生端口是一次性通知，重复由 Go 拥有。** `System.ScheduleNotification` 接受 `Notification{ID, Title, Body, DeliverAt}`，
   没有重复字段；Go 每次只排下一次，投递或时刻变更后再排。
2. **用墙钟时刻，不用 4 点逻辑日。** `nextReminderAt` 用本地 `time.Location` 逐日构造，不做 `Truncate(24h)` 之类的时长算术，
   DST 与半小时 / 45 分钟时区由 `time.Date` 的本地语义承担。
3. **只有一个调度器，且只在读写 / 捕获所有者实例上运行。** 只读实例不排任何通知。
4. **文案经 `NativeUiLabelsDTO` 下发**，适配层不持有 locale（05 §5.5.1）。

## 2. 为什么重复归 Go

| 候选 | 结论 | 理由 |
|---|---|---|
| **Go 每次排下一次** | **选定** | Go 是唯一写入方与进程级状态持有者，能在时刻变更、关闭、实例易主时精确重排 / 取消 |
| 端口加 `Repeat` / cron 字段 | 否决 | 迫使适配层理解设置与冲突规则；macOS 与 Windows 的重复语义不一致，无法用一套夹具证明 |
| 进程内 `sleep` 到点再投递 | 否决 | 关机 / 睡眠期间不触发，重启后丢失；必须把 `DeliverAt` 交给系统 |

## 3. 调度语义

- **稳定 ID** `journal-reminder`：重排是同 ID 覆盖，绝不累积多条通知。
- **幂等对账**：每次 tick 比较期望状态与上次下发的 `(enabled, time, deliverAt, title, body)`，仅在不一致时调用平台端口。

  | 设置 | 期望动作 |
  |---|---|
  | 关闭 | 进程首次对账或此前已排 → 取消；随后无事 |
  | 开启，时刻与文案未变且已排同一 `deliverAt` | 无事 |
  | 开启，时刻 / 文案变更、未排或 `deliverAt` 已过 | 覆盖排下一次 |

- **对账时机**。启动后立即对账，随后每 5 分钟一次。提交提醒设置或下发原生文案后非阻塞唤醒。已排通知由系统投递，
  进程退出后不能再安排第二天的提醒。Windows 定时通知有[五分钟送达窗口](notifications-windows-toast.md)，关机或休眠可能错过。
- **权限**。macOS 首次排程时按授权状态决定是否请求，已拒绝时不再追问。Windows 读取 `ToastNotifier.Setting`，
  禁用时返回拒绝，不走 macOS 的弹窗流程。排程失败不记为已成功，下次对账重试。
- **能力不可用**：端口返回 `platform.ErrCapabilityUnavailable`（以 `errors.Is` 判定）时静默跳过，不 arm、不每 tick 记日志；
  其他错误记日志并在下一次 tick 重试。
- **能力报告**：`NotificationAvailability` 无授权副作用地报告是否有投递实现，以 `notifications` feature 下发；
  缺失时设置与计划编辑器禁用提醒并说明，保留已有偏好。支持投递不等于获准投递。

## 4. 文案

标题与正文进九语言 `native` 命名空间，locale 变化时一并推送，`defaultNativeUiLabels` 提供 zh-CN 种子。
正文**不含屏幕内容、窗口标题或用户数据**（[07](../07-privacy-security.md)），只写固定引导语。

## 5. 计划通知与 macOS 投递

[plan](../modules/plan.md) 复用同一端口：开始通知 `plan-start-<id>` 用 `DeliverAt` 按时投递，分心提醒
`plan-distraction-<id>` / `plan-day-distraction-<day>` 立即投递（`DeliverAt` 为空）。

[macOS 实现](../../internal/platform/darwin/notifications_darwin.go)每进程至多调用一次 `requestAuthorization`。
无 bundle 时返回 `ErrCapabilityUnavailable`。前台仍可显示横幅，距投递超过 1 秒时使用不重复的日历触发器，否则立即投递。
cgo 的 `#cgo CFLAGS` 在包内合并，因此该文件不开 ARC。

## 6. 验证边界

- [Go 夹具](../../internal/app/journal_reminder_test.go)覆盖改设置或语言后立即对账、重启取消旧排程、拒绝后重试、只读实例、
  半小时时区和洛杉矶春季切换日的 18 点。未覆盖本地时刻不存在或重复的选择规则。
- 两平台授权状态、排程与取消、真实送达、重启与升级，以及 Windows 卸载清理有用户确认，缺逐项记录。
  后续回归须在签名应用上核对权限处理、关窗与退出后的投递，单独检查休眠超过送达窗口的结果。
- **未实现**：点击通知唤回窗口（`SystemEventData.NotificationID` / `EventNotificationClick` 仅为预留）。
- **回退**：停止 `runJournalReminder` 并取消已排通知，保留设置键与开关，不迁移数据。
