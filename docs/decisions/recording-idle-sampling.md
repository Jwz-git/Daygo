# recording 空闲采样：macOS 用 HID 空闲时间加显示器唤醒标志，其余平台保持未知

> **状态：macOS 已决定并实现；Windows / Linux 待定，继续写 NULL。** 未经真实离席、真实视频播放器
> 与用户确认验收。端口签名以 [`ports.go`](../../internal/platform/ports.go) 为准，
> C ABI 以 [`daygo_system.h`](../../native/include/daygo_system.h) 为准。

## 1. 问题

[04 §4.4](../04-data-flow.md#44-空闲判定) 的空闲短路依赖每帧的 `idle_seconds_at_capture`。
没有采样实现时 recorder 只能写 NULL，判定因样本可用率不足永远返回“不空闲”，离席但没有锁屏、
睡眠或进入屏保时批次照常调用 LLM（[AUD-01](../09-roadmap.md#912-当前不足与改进清单)）。
Windows / Linux 目前仍是这种情况。

两种判错的代价不对等：漏判只多花一次 LLM 调用；误判会直接写 `Idle` 卡、丢失那段活动，而且 `Idle`
卡没有 observations，「重新生成」返回 `invalid_argument`，整日重跑仍得到同一判定。
因此**拿不准时必须记为未知（NULL），不能记 0，也不能记空闲**。

## 2. 决策

- **端口**：`System` 的可选能力 `InputIdleReporter`，返回距上次硬件输入的时长与“是否有进程正在阻止
  显示器休眠”。适配器只报告这两个事实，不做判断；app 层按类型断言接入，缺失即写 NULL。
- **recorder**：每帧截图前取样一次，分段与单图路径相同。读取失败、时长为负或显示器被保持唤醒时写 NULL，
  否则写整秒数。
- **判定规则不变**：`DetectIdle` 的阈值、schema 与已有数据都不改，历史 NULL 不回填。
- **macOS**：`CGEventSource.secondsSinceLastEventType(.hidSystemState, …)` 取空闲时长，
  `IOPMCopyAssertionsStatus` 的 `PreventUserIdleDisplaySleep` 汇总级别取唤醒标志。
- **Windows / Linux**：未接入，写 NULL。

为什么要第二个信号：看视频、开会和放映时用户在看屏幕却没有输入，只看空闲时长会把它们判成离席。
这些应用通常会阻止显示器休眠，用它把“没有输入”降级为“不知道”。

## 3. 候选

| 候选 | 结论 | 理由 |
|---|---|---|
| **HID 空闲时长 + 显示器唤醒标志** | **选定（macOS）** | 无需额外授权，可在任意线程同步读取，只得到两个标量，不接触输入内容 |
| 只用空闲时长 | 否决 | 看视频超过 12 分钟会被判为离席，且无法恢复 |
| `.combinedSessionState` | 否决 | 会计入其他软件投递的合成事件，违反 04 §4.1.4“反映硬件输入而非合成事件” |
| 全局事件监听（`CGEventTap`） | 否决 | 需要输入监控授权，并接触按键内容 |
| 比较相邻帧画面差异 | 否决（本次） | 静止画面不等于离席，还要新增像素计算；可作为以后的辅助信号另行评估 |
| Windows `GetLastInputInfo` 单独使用 | 暂不接入 | 只覆盖调用会话，且 `dwTime` 不保证递增（[函数](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getlastinputinfo)、[结构](https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-lastinputinfo)）；缺唤醒标志时等同“只用空闲时长” |

Windows 的唤醒标志候选是 `CallNtPowerInformation(SystemExecutionState)`，未能从文档确认它能反映
`PowerSetRequest` 发起的请求，需在 Windows 主机上用真实播放器验证后再定。Linux 的 System 端口仍为
`nil`，随 [Linux 决策](recording-screen-capture-linux.md) 推进。

## 4. 实验（macOS 26，2026-12-22）

| 操作 | 结果 |
|---|---|
| 进程自建 `PreventUserIdleDisplaySleep` / `NoDisplaySleepAssertion` | 汇总级别由 0 变 1，释放后回到 0 |
| 进程自建 `PreventUserIdleSystemSleep`（只阻止系统休眠） | 汇总级别保持 0 |
| 单次查询两项信号 | 平均约 0.035 ms，最慢约 0.05 ms |
| 经 Go 桥读取时本机有演示软件持有 `NoDisplaySleepAssertion` | 返回“被保持唤醒”，与 `pmset -g assertions` 一致 |

最后一项说明桥能读到真实应用的标志；经 Go 桥读到“未被保持唤醒”没有单独观察到，只在 Swift 探针中观察过。

## 5. 夹具

- `TestRecorderStoresIdleSample`：有输入、离席、被保持唤醒、读取失败、负值与平台不支持时，分段和单图路径存入的值。
- `TestPipelineIdleScenarios`：离席、静态阅读时偶尔滚动、看视频、视频结束后离开、最后几分钟回来，
  核对 `Idle` 卡与 LLM 调用次数。
- `TestRecordingStoresSystemInputIdle`：从 fake `System` 到真实 SQLite 的接线。
- `native/darwin/system-smoke.sh`：真实系统上两项信号的取值与唤醒标志的变化。

## 6. 已知边界

- **完全没有输入的静态阅读会判为空闲**：整批至少 12 分钟、没有任何键鼠输入，也没有应用阻止显示器休眠时，
  无法与离席区分。按合格帧占比 0.90 推算，输入间隔短于约 10 分钟不会命中；夹具只覆盖 40 秒与 5 分钟两种间隔。
- **常驻持有唤醒标志的应用会让空闲判定不触发**，例如一直开着的演示软件或防休眠工具。结果是照常调用 LLM，
  与此前行为相同，不会丢记录。
- 通过远程控制软件操作本机时，输入可能是合成事件而不计入硬件空闲时长，未验证。
- 不阻止显示器休眠的播放器会被当作没有输入，未逐个核对真实播放器与浏览器。

## 7. 未验证与回退

**未验证**：真实离席 12 分钟以上的端到端结果、真实视频与会议软件、实际减少的调用次数、Windows 与 Linux。

**回退**：在 `internal/app/recording_binding.go` 去掉 `InputIdle` 接线，新帧即恢复写 NULL，
判定退回不生效；已有数据与 schema 无需改动。
