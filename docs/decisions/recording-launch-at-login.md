# recording 开机自启：macOS 用 SMAppService.mainApp，Windows 用 Run 键

> **状态：已决定并实现（macOS / Windows）；OS 状态对账与「需要批准」引导未实现。**
> 用户确认的范围与限制见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。
> 端口签名以 [`ports.go`](../../internal/platform/ports.go) 为准，C ABI 以 [`daygo_system.h`](../../native/include/daygo_system.h) 为准。

## 1. 决策

「开机自启」指用户登录系统时自动拉起 Daygo，与 `maybeAutoStartRecording`（App 启动后自动开始**录制**）是两个概念。

- **macOS**：`SMAppService.mainApp`（ServiceManagement，macOS 13+；App 最低系统为 14.0，无需回退路径）。
- **Windows**：per-user Run 键 `Software\Microsoft\Windows\CurrentVersion\Run`，值名 `Daygo`。
- **Linux**：不支持，跟随 [Linux 决策](recording-screen-capture-linux.md)另行落地。

## 2. macOS 选型与取舍

| 候选 | 结论 | 理由 |
|---|---|---|
| **`SMAppService.mainApp`** | **选定** | 官方 API，注册主 App 自身，无需 helper bundle 或 plist |
| `SMLoginItemSetEnabled` | 否决 | macOS 13 起废弃，需要单独打包 login-item helper |
| `LSSharedFileList` | 否决 | macOS 10.11 起废弃的半私有 API |
| `SMAppService.agent`（LaunchAgent plist） | 否决 | launchd 常驻语义与 Daygo 自有的[生命周期退出模型](lifecycle-quit-model.md)冲突 |

## 3. macOS 承载机制

- `register()` 首次注册时系统会弹「已添加登录项」通知，属正常行为；`unregister()` 停用。
- `status`：`.enabled` 已开启；`.requiresApproval` 表示用户在系统设置里手动关掉，仅 `register()` 不足以生效；
  `.notRegistered` / `.notFound` 未开启。
- **必须是正确打包并签名的 `.app`**，否则得到 `Operation not permitted`；开发构建下预期失败，属 G-native。
- 登录项面板深链已映射到 `PaneLoginItems`，可在 `.requiresApproval` 时复用。
- **区分登录启动**：AppKit 启动完成通知期间的 `kAEOpenApplication` 事件，其 `keyAEPropData` 等于 `keyAELaunchedAsLogInItem`
  时确认为登录启动，用于[窗口延迟创建](lifecycle-quit-model.md#3-承载机制wails-v310)。

## 4. 状态映射与当前缺口

- DB 的 `system.launchAtLogin`（默认 `false`）保存**用户意图**，OS 的 `status` 表示实际注册，两者不自动对账。
- `UpdateSettings` 提交成功后，仅当此键变更时尽力调用 `SetLaunchAtLogin`；失败只记日志，不撤销保存。`GetSettings` 只读回意图。
- `LaunchAtLogin()` 把非 `.enabled` 都映射为 `false`，不能区分「未注册」和「需要批准」。

**未实现**：设置页加载时与 OS 实际状态对账；`.requiresApproval` 的专门引导。新增绑定或 DTO 前先补 05 与双侧夹具。

## 5. 验证边界

标记与未标记的登录启动已用 LaunchServices 匿名应用验证。签名 `.app` 下 `register()` 生效、下次登录真的自启、
系统通知与 `.requiresApproval` 行为须在真实 macOS 观察；Windows 真实分发身份下的自启属 WD 矩阵。
