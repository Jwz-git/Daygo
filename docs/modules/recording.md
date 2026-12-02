# recording — 常驻录制

## 2026-12-02 修复扩展未连接时前端状态未知

复现：Linux 扩展尚未被当前 Shell 加载时，`ScreenRecordingPermission` 返回 unsupported，
`GetRecordingState` 随之失败，前端没有快照、无法取得所有权，按钮显示状态未知并禁用。
现将权限失败与 recorder 状态解耦：状态快照保留，permission=unknown 并提供脱敏 reason；
前端九语言显示“服务不可用”，点击说明和重新检查，权限恢复后可继续操作。
unknown 不等于授权成功，store 拒绝开始 / 恢复，不改变录制状态机。
匿名 Go 夹具先复现旧查询报错；新夹具验证失败仍保留 idle / owner，以及服务恢复读回 granted。
前端夹具覆盖未知权限不启动与刷新恢复；旧缺 System 绑定夹具的期望显式调整为返回快照。
定向 Go 状态 / 权限回归、前端 323 项测试（含实际组件 SSR 文案与可点击性）、
类型检查与前端打包通过。`./scripts/gate.sh` 退出 0：三平台纯 Go 构建、Go 测试、
323 项前端测试、9 项扩展测试、类型检查 / 打包和文档检查通过；Windows 安装器
16 项中 12 项因平台条件跳过。临时诊断文件格式化后，单独复核 `gofmt -l .` 无输出。
`CGO_ENABLED=1 go build -tags daygo_desktop -o build/bin/Daygo ./cmd/daygo` 通过。
真实用户会话已识别并启用扩展（ACTIVE），生产 Go 适配器查询 granted，未输出令牌；
只读确认屏蔽项数量为 0。本机构建 `build/bin/Daygo` 后启动，系统无障碍接口仅匹配
Daygo 的录制按钮，确认其状态为 capturing；同一进程存活，最近一分钟 2 帧已落库。
未读取或输出屏幕内容、窗口标题或凭据；这次短测不替代关窗十分钟与休眠 / 多屏验收。
回退可撤销本次绑定 / store / 文案改动；不会卸载扩展或删除录制。


## 2026-12-01 Linux GNOME 46 离散截图试点

用户批准配套 GNOME 扩展路径；实现纯 Go D-Bus Capture、主屏离散截图、可选鼠标、
按目标高度保持比例转 JPEG、0600 原子落盘和一文件一帧分段。Linux factory 已接入，
无需 cgo；原始 PNG 仅经内存桥传递。扩展用运行目录内 0600 随机令牌验证调用，
无任意路径写入、定时器、持续录屏会话或网络。缺扩展仍失败关闭。

隐私边界：前台命中返回脱敏单帧；其它非空屏蔽名单返回 privacy_unsupported，
不读取像素、不降级成只查前台。九语言设置页明确显示限制，Supported=false。
锁屏 / 登录界面拒绝截图，会话和显示器变化丢弃在途帧；订阅 logind 睡眠信号，
睡眠拒绝、唤醒等 5 秒、解锁等 0.5 秒。完整 Linux System / 自启仍未实现；基础托盘恢复入口见下方 2026-12-02 记录。
独立 CapturePermissionReporter 允许已启用扩展报告截图权限，不伪造其它系统能力。

验证使用本机 Linux amd64、Go 1.26.11（go.mod 的 1.26.10 未改）：
- 匿名 Go 夹具覆盖合法 JPEG、尺寸上限、取消、不覆盖、令牌权限 / 符号链接、脱敏段，
  以及真实 SQLite + recorder + Media 的三帧写入、暂停与停止闭环。
- Node 夹具执行扩展实际请求流程，覆盖令牌错误、锁屏、前后台隐私、重叠请求、
  在途锁屏 / 禁用 / 令牌更换、Ubuntu 派生会话、睡眠与恢复等待。
- 独立 D-Bus / GNOME 46 无头 800×600 虚拟桌面实测：扩展 ACTIVE，
  含 / 不含鼠标各生成 400×300 可解码非黑 JPEG；错误令牌与非空隐私名单拒绝。
  真实 Shell → Capture → recorder → 隔离 SQLite 写入 4 个 JPEG 段，暂停 / 停止后
  全部经 Media probe / decode 通过。未捕获日常用户桌面，截图和数据库不入库。
  首轮因 Ubuntu 派生会话被误拒绝而失败，修正 parentMode 判断后复测通过。
- `CGO_ENABLED=0 go test ./internal/...`、`go vet ./...` 与核心构建通过；
  `go test -race ./internal/platform/linux -run 'TestCapture|TestSingle' -count=1` 通过。
  前端单测 / typecheck / build 通过，74 篇文档检查与 `git diff --check` 通过。
  `CGO_ENABLED=1 go build -tags daygo_desktop` 本机 GTK4 / WebKitGTK 6.0 桌面构建通过。
  完整 `./scripts/gate.sh` 退出 0：Linux / Darwin / Windows 纯 Go 构建、前端 320 项、类型检查与打包、文档与入口检查通过；Windows 安装器 16 项中 12 项因平台条件跳过，不计为通过。手工确认 `gofmt -l .` 无输出。首次沙箱核心测试因 Unix socket 权限受限失败，
  在允许本地 socket 的环境复测通过；测试夹具初版 Go 嵌入字段冲突已修正。

已通过显式脚本安装扩展，当前用户 Shell 尚未发现它，需要注销登录后启用；
未注销或重启用户桌面。用户真实主屏、多屏缩放 / 旋转、真实锁屏 / 休眠、
Wails 关窗十分钟、G-host / G-native 与长期观察均未验收。
回退：禁用 / 卸载该扩展，并撤销本次 Linux factory / 适配器 / 可选权限接入；
既有设置和 JPEG 不删除，无 schema 迁移。决策与安装命令见
[Linux 决策 §7](../decisions/recording-screen-capture-linux.md#7-2026-12-01-增量决策gnome-扩展离散截图试点)与
[脚本说明](../../scripts/README.md#gnome-46-离散截图扩展实验)。


2026-12-01 Linux 已安装应用识别：新增纯 Go desktop-entry 适配器和可选
`platform.ApplicationLister`，使应用列表不再依赖尚未实现的 Linux System。
目录按 `XDG_DATA_HOME`（默认 `~/.local/share`）及 `XDG_DATA_DIRS`（默认
`/usr/local/share:/usr/share`）优先级枚举；Snap / Flatpak 的导出目录需在 XDG 搜索路径中。
使用稳定 desktop-file ID，支持用户覆盖、Hidden / NoDisplay、桌面环境过滤、TryExec、
本地化名称和导出文件符号链接，不执行 Exec。按 ID 查询保留输入顺序和未知 ID；
手动选择仅接受已注册的 `.desktop` 入口，不再默认打开 macOS 的 `/Applications`。
图标暂为空，由现有 UI 回退；无 desktop 入口的独立 AppImage / 可执行文件不会自动出现。
Linux Capture / System 与截图隐私屏蔽仍未实现，本改动不解除这些门禁。
匿名目录夹具与真实目录测试通过：本机读取并按 ID 重新解析 72 个应用，只记录数量。
本轮使用已安装的 Go 1.26.11（`GOTOOLCHAIN=go1.26.11`），未修改 go.mod 的
1.26.10 声明。`CGO_ENABLED=0 go test ./internal/...`、`CGO_ENABLED=0 go build ./...`、
`CGO_ENABLED=0 go vet ./internal/platform/linux ./internal/platform/factory ./internal/app`、
`go test -race ./internal/platform/linux` 和 `go build -tags daygo_desktop -o .tmp/daygo-application-check ./cmd/daygo`
均通过。相关绑定夹具覆盖 System 为 nil 的 Linux 目录路径和现有 System 枚举回退；
`DAYGO_APPLICATIONS_TEST=1 CGO_ENABLED=0 go test -v ./internal/platform/linux -run TestRealDesktopCatalog`
为可复核的本机只读测试，仅输出计数。文档检查和 `git diff --check` 通过。
真实 Wails 页面、手动选择对话框及隐私配置重启闭环尚未验证。
回退：撤销 Linux 应用适配器、可选列表端口及绑定接入；不删除既有配置中的 ID。
依据：[Desktop Entry 规范](https://specifications.freedesktop.org/desktop-entry/latest/recognized-keys.html)。


2026-11-21 macOS 原生读取（基于 `356e31f` 的 `test` 工作树）：缓存锁只用于访问和发布轨道对象，文件加载在锁外；分段探针及应用检查使用局部自动释放池。`native/darwin/build.sh` 生成 arm64 / x86_64 通用静态库，`go test -a -count=1 ./internal/platform/darwin -run 'Test(Native1080pDecodeOwnershipAndConcurrentSegments|NativeSegmentAppendDecodeAndLegacyFallback|NativeSegmentRepeatedSingleFrameDecode|ApplicationInspectorUsesBundleIdentifierWithoutSignatureGate|ApplicationLookupReportsUnknownIdentifier)$'` 通过。使用匿名合成媒体与应用夹具，未测实际 WebView 或长时内存。回退为撤销提交并重建原生库。


2026-11-21 应用身份读取（基于 `6a19895` 的 `test` 工作树，macOS arm64）：前端同语言列表请求与同 ID 图标请求合并，保持请求 ID 顺序；隐私区离页和重新枚举会使旧图标批次失效。macOS 枚举及时释放原生返回缓冲区，枚举与按 ID 回扫使用局部自动释放池。匿名并发绑定夹具修正前发出重复列表请求，修正后同语言一次、重叠 ID 各一次。前端 309 项单测 / 类型检查和匿名 Darwin 应用身份定向测试通过。未测系统应用目录枚举的实际内存或时延。回退为撤销提交。


2026-11-21 Windows 单帧解码（基于 `87ef562` 的 `test` 工作树）：单帧请求成功取到目标样本后结束读取，分段总数探针仍读到流末尾。macOS arm64 上从生产读样本循环提取的匿名 C++ 替身夹具，修正前首帧读取次数断言失败，修正后首帧一次读取、中间帧忽略后续故障、越界拒绝和完整计数通过；`CGO_ENABLED=0 GOOS=windows go build ./internal/platform/windows` 通过。该交叉构建不含 Windows C++，Media Foundation 真机解码和延迟尚未验收。回退为撤销提交。


2026-11-21 录制事件（基于 `275907d` 的 `test` 工作树，macOS arm64）：正常帧沿用录制事件并携带最近帧时间戳，主前端无需再读权限及录制 DTO。隐藏窗口合并为重开时一次补读。原生状态栏仅重绘变化的状态，失败会重试。匿名事件夹具修正前健康帧触发额外读取，修正后验证单帧只更新时戳、隐藏期间零读取、重开一次读取；Go 夹具覆盖原生调用失败重试与语言标签变化。前端 308 项单测 / 类型检查、定向 `CGO_ENABLED=0 go test` 和带 `daygo_desktop server` 的入口构建通过。实际 Windows 通知区、WebView 与 macOS 后台功耗待测。回退为撤销提交。


## 用户结果与范围

Windows 端可从设置页迁移全部历史录制到空目录；录制停写、分段收尾、状态恢复与目录失联时的保护见[Windows 录制目录迁移](../decisions/recording-directory-windows.md)。当前只有自动化验证，真实 Windows 跨盘与拔盘验收待补。macOS 固定目录行为不变。

迁移时 recorder 使用 `storage_migration` 停止来源并在新目录按原启停 / 暂停状态恢复；`GetRecordingState.stopCause` 仅在 `idle` 时提供最近停止来源，新一次录制启动时清空。

2026-09-26 Windows 工作树：`go test ./internal/app ./internal/recorder ./internal/recordinglocation ./internal/storage` 与目录迁移相关 `-race` 用例通过；`npm --prefix frontend run build` 通过。完整 `CGO_ENABLED=0` 核心门禁通过。真实 HEVC 分段收尾和外置磁盘断连尚未按本变更重新验收。

用户授权后可开启、关闭或定时暂停记录；关窗后继续离散截图，状态栏可查看状态并重开窗口。
屏蔽应用既从截图排除，前台命中时又生成脱敏占位帧；睡眠、锁屏、屏保、退出的分段安全收尾。
包含间隔 / 分辨率、屏蔽名单与原生应用选择器、自启和 Dock 设置。
负责 U6/8/10、F-C1–9、F-S5/8、F-L1–3；不包含 AI 分析、时间线页面或 Windows 发布承诺。

公共依据：[04 §4.1](../04-data-flow.md#41-捕获流水线)、
[05 §5.7](../05-interface-contract.md#57-b4platform-端口契约)、
[06](../06-native-integration.md)、[截图 v2 实现与调用](../decisions/recording-screen-capture-v2.md)、
[Windows 截图实现与限制](../decisions/recording-screen-capture-windows.md)、
[图片存储流水线](../decisions/recording-image-storage.md)、
[开机自启方案](../decisions/recording-launch-at-login.md)、
[07 §7.2](../07-privacy-security.md#72-捕获侧的两层保护)。
实机矩阵：[08 §8.6.2 MC](../08-testing-strategy.md#862-mc真实-macos-捕获矩阵)、
[§8.6.3 WC](../08-testing-strategy.md#863-wc真实-windows-捕获矩阵)。

## 当前状态与证据

### 2026-11-24 macOS 回收等待中的窗口

红叉隐藏满 120 秒后，前端在同一次关窗请求内跟踪可恢复状态。保存完成、编辑控件移除后重新判断；
确认回收、收到新请求、窗口重开或根组件卸载时清理监听。回收前宿主仍校验窗口可见性和本次 token。
前端回归夹具覆盖 DOM 保护解除、两个重叠操作全部完成、重开使旧请求失效，以及下一次关窗独立确认。
macOS 26.0.1 arm64 的匿名 Wails 宿主使用合成红叉事件和隔离库。完整等待 120 秒时，忙碌窗仍被保留，
第 123 秒清除忙碌标记后自动接受同一 token，旧 WebContent PID 当秒退出，主进程存活。第二次完整等待后，
重开读回了匿名草稿；该轮 Wails 窗口可见性断言失败。加速至 2 秒的独立复测同时核对原窗口身份、Wails
可见性和 AppKit 状态，确认同一窗口已显示、未最小化，文本保留。该轮真实 recorder 通过合成像素适配器
写入 9 帧，关窗、回收、重开前后均有写入，最大间隔 5 秒；分段收尾后 ffprobe 读到 9 帧。
隔离副本 `./scripts/gate.sh` 通过，320 项前端测试通过；Windows 专属安装器测试跳过 10 项。
正式签名安装身份及真实屏幕捕获的十分钟门禁本轮未重跑。回退可撤销本次前端回收提交。

### 2026-11-23 macOS 按需创建和回收主窗口

同一进程保留录制与数据库所有权。登录启动推迟首次建窗，红叉隐藏 120 秒后按本次请求与前端可恢复状态回收，
状态栏或 Dock 可重建。时间线、日报和周报可恢复，复杂编辑界面保留原窗口。九语言状态栏文案及通知源自现有翻译包。

macOS 26.0.1 arm64 匿名 Wails 宿主在隔离目录运行；两组均以原生 writer 每五秒写入一张合成 1080p 帧。
确认 RunningBoard 归属后，同一时刻加总宿主、WebContent、GPU、Networking 的物理内存。
红叉后约第 10 分钟（最后约 30 秒采样中位数）仅隐藏为 212.4 MiB，回收为 71.6 MiB，差 140.8 MiB。
两组写入均收尾，ffprobe 分别读出 120 + 1 帧。真实屏幕像素和用户数据未参与。
加速回收等待的独立 10 次红叉 / 重开，10 次均回收并显示时间线，重开至页面就绪 P95 为 257 ms。
密码输入和未保存日记保留原窗口；日记重开后仍含输入。历史日报与周报重开后仍显示原日期或周。
历史时间线卡片重开后，日期、放大状态、52% 进度及 60 倍速均一致。
带和不带登录标记的匿名 LaunchServices 启动分别创建 0 和 1 个窗口，前者在建窗前显示已保存语言的菜单。
普通开窗另以相同中文时间线、空库、无录制的隔离宿主各冷启动三次，取启动后第 12–18 秒的进程组物理占用中位数，再取三轮中位数。原版本为 163.1 MiB，本次为 155.0 MiB，未观察到空闲占用回退。
正式安装身份下的登录、真实 G-host 屏幕捕获与 24 小时 / 14 天常驻观察需另验。
回退可独立撤销窗口生命周期提交。

2026-11-23（增量）：真机鼠标点击红叉触发 Wails v3.1.0 `WebviewWindowDelegate.leftMouseEvent`
引用环导致回收后旧 `WKWebView` 进程滞留的问题，已通过 macOS System ABI 1.9
（`dg_main_window_prepare_release`）与红叉隐藏时主动调用 `handleLeftMouseUp:` 清除左键保留引用、
卸载 `WKWebView` 的 `"external"` 消息处理器并清空 `webView` 指针。macOS 26.0.1 arm64 上，
`./scripts/gate.sh`、`native/darwin/build.sh`（arm64 / x86_64）、`-tags daygo_desktop` 构建和
`internal/app` 四项定向单测通过。独立与匿名 `.app` 原生 smoke 均验证红叉清除鼠标引用，以及
回收清理后 `NSWindow`、`WKWebView` 和委托均释放。
匿名 Wails 宿主以合成鼠标事件和 1 秒回收定时器运行 10 轮，每轮红叉均清除保留事件，窗口均回收到零个并重开至时间线。
正式桌面包下使用真实鼠标关闭、完整等待 120 秒后重开，以及旧 WebContent 进程退出和持续捕获仍待验。
回退可独立撤销此回收修复提交。

2026-11-21 隐藏窗口录制事件（基于 `6d92756` 的 `test` 工作树，macOS arm64）：健康帧只在窗口可见时发布时间戳。状态变化仍发布并更新状态栏，健康帧仅重试未应用的状态栏快照。重开后前端读回最新快照。匿名 Go 夹具验证三帧无隐藏窗口事件及状态栏失败重试，前端夹具覆盖隐藏期间未收到任何录制事件时的重开读回。Go 相关竞态测试、前端 313 项单测和类型检查通过。真实常驻耗电待测。回退为撤销提交。

2026-11-21 Windows 应用图标预算（基于 `263b1e2` 的 `test` 工作树，macOS arm64）：DLL 应用图标缓存按最近使用顺序限制为 256 条和 8 MiB 图标字节。匿名 C++ 夹具提取生产缓存类，验证条数、字节淘汰、覆盖和大图标跳过。Windows 实际图标提取耗时待验。回退为撤销提交。

2026-11-21 Windows BGRA（基于 `a55f5b8` 的 `test` 工作树，macOS arm64）：方向无需校正时移交原像素缓冲，目标高度相同时直接使用已定向缓冲。匿名 C++ 夹具提取生产旋转函数，用 clang++ 验证 identity / unspecified 保留同一缓冲及 90、180、270 度像素位置。修正前缓冲地址断言失败，修正后通过。未编译 Windows DLL，未运行目标设备的真实旋转、缩放或隐私验收。回退为撤销提交。

2026-11-21 Windows 录制目录解析（基于 `f777aad` 的 `test` 工作树，macOS arm64）：持写锁的宿主在设置代次内复用已校验的媒体根目录。迁移提交后读到新目录，只读实例直接读取 SQLite。匿名夹具覆盖默认、提交、无效路径失败、取消及跨实例读回。相关 Go 竞态测试通过；Windows 实际跨盘及回放时延待测。回退为撤销提交。

2026-11-08：macOS 主窗口红叉关窗后继续录制并隐藏 Dock 运行标记；Dock「退出」、Cmd+Q
和状态栏退出按同一安全收尾流程终止进程。见[本轮宿主回归](#2026-11-08-macos-关窗与退出回归)。

2026-10-20：修复 macOS 分段 writer 创建 / 滚动 / 收尾缺少完整 autoreleasepool 边界导致的
原生对象保留；三进程匿名原生夹具通过。已安装版未替换，真实 Wails 与长期回归尚未运行，
不扩大历史验收。输入、前后测量及门禁范围见[本轮内存回归](#2026-10-20-分段收尾内存回归)。

2026-10-13 审查补充：真实空闲采样未接入，分段 / legacy 捕获均写 NULL（AUD-01）；
已有错误可见 / 重试，但独立缺帧看门狗未实现，适配调用不返回的风险未复现（AUD-02）；
手动停止不跨重启保存，满足启动条件会再次录制；2026-11-30 用户决定保持该行为（AUD-04 关闭）。
Linux Capture 为 unsupported、System 为 nil（AUD-07）。后续先落定空闲端口，
用阻塞调用 / 恢复 / 取消夹具验证，再补目标平台回归。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

2026-10-01 软退出后重新激活增量（基于 `06317e7` 的未提交工作树）：重开窗口时即使 Dock
策略恢复失败，也清除软退出恢复标记；普通激活不再重复 Show，下一次显式重开仍重试策略。
匿名 Go 夹具 `TestReopenAfterDockPolicyFailureDoesNotRepeatOnActivation` 先于实现添加：
输入为软退出成功、恢复策略失败、连续三次激活；期望仅显示一次，失败策略不缓存成功。
旧实现实际 `shown=3, backgrounded=true`，修复后定向测试与
`CGO_ENABLED=0 go test ./internal/app -count=1` 通过，既有期望未改。
Darwin 25.0.0 / arm64 验证：`CGO_ENABLED=0 go test ./internal/...`、
`CGO_ENABLED=0 go build ./...`、`go vet ./...`，以及 Linux / Darwin / Windows 的
`CGO_ENABLED=0 go build ./internal/...` 交叉构建通过（不代表目标平台运行）。
`go test -race ./internal/app -run 'Test(ReopenAfterDockPolicyFailure|ActivationRestores|BackgroundTransitions|FailedActivationPolicy|ExplicitReopen|UnavailableStatusItem|DockPreference)' -count=1`
通过；链接器输出 `LC_DYSYMTAB` 警告，未阻止测试。
`python3 scripts/check-docs.py` 通过，改动 Go 文件的 `gofmt -l` 无输出。
`git diff --check` 将本文件原有 CRLF 格式的新行报作行尾空白；保留原格式后，
`git -c core.whitespace=cr-at-eol diff --check` 通过，未修改 Git 配置。
未跑完整 `gate.sh`、前端或真实宿主门禁。

用户报告红叉关窗 → Dock 软退出 → 重开 → 切换其他应用 → 调度台选中窗口时闪现回后台。
当前只证明上述失败分支存在，未取得其现场策略失败证据；用户随后明确反馈“并没有修复成功”，
原始闪现问题保持未解决，不将该分支修正记录为本问题修复成功。
匿名 Swift 窗口探针未获得真实激活（`isActive` 始终 false），不计为调度台验证。
真实 Wails 完整操作序列、Dock 偏好重启读回及 IT-14 十分钟捕获回归待补；未启动或替换
已安装 Daygo、未读取用户录制数据，G-host 历史验收不覆盖此增量。
回退只需还原本次 `exitBackground`、回归夹具及对应文档；无 schema、偏好或原生 ABI 变更。

2026-09-26 Dock 重新启用报错与反馈布局修复（本次增量）：用户报告关闭后正常、重新启用
弹出截断正文、英文占位复选框和空按钮。macOS 26.0.1 / arm64、基于 `ff573bf` 的修复工作树：
匿名 AppKit 宿主实测重复设置当前激活策略返回 false、实际策略保持目标值；旧桥将其误判为 -2。
桥现在只在实际策略不同才设置，并以主线程读回值判断成功；仍不匹配才报失败。
直接显示 `NSAlert.window` 前补 `layout()`，保留非阻塞与原有按钮动作；
[Apple NSAlert 文档](https://developer.apple.com/documentation/appkit/nsalert/layout())说明其用于立即布局。

夹具先行：新增重复 accessory 断言在旧桥失败；修策略后，渲染控件断言在旧弹窗失败。
修复后 `bash native/darwin/system-smoke.sh` 的独立可执行程序 / 匿名 `.app` 均通过：可见窗口
regular → accessory → regular、主 / 工作线程重复设置、宿主先恢复 regular、正文不裁切、
恰好一个按钮及点击关闭 / System 清理。Go 匿名库夹具覆盖 false → true → false → true 的
设置保存 / 读回与策略，同时保持前台状态。既有夹具期望未放宽。
`native/darwin/build.sh` universal 重建、
`go test -a ./internal/platform/darwin -run '^TestSystem' -count=1`、
`CGO_ENABLED=0 go test ./internal/app -run 'Test(DockPreference|UpdateSettingsAppliesDockPreference|FailedActivationPolicy|ExplicitReopen)' -count=1`
及 `./scripts/gate.sh` 通过（169 项前端测试、三平台无 cgo 构建、文档 0 问题；
Windows 安装器 4 项通过 / 5 项限 Windows 跳过）。`gofmt -l .` 无输出。

范围：recording 宿主 / preferences Dock 消费者；属于 G-host 增量回归，不扩大正式分发身份验收。
用户未注意报错时图标是否恢复，故尚不能确定其那次报错必然来自重复设置；本次修复后真实
Wails 开关 / 重启读回和持续捕获待回归，运行中的已安装应用未替换。所有原生夹具不读用户库或屏幕。
回退：整体回退本修复的桥、提示布局、夹具与契约，并重新构建原生库；不修改数据库或偏好键。

2026-09-26 菜单栏 / Dock 增量：macOS Dock 开关已在启动与设置持久化后应用，重开尊重偏好，
恢复入口不可用保留 regular，失败策略不缓存成功并可重试。状态栏首行与五类图标区分启动、
录制、暂停、空闲和警告；只读 / 不可用禁用操作，系统阻塞不允许手动恢复，定时暂停显示恢复
时刻。所有菜单动作消费错误并显示脱敏、本地化非阻塞提示，不阻塞系统事件泵；普通退出收尾
失败默认保留应用，可明确选择仍然退出。原生相同快照不重建菜单，暂停时长项平铺。
主应用 / 编辑 / 窗口菜单 20 项标题保留 selector 与快捷键，Cmd+Q 明确“留在后台继续记录”。
原生在 Wails 启动完成后重应用已下发策略，避免启动 regular 覆盖已保存的 Dock 关闭偏好。
Dock、菜单与错误文案全九种语言覆盖；recorder 的暂停元数据补齐既有 DTO，并在停止 / 到期时清除。

Go 夹具覆盖八类状态、暂停 / 锁屏交错、过期状态事件、设置持久化及策略失败重试；原生独立
smoke 覆盖工作线程同步策略与异步字符串拷贝、状态栏去重、20 项主菜单本地化与非阻塞提示
显示 / 关闭 / 生命周期清理。状态栏 ABI 3 新增 icon 字段，macOS 静态库已匹配；Windows
桥同步字段并需匹配 DLL 重建，本次自动化记录未在 Windows 主机运行原生通知区验证；已实现功能另经 09-26 用户确认验收。
本轮真实 Wails Dock 开关、语言切换、捕获连续性与已实现关机 / 注销路径于 09-26 用户确认已验收（无逐项记录），
步骤见 [08 增量回归](../08-testing-strategy.md#861-l2-用例)；匿名原生宿主不替代 G-host。

本增量验证：`./scripts/gate.sh` 通过（Go build / internal 单测 / vet、Linux / Darwin / Windows
无 cgo 核心构建、169 项前端测试 / typecheck / build、54 篇文档链接、Windows 安装器夹具
4 项通过 / 5 项限 Windows 执行跳过）。
`bash native/darwin/system-smoke.sh` 通过（含启动策略被宿主重置后的重应用）；app / recorder /
Darwin System 的定向 `-race` 通过。门禁已重新生成绑定并构建匹配的 universal 原生 archive；
先前全 app 的 race 扩扫在旧 `recordingEmitter` 测试夹具中报告竞争，未将全包 race 记为通过。
强制重新链接的 `go test -a ./internal/platform/darwin -run 'TestSystem' -count=1` 通过。

2026-09-26：macOS 宿主控制加固：新增状态栏已应用可用性查询，入口不可用时软退出保留
Dock；激活策略同步返回 AppKit 成功 / 拒绝并可重试；普通真退出遇分段收尾失败保留进程，
系统关机 / 注销独立放行且禁用授权自重启；System 关闭后拒绝晚到回调，终态关机事件优先入队。
`CGO_ENABLED=0 go test ./internal/app ./internal/platform/darwin` 与
`bash native/darwin/system-smoke.sh` 通过，后者在独立匿名宿主验证 regular / accessory、
状态栏安装 / 隐藏 / 移除、合成关机通知与观察者移除；不读取用户库或屏幕。
`native/darwin/build.sh` universal 构建、`go test -a ./internal/platform/darwin -run 'TestSystem' -count=1`
与 `./scripts/gate.sh`（含三平台无 cgo 构建、168 项前端测试）通过。本切片生命周期与 System
关闭夹具的定向 race 扫描通过；扩大到整个 app 包的 race 扫描在既有 `recordingEmitter`
无锁测试收集器中失败（chat / timeline 测试），不记为全包 race 通过。
真实注销 / 关机、策略与关窗持续捕获的已实现功能于 09-26 用户确认已验收；未附逐项步骤，
不倒填为上述匿名 smoke 的真实宿主证据。

2026-09-26：macOS 解码 ABI 增加每次调用的 `autoreleasepool`，保留 reader 取消和独立
C 输出缓冲的所有权。新增匿名 1080p 多段 / 并发 / 缩略图 / 错误恢复夹具，验证返回缓冲不会
被后续调用改写。`native/darwin/build.sh`、强制重新链接的原生测试和 `./scripts/gate.sh` 通过。
`DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNativeDecodeMemoryPlateau$' -count=1 -v`
在三个独立进程中，300→600 次解码的静置 footprint 分别为 71.1→70.8、59.5→59.5、
59.7→57.4 MiB，均未超过 5 MiB 增量上限；修改前同一夹具为 77.2→94.8 MiB，失败。
测试内 Go GC 仅用于隔离原生保留，不是生产释放策略。长期真实应用观察于 09-26 用户确认已验收；未附 24 小时 / 14 天逐项记录或新增测量值。

2026-09-23：macOS HEVC 单帧读取补充资源收尾。`SegmentReader.decodeFrame` 在
`AVAssetReader.startReading()` 成功后，无论解码成功、帧缺失还是 JPEG 编码失败，均调用
`cancelReading()` 结束该次 CoreMedia 读取。此前每次读取只取一个样本，不会自然读到文件末尾，
存在解码工作线程滞留的风险。原生 universal 静态库构建和 macOS 分段读写 smoke 已通过，
另以同一进程连续 200 次单帧解码验证结果可读；
尚无同一进程连续 24–48 小时的线程数与 RSS 对照记录，因此不能将用户观察到的全部长期增长
归因于这一处；macOS 长期观察已于 2026-09-22 经用户实测验收（无逐项运行记录）。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：部分实现。单元 / fake 契约已覆盖单次截图语义；macOS 原生单次截图与 cgo 适配已
落盘并完成一轮真实像素 smoke；Go recorder、pending capture 提交 / 恢复已落盘并通过 fake
生命周期测试。录制设置、主页开始控制、`recording:state` 前端同步和 macOS 状态栏的有限接入
已经落盘，用户已确认 dev 基本功能正常。**2026-09-12：启动自动录制已落盘**——
OnStartup 在状态栏安装后调用 `maybeAutoStartRecording`，三重防呆（capture owner /
屏幕授权 granted / 路由链主 provider 存在）全过才 `SetRecording(true)`，否则静默跳过；
已知偏差：无「停止后不自启」记忆（每次启动都录，设置项后续切片）、G-host 当时未跑
（退出即停，空窗由分析流水线 24h 未分批回看补齐），后已于 2026-09-22 经用户实测验收（无逐项运行记录）。production、隐私实机矩阵和长期观察
经用户确认已验收。
**2026-09-13：录制鲁棒性与崩溃恢复修复已落盘**——
① 崩溃恢复接线：启动时 `Captures().Reconcile` 在分析流水线之前运行，把已落盘但未提交的
pending intent 提交进 `screenshots`、把文件缺失的 intent 丢弃（此前该方法无调用点，崩溃
帧静默丢失）；`Reconcile` 的 recordings 根目录改为调用方显式传入，不再从 store 路径反推。
② 暂停竞态泄漏修复：capture 过程中被暂停的帧现在 `Abandon` 其 pending 行（此前文件删除
但行永久泄漏）。
③ 单帧失败容错：截图失败（含占位帧写失败）不再终止录制循环——适配器失败时 Abandon
intent，持续失败时仍按间隔重试，成功即清除失败状态；初始 capture 同样容错。
④ 空闲采样仍未接入：`idle_seconds_at_capture` 恒为 NULL，空闲判定因此永不命中——
platform 端口缺 idle 查询能力，属待定设计，需要在 `System` 或 `Capture` 端口决策后
（docs/09 §9.8）补一个 `docs/decisions/` 记录再实现。

**2026-09-17：直接追加 HEVC 帧段优化落盘（Dayflow 方式）**——
落实 [HEVC 分段落盘决策](../decisions/recording-frame-segments-hevc.md) 的切片 A–D：
① 捕获端免 JPEG staging：Swift `SegmentWriter` 采用 VideoToolbox / `AVAssetWriter`
硬件编码器直接追加 HEVC 帧（质量 0.55、关键帧间隔 30、600 帧/600 秒滚动、分辨率变更滚动、
前台应用屏蔽时写入脱敏占位帧）；`SegmentCloser` 接口用于暂停与进程退出时的活跃段安全收尾。
② 读路径接入：Swift `SegmentReader` 采用 `AVAssetReader` 按段与帧序号随机访问解码（带 LRU
段缓存与 `maxPixelSize` 缩略图下采样），并保留旧 JPEG staging 文件的 legacy 直读回退；
Go 侧通过 darwin `platform.Media` 驱动，`/media/frame` 资源处理器与 analysis 流水线源已统一接入。
③ 存储与迁移 v15：`pending_captures` 增加 `frame_index`（迁移 v15），支持同一段文件内多帧
意图跟踪；`gen.go` 增加 v14 夹具，DB-2 迁移测试与崩溃对账测试通过；`Reconcile` 增加 `hasMoovAtom`
校验，未收尾的残破 MP4 自动丢弃不入库。
④ 整段清理：`cleanup.go` 改写为按 `segment_path` 整段软删除并物理删除段文件，豁免未收尾段与
活跃分析批次租用段。
⑤ 门禁：macOS 真实像素往返与段滚动 smoke、Go 单元 / 夹具测试、`CGO_ENABLED=0` 构建与
`./scripts/gate.sh` 全绿通过。

Windows 侧另有一份同 ABI 的 DXGI/WGC 实现（`internal/platform/windows` + `native/windows`），
已在一台 Windows 11 双屏机器完成原生与 Go cgo 的真实非黑 JPEG smoke；发布范围经决策记录推进（§9.8 #18），
完整 WC 隐私 / 显示器 / 资源矩阵由用户确认验收，未附逐项运行记录。Windows Store 已由 `LockFileEx` 接通，不再因锁实现缺失而
无法打开数据库。Windows System 也已接入睡眠/唤醒/锁屏/解锁、显示器枚举和通知区动作；这些
只有编译、回调夹具与有限启动证据，尚不能替代关窗持续捕获、真实系统事件和 24 小时资源矩阵。
以上不改变本模块的验收口径。

2026-09-20：Windows 平台差集实现已接线：Media Foundation HEVC/MP4 分段写入、Source Reader
按帧读取和 legacy JPEG 回退；`System` 增加屏保状态转换与 `WM_DISPLAYCHANGE`；隐私应用列表从
当前用户/机器、32/64 位 App Paths 与 Uninstall 注册表枚举，并统一经过现有 EXE 身份解析；
`SetActivationPolicy` 按 Windows 无进程级 Dock 策略的事实实现为幂等等价语义，窗口显示仍由
Wails/app 层管理。Go 平台测试、Windows `CGO_ENABLED=0` 交叉构建和全量 `gate.sh` 通过；原生
Windows 编译、HEVC 编解码 smoke、真实屏保/显示器通知与应用枚举结果经用户确认已验收；Windows 发布仍需独立授权。

**2026-09-20：macOS Dock 点击重开窗口修复已落盘**——原生 `System` 观察应用重新激活并通过
平台事件上送，app 层与状态栏“打开 Daygo”共用恢复激活策略及显示窗口的动作；Go 路由测试已覆盖。
真实 Dock 点击、accessory/regular 切换观感及关窗后长期捕获已于 2026-09-22 经用户实测验收（无逐项运行记录）。

**2026-09-21：原生界面文案接入 i18n**——此前 `PickApplication` 的 Windows 面板标题 /
`.exe` 过滤器名是硬编码英文，与状态栏文案走的两条通道不同。新增绑定
`SetNativeUiLabels(NativeUiLabelsDTO)`（[05 §5.5.1](../05-interface-contract.md#551-绑定方法目录)）：
前端在加载与语言切换时下发面板标题、过滤器名与更新弹窗拒绝安装的说明，后端按表面路由，
适配器仍不持有 locale。`PickApplication` 改为在调起面板时读取当前 bundle（
`applicationPickerOptions(goos, labels)` 是纯函数，macOS / Windows 两个分支都有单测）；三个
字段在后端各有 zh-CN 默认值，避免下发前渲染出无标题的原生面板。已验收部分：Go 单测
（存储、转发、默认值、两个平台分支）、契约清单、前端 typecheck 与 65 项前端单测、
`CGO_ENABLED=0` 构建。**经用户确认已验收**：Windows 上原生面板标题与过滤器名的实际渲染、
macOS 面板仍按决策不下发标题。系统授权框、钥匙串与 WinSparkle 的文案不由本应用提供，
不在本通道内（见 [delivery](delivery.md)）。
**2026-09-23：连续失败后保持重试**——recorder 遇连续捕获/提交失败仍保持 `capturing` 并按间隔重试，
保留最后一次失败供 `GetRecordingState.reason` 查询；成功捕获、重新启动或用户主动
停止时清除。原因只包含 Capture 稳定错误码及原生数值码、storage 错误类别，或通用文件/未知类别，
不包含错误文本、路径或屏幕内容。Windows Recorder 测试页显示该代码。该改动证明失败原因可见，
并不证明当前 Windows 真机停止录制的实际根因；仍需对应故障时的代码和 WC-8 长时间观察。
`internal/recorder` 提供可停止的 Go 状态机：`idle → starting → capturing`，支持 `paused`
与恢复；Capture 前写入 pending intent，完成后幂等提交 `screenshots`。`Backend` 已接入
`SetRecording`、`PauseRecording`、`ResumeRecording`，绑定首次调用时读取真实 settings 并装配
当前平台 Capture；后续设置更新会下发给运行中的 recorder。系统事件桥与 recorder 处理已有代码，
但真实权限请求和睡眠 / 锁屏 / 屏保矩阵经用户确认已验收。

截图测试页现在按平台切换：macOS 面板保留直接 ABI 单次 / 定时联调；Windows 面板通过正式
`SetRecording` / `GetRecordingState` 与 `recording:state` 驱动并观测共享 Go recorder，截图成功且
`screenshots` 提交完成后才更新 `lastFrameAtTs` 和本轮帧数。Windows 面板不会为测试清空或
绕过用户隐私设置；build 26100+ 的非空名单由 WGC `SetWindowExclusionList` 做画面排除，
更旧系统返回 `privacy_unsupported`。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| data: db-core / settings-store | 用 pending capture ID 和文件夹具验证提交、恢复与去重；状态机使用 repository fake | DB 门禁、连接层只读、捕获所有权验收 |
| preferences: settings-access / ui-bridge | 固定录制配置快照、绑定 DTO 和状态事件夹具 | 配置落库、事件重拉；UI 扩张需 G-host |
| delivery: 身份与分发探针 | 有限宿主、截图、编解码实验 | G-native 与本能力原生决策 |
| data: 清理能力 | 接入完整 JPEG 与后续 Media 分段元数据 | 真实长期录制前验证 staging 与整段清理集成 |

输出 host、capture、media-read 三项能力，按 09 §9.3 分别验收。
Go 负责录制意愿、暂停、恢复延迟、监管和配置；internal/app 编排生命周期、绑定和事件；
平台层负责 System/Capture/Media 与各自 fake，不写 SQL；screenshots repository 在
internal/storage。recording 协调 System 公共端口，daily 自行交付通知实现。
隐私名单的设置、UI 和捕获行为均归本模块。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 宿主与 IT-14 | 限时一周探针；真实截图后关窗，观察至少 10 分钟，再从状态栏重开并切激活策略 | 进程与离散捕获持续，窗口可重开 | 心跳正常但截图停止仍失败；记录匿名帧计数 / 时间、进程状态 |
| MC-1–8 / IT-5/8/9 | 未授权、撤权、双屏、旋转 / HDR、屏蔽应用前台与后台窗口 | 授权显式请求；两层保护、目标屏及尺寸正确，无持续录屏指示 | 泄漏、过期帧或指示不符阻塞真实捕获；实机矩阵保存脱敏结果 |
| IT-1–4/10/11/13 | 匿名帧、提交前后崩溃、pending 恢复、双实例 | 单写入 / 单捕获、幂等提交、无重复行 | 丢帧、重复、错误只读或孤儿文件无法恢复会阻塞接入 |
| IT-6/7 与 MC-9/10 | user idle / user pause / capturing 下触发睡眠、锁屏、退出 | 各事件分别建模；唤醒 5 秒、解锁 0.5 秒；系统不恢复 idle | 状态混淆、过期截图入库或 pending 文件失控失败 |
| MC-12 与 08 长期断言 | 真实 24 小时分间隔实验，后续累计稳定性窗口 | 资源有界、无未解释缺口 | 编译通过不能代替长时间证据 |

## 实现切片与集成

1. 冻结实验输入与失败条件，完成宿主和捕获 / 分段候选实验；按 06 §6.6 落盘相关子决策。
   未决前只做有限探针，G-host 需要真实截图证明。
2. 补 fake System/Media 与 Capture 执行中取消、故障注入契约；实现 Go 录制状态机及可停止监管。
   产物是可无 GUI 运行的状态序列测试。
3. 使用 db-core 接 pending capture 与 screenshots repository；真实 Capture 跑同一套单次调用契约，
   验证“文件发布 → 幂等入库”及崩溃对账，再由 Media 能力决定是否转入分段。
4. 实现录制 / 授权绑定与事件、状态栏控制及设置分区，store 负责重拉；拒绝授权、无所有权、
   适配器故障均有可见状态。Go recorder 状态是真实来源，不用“希望录制”冒充实际 capturing。
5. 逐条运行 IT / MC 实机矩阵；与 timeline 接入后累计 G-loop 与 G-stability 证据。

## 验收、阻塞与回退

完成要求：用户闭环与 IT-1–14 中本模块路径、相关 MC 门禁通过，真实 JPEG 与后续媒体产物可读、
可恢复，隐私双保护和状态栏可操作。fake 仅证明契约，不证明像素、身份、耗电。
G-host/G-native 失败限制原生接入与大规模 UI；核心状态机、fixture 和其他模块仍可推进。G-host 已于 2026-09-22 经用户实测验收（无逐项运行记录），大规模 UI 扩张解锁；真实安装升级、后续增量与原待验收 G-native 正式身份于 10-13 用户确认已验收；本轮未独立核验证书 / 公证材料或补录逐项运行记录，见 09 §9.1.1。

待决：宿主 / 适配形态、截图真实门禁、系统事件、分段格式、解码、状态栏正式形态与长驻验收、
协议；负责人为 recording 工程，身份协同 delivery；均须在相应大规模实现前决定，见 09 §9.8。
回退：停止新增 Capture 调用，清理未提交 staging 文件并保留数据库；撤销未启用的接入改动可
恢复外壳。禁止以清空数据目录代替恢复。

## 验证记录

### 2026-10-20 分段收尾内存回归

范围：recording / macOS HEVC writer 生命周期，`test`、基于 `3b5c922` 的修复工作树；
macOS 26.0.1 / arm64，Go 1.25.14、Swift 6.2.3。对应 G-core 与匿名 macOS 原生回归，
不替代真实 Wails、G-host 或 24 小时 / 14 天观察。

现场只读诊断：已安装 Daygo 0.3.6（未核验其源码 commit，已运行约 3 天）的主进程
footprint 约 678 MiB，IOSurface 驻留约 579 MiB；`heap --noContent` 发现 41 个
AVAssetWriter / VTCompressionSession。临时暂停并收尾、关闭窗口后主进程仍约 678 MiB，
恢复窗口与录制后已由 UI 确认正在记录。未在真实用户库运行测试、迁移或媒体读取夹具。
采样、临时探针及原始输出仅留在忽略目录 `.tmp/memory-20261020/`，不提交。

夹具先于实现添加：`TestNativeSegmentWriterMemoryPlateau` 在独立进程、长驻 Go 原生线程上，
逐段追加 4 张匿名 1920×1080 合成帧并显式收尾；分别在 8 / 16 段后静置 3 秒，回收 Go 堆
仅用于隔离原生保留，采集 `heap --noContent` 和 `vmmap -summary`。预先设定完成后 writer
至多 1 个、8→16 段 footprint 增量至多 8 MiB；期望值没有随失败修改，不在生产调用 GC。
旧实现在同一正式夹具中由 298.3 增至 600.0 MiB，writer 从 8 增至 16，两个断言均失败。
单独移除完成回调的 writer 引用仍失败；最终保留原回调、10 秒超时及错误处理，只将
autoreleasepool 从逐帧像素转换扩展到完整追加（含创建 / 滚动）与显式收尾操作。

重建 universal archive 后执行：

```bash
native/darwin/build.sh
DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNativeSegmentWriterMemoryPlateau$' -count=1 -v
```

三个独立进程均通过，8 / 16 段后的 writer 计数均为 0：

| 进程 | 8 段 footprint | 16 段 footprint | 增量 |
|---|---:|---:|---:|
| 1 | 15.1 MiB | 15.7 MiB | 0.6 MiB |
| 2 | 15.3 MiB | 15.5 MiB | 0.2 MiB |
| 3 | 15.2 MiB | 15.8 MiB | 0.6 MiB |

初始工作树门禁：`./scripts/gate.sh` 退出 0；无 cgo Go build / internal 单测 / vet、三平台
无 cgo 核心交叉构建、前端 269 项测试 / typecheck / build 和文档 74 篇 / 0 问题通过。
Windows 安装器夹具 6 项通过、10 项因需 Windows 主机跳过，不记为 Windows 实测。
格式检查单独复核：`git ls-files '*.go' | xargs gofmt -l` 无输出，`git diff --check`
通过；`gofmt -l .` 仍列出 7 个既有忽略目录 `.tmp/` 探针（未修改），因此不将脚本打印的
`gofmt: clean` 记为全树格式通过。

最终原生整组：`DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNative' -count=1 -v` 通过（7 个顶层用例，含三种合成系统暂停事件、并发 / 缩略图 / 错误恢复、
解码三进程内存门禁、writer 三进程门禁、追加往返 / legacy、分辨率滚动与 200 次重复解码）。
该次 writer 三进程的 8→16 段增量分别为 0.3 / 0.5 / 0.2 MiB，残留 writer 均为 0；
解码 300→600 次 footprint 分别为 17.6→17.9、17.4→17.7、17.6→18.4 MiB。
既有 Swift 弃用 / Sendable 编译告警保留，未注入真实编码器卡死 / 收尾超时。

推送前同步：远端 `test` 已前进到 `4b5896a`，本轮提交无冲突 rebase，其原生实现和测试与
原始已验证版本一致。集成后的 `./scripts/gate.sh` 再次退出 0：前端 287 项测试通过，Go /
三平台无 cgo 核心构建、typecheck / build、74 篇文档检查通过；安装器仍为 6 通过 / 10 跳过，
跟踪 Go 文件格式与 `git diff --check` 通过，既有忽略目录格式例外同上。
相同的全量 `TestNative` 命令在 rebase 后再次通过：writer 三进程 8 / 16 段 footprint
分别为 14.8→15.3、15.2→15.4、15.4→15.8 MiB，writer 均为 0；解码三进程
300→600 次分别为 17.6→17.8、17.1→17.6、17.5→18.2 MiB。

限制：上述结果证明匿名真实编码器的分段收尾保留被消除，不是整个应用的内存预算。
未替换或重启已安装应用，不能声称其当前占用已降低；真实截图、Provider、Wails 关窗捕获、
跨休眠和长期曲线仍需使用包含本修复的应用独立回归。Windows 无代码变更、未运行主机原生验证。
回退：整体还原本轮 Swift / 回归测试 / 文档提交，重建原生库和应用；无 schema、设置或 ABI 变更。


2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
已实现捕获、隐私双保护、分段恢复、宿主 / Dock / 菜单与生命周期增量、Windows 目录迁移及长期观察，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

2026-10-07（`test`，基于 `1a0e2c3` 的工作树，macOS arm64）：未实现的 darwin
`System.Displays` / `FrontmostApplication` 改为 `ErrCapabilityUnavailable`，不再返回
空数据 + nil 成功。两端口经调用搜索确认无业务消费者，真实截图仍走既有 Capture / 原生桥；
保留端口供后续实现，不替待定设计选型。先加匿名夹具，旧实现的显示器查询因返回 nil 错误而失败；
修复后无 cgo / cgo 查询夹具通过，完整 `./scripts/gate.sh` 通过（前端 265 项），
`gofmt -l .` 无输出，文档 60 篇 / 0 处问题；Windows 安装器 15 项中 10 项需 Windows 主机而跳过。未运行真实捕获 / 宿主回归；
回退：撤销本次 Go 提交，无存储、配置或原生 ABI 变更。

- **2026-10-05 系统暂停收尾（基于 `970e20e` 的 `test` 工作树，macOS arm64）**：
  匿名夹具先复现睡眠 / 锁屏 / 屏保只改状态不关闭容器，以及暂停丢弃已追加的在途帧。
  现在追加与关闭 / 记账串行：暂停先阻止新捕获，等待已追加帧落库，再关闭并记账；失败保留
  活跃路径与可见错误，自动恢复被阻止，手动 Resume 可重试。恢复延迟与用户定时暂停保持原契约。
  `CGO_ENABLED=0 go test ./internal/recorder ./internal/app -count=1` 与
  `go test -race ./internal/recorder -run '^(TestSystem|TestRecorderTimedPause|TestRecorderStopCancels|TestStopReports)' -count=1`
  通过。`native/darwin/build.sh` 成功（既有 Swift 弃用 / Sendable 告警）；
  `go test -a ./internal/platform/darwin -run '^TestNativeRecorderSystemPauseFinalizesReadableSegment$' -count=1`
  通过：合成像素经真实 native writer，三个合成系统事件后的容器均可 probe / decode。
  未读取真实屏幕，未触发实际睡眠 / 锁屏 / 屏保，不将匿名原生集成提升为本次 IT-6/7、
  Windows DLL 或 G-host / 长期观察验收。无 ABI / schema 变更，回退可还原提交，
  但会恢复系统暂停未收尾与在途帧丢弃风险。

- **状态机回归（2026-09-23）**：连续 4 次捕获失败后自动恢复、睡眠期间定时暂停、停止时恢复定时器竞态的 Go 夹具通过；`./scripts/gate.sh` 通过。尚未在真实 Windows 捕获故障上复现与复核。
- **macOS 分段追加（2026-09-23）**：取消后的截图任务在写段前再次检查取消；每帧像素缓冲在
  `autoreleasepool` 内释放；段收尾等待限制为 10 秒并记录超时诊断。`native/darwin/build.sh`
  构建 arm64 / x86_64 通用静态库，`go test -a ./internal/platform/darwin -run TestNativeSegment -count=1`
  的追加、解码、滚动和重复读取 smoke 通过。尚未注入 HEVC 收尾卡死，也未完成 24–48 小时 RSS 对照。
- **macOS（2026-09-10—17）**：Capture fake 契约、Swift 通用静态库构建、真实单次像素 smoke、HEVC 段追加 / 解码 / 滚动 smoke、迁移夹具及 `./scripts/gate.sh` 通过。Go recorder 的暂停、失败容错和 pending 恢复有单元测试。
- **Windows（2026-09-11—20）**：Windows 11 双屏机器上完成原生与 Go cgo 的非黑 JPEG smoke；`LockFileEx`、设置页应用选择和通知区完成有限验证。Media Foundation 分段与系统事件已有代码和 Go 测试；完整矩阵由用户于 2026-09-22 确认验收，未附逐项运行记录。
- **用户闭环**：隐私、授权、G-host 和长期观察由用户于 2026-09-22 确认验收，未附逐项运行记录。未实现的空闲采样与 Linux Capture / System 不在本次验收范围；边界见 [09 §9.1](../09-roadmap.md#91-模块总表)。
- **2026-10-12（`test`）Windows 应用图标**：改由 `IShellItemImageFactory::GetImage` 按 96px 直接取
  （原 `SHGetFileInfoW` + `SHGFI_LARGEICON` 只得到 32px 再拉伸到 64px，隐私列表中发糊），失败时回退旧路径；
  **未编译、未在 Windows 主机验证**（本机无 MSVC），交叉编译与 macOS 门禁不覆盖该 DLL。
- **2026-10-12（`test`）暂停菜单与权限弹窗配色**：两处引用了未定义的 `--dg-surface-raised` / `--dg-surface-sunken`，
  浅色主题下落到近黑后备色而文字为深色；现改用 `.dg-popover` / `--dg-surface` / `--dg-hover-fill`。前端 typecheck、
  build 通过，外观由用户人工检查。


### 2026-11-08 macOS 关窗与退出回归

基于 `c850f8b` 的工作树。范围为 recording 宿主与原生菜单。匿名夹具输入为主窗口红叉、
普通应用隐藏、菜单栏重开、普通退出与已武装的授权重启。红叉与退出路由分别见
[生命周期退出模型](../decisions/lifecycle-quit-model.md)。

- macOS 26.0.1 arm64，`bash native/darwin/build.sh` 和 `bash native/darwin/system-smoke.sh`
  通过；后者在独立进程与匿名 App bundle 核对红叉、普通隐藏、窗口恢复、菜单文案与关机事件。
- 用 `CGO_ENABLED=1 go build -tags production -overlay … ./cmd/daygo` 构建匿名 Wails 包，
  overlay 只隔离数据目录、关闭截图并标识测试窗口及可见性日志。通过 macOS Accessibility
  点击红叉、菜单栏「打开 Daygo」、应用菜单「隐藏」和 Dock 右键「退出」。同一 PID 在关窗后
  存活，屏幕可见窗口及 Dock 项各从 1 变为 0；重开均恢复到 1。普通隐藏保留 Dock 项。
  Dock「退出」、应用菜单 Cmd+Q 对应项和菜单栏「停止录制并退出 Daygo」均终止进程。
  可见性回调在隐藏与重开后分别返回 false 和 true。
- 2026-11-08 补测 `f05d166`，同一 macOS 26.0.1 arm64 匿名 Wails 包。用 Accessibility
  选择测试图标的「在程序坞中保留」后点击红叉。期望图标留下、运行标记消失、进程存活；
  实测 Dock 图标仍为 1，`AXIsApplicationRunning` 从 true 变为 false，同一 PID 存活且窗口
  离开屏幕。测试后移除匿名固定项。该夹具关闭截图，未覆盖真实录制。
- `./scripts/gate.sh` 通过 Go 核心、三平台纯 Go 构建、前端 300 项、文档与匿名 Windows 安装器
  夹具（6 项通过，10 项需要 Windows 而跳过）。本机 cgo 生命周期定向 race 通过。
- 本轮未替换已安装客户端，未验证真实 TCC 授权重启、更新器或 IT-14 十分钟连续离散捕获。

回退可撤销本次提交并重建 macOS Go 宿主与静态库；无 schema 或用户数据迁移。

### 2026-11-20 Wails v3.1.0 宿主验收

基于 `c07a0cc` 的迁移工作树，macOS 26.0.1 arm64 / Go 1.26.10。
使用独立应用身份和匿名 SQLite，ScreenCaptureKit 主显示器过滤器只包含生成的测试窗口。
Swift 截图、HEVC 分段、Go recorder 和原生菜单均走真实路径。测试脚本和阶段日志保存在忽略目录。

- 首轮最小宿主关窗 600 秒后仍存活，但窗口期内只有 37 帧，最大间隔 110 秒。
  调整测试窗口跨空间可见性，并让截图输入明确限于该匿名窗口后，连续捕获通过。
- 两次完整时长的测试在状态栏重开时观察到激活策略恢复、窗口仍未显示。单独追加
  Window.Show 仍复现。显式执行 Focus 后重测。
- 最终用完整 Vue 宿主运行，初始 PID 46852，点击红叉后 accessory 且窗口离开屏幕。
  600 秒内提交 60 帧，最大帧间隔 10 秒。状态栏重开时同一 PID 恢复 regular、可见窗口为 1。
  状态栏退出后完成分段收尾、清理 IPC socket、终止进程，退出准备和清理各发生一次。
- 匿名短测覆盖固定 Dock 图标的运行标记、Cmd+H、Dock 真退出和 Cmd+Q。故障注入令分段收尾
  返回错误，默认保留时进程存活，明确选择继续退出后只清理一次。Go 生命周期定向 race 通过。
  授权重启、正式更新器、实际关机和已安装版本 TCC 仍需独立验收。

对应 G-host / IT-14 通过的是匿名输入的真实宿主回归。安装、升级和回退范围见
[Wails v3 GA 迁移](../decisions/wails-v3-migration.md)及 [delivery 执行册](delivery.md#验证记录)。

## 2026-12-02 Linux 托盘恢复入口

Linux 桌面宿主使用 Wails SystemTray 保留 Daygo 小图标，主点击或菜单中的
“打开 Daygo”复用现有显示窗口逻辑；菜单退出复用现有安全收尾流程。关窗仍隐藏
窗口，不停止后台录制。托盘由应用持有，菜单对象在语言更新时复用，沿用已有九语言
状态栏文案。范围为 recording 的常驻恢复入口，不代表完整 Linux System 已实现。
选型与边界见 [Linux 常驻窗口恢复入口](../decisions/linux-resident-tray.md)。

本机 D-Bus 查询确认 StatusNotifierWatcher 已存在。无托盘宿主的 GNOME 会话仍需
AppIndicator 扩展；桌面可将主点击解释为展开菜单，此时选择打开菜单项。
G-host / G-native 的关窗后持续录制、托盘重开与语言持久化重启仍需真机交互验收。
回退可撤销 Linux 托盘接入，不涉及数据库与录制状态机。

验证记录：Linux amd64 / 本机已有 Go 1.26.11（项目声明 1.26.10），
`CGO_ENABLED=1 go build -tags daygo_desktop,production -o build/bin/Daygo ./cmd/daygo`
通过；`CGO_ENABLED=1 go test -tags daygo_desktop,server ./internal/app -run
'TestResidentTray|TestPlatformWindowChrome|TestResident' -count=1` 通过；
`CGO_ENABLED=0 go test ./internal/app` 通过（缓存）。菜单夹具验证语言变更保留
恢复入口且移除旧文案；`check-docs.py` 与 `git diff --check` 通过。未运行全量 gate，
未完成真实托盘关窗重开、语言切换与退出验收，不将 server 测试记为原生交互通过。
