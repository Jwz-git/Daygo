# recording — 常驻录制

## 用户结果与范围

用户授权后可开启、关闭或定时暂停记录；关窗后继续离散截图，状态栏可查看状态并重开窗口。
屏蔽应用既从截图排除，前台命中时又生成脱敏占位帧；睡眠、锁屏、屏保、退出的分段安全收尾。
包含间隔 / 分辨率、屏蔽名单与原生应用选择器、自启和 Dock 设置；Windows 可从设置页把全部历史录制
迁移到空目录（见[Windows 录制目录迁移](../decisions/recording-directory-windows.md)），macOS 目录固定。
负责 U6/8/10、F-C1–9、F-S5/8、F-L1–3；不包含 AI 分析、时间线页面或 Windows 发布承诺。

公共依据：[04 §4.1](../04-data-flow.md#41-捕获流水线)、
[05 §5.7](../05-interface-contract.md#57-b4platform-端口契约)、
[06](../06-native-integration.md)、[屏幕截屏决策](../decisions/recording-screen-capture.md)、
[Windows 截图实现与限制](../decisions/recording-screen-capture-windows.md)、
[Linux 截图决策](../decisions/recording-screen-capture-linux.md)、
[HEVC 分段](../decisions/recording-frame-segments-hevc.md)、
[开机自启方案](../decisions/recording-launch-at-login.md)、
[空闲采样](../decisions/recording-idle-sampling.md)、
[生命周期退出模型](../decisions/lifecycle-quit-model.md)、
[07 §7.2](../07-privacy-security.md#72-捕获侧的两层保护)。
实机矩阵：[08 §8.6.2 MC](../08-testing-strategy.md#862-mc真实-macos-捕获矩阵)、
[§8.6.3 WC](../08-testing-strategy.md#863-wc真实-windows-捕获矩阵)。

## 当前状态与证据

实现进度：**部分实现**。除注明外，下表能力均在 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界) 的用户确认范围内
（无逐项记录）；第三列只写自动化证据的边界与仍未验证的部分。

| 能力 | 当前实现 | 证据边界与未验证 |
|---|---|---|
| macOS 捕获与分段 | ScreenCaptureKit 离散单帧截主显示器；`SegmentWriter` 经 VideoToolbox / `AVAssetWriter` 直接追加 HEVC（质量 0.55、关键帧间隔 30，600 帧 / 600 秒或分辨率变化时滚动）；分段入口命中前台屏蔽应用时写脱敏占位帧；收尾等待上限 10 秒 | 匿名原生内存门禁见下方验证记录；未注入编码器卡死 / 收尾超时。入口通过后[复查命中](../decisions/recording-screen-capture.md#62-隐私双保护)可能缺占位帧，待真机验证 |
| macOS 读取 | `SegmentReader` 用 `AVAssetReader` 按 `(segment_path, frame_index)` 随机访问，缓存至多四组资源与视频轨道，每帧单建 reader，支持 `maxPixelSize` 缩略图；兼容 legacy JPEG 直读；AVAsset 载入在缓存锁外 | 锁外载入只有匿名合成媒体夹具 |
| Windows 捕获与分段 | DXGI / WGC；Media Foundation HEVC → H.264 → 单帧 JPEG 降级，按系统能力允许硬编，建流或首帧被拒时先重试同格式默认配置；非空屏蔽名单在 build 26100+ 用 WGC `SetWindowExclusionList` 排除屏蔽窗口，更旧系统或缺少 helper 返回 `privacy_unsupported`；不合成鼠标指针 | 硬编选择与回读见下方验证记录；BGRA 复用只有替身夹具，真实桌面旋转与延迟未验证 |
| Windows 关窗回收 | 自绘关闭按钮与 Alt+F4 走同一隐藏流程；满 120 秒后，若通知区图标可用且页面确认可恢复，则关闭 WebView2，托盘打开时按内存快照重建。可恢复页面含时间线 / 日报 / 周报与空闲设置分区；提前重开取消回收，编辑中或录制目录迁移中保留窗口 | 真实桌面实测仅覆盖时间线页（见下）；设置分区回收只有 Go / 前端夹具与 macOS 宿主短测，未在 Windows 宿主运行 |
| Windows 系统能力 | 睡眠 / 唤醒 / 锁屏 / 解锁 / 屏保、`WM_DISPLAYCHANGE`、通知区；隐私应用从 App Paths 与 Uninstall 注册表枚举，图标缓存上限 256 条 / 8 MiB；`LockFileEx` 实例锁；`SetActivationPolicy` 为幂等等价语义 | 图标缓存上限仅匿名 C++ 夹具，真实提取耗时未测 |
| Linux 捕获（GNOME 46 试点） | GNOME 扩展按需返回主屏 PNG；FFmpeg 按 VAAPI HEVC → VAAPI H.264 → libx264 探测，缺依赖 / 无可用编码器 / 奇数尺寸回退 JPEG；运行中失败保留错误，需重建适配器；滚动条件同 macOS；命中屏蔽名单写脱敏帧，其余隐私拒绝策略不变。见 [Linux 编码决策](../decisions/recording-linux-segment-codec.md) | 匿名 Go 夹具与真实 FFmpeg 6.1.1 / libx264 往返、滚动、脱敏、取消回收、SQLite 闭环及 race 检查通过；VAAPI、长时 CPU / 总 RSS 与真实压缩率无测量值，补验项见 [验证矩阵](../08-testing-strategy.md#linux-分段优化验证) |
| 显式性能诊断 | 设置 `DAYGO_PERF_OUTPUT` 才启用本地 JSONL（独占创建 / 0600 / 16 MiB 上限），记录捕获各阶段耗时与进程级分配 / 堆 / GC 计数；不含像素、标题、媒体路径或错误原文，不开放网络或 pprof 端点；写入失败不影响录制 | 匿名计时与捕获回环夹具；真实桌面观测扰动与阶段耗时未验证。累计分配属于整个进程，不能归因于单个阶段，也不含 FFmpeg 子进程 |
| Linux 应用列表 | `linux.ApplicationInspector` 按 XDG 数据目录读取 desktop entry（用户目录优先），ID 带 `.desktop` 后缀；过滤 `Hidden` / `NoDisplay` / `OnlyShowIn` / `NotShowIn` / 缺失的 `TryExec`，名称本地化，从不执行 `Exec`；手动选择只接受已注册的 `.desktop`；图标由 UI 回退 | 匿名目录夹具；真实 Wails 页面、手动选择对话框与隐私配置重启读回未验证 |
| Linux 关窗恢复 | 关窗隐藏窗口、录制继续；Wails SystemTray 提供图标、「打开 Daygo」与退出，见 [Linux 决策 §8](../decisions/recording-screen-capture-linux.md#8-决策linux-关窗恢复入口wails-systemtray)。GNOME 需 AppIndicator 扩展，否则关窗后无恢复入口 | 菜单夹具 `TestResidentTrayLocaleUpdateKeepsRecoveryItems` 需 `daygo_desktop,server` 标签，不在 `gate.sh` 内，曾在 macOS 通过。真实托盘重开、语言切换与退出收尾有用户确认，无逐项记录 |
| 捕获服务不可用 | 平台权限查询失败（如 Linux 扩展未启用）时，`GetRecordingState` 仍返回状态与所有权，`permission=unknown` 并附脱敏 `reason`；前端显示「服务不可用」、说明与「重新检查」并拒绝开始 / 恢复；与缺帧告警同时出现时以服务不可用为准 | Go 绑定及前端 store / SSR 夹具覆盖告警优先级，真实 Wails 呈现未验证 |
| recorder 状态机 | `idle → starting → capturing`，`paused` 可自动恢复；唤醒 5 秒、解锁 0.5 秒恢复。单图先写 pending，分段接口成功返回帧引用后登记并幂等提交，入库有独立 10 秒预算；Windows 保留与停止请求重叠的成功追加结果。macOS 的[取消处理](../05-interface-contract.md#573-截图文件交付与恢复)不同，仍待真机验证。连续失败保持 `capturing` 并按间隔重试，`reason` 只含稳定错误码 / 类别。收尾失败保留活跃路径并阻止自动恢复，手动恢复或再次开始会先重试收尾；滚动关闭的旧分段记账失败不影响捕获，稍后重试 | 停止后重试收尾与滚动记账重试**未经用户确认**，只有匿名 Go 夹具，未做真实数据库或磁盘故障注入；长时间磁盘阻塞与 WC-8 未验证 |
| 空闲采样（AUD-01） | macOS 每帧截图前经 `InputIdleReporter` 取距上次硬件输入的时长写入 `idle_seconds_at_capture`；显示器被其他应用保持唤醒、读取失败或平台不支持时写 NULL。判定见 [04 §4.4](../04-data-flow.md#44-空闲判定)，取舍见 [决策](../decisions/recording-idle-sampling.md) | **未经用户确认**：Go 夹具与 macOS 匿名原生 smoke；真实离席 12 分钟以上、真实播放器与会议软件未验证 |
| 缺帧看门狗（AUD-02） | `capturing` 中距上次帧提交超过间隔 5 倍时发一次 `recording:warning`，帧提交或离开该状态时清除；状态栏、macOS 面板、侧栏录制控件与时间线今日视图展示告警，可跳转诊断 | 匿名阻塞 Capture / 虚拟时钟、Go 绑定与前端 store 夹具；真实故障注入、连续一天的睡眠 / 锁屏 / 暂停 / 占位回归及真实 WebView 呈现有用户确认，无逐项记录 |
| 启动与恢复 | 持写入锁及捕获锁、目录可用时在分析前执行[对账](../04-data-flow.md#416-崩溃恢复)。自动开始录制还需授权和路由主 Provider。手动停止不跨重启保存（AUD-04，用户决定） | 缺 `moov` 有夹具。`blocked` 登记后提交前中断的恢复待验证 |
| macOS 宿主 | 红叉隐藏窗口与 Dock 运行标记、捕获继续；Dock「退出」、Cmd+Q、状态栏退出走同一收尾后终止；普通退出遇收尾失败默认保留应用，关机 / 注销独立放行；状态栏不可用时保留 Dock 恢复入口；登录启动推迟首次建窗。红叉隐藏 120 秒后，页面确认可恢复时拆除 `WKWebView` 并清空缩略图与 favicon 缓存，不可回收时上报封闭原因供诊断显示 | 匿名宿主回归与测量见下；正式安装身份下的真实鼠标关窗、旧 WebContent 退出与持续捕获未验证 |
| macOS 状态栏 | 状态首行与五类图标，只读 / 不可用时禁用操作；左键打开 SwiftUI `NSPanel`（录制状态、四档暂停、今日目标或已记录时长、最多三条可勾选计划），右键 / Ctrl+左键打开原生菜单；面板按 4 点逻辑日取数，关闭期间不查 SQLite，计划写入核对逻辑日、原状态与写入所有权 | race 定向测试、匿名原生 smoke 与 Wails 夹具；外部点击收起、完整退出收尾、浅深色与已安装版本重启读回未验证 |
| 原生文案 | 状态栏与面板文案、其余原生界面（应用选择器、应用菜单、更新窗口与拒绝说明、日记 / 计划 / 分心通知）分两条通道下发九语言文案，字段见 [05 §5.5.1](../05-interface-contract.md#551-绑定方法目录) | — |
| 测试专用绑定 | `production` 且无 `daygo_test_tools` 时 `CaptureTest`、`OpenCaptureTestFolder`、`ClearHistoryData` 返回 `permission_denied`，`PollSystemEvents` 返回空列表；`VITE_DAYGO_TEST_TOOLS=1` 构建保留测试页 | 三种构建标签下 `internal/app` 测试通过；Windows 构建脚本断言未在 Windows 主机运行，未在已安装正式包上实测 |
| Windows 录制目录迁移 | 停写、分段收尾后复制到空目录，状态与有效目录持久化，重启续做复制或旧目录清理；recorder 以 `storage_migration` 停止并按原状态恢复 | 媒体根缓存只有 Go 夹具 |

**未实现**：Windows / Linux 空闲采样（写 NULL，AUD-01）；Linux System（nil：系统事件、通知、自启、
显示器枚举）、Linux 画面级应用排除、GNOME 46 以外的 Linux 捕获（X11、其它 GNOME 版本与桌面）；
darwin `System.Displays` / `FrontmostApplication` 返回 `ErrCapabilityUnavailable`（无业务消费者）。

**历史未解决报告**。旧版“红叉关窗 → Dock 软退出 → 重开 → 切到其他应用 → 在调度台选中窗口”曾出现窗口闪现后回到后台。
修正重复 Show 后用户仍能复现。现行 Dock 退出会终止进程，旧序列不能直接复用。隐藏、重开后切换空间的表现仍待真机复核。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| data: db-core / settings-store | 用 pending capture ID 和文件夹具验证提交、恢复与去重；状态机使用 repository fake | DB 门禁、连接层只读、捕获所有权验收 |
| preferences: settings-access / ui-bridge | 固定录制配置快照、绑定 DTO 和状态事件夹具 | 配置落库、事件重拉；UI 扩张需 G-host |
| delivery: 身份与分发探针 | 有限宿主、截图、编解码实验 | G-native 与本能力原生决策 |
| data: 清理能力 | 接入完整分段元数据 | 真实长期录制前验证整段清理集成 |

输出 host、capture、media-read 三项能力，按 09 §9.3 分别验收。
Go 负责录制意愿、暂停、恢复延迟、监管和配置；internal/app 编排生命周期、绑定和事件；
平台层负责 System/Capture/Media 与各自 fake，不写 SQL；screenshots repository 在
internal/storage。recording 协调 System 公共端口，daily 自行交付通知实现。
隐私名单的设置、UI 和捕获行为均归本模块。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 宿主与 IT-14 | 真实截图后关窗，观察至少 10 分钟，再从状态栏重开并切激活策略 | 进程与离散捕获持续，窗口可重开 | 心跳正常但截图停止仍失败；记录匿名帧计数 / 时间、进程状态 |
| MC-1–8 / IT-5/8/9 | 未授权、撤权、双屏、旋转 / HDR、屏蔽应用前台与后台窗口 | 授权显式请求；两层保护、目标屏及尺寸正确，无持续录屏指示 | 泄漏、过期帧或指示不符阻塞真实捕获；实机矩阵保存脱敏结果 |
| IT-1–4/10/11/13 | 匿名帧、提交前后崩溃、pending 恢复、双实例 | 单写入 / 单捕获、幂等提交、无重复行 | 丢帧、重复、错误只读或孤儿文件无法恢复会阻塞接入 |
| IT-6/7 与 MC-9/10 | user idle / user pause / capturing 下触发睡眠、锁屏、退出 | 各事件分别建模；唤醒 5 秒、解锁 0.5 秒；系统不恢复 idle | 状态混淆、过期截图入库或 pending 文件失控失败 |
| MC-12 与 08 长期断言 | 真实 24 小时分间隔实验，后续累计稳定性窗口 | 资源有界、无未解释缺口 | 编译通过不能代替长时间证据 |

## 实现切片与集成

1. 空闲采样：macOS 先做真实离席、静态阅读与视频播放验收；Windows 先在真机确认显示器唤醒信号再接入（AUD-01）。
2. 缺帧看门狗：补写入方静默失败的检查与诊断计数（AUD-02）。
3. Linux：System 与其它桌面按 [Linux 截图决策](../decisions/recording-screen-capture-linux.md) 逐项推进。
4. 状态栏正式形态：补 [09 §9.8](../09-roadmap.md#98-待定设计清单) #5 决策记录。

## 验收、阻塞与回退

完成要求：用户闭环与 IT-1–14 中本模块路径、相关 MC 门禁通过，真实媒体产物可读、
可恢复，隐私双保护和状态栏可操作。fake 仅证明契约，不证明像素、身份、耗电。
G-host / G-native 失败限制原生接入与大规模 UI；核心状态机、fixture 和其他模块仍可推进。

待决：宿主 / 适配形态、系统事件、解码、状态栏正式形态与协议；负责人为 recording 工程，
身份协同 delivery，见 09 §9.8。
回退：停止新增 Capture 调用，清理未提交 staging 文件并保留数据库；撤销未启用的接入改动可
恢复外壳。禁止以清空数据目录代替恢复。修改共享原生 ABI 后须重建静态库 / DLL。

## 验证记录

下列记录区分测试条件与验收范围，原生实验只适用于所列环境。

- **原生内存门禁（macOS）**：`native/darwin/build.sh` 后运行
  `DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNative|^TestScaledDecode' -count=1 -v`。
  合成 1080p 分段解码峰值中位数要求 256 / 720 px 均低于原尺寸。`a89c6dd` 的隔离进程测得原尺寸 15.59、
  256 px 13.78、720 px 14.36 MiB。300→600 次解码 footprint 增量须 ≤5 MiB。
  8→16 段后残留 writer 须 ≤1、增量 ≤8 MiB。`eb40373` 修复前分别残留 8 / 16 个 writer，测得 298.3 / 600.0 MiB。
  修复后三次均无残留，增量 0.2–0.6 MiB。以上只衡量匿名测试进程。
- **macOS 宿主（IT-14）**。`c07a0cc` 为 Wails v2 对照版本，v3.1.0 测试使用基于该提交的迁移工作树。
  [原始记录](https://github.com/Jwz-git/Daygo/blob/bc616cf/docs/modules/recording.md)使用 macOS 26.0.1 arm64、
  Go 1.26.10、独立身份和匿名 SQLite，真实 ScreenCaptureKit 只取生成的测试窗口。
  - 首轮关窗 600 秒进程仍存活，却只有 37 帧，最大间隔 110 秒。调整跨空间可见性和捕获过滤后连续捕获通过。
    两轮重开仅恢复激活策略，窗口仍不可见。单独追加 Show 仍复现，显式 Focus 后重测。
  - 完整 Vue 宿主关窗 600 秒提交 60 帧，最大间隔 10 秒。状态栏重开后同一进程恢复 regular 且窗口可见，
    从状态栏退出后分段收尾、清理 socket 并终止，退出准备与清理各一次。
  - Dock 标记、Cmd+H、Dock 退出及 Cmd+Q 另做短测。注入收尾失败时默认保留进程，明确继续退出后仅清理一次。
- **窗口回收（macOS）**。隔离宿主每 5 秒写合成 1080p 帧。时间线页隐藏约 10 分钟 212.4 MiB、回收后 71.6 MiB，
  重开就绪 P95 257 ms。空闲设置页关窗后第 100–119 秒 206.1 MiB、第 129–139 秒 123.9 MiB。
  周报页第 190–209 秒在焦点修复前后为 155.8 → 70.1 MiB。`bash native/darwin/system-smoke.sh` 覆盖回收前解除键盘焦点。
- **状态栏面板**：`CGO_ENABLED=1 go test -race -count=1 ./internal/app -run TestStatusPanel` 与 `native/darwin/system-smoke.sh`
  覆盖 4 点换日、取消与过期写入、串行刷新、面板对齐与勾选回调。
- **Linux**：`internal/platform/linux` 的 Go 测试只能在 Linux 主机运行；协作者 Ubuntu 24.04 amd64 的试点记录见
  `f376572` 版本的本执行册，分段编码证据见上表与 [编码决策](../decisions/recording-linux-segment-codec.md)。
- **Windows**：硬编回退夹具与合成帧回读对照见 [分段编解码决策](../decisions/recording-windows-segment-codec.md#7-验证状态)。
  关窗回收：隔离 Wails 宿主 120 秒后 WebView2 子进程 6 → 0、私有工作集约 155 → 52 MiB；真实主屏两轮（1080p / 10 秒）
  回收前均值 168.9 / 161.5、回收后 67.4 / 64.2 MiB。停止时提交在途帧后库与原生回读均为 22 帧、索引连续。
