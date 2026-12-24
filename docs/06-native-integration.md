# 06 原生集成

> 本文说明平台能力、端口归属与各平台实现；实现与验收状态以 [09 §9.1](09-roadmap.md#91-模块总表) 为准，
> 用户确认的证据边界见 [09 §9.1.1](09-roadmap.md#911-本轮验收记录与证据边界)。
> 平台适配的最终形态及部分选型仍是 [09 §9.8](09-roadmap.md#98-待定设计清单) 的待定项：决策落盘前不得按某一种候选
> 大规模实现，也不得删除其它候选路径。

## 6.1 为什么单独隔离这一层

必须依赖操作系统的能力是一份**有限且可枚举**的清单。把它们收拢到端口后面：

1. `CGO_ENABLED=0 go test ./internal/...` 能在 Linux CI 上无头跑完整条流水线；
2. 业务代码不需要知道适配层是进程内还是进程外；
3. 适配方案换了，改的是一个包，不是整个代码库。

代价是每次跨界都有一次调用开销。对捕获（每 10 秒一次）无所谓；对帧解码须靠批量接口与缓存摊销，见 §6.4。

## 6.2 需要的平台能力清单

这是**完整**清单：不在表内的能力，说明 Go 侧应该自己做。各平台状态见 [§6.7](#67-平台实现状态)。

| # | 能力 | 用于 | 端口方法 |
|---|------|------|----------|
| 1 | 查询屏幕录制授权状态 | 捕获前预检 | `System.ScreenRecordingPermission` / 可选 `CapturePermissionReporter` |
| 2 | 触发授权申请 | 引导流程 | `System.RequestScreenRecordingPermission` |
| 3 | 跳转到系统设置的指定面板 | 授权被拒后的引导 | `System.OpenSystemSettings` |
| 4 | 枚举显示器 | 诊断 | `System.Displays` |
| 5 | 截取当前主显示器的一帧 | 捕获 | `Capture.Capture` |
| 6 | 从捕获中排除指定应用 | 隐私屏蔽 | `CaptureRequest.BlockedApplicationIDs` |
| 7 | 持久化捕获像素 | 帧段写入 | `Capture.Capture` / `SegmentCloser` |
| 8 | 从分段解出单帧为 JPEG | 缩略图、帧条 | `Media.DecodeFrame(s)` |
| 9 | 把多帧合成为 mp4 | timelapse | `Media.EncodeVideo` |
| 10 | 探测分段的帧数与尺寸、可读性 | 媒体验证。启动对账另由 storage 检查 MP4 的 `moov` | `Media.ProbeSegment` |
| 11 | 读取系统空闲秒数 | 空闲判定 | `System` 可选 `InputIdleReporter` |
| 12 | 解析调用时的系统主显示器 | 捕获目标 | `Capture.Capture`（内部） |
| 13 | 最前方可见应用标识 | 隐私屏蔽判定 | `Capture` 内部 / `System.FrontmostApplication` |
| 14 | 已安装应用列表与应用身份 | 隐私名单选择器 | `System.InstalledApplications` / 可选 `ApplicationLister` / `ApplicationInspector` |
| 15 | 睡眠 / 唤醒 / 锁屏 / 解锁 / 屏保事件 | 捕获状态机 | `System.Events` |
| 16 | 显示器配置变化事件 | 刷新捕获目标 | `System.Events` |
| 17 | 开机自启开关 | 设置 | `System.{,Set}LaunchAtLogin` |
| 18 | 激活策略切换（是否占 Dock） | 后台 Agent 语义 | `System.SetActivationPolicy` |
| 19 | 状态栏项、菜单与面板 | 无窗口时的入口 | `System.SetStatusItem` / 可选 `StatusPanelHost` |
| 20 | 本地通知 | 日记与计划提醒 | `System.ScheduleNotification` |
| 21 | 系统钥匙串读写删 | provider 密钥 | `Secrets` |
| 22 | 自动更新 | 版本分发 | `Updater` |

端口签名以 [`internal/platform/ports.go`](../internal/platform/ports.go) 为准，语义与可选能力的退化规则见
[05 §5.7](05-interface-contract.md#57-b4platform-端口契约)。

### 6.2.1 关于捕获方式的一条产品约束

**捕获必须是离散截图，不是连续屏幕录制流。** 连续录制会让系统的屏幕录制指示器常亮，
从根本上改变这个应用给用户的观感。任何把第 5 项换成"持续录制流"的适配实现都改变了产品，不只是改变了实现。

## 6.3 适配层的职责边界

适配层**承担**：

- 上表 22 项能力的具体实现；
- 像素捕获、原生帧段编码 / 收尾、解码 / 探测及 legacy JPEG 兼容；帧段 writer / reader 可以
  持有有界媒体状态，但不拥有 Go recorder 的定时器、用户意愿、批次和数据库状态；
- 与 Go 之间的协议编解码（若形态是进程外）。

适配层**明确不承担**：

- **不打开、不写 SQLite。** Go 是唯一写入方；Go 负责 pending 记录、幂等提交和启动对账。
- **不读设置为自己决策。** 每次 Capture 请求携带本次配置；媒体状态按段管理，宿主菜单文案与
  策略由 Go 下发，重建后重新应用，测试中可复现。
- **不发起网络请求。**
- **不含产品逻辑**：不分批、不做空闲判定、不生成卡片、不判断哪天属于哪个逻辑日。

## 6.4 已知的工程约束

下面几条对**任何**适配方案都成立，选型时必须一并评估：

| # | 约束 | 后果 |
|---|------|------|
| 1 | 屏幕录制授权与钥匙串访问由系统绑定到**代码身份** | 执行捕获的二进制若身份变化，用户会重新收到授权提示，且已存的密钥读不出来。见 [风险 C-3](10-risks.md#c-3身份与授权不稳定) |
| 2 | 未收尾的分段文件可能完全不可读 | 睡眠、锁屏、更新重启、宿主退出、关机路径都必须收尾或安全移交当前分段 |
| 3 | 唤醒后立即查询显示器列表可能得到过期结果 | 唤醒恢复延迟 5 秒，解锁 0.5 秒（[04 §4.1.5](04-data-flow.md#415-睡眠--唤醒--锁屏)） |
| 4 | 单帧解码的跨界开销会被缩略图条放大数百倍 | 端口提供 `DecodeFrames` 批量接口；`internal/app` 合并并发请求并做有界 LRU |
| 5 | 编码器可能静默卡死，或调用永不返回 | 写入方检查状态并把失败上报给 Go；另有独立于捕获循环的 Go 看门狗，超过 5 × 捕获间隔无新帧即告警（[05 §5.5.3](05-interface-contract.md#553-事件目录)） |
| 6 | 若适配层是独立进程，签名与公证涉及嵌套代码签名 | 配置错误只在最终用户机器上复现，必须在原生形态决定前由 delivery 以有限探针验证完整签名 / 公证可行性（[风险 M-3](10-risks.md#m-3打包签名与安装内容漂移)） |

## 6.5 fake 适配层

`internal/platform/fake` 与真实适配层是**同等地位的实现**，不是测试脚手架：它让分析流水线、AI 层、insight
构建器在没有目标平台的环境里可测，并随各功能使用的能力交付，无需先完成所有端口。

**它和真实适配层必须通过同一套契约测试**（`platformtest.Suite`）。只有 fake 通过、真实适配层没跑同一套测试的接口，
不算已验证；目前真实适配层尚未接入套件（[05 §5.7.4](05-interface-contract.md#574-fake-实现与契约测试)）。

## 6.6 选型时要回答的问题

平台适配形态定案时须逐项记录证据；没有相关证据就不能宣称该能力已决定 / 已验收。

| # | 问题 | 负责模块 | 验证时机 |
|---|------|----------|----------|
| 1 | 关闭最后一个窗口后进程能否存活并继续捕获？ | recording | G-host；真实离散截图持续至少 10 分钟 |
| 2 | 状态栏项能否在无窗口状态下工作，并重新打开窗口？ | recording | G-host |
| 3 | 激活策略能否在运行时切换？ | recording | G-host |
| 4 | 屏幕录制授权与钥匙串访问在该形态下是否稳定，升级后是否会重新提示？ | recording / providers，delivery 协调身份 | 原生形态确定前做身份探针，真实捕获 / 密钥接入前验收 |
| 5 | 若为进程外形态：签名、公证、Gatekeeper 是否在干净机器上通过？ | delivery | 原生形态确定前做分发探针；进程内同样须验证发行身份 |
| 6 | 适配层崩溃后能否自动恢复，且不丢帧？ | recording，data 提供写库去重 | capture / media-read 真实接入前 |
| 7 | 帧解码的跨界开销在 200 张缩略图的一屏下是否可接受？ | recording，timeline 提供资源 / 缓存接入 | media-read 及真实帧条验收前 |
| 8 | 自动更新链路在该形态下如何工作？ | delivery，recording 提供收尾协议 | 原生形态确定前验证可行性；Updater 完成时验证真实升级 |
| 9 | 崩溃报告能否关联两侧（若为两个进程）？ | delivery，data 提供匿名诊断 | 边界诊断设计前明确关联方式，崩溃上报接入前验收 |

回答写入 `docs/decisions/<module>-<topic>.md` 并在执行册链接；形态总记录 `recording-native-adapter.md` 由 recording
在决策时建立，**当前尚未落盘**，落盘时同步本文和 [05 §5.8](05-interface-contract.md#58-b5平台适配边界待定设计)。
设备、签名身份或发布授权缺失时记录对应实验阻塞，不伪造通过；编译探针不替代真实机器证据。

## 6.7 平台实现状态

macOS 是当前主线，Windows 与 Linux（只适用 GNOME Shell 46 用户会话的试点）是一等发布目标。
下表是**实现**状态；验收状态与证据边界见 [09 §9.1.1](09-roadmap.md#911-本轮验收记录与证据边界)，
“仓库里有代码”不等于“已验收可发布”。

| 能力 | macOS | Windows | Linux（GNOME 46） |
|---|---|---|---|
| 单次截图（5、12） | ScreenCaptureKit | 空名单用 DXGI，建会话失败、取帧等待超时或有效更新全零可[回退 GDI](decisions/recording-screen-capture-windows.md) | 显式启用的 Shell 扩展取主屏 PNG，Go 缩放。扩展未启用时 `unsupported`，不回退持续流 |
| 帧段写入（7） | HEVC | 按探测 HEVC → H.264 → 单帧 JPEG | FFmpeg VAAPI HEVC → VAAPI H.264 → libx264；不可用或奇数尺寸回退 JPEG |
| 隐私屏蔽（6、13） | 前台兜底 + 画面排除 | build 26100+：前台兜底 + WGC `SetWindowExclusionList`；更旧系统名单非空即失败关闭 | 无画面级排除：前台命中写脱敏帧，名单非空的其它情况 `privacy_unsupported` |
| 光标（`ShowsCursor`） | 生效 | **忽略**（Desktop Duplication 不含指针；已决定不合成） | 经 Shell 合成 |
| 录制授权（1–3） | TCC 查询 / 请求 / 设置入口 | 无对应 TCC，查询报告 `granted`，请求为 no-op | 无 TCC；以扩展启用状态报告 `granted` / `denied`，不可达时为 `unknown` |
| 帧解码 / 段探测（8、10） | 原生读取 | Media Foundation / WIC | [`linux.Media`](../internal/platform/linux/media_linux.go) 经 FFmpeg 读 MP4 |
| 视频合成（9） | 未实现 | 未实现 | 未实现 |
| 应用枚举与身份（14） | `.app` picker + 枚举 + 身份 ABI | Explorer `.exe` picker + App Paths / Uninstall 注册表枚举；路径哈希 ID，路径不进 DTO | XDG desktop entry，ID 为 desktop-file ID；图标为空 |
| 系统事件（15、16） | 睡眠 / 唤醒 / 锁屏 / 解锁 / 屏保 / 显示器变化 | 同左；屏保状态每秒轮询一次 | 无 Go 侧事件；扩展在锁屏、非用户会话与睡眠中拒绝截图，recorder 不因此进入 `paused` |
| 显示器枚举（4） | 返回 `ErrCapabilityUnavailable`，Capture 内部独立选主屏 | 已实现 | 未实现 |
| 空闲采样（11） | HID 空闲时长与显示器唤醒标志 | 未接入，写 NULL，空闲短路不生效 | 同 Windows |
| 状态栏（19） | 菜单 + 交互面板 | 通知区图标与菜单 | 宿主层 Wails SystemTray（打开 / 退出）；GNOME 需 AppIndicator 扩展 |
| 自启（17） | SMAppService | Run 键 | 未实现 |
| 激活策略（18） | AppKit 同步应用并确认 | 无同等策略，窗口由 app 管理 | 未实现 |
| 通知（20） | UNUserNotificationCenter；点击唤回未实现 | C++/WinRT toast；点击唤回未实现 | 未实现 |
| 密钥（21） | Keychain | Credential Manager | Secret Service |
| 更新（22） | Sparkle + Daygo 更新窗口（仅发行 tag 构建） | WinSparkle | 无应用内更新；Ubuntu 24.04 amd64 / arm64 `.deb` |
| 实例锁 | `flock` | `LockFileEx` | `flock` |

三平台的 `Media` 都兼容 legacy JPEG；便携路径 [`mediafile`](../internal/platform/mediafile/mediafile.go) 只支持 JPEG
单帧段。`System.FrontmostApplication` 在 macOS / Windows 均返回不可用，前台判断只在 Capture 内部。Linux 的 `NewSystem()`
为 nil。macOS 空闲采样有匿名原生 smoke 与 Go 夹具，真实离席未验证。

构建接线：`scripts/build-desktop.sh` 与 Windows 的构建 / 打包入口在对应平台上调用
`native/darwin/build.sh` 或 `native/windows/build.ps1`；产物分别是
`build/native/darwin/universal/libdaygo_capture.a` 与
`build/native/windows/<arch>/libdaygo_capture.a`（`amd64` / `arm64`）；Windows 26100 隐私路径另生成并随 EXE 放置
`daygo_windows_native.dll`。截图与应用身份分别使用
[`native/include/daygo_capture.h`](../native/include/daygo_capture.h) 和
[`native/include/daygo_application.h`](../native/include/daygo_application.h) 两份独立 ABI。

单独执行 `native/windows/build.ps1` 时可跳过缺少 SDK 26100 的 WGC helper，非空隐私名单随即失败关闭。
`scripts/build.ps1` 即使在开发模式也会检查 `build/bin/daygo_windows_native.dll`，发行打包同样要求该文件。
NSIS 使用仓库内模板同时封装 EXE 与该 DLL，不能退回 Wails 默认的“只装 EXE”模板。

实现细节与限制：[macOS 截屏](decisions/recording-screen-capture.md)、[Windows 截屏](decisions/recording-screen-capture-windows.md)、
[Linux 截屏](decisions/recording-screen-capture-linux.md)、[应用选择与身份](decisions/recording-application-picker.md)、
[空闲采样](decisions/recording-idle-sampling.md)、[Windows 通知](decisions/notifications-windows-toast.md)、
[更新](decisions/delivery-auto-update.md)、[Linux 安装包](decisions/delivery-linux-packaging.md)；
真机验收矩阵：[08 §8.6.2 MC](08-testing-strategy.md#862-mc真实-macos-捕获矩阵)、
[§8.6.3 WC](08-testing-strategy.md#863-wc真实-windows-捕获矩阵)。
