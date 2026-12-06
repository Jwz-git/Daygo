# recording 屏幕截屏（Linux）：候选、约束与决策进度

> **最新验收确认（2026-10-13，`test` / `bf49b34` 工作树）**：本文涉及的已实现能力及后续增量，
> 此前仍待验收的项目均由用户确认已验收，未附逐项运行记录；未实现项与待定设计保留。
> 下文旧日期的失败 / 跳过 / 未运行结果是历史记录，不倒填为通过；后续新改动需独立验收。
> 正式身份与签名材料的证据边界、统一范围见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

> **状态：GNOME 46 Wayland 配套扩展路径已作为首条试点接入（§7），常驻托盘入口见 §8；
> X11、Portal、其它 GNOME 版本与其它桌面仍在决策中。** Linux 从「仅可移植 / CI 目标」升级为
> 一等发布目标（[09 §9.8 #24](../09-roadmap.md#98-待定设计清单)），本文收拢 Linux 屏幕捕获与
> 适配器形态的候选、硬约束与验证门槛。**未在本文标为「已决定」的路径不得按单一候选大规模实现，
> 也不得删除其它候选路径**（AGENTS.md 待定设计纪律）。
>
> 端口契约以 [`internal/platform/ports.go`](../../internal/platform/ports.go) 与
> [05 §5.7](../05-interface-contract.md#57-b4platform-端口契约) 为准；跨平台单次调用规格见
> [屏幕截屏：单次调用契约与原生 ABI](recording-screen-capture.md)。macOS / Windows 实现见
> [v2](recording-screen-capture-v2.md) 与 [Windows](recording-screen-capture-windows.md)。

> **2026-09-26 验收边界**：用户确认仅覆盖已实现能力；Linux Capture / System 与本页候选
> 方案仍未实现 / 未决定，不因本轮确认改标为已支持。统一范围见
> [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

## 1. 当前事实（不是规划，2026-12-03 按代码核对）

- Linux 桌面壳为 Wails v3.1.0，默认 GTK4 + WebKitGTK 6.0（`DAYGO_LINUX_WEBKIT_TAG=gtk3` 可选旧栈）；
  Go Core 与 SQLite 在 Linux 上与 macOS 等价。
- `Capture` 由 [`factory/capture_linux.go`](../../internal/platform/factory/capture_linux.go) 注入纯 Go 的
  [`linux.Capture`](../../internal/platform/linux/capture_linux.go)，经 GNOME 46 配套扩展取帧（§7）；
  扩展未安装 / 未启用时返回 `unsupported`。
- `ApplicationInspector` 由 [`linux.ApplicationInspector`](../../internal/platform/linux/application_linux.go)
  读取 XDG desktop entry，并实现可选的 `ApplicationLister`，应用列表不依赖 `System`。
- `System` 仍走 [`factory/system_unavailable.go`](../../internal/platform/factory/system_unavailable.go)，
  `NewSystem()` 返回 `nil`：无系统事件订阅、通知、自启、显示器枚举与原生状态栏；
  录制权限改由 Capture 的可选 `CapturePermissionReporter` 报告（见 §7）。
- 关窗恢复入口由 `internal/app` 宿主层的 Wails SystemTray 提供（§8），不是 System 适配器。
- `Media` 在 Linux 是**真实实现**（[`internal/platform/linux/media_linux.go`](../../internal/platform/linux/media_linux.go)，
  FFmpeg MP4 逐帧读取与纯 Go JPEG 兼容；见[分段编码决策](recording-linux-segment-codec.md)）；`EncodeVideo` 未实现，视频合成仍待单独决策。
- `Secrets` 已决定用 freedesktop Secret Service / `secret-tool`
  （[Linux 密钥决策](providers-secrets-linux.md)），真实桌面钥环经用户确认已验收（无逐项记录）；
  适配器启动时查找 `secret-tool`，缺失时使用即报 `SecretUnsupported`。
- 实例锁走 `lock_unix.go` 的 `flock`，时区走 `zone_notwindows.go`——与 macOS 共用非 Windows 路径。
- `native/linux/gnome-extension/` 是唯一的 Linux 原生代码（GNOME Shell JavaScript 扩展），
  不参与 Go 构建，由 [`install-gnome-capture.sh`](../../scripts/install-gnome-capture.sh) 显式安装。

## 2. 不可让步的约束

1. **捕获必须是离散截图，不是连续屏幕录制流**，且不得让桌面出现常亮的「正在共享屏幕」指示器
   （[06 §6.2.1](../06-native-integration.md#621-关于捕获方式的一条产品约束)）。这条对 Linux 尤其关键——
   见 §3 的 Wayland 取舍。
2. **不得引入第二套 `Capture` 契约、第二个 ABI 或平台专用 DTO。** Linux 差异只落在原生实现能力上。
3. **Go Core 必须保持 `CGO_ENABLED=0` 可构建、`go test ./internal/...` 在 Linux 通过。** 任何 cgo
   或系统库只能进 `internal/platform` 适配层，不得回流核心。
4. 适配层不打开 / 不写 SQLite、不读设置自决策、不发网络请求、不含产品逻辑
   （[06 §6.3](../06-native-integration.md#63-适配层的职责边界)）。

## 3. 候选与取舍

### 3.1 捕获后端：X11 vs Wayland

| 维度 | X11 | Wayland |
|---|---|---|
| 单帧抓取 | `XGetImage` / `XShmGetImage` 直接读根窗口或主输出，天然离散、无持久指示器 | 合成器不允许任意进程读帧；标准路径是 `xdg-desktop-portal` |
| Portal 路径 | 不需要 | `org.freedesktop.portal.ScreenCast`（PipeWire 流）**面向连续流**且通常带共享指示器——与 §2.1 直接冲突；`org.freedesktop.portal.Screenshot` 是交互式单次截图，不适合静默周期捕获 |
| 授权模型 | 无系统授权（与 Windows 类似） | Portal 每会话询问 / 可能带持久指示器 |
| 隐私画面级屏蔽 | 无原生「排除指定应用」能力，须评估失败关闭语义 | Portal 无等价「排除应用」原语 |
| 现状占比 | 仍广泛存在，尤其旧发行版与部分 DE | 新发行版默认（GNOME / KDE Wayland 会话） |

**核心矛盾：** Daygo 的「静默、离散、无常亮指示器」产品约束在 X11 上自然成立，在 Wayland 上
与 Portal 的流式 / 指示器模型**根本冲突**。这不是实现细节，是产品与平台能力的冲突，必须在本文
显式决策，而不是在实现里悄悄放宽 §2.1。

**补充候选：GNOME Shell 配套扩展。** 扩展运行在合成器进程内，可调用 Shell 自身的单次截图
（与系统截图键同源），不创建 ScreenCast / PipeWire 会话，因此不出现共享指示器；代价是绑定
具体 GNOME Shell 版本、需要用户显式安装并启用扩展，且其它桌面不适用。该路径已作为试点接入（§7）。

**待验证实验（LC 前置，尚未运行）：**
- LC-a：X11 下 `XShmGetImage` 周期抓主输出的资源占用与多屏 / 缩放 / 旋转正确性；
- LC-b：Wayland 下是否存在任何合规且**不常亮指示器**的周期截图路径（含各 DE 差异），若无则
  明确「Wayland 会话下捕获失败关闭」的产品结论；
- LC-c：X11 隐私屏蔽的失败关闭语义（无法可靠排除应用时返回何种 `CaptureErrorCode`）。

### 3.2 适配器形态

沿用 [06 §6.6](../06-native-integration.md#66-选型时要回答的问题) 的宿主 / 形态问题（#1）：进程内 cgo
适配器 vs 进程外。Linux 与 macOS / Windows 共享同一形态决策，不单独另立。

### 3.3 分发形态

| 候选 | 优点 | 代价 / 风险 |
|---|---|---|
| AppImage | 单文件、跨发行版、无需安装权限 | 自更新与桌面集成需额外处理；沙箱外 |
| Flatpak | 沙箱、Portal 集成、更新链成熟 | 沙箱内截图强制走 Portal，回到 §3.1 的 Wayland 矛盾 |
| deb / rpm | 原生包管理、系统集成好 | 需分别维护，覆盖面碎片化 |

分发身份（自启、密钥钥环、更新）与 [delivery](../modules/delivery.md) 协调，受 G-native 约束。

## 4. 推荐方向（待实验确认，非最终结论）

> 本节写于 GNOME 扩展试点之前。§7 接入后，X11 与其它 Wayland 桌面的方向仍按本节推进；
> §4.2 的 AppImage 探针被 [Linux Release 安装包决策](delivery-linux-packaging.md) 的 `.deb`
> 首条路径取代，AppImage / Flatpak / rpm 候选仍保留。

1. **优先落地 X11 离散抓取**作为第一条可发布路径（`XShmGetImage`），因为它天然满足 §2.1；
   Wayland 作为**独立后续决策**，在 LC-b 给出「有无合规无指示器路径」结论前，Wayland 会话
   按失败关闭处理，不降级到带常亮指示器的流式捕获。
2. **分发先做 AppImage 的有限探针**（无自更新），验证纯 Go Core + GTK 壳的启动与钥环行为，
   再决定 Flatpak / deb / rpm。
3. 隐私屏蔽在 Linux 若无可靠的画面级排除，**失败关闭**（返回 `privacy_unsupported`），
   与 Windows 旧系统同规则，**不得**降级为「只查前台」。

以上均需 §5 的实验证据支撑后方可在本文改标「已决定」。

## 5. 门禁与验证

- **G-core 不变**：`CGO_ENABLED=0` 核心与 `go test ./internal/...` 在 Linux 常绿；Linux 原生代码
  仅在带 cgo / 相应 build tag 时编译，不进核心。
- **LC 真机矩阵（待建）**：类比 [08 §8.6.3 WC](../08-testing-strategy.md#863-wc真实-windows-捕获矩阵)，
  覆盖单帧非黑、多屏 / 缩放 / 旋转、隐私失败关闭、资源 24h、X11 与 Wayland 会话差异。
- **G-host / G-native 照旧**：关窗后持续离散捕获、状态栏 / 托盘重开、激活策略、签名 / 分发身份
  在 Linux 上分别验收；`secret-tool` 真实钥环按 [Linux 密钥决策](providers-secrets-linux.md) 验收。

## 6. 边界与回退

- 回退：让 Linux 重新落入 `factory/*_unavailable.go`（删除 `capture_linux.go` / `application_linux.go`，
  并去掉 `capture_unavailable.go` / `application_unavailable.go` 构建约束中的 `!linux`），并停用 / 卸载 GNOME 扩展，即回到「可移植核心 + 桌面壳」状态；
  已写入的 JPEG 段与设置保留可读，无 schema 迁移。
- 不为让 Linux 出图而放宽 §2 任一约束；任何降低隐私或引入常亮录制指示器的路径直接否决。

## 7. 决策：GNOME 46 Wayland 配套扩展离散截图（试点）

**来源与范围。** 实现于 2026-12-01–02 完成，2026-12-03 由用户合入 `test`（`f24dfc0`）并要求按现状
更新文档，本节据此记为已接入的试点路径。范围仅限 GNOME Shell 46 用户会话；X11、Portal、
其它 GNOME 版本、KDE 等桌面不受本决策约束，候选保留。

**桥接协议（扩展 ↔ Go，内部 ABI，不进前端 DTO）。**

| 项 | 规则 |
|---|---|
| D-Bus | 会话总线上 `org.gnome.Shell` 的 `/io/github/jwz_git/Daygo/Capture`，接口 `io.github.jwz_git.Daygo.Capture1`：`Status(s token) → (u version=1, b enabled)`；`Capture(s token, as blockedIDs, b cursor) → (s status, ay png)` |
| 授权令牌 | 扩展启用时在 `$XDG_RUNTIME_DIR/daygo-capture.token` 写入 64 位十六进制随机令牌（权限 0600），停用即删除。Go 不跟随符号链接，要求属主为当前用户、普通文件、0600、恰好 64 字节，否则 `permission_denied`。同一 Unix 用户下能读该文件的进程不在防护范围内 |
| 截图 | 每次请求只截主显示器一张 PNG；可选鼠标时截整个 stage 再裁剪主屏并合成指针。扩展无定时器、无 PipeWire 会话、无网络、不接收输出路径，日志与错误不含像素、标题、路径或令牌；同一时刻只处理一个请求（重叠返回 `native`） |
| 上限 | PNG ≤32 MiB、像素 ≤32 Mpx；截图 / 缩放 / 追加共用 8 秒预算；分段关闭输入后等待编码进程退出最多 10 秒，不含后续回收与 Sync 总耗时 |
| 落盘 | Go 按目标高度等比缩放，探测后写 HEVC / H.264 MP4；缺依赖、探测无可用编码器或奇数尺寸时回退原子发布的独立 JPEG。运行中编码失败保留错误，不能承诺自动降级恢复；滚动在下一次追加时判断。收尾和兼容规则见 [Linux 编码决策](recording-linux-segment-codec.md) |

**会话与隐私策略（失败关闭）。** 扩展在截图前后各判定一次，期间会话模式、睡眠信号或显示器
变化会使在途帧作废：

1. 扩展未启用、令牌不符、非用户会话、登录界面、锁屏、系统睡眠中，或处于恢复等待期
   （logind `PrepareForSleep` 后 5 秒、会话模式变化后 0.5 秒）→ `permission_denied`；
2. 无主显示器或尺寸超限 → `no_display`；
3. 屏蔽名单非空且前台应用（desktop-file ID）命中 → `blocked`，Go 写一帧 16:9 脱敏灰帧；
4. 屏蔽名单非空但前台未命中 → `privacy_unsupported`，不读取像素，也不降级成「只查前台」；
5. 否则返回像素（`written`）。

`CapturePrivacyCompatibility` 恒为 `Supported=false`，设置页九语言提示该限制。
屏蔽名单为空时才会保存真实画面。

**权限报告。** Linux 没有 `System`，Capture 实现可选的 `CapturePermissionReporter`：`Status` 成功且启用为
`granted`，令牌不符为 `denied`，桥不可达为 `unsupported` 错误。`GetRecordingState` 在该查询失败时
仍返回 recorder 状态与所有权，`permission=unknown` 并附脱敏 `reason`；前端显示「服务不可用」，
不发送开始 / 恢复请求（[05 §5.7](../05-interface-contract.md#57-b4platform-端口契约)）。
自动启动沿用「授权为 granted」条件，扩展不可用时不自启。

**已知后果（据代码路径推断，未实测）。** Linux 没有 System 事件，锁屏 / 睡眠时 recorder 不进入
`paused`，扩展的拒绝被当作捕获失败：recorder 保持 `capturing` 并按间隔重试，状态带失败 `reason`，
超过间隔 5 倍无新帧时触发缺帧告警。屏蔽名单非空且前台不是被屏蔽应用时同理，每次都是
`privacy_unsupported`。即这两种场景下用户会看到捕获异常提示，而不是暂停状态。

**不在本试点内。** 多屏选择、画面级窗口排除、Linux System（系统事件、通知、
自启）、其它 GNOME 版本与桌面。

**验收与回退。** 自动化证据与未验证项见 [recording 执行册](../modules/recording.md#验证记录)；
真实桌面的关窗十分钟持续捕获、托盘重开、真实锁屏 / 睡眠、多屏缩放 / 旋转与长期观察完成前，
不得宣称 Linux 捕获「已支持」，G-host / G-native 不因本节提升。回退见 §6。

## 8. 决策：Linux 关窗恢复入口（Wails SystemTray）

Linux 关窗只隐藏窗口、录制继续，恢复入口使用 Wails v3 自带的 SystemTray
（StatusNotifierItem / DBusMenu），代码在唯一依赖 Wails 的 `internal/app` 宿主层
（[`resident_tray_desktop.go`](../../internal/app/resident_tray_desktop.go)），不新增平台 IPC，也不算 System 适配器。
托盘只提供应用图标、「打开 Daygo」与退出：主点击和菜单项复用显示窗口逻辑，退出复用既有收尾流程；
文案与提示沿用九语言状态栏资源，语言切换时复用同一菜单对象更新。不提供录制控制菜单。

GNOME 默认没有托盘宿主，需要 AppIndicator / StatusNotifier 扩展；没有宿主的桌面不保证显示图标，
此时关窗后没有恢复入口：再次启动只会因实例锁以只读实例打开，不会唤出原窗口。
这与 macOS 状态栏不可用时保留 Dock 入口不同，尚无替代方案。
状态栏 / 托盘正式形态仍归 [09 §9.8 #5](../09-roadmap.md#98-待定设计清单)。
回退：撤销 Linux 宿主的托盘接入，不涉及录制状态机、设置或数据库。
