# recording 屏幕录制授权：启用时弹框 + 跳设置 + 提示重启

> **状态：已决定并实现（macOS）。** 用户确认的范围与限制见
> [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)；稳定签名身份仍受 G-native 约束。
> 权限状态与 pane 枚举以 [`enums.go`](../../internal/platform/enums.go) 与
> [`daygo_system.h`](../../native/include/daygo_system.h) 为准。

## 1. 决策

recorder 在捕获报错后保持运行并重试。为避免无权限时持续失败，**在用户启用录制时请求授权，不在启动时弹框**。

1. 用户点录制 → 前端先查 `GetPermissionState()`；`granted` 直接放行。
2. 未授权 → `RequestScreenRecordingPermission()` 首次触发系统弹框，已拒绝过则为 no-op；同时升起引导层，
   提供「打开系统设置」与「重启使授权生效」。
3. 授权**只有重启进程后才生效**（macOS 启动时缓存 TCC 状态），因此引导层不在同一会话内轮询等待授权成功。

`CGPreflightScreenCaptureAccess()` 不能区分「从未决定」和「已拒绝」，而已拒绝时系统弹框不再出现，
所以请求后仍要升起自有引导层。首次授权时两者短暂并存，可接受。

## 2. 授权后的「完全退出 + 自动重启」

- **可武装意图**：引导层出现时经 `SetPermissionRestartArmed(true)` 武装，关闭 / 取消时解除；状态只在进程内。
- **退出路由**。状态栏退出、更新重启与系统终止不触发授权自重启，各自的收尾规则见[生命周期决策](lifecycle-quit-model.md)。
  已武装时，系统「退出并重开」、Cmd+Q 与引导层按钮走授权重启。`ShouldQuit` 首次取消原生退出，
  异步完成收尾和重启准备后再请求退出。未武装时按普通退出处理，收尾失败默认保留应用。
- **收尾与 relaunch 调度都成功才退出**；任一步失败时显式按钮返回错误，系统触发的退出被取消。
- **自重启原语** `platform.Relauncher`（可选 System 能力）：darwin 用分离助手等父进程退出后重新拉起 bundle，
  保证新实例在旧实例释放写入 / 捕获锁后启动。只拉起自身，不接受外部路径或参数；bundle 路径作 `$0` 传入，不拼进脚本。

## 3. macOS 承载机制

| 动作 | API | 说明 |
|---|---|---|
| 查询 | `CGPreflightScreenCaptureAccess()` | 从不弹框；`false` 一律映射为 `not_determined` |
| 请求 | `CGRequestScreenCaptureAccess()` | 首次触发弹框，之后 no-op；后台队列异步调用并立即返回 |
| 跳设置 | `x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture` | pane 经 `SettingsPane.Valid()` 白名单校验，不接受任意 URL |

`denied` 在屏幕录制查询中永不返回，保留在 ABI 中供能区分的调用方使用。
权限查询失败（无 System 适配器或纯浏览器）时前端不闸门，由后端既有语义处理。

实现入口：`SystemABI.swift`、`system_bridge_darwin.go`、`internal/app/system_bindings.go`、`stores/recording.ts` 与 `RecordingControl.vue`。

## 4. 验证边界

- Go 夹具覆盖 relaunch 失败；真实 TCC 弹窗、「退出并重开」、自重启后重获捕获 / 写入锁，以及授权流程外 Cmd+Q
  不自动重启，须在真实 macOS 上观察。
- ad-hoc 签名的授权不跨更新保持，须用固定证书；首次从 ad-hoc 迁移预计仍需重授权一次，见
  [签名身份决策](delivery-macos-signing-identity.md)。
