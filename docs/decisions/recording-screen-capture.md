# recording 屏幕截屏：单次调用契约、原生 ABI 与 macOS 实现

> **状态：已决定并实现。** 捕获是 Go 驱动的离散单次截图，不使用持续录屏流。macOS 用
> ScreenCaptureKit `SCScreenshotManager.captureImage`（本文 §6）；Windows 见
> [Windows 截图实现与限制](recording-screen-capture-windows.md)；Linux 的 GNOME 46 试点见
> [Linux 决策](recording-screen-capture-linux.md)。
>
> C ABI 的布局、常量与导出符号以 [`native/include/daygo_capture.h`](../../native/include/daygo_capture.h)
> 为准；Go 端口与请求校验以 [`internal/platform`](../../internal/platform) 为准，语义见
> [05 §5.7](../05-interface-contract.md#57-b4platform-端口契约)。验收范围与证据边界见
> [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

## 1. 决定

Daygo 的原生截屏层是一个**无会话、调用方驱动的单次函数**：

```text
Go recorder
  └─ platform.Capture.Capture(ctx, request)
       └─ 平台适配层（cgo / DLL / GNOME 扩展桥）
            ├─ 检查本次隐私条件
            ├─ 调用一次系统截屏 API
            └─ 交付一帧：追加到活跃分段，或原子发布一张 JPEG
```

原生层不持续运行，不拥有定时器，不保存 recorder 状态，也不产生异步事件。每次调用最多交付
一帧；返回后不再持有调用方内存。

| 项 | 决定 | 原因 |
|---|---|---|
| 调度 | Go 拥有 timer / worker | 间隔、暂停、恢复和重试是产品逻辑 |
| Go 端口 | `Capture(ctx, request) (result, error)` | 与“一次调用、一帧”一致 |
| 截图目标 | 每次调用时的系统主显示器 | 没有显示器枚举、选择、光标跟随或跨屏状态 |
| 原生 ABI | macOS / Windows 截图使用同步 C 函数，Go 控制定时与生命周期 | 截图原语不维护持续采集会话，编码器可跨调用持有活跃段 |
| 像素交接 | macOS / Windows 原生层直接写文件。Linux 的 GNOME 扩展经 D-Bus 返回 PNG，Go 适配器负责缩放与写段 | 隔离平台细节，业务层只接收引用与元数据 |
| 交付：分段模式 | 生产 recorder 在 Capture 实现 `SegmentCloser` 时使用：追加到活跃分段，按 `(segment_rel_path, frame_index)` 寻址；编码器由平台按能力选择 | 见 [HEVC 帧段](recording-frame-segments-hevc.md)、[Windows](recording-windows-segment-codec.md) / [Linux](recording-linux-segment-codec.md) 编码决策 |
| 交付：单图模式 | `CaptureTest` 与不支持分段的实现：原子发布一张 JPEG，质量由请求给出 | 保留为联调与回退路径 |
| 崩溃恢复 | Go 的 pending 记录与分段 / staging 对账 | 可靠性归 SQLite 唯一写入方，原生层不复制日志 |
| macOS | Swift + `SCScreenshotManager.captureImage`，最低 macOS 14 | 真正的一次性截图，不启动持续 `SCStream` |
| Windows | DXGI Desktop Duplication / WGC；屏蔽名单需 build 26100+ 的 WGC 窗口排除 | 见 Windows 决策 |
| Linux | GNOME 46 配套扩展的有界 PNG 桥 | 见 Linux 决策 |

## 2. 职责边界

### 2.1 原生截屏层的职责

一次 `Capture` 调用只做这些工作：

1. 校验本次请求和 ABI 版本；
2. 在每次调用中解析当前系统主显示器；
3. 屏蔽名单非空时，在真正截图前检查前台应用是否命中；
4. 命中时不调用系统截图 API 并返回 `blocked`：单图模式不创建文件，分段模式追加脱敏占位帧；
5. 未命中时把屏蔽应用排除规则应用到本次系统截图；
6. 调用一次系统截图 API，按目标高度等比缩放；
7. 单图模式编码 JPEG 并排他发布到请求路径；分段模式追加到活跃分段；
8. 返回采集时间、尺寸、文件大小（分段模式另返回相对段路径与帧号）；
9. 在返回前释放本次调用创建的系统对象和临时内存。

屏蔽 ID 必须由 Go 在每次调用中完整传入；原生层不得读设置。分段模式下的编码、轮换与收尾
属于平台分段写入器，由 recorder 经 `SegmentCloser` 协调（[05 §5.7.3](../05-interface-contract.md#573-截图文件交付与恢复)）。

### 2.2 不属于原生截屏层

以下职责全部在 Go、storage、Media 或 System 层：

- 捕获间隔、ticker 和 `idle` / `starting` / `capturing` / `paused` 状态机；
- 用户开关、定时暂停、自动恢复，以及唤醒 5 秒、解锁 0.5 秒等恢复策略；
- 睡眠、唤醒、锁屏、屏保、窗口关闭、退出与关机编排；
- 查询 / 申请屏幕录制权限、打开系统设置；
- 捕获所有者锁和只读实例判断；
- 输出路径分配、pending 记录、幂等入库和启动对账；
- 并发限制、重试、退避、熔断、空闲采样、批处理、LLM 调用和时间线生成；
- 帧索引、Media 解码、磁盘配额和清理。

因此 ABI 不包含 `create/start/stop/poll/ack/destroy`，不包含事件、channel、序号、权限接口或
recorder phase。

### 2.3 隐私失败关闭

隐私前台兜底与画面排除是每次截图的前置条件，不是长期业务状态。平台不能完整保证本次屏蔽要求时
返回 `privacy_unsupported`：不得降级为只检查前台、不得忽略屏蔽名单，也不得用不支持排除的
API 生成可能泄漏的图片。Go 侧的前台观察只能用于 UI 和调度，不能替代原生层的调用时检查，
否则应用在两次检查之间切换会产生隐私竞态。

## 3. Go 端口与调用语义

端口签名与请求 / 结果结构体见 `internal/platform`。每次调用前，上层准备一份完整、不可变的
请求快照：

- 单图模式：`OutputPath` 是 Go recorder 分配的绝对 `.jpg` / `.jpeg` 路径，父目录已存在、目标尚不存在；
  分段模式：`SegmentDirectory` 是绝对录制根目录。平台层不拼接业务目录；
- `ImageFormat` 只允许 `CaptureImageJPEG`；原生层不根据路径后缀猜格式；
- `BlockedApplicationIDs` 是本次所需的完整不透明 ID 集合（macOS 为 bundle identifier）；
- 请求边界由 `CaptureRequest.Validate()` 在进入原生前校验，原生入口再校验一次：路径 ≤ 32768 字节，
  目标高度 1–16384，JPEG 质量 1–100，屏蔽 ID ≤ 4096 项、每项 ≤ 4096 字节且总长 ≤ 1 MiB，
  `timeout_ms` 1–60000。`Validate()` 不创建目录、不分配路径、不写 pending。

| `Outcome` | error | 单图模式 | 分段模式 | 上层动作 |
|---|---:|---|---|---|
| `written` | `nil` | 完整 JPEG 已在 `OutputPath` | 返回 `SegmentPath` / `FrameIndex` | 校验元数据，幂等入库 |
| `blocked` | `nil` | 无文件 | 应追加脱敏占位帧，macOS 复查命中有例外（§6.2） | 记录脱敏诊断；不计为原生失败，不绕过屏蔽重试 |

### 3.1 调用不变量

1. 同一个调用只对应一个请求；`written` 的单图结果就是请求路径，且是完整、可解码的 JPEG；
2. 单图模式返回 `blocked` 时，适配器不创建文件。旧 recorder 随后自行写入占位图；
3. 出错时尽力清理本次未完成的文件，不破坏原有文件；
4. 原生层不覆盖已有目标，路径已存在映射为 `io`；
5. 原生层只在调用期间借用输入，返回后不保留 Go 指针；
6. 同一个 recorder 最多一个在途调用，单次截图不维护持续捕获会话；
7. 旧单图返回时若 recorder 已暂停则移除结果并放弃意图。分段已返回的帧引用继续入库；
8. 图片内容、窗口标题、应用标题、路径和屏蔽 ID 不得进入错误、日志或指标；
9. 分段路径使用适配器返回的 `CapturedAt`，旧单图登记使用调用前的 recorder 时间。

分段模式的追加、入库预算与收尾语义见 [05 §5.7.3](../05-interface-contract.md#573-截图文件交付与恢复)。

### 3.2 context 与超时

C ABI 是同步调用，不能持有 Go `context.Context`。Go wrapper 按以下规则适配：

1. 调用前 `ctx` 已取消则直接返回 `ctx.Err()`，不进入原生；
2. 有 deadline 时传剩余毫秒作 `timeout_ms`，无 deadline 默认 10 秒，原生最长接受 60 秒；
3. 超时时原生层原子撤销本次发布权限、取消平台任务，只删除确由本次调用发布的文件；已提交给系统的
   异步回调可能短暂排空，但只持有复制后的值，不能在 ABI 返回后发布文件或写调用方输出指针；
4. 进入 cgo 后显式取消不能中断同步调用。单图按取消路径清理，分段追加后的取消处理有平台差异，
   见 [05 §5.7.3](../05-interface-contract.md#573-截图文件交付与恢复)；
5. recorder 不把 cgo 调用放进失去所有者的 goroutine。

### 3.3 错误分类

`CaptureError.Code` 是业务可分支的稳定分类，`NativeCode` 与 C 侧 `native_domain` / `native_code`
只用于本地数值诊断，不携带动态字符串。所有错误都不产生最终文件。

| Code | C 返回码 | 含义 | 上层处理 |
|---|---|---|---|
| `invalid_argument` | `DG_CAPTURE_E_INVALID_ARGUMENT` | 字段、UTF-8、长度、范围或路径不合法 | 编程 / 配置错误，不重试同一请求 |
| `abi_mismatch` | `DG_CAPTURE_E_ABI_MISMATCH` | ABI major 不同或结构太小 | 禁用捕获，修复构建产物 |
| `unsupported` | `DG_CAPTURE_E_UNSUPPORTED` | 格式、flag 或平台能力不支持；macOS `!cgo` 构建也返回此值 | 禁用该能力 |
| `permission_denied` | `DG_CAPTURE_E_PERMISSION_DENIED` | 无屏幕录制授权或运行中被撤权 | 更新状态、提示授权，不循环请求 |
| `no_display` | `DG_CAPTURE_E_NO_DISPLAY` | 调用时没有系统主显示器 | 等显示器事件或有界退避 |
| `timeout` | `DG_CAPTURE_E_TIMEOUT` | 超过本次 `timeout_ms` | 丢弃本次结果，按 recorder 策略退避 |
| `io` | `DG_CAPTURE_E_IO` | 临时文件、编码、追加或发布失败；目标已存在 | 检查磁盘 / 路径后有界重试 |
| `privacy_unsupported` | `DG_CAPTURE_E_PRIVACY_UNSUPPORTED` | 不能可靠执行本次隐私前置条件 | 失败关闭（§2.3） |
| `native` | `DG_CAPTURE_E_INTERNAL` | 已截获的未知原生故障 | 记录稳定 code 与数值，有界退避 |

成功与 `blocked` 对应 `DG_CAPTURE_OK` / `DG_CAPTURE_BLOCKED`，此时诊断字段为 0；返回非成功码时
`out_result` 除 `struct_size` 外保持为 0。

## 4. 单图模式的文件交接与恢复

### 4.1 排他发布

1. Go 创建父目录；原生层不递归建目录，也不选择业务目录或扫描已有文件；
2. 在目标同目录创建唯一的 `.partial` 临时文件，权限为当前用户独占（POSIX `0600`），保证发布不跨文件系统；
3. 编码完成后排他发布，目标已存在时失败而不覆盖：macOS 用 `link(temp, output)` 再 `unlink(temp)`，
   删除临时目录项失败时同时删除最终链接并返回 `io`；Windows 用不带替换标志的 `MoveFileExW`；
4. `written` 只在发布完成后返回，`FileSize` 是最终文件的实际字节数；
5. 每次截图强制 `fsync` 不属于 ABI，由 storage 的耐久策略决定。

### 4.2 Go 侧事务边界与恢复

旧单图路径见 [`captureLegacy`](../../internal/recorder/recorder.go)。捕获所有者先分配 staging 路径，
在数据库登记 `pending` 后调用 Capture，文件写入和 SQLite 提交分开执行。

- `written` 时读取最终文件大小并提交。若返回时已暂停，则删除结果并放弃意图。
- `blocked` 时由 recorder 写占位 JPEG，再调用 `MarkBlocked` 和 `Commit`。旧路径 Begin 传入
  `redacted=false`，`MarkBlocked` 只改状态。占位图和数据库脱敏标记的一致性须单独验证。
- 捕获报错时尝试 `Abandon`。成功提交后，意图转为 `committed`，截图按路径与帧号去重。

启动对账只从已登记的 `pending` 意图补交非空最终文件，不把 `.partial` 当成结果，也不推测未知文件的采集时间。
`blocked` 中断窗口、分段追加后的登记顺序及清理保护见 [04 §4.1.6](../04-data-flow.md#416-崩溃恢复)。

## 5. C ABI

头文件是布局、常量和导出符号的唯一来源，当前 ABI 为 1.0。`dg_capture_abi_version` 报告链接库的
版本；`dg_capture_once` 截取并发布一张 JPEG；`dg_frame_append`、`dg_frame_decode` / `dg_frame_free`、
`dg_segment_probe` 与 `dg_segment_close_active` 承载分段追加、解码、探测与收尾（见
[HEVC 帧段决策](recording-frame-segments-hevc.md)）。规则：

1. 只支持 64 位目标；头文件用 `_Static_assert` / `static_assert` 固定布局；
2. Windows 导出显式使用 `__cdecl`，其它平台使用默认 C calling convention；
3. major 不同立即失败；同 major 新增字段只能追加到结构尾部并提升 minor；
4. 跨 ABI 字段固定为 `uint32_t`、`int32_t`、`int64_t` 等定宽类型，不直接用 enum 作字段类型；
5. 所有输入指针只借用到函数返回；原生层不保留 Go 指针，不回调 Go，不返回原生对象或所有权不明的
   字符串，像素缓冲只经 `dg_frame_decode` / `dg_frame_free` 成对交还；
6. 所有 Swift error、Objective-C exception、C++ exception 和 HRESULT 必须在 C 边界内截获；
7. 截图入口可从非 UI 线程调用并允许阻塞，Go 不得在 Wails 主线程直接调用；
8. 实现可以为平台 API 串行化短暂临界区，但不得把 recorder 配置、状态或上一次请求作为行为依据；
9. 修改共享 ABI 时同步 Go / Swift / C++ 两侧并重建静态库与 DLL。

## 6. macOS 实现

### 6.1 系统 API 与主显示器

基线为 macOS 14 的 `SCScreenshotManager.captureImage`，返回一张 `CGImage`。不用 `SCStream`，因为它是
持续捕获会话，会引入本设计排除的 start / stop / 首帧状态。单图模式用 ImageIO 在 Swift 内编码 JPEG；
分段模式交给 Swift `SegmentWriter`。

主显示器取调用时 `CGMainDisplayID()` 对应的 `SCShareableContent.displays` 项，通常是承载菜单栏的
显示器，不随鼠标位置改变；用户更改主显示器后下一次调用自然使用新显示器，不缓存显示器 ID。
输出宽度为 `round(displayWidth × targetHeight / displayHeight)`，最小为 1；结果尺寸取实际 `CGImage`
尺寸而非预估值。

### 6.2 隐私双保护

屏蔽名单为空时不查询前台应用。名单非空时，单图和分段共用的截图函数执行以下检查。

1. 截图内容枚举前检查一次最前方可见应用；
2. `SCShareableContent` 返回后、创建 filter 前再检查一次；
3. 任一次命中都返回 `blocked`，不调用截图 API；
4. 未命中时把名单对应的 `SCRunningApplication` 放进 `SCContentFilter(excludingApplications:)`。

[前台识别](../../native/darwin/Sources/Screenshot.swift)按 WindowServer 顺序遍历可见的普通窗口（layer 0），
用第一个能解析出非空 `bundleIdentifier` 的应用与名单比较，身份规则见[应用身份解析](recording-application-picker.md)。
一个窗口缺 PID 或标识时会继续向后查找，全部找不到才返回 `privacy_unsupported`。
因此真机验证应包含最前窗口标识不可用、快速切换前台、后台窗口、多空间、多屏与系统窗口。
最后一次检查后仍有切换前台的竞态。

**分段路径的占位帧缺口。** [`dg_frame_append`](../../native/darwin/Sources/CaptureABI.swift) 在进入上述函数前还检查一次前台。
此时命中会直接追加占位帧。若此时未命中，进入截图函数后才命中，Swift 经 `writeFailure(.blocked)` 返回
`DG_CAPTURE_BLOCKED`，没有追加帧或填充结果。[Go 桥](../../internal/platform/darwin/bridge_darwin.go)仍按 `CaptureBlocked`
返回，空路径和零尺寸会被 [`CaptureRepo.Begin`](../../internal/storage/captures.go) 拒绝。该路径不会采集被屏蔽画面，
但不能满足每次命中都有占位帧的要求。以上为代码核对，尚无真机复现记录。复核 MC-8 时应在进入分段调用后切换前台，
逐次比对返回码、段内帧号和数据库中的 `redacted` 标记。

### 6.3 权限与身份

权限查询和申请属于 `platform.System`。截图入口用 `CGPreflightScreenCaptureAccess` 做运行期预检，不主动
弹授权框；运行期被撤权返回 `permission_denied`。静态库链接进 Wails 主可执行文件，沿用
`io.github.jwz-git.Daygo` 的应用身份，不产生第二个需要授权的 helper；开发、Release 与升级签名
的 TCC 身份须分别验证。

### 6.4 构建与装配

`native/darwin/build.sh` 分别编译 arm64 与 x86_64，再用 `lipo` 生成
`build/native/darwin/universal/libdaygo_capture.a`，由 `scripts/build-desktop.sh` 自动调用。
`internal/platform/darwin/bridge_darwin.go` 是 include 头文件并链接静态库与系统框架的 cgo 入口；
`unavailable_darwin.go` 只服务 `darwin && !cgo`，返回 `unsupported`，使
`CGO_ENABLED=0 go build ./...` 与 Linux 交叉构建不依赖 macOS 框架。生产调用方向保持
`Vue → internal/app 绑定 → Go recorder → platform.Capture`，Vue 与正式绑定不直接调用原生包。

## 7. 调试与 smoke

阶段日志默认关闭，显式设置 `DAYGO_CAPTURE_DEBUG=1` 后只向 stderr 输出不含路径、窗口标题、应用
标识或图像内容的阶段名、单调时钟和图片尺寸 / 字节数，例如 `abi.enter`、
`permission.preflight.granted`、`content.query.completed`、`display.resolved.<w>x<h>`、
`screenshot.capture.completed.<w>x<h>`、`jpeg.write.completed.<bytes>`、`abi.success`。停在
`abi.timeout` 表示同步 ABI 未在超时内拿到任务结果。

本地 smoke 放在忽略目录中：先运行 `native/darwin/build.sh`，再用 `go run -a` 强制重新链接刚构建的
静态库，否则 Go 缓存可能继续使用旧 archive。屏蔽验证可把当前前台应用的 bundle identifier 放进
屏蔽名单，预期得到 `blocked` 且没有输出文件；须记录实际前台应用、系统版本和结果，普通截图成功
不能代替隐私验收。

## 8. 验证门禁与回退

- **C ABI**：C11 与 C++20 都能 include 头文件，布局断言全部通过；Swift / C++ 实现与 Go bridge 都
  include 同一头文件；ABI major 不匹配、过小结构、未知 flag、非法 UTF-8、超长数组全部明确失败；
  输入在返回后不被访问；导出表与头文件声明一致。
- **单次调用契约**：fake 与真实适配层运行同一套契约套件，断言见
  [05 §5.7.4](../05-interface-contract.md#574-fake-实现与契约测试)；另需覆盖编码 / 发布失败后无残留、
  调用期间 generation 变化不入库、连续 10,000 次调用无内存 / 线程 / 句柄增长。
- **真实平台**：macOS 见 [08 §8.6.2 MC 矩阵](../08-testing-strategy.md#862-mc真实-macos-捕获矩阵)，
  Windows 见 §8.6.3 WC。关窗后存活、状态栏重开与 recorder 持续调度另由 G-host 验证。

上述门禁与 MC 矩阵、G-host、G-native 身份均经用户确认验收，均无逐项运行记录；证书与公证材料
未独立核验，范围见 09 §9.1.1。

不得重新引入 `Start/Stop/Events/Ack` 兼容别名或第二套捕获契约。回退方式：停止在 composition root
注入真实适配器，保留 Go recorder、fake 和权限 UI；不得回退到持续 `SCStream`、旧 CoreGraphics API、
覆盖式文件写入或隐私失败后继续截图。

## 9. 资料来源

- [Apple WWDC23: What’s new in ScreenCaptureKit](https://developer.apple.com/videos/play/wwdc2023/10136/)
- [Apple: SCScreenshotManager](https://developer.apple.com/documentation/screencapturekit/scscreenshotmanager)
- [Apple: SCContentFilter](https://developer.apple.com/documentation/screencapturekit/sccontentfilter)
- [Apple: CGPreflightScreenCaptureAccess](https://developer.apple.com/documentation/coregraphics/cgpreflightscreencaptureaccess%28%29)
- [Swift Evolution SE-0495](https://github.com/swiftlang/swift-evolution/blob/main/proposals/0495-cdecl.md)
- [Microsoft: Screen capture](https://learn.microsoft.com/en-us/windows/apps/develop/media-authoring-processing/screen-capture)
- [Microsoft: Desktop Duplication API](https://learn.microsoft.com/en-us/windows/win32/direct3ddxgi/desktop-dup-api)
- [Microsoft: SetWindowDisplayAffinity](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowdisplayaffinity)
