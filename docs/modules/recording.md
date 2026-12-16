# recording — 常驻录制

## 用户结果与范围

用户授权后可开启、关闭或定时暂停记录；关窗后继续离散截图，状态栏可查看状态并重开窗口。
屏蔽应用既从截图排除，前台命中时又生成脱敏占位帧；睡眠、锁屏、屏保、退出的分段安全收尾。
包含间隔 / 分辨率、屏蔽名单与原生应用选择器、自启和 Dock 设置；Windows 可从设置页把全部历史录制
迁移到空目录（见[Windows 录制目录迁移](../decisions/recording-directory-windows.md)），macOS 目录固定。
负责 U6/8/10、F-C1–9、F-S5/8、F-L1–3；不包含 AI 分析、时间线页面或 Windows 发布承诺。

公共依据：[04 §4.1](../04-data-flow.md#41-捕获流水线)、
[05 §5.7](../05-interface-contract.md#57-b4platform-端口契约)、
[06](../06-native-integration.md)、[截图 v2 实现与调用](../decisions/recording-screen-capture-v2.md)、
[Windows 截图实现与限制](../decisions/recording-screen-capture-windows.md)、
[Linux 截图决策](../decisions/recording-screen-capture-linux.md)、
[图片存储流水线](../decisions/recording-image-storage.md)、
[HEVC 分段](../decisions/recording-frame-segments-hevc.md)、
[开机自启方案](../decisions/recording-launch-at-login.md)、
[生命周期退出模型](../decisions/lifecycle-quit-model.md)、
[07 §7.2](../07-privacy-security.md#72-捕获侧的两层保护)。
实机矩阵：[08 §8.6.2 MC](../08-testing-strategy.md#862-mc真实-macos-捕获矩阵)、
[§8.6.3 WC](../08-testing-strategy.md#863-wc真实-windows-捕获矩阵)。

## 当前状态与证据

实现进度：**部分实现**。下表“验证”列中，“用户确认”指 10-13 及之前的用户确认验收
（无逐项记录，见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| macOS 捕获与分段 | ScreenCaptureKit 离散单帧截主显示器；`SegmentWriter` 经 VideoToolbox / `AVAssetWriter` 直接追加 HEVC（质量 0.55、关键帧间隔 30、600 帧 / 600 秒或分辨率变化时滚动）；屏蔽应用在前台时写脱敏占位帧；writer 创建 / 滚动 / 收尾在完整 autoreleasepool 内，收尾等待上限 10 秒 | 用户确认；匿名原生内存门禁见下方验证记录。未注入编码器卡死 / 收尾超时 |
| macOS 读取 | `SegmentReader` 用 `AVAssetReader` 按 `(segment_path, frame_index)` 随机访问，LRU 段缓存、`maxPixelSize` 缩略图，每次读取后 `cancelReading()`；保留 legacy JPEG 直读；AVAsset 载入在缓存锁外 | 用户确认；11-21 锁外载入只有匿名合成媒体夹具 |
| Windows 捕获与分段 | DXGI / WGC；Media Foundation HEVC → H.264 → 单帧 JPEG 降级，视频按系统能力允许硬编，建流或首帧拒绝时先重试同格式默认配置，Source Reader 按帧读取，单帧命中后停止读取；build 26100+ 用 WGC `SetWindowExclusionList` 排除屏蔽窗口，更旧系统返回 `privacy_unsupported`；无旋转 / 缩放时复用 BGRA；不合成鼠标指针 | 硬编选择与回读见下方 Windows 证据；11-21 BGRA 复用有替身夹具，真实桌面旋转与延迟未验证 |
| Windows 关窗回收 | 自绘关闭按钮与 Alt+F4 走同一隐藏流程；满 120 秒后，如通知区图标最近更新成功且页面确认可恢复，则关闭 WebView2。可恢复页面含时间线 / 日报 / 周报与空闲设置分区（规则同 macOS，录制目录选择与迁移进行中保留）。托盘打开时按内存快照重建；提前重开取消回收，编辑中保留窗口 | Windows x64 合成帧与隔离库真实桌面实测见下（仅时间线）；设置分区回收只有 Go / 前端夹具与 macOS 宿主短测，未在 Windows 宿主运行；真实安装身份、手动托盘重开及多设备长期使用未验收 |
| Windows 系统能力 | 睡眠 / 唤醒 / 锁屏 / 解锁 / 屏保、`WM_DISPLAYCHANGE`、通知区；隐私应用从 App Paths 与 Uninstall 注册表枚举，图标经 `IShellItemImageFactory` 取 96px，DLL 图标缓存上限 256 条 / 8 MiB；`LockFileEx` 实例锁；`SetActivationPolicy` 为幂等等价语义 | 用户确认；图标缓存上限仅匿名 C++ 夹具，真实提取耗时未测 |
| Linux 捕获（GNOME 46 试点） | GNOME 扩展按需返回主屏 PNG；Go 最近邻缩放，同尺寸 RGBA 借用原缓冲；探测阶段按 VAAPI HEVC → VAAPI H.264 → libx264 选择，缺依赖 / 无可用编码器 / 奇数尺寸回退 JPEG；运行中失败保留错误，需要重建适配器。追加时检查 600 帧 / 600 秒、尺寸或目录变化；关闭输入后等待进程退出预算 10 秒，不是收尾总耗时上限；`Media` 按帧解码并兼容旧 JPEG。隐私拒绝策略不变，命中屏蔽名单写脱敏帧；见 [Linux 编码决策](../decisions/recording-linux-segment-codec.md) | Linux amd64 匿名 Go 夹具及真实 FFmpeg 6.1.1 / libx264 往返、帧号像素对应、缩略图、滚动、脱敏、取消 / 超时回收、SQLite 闭环及 race 检查通过；`gate.sh` 退出 0（12 项 NSIS 夹具因缺 `makensis` 跳过，FFmpeg 夹具另行显式运行）；60 张相同 640×360 合成图由 JPEG 997,680 B 降至 MP4 98,569 B（非同画质、非真实桌面对照）；原点为零的 1080p RGBA 同尺寸缩放约 8.3 MB/op → 0 B/op，不代表总 RSS。VAAPI、真实 GNOME 长时录制、文字可读性、CPU / 总 RSS 与真实压缩率未验收；Linux System 仍为 nil；缺工具夹具覆盖不足、批量读取成本与进程生命周期补验见 [验证矩阵](../08-testing-strategy.md#linux-分段优化验证) |
| 显式性能诊断 | 启动时设置 `DAYGO_PERF_OUTPUT` 才启用本地 JSONL，文件独占创建 / 0600 / 16 MiB 上限；Linux 记录桥接、PNG 解码、缩放、数据库 Begin/Commit、落库帧与捕获尝试，JPEG 降级路径另有编码、Sync、发布阶段；FFmpeg 子进程的 CPU / RSS 不在 Go 堆统计内；附进程级分配 / 堆 / GC 计数，不含像素、标题、媒体路径或错误原文；默认关闭，不开放网络或 pprof 端点。容量耗尽 / 写入失败不改变录制结果，退出提示诊断不完整 | 匿名计时输出与捕获回环夹具；真实桌面观测扰动、阶段耗时和函数级分配热点未验证；累计分配属于整个进程，不能归因于单个阶段。独立 Monitor 可按时间窗口生成场景对照 |
| Linux 应用列表 | `linux.ApplicationInspector` 按 `XDG_DATA_HOME` → `XDG_DATA_DIRS`（默认 `~/.local/share`、`/usr/local/share:/usr/share`）读取 desktop entry，ID 为带 `.desktop` 后缀的 desktop-file ID（用户目录优先）；过滤 `Hidden` / `NoDisplay` / `OnlyShowIn` / `NotShowIn` / 缺失的 `TryExec`，名称按请求语言本地化，从不执行 `Exec`；作为可选 `ApplicationLister` 提供列表，不依赖 System；手动选择只接受已注册的 `.desktop`；图标为空，由 UI 回退 | 匿名目录夹具；真实 Wails 页面、手动选择对话框与隐私配置重启读回未验证 |
| Linux 关窗恢复 | 关窗隐藏窗口、录制继续；Wails SystemTray 提供图标、「打开 Daygo」与退出，文案沿用九语言状态栏资源，见 [Linux 决策 §8](../decisions/recording-screen-capture-linux.md#8-决策linux-关窗恢复入口wails-systemtray)。GNOME 需 AppIndicator 扩展，否则关窗后无恢复入口 | 菜单夹具 `TestResidentTrayLocaleUpdateKeepsRecoveryItems`（需 `daygo_desktop,server` 标签，不在 `gate.sh` 内）12-03 在 macOS 通过；真实托盘关窗重开、语言切换与退出收尾**未验收** |
| 捕获服务不可用 | 平台权限查询失败（如 Linux 扩展未启用）时，`GetRecordingState` 仍返回 recorder 状态与所有权，`permission=unknown` 并附脱敏 `reason`；前端录制控件显示「服务不可用」，点击弹出说明与「重新检查」，`capture_unsupported` 时附 GNOME 扩展启用提示；store 拒绝开始 / 恢复，重新查询成功后恢复。与缺帧告警同时出现时以服务不可用为准，缺帧告警暂不显示 | Go 绑定夹具与前端 store / SSR 组件夹具（含两者同时出现的优先级）；真实 Wails 呈现未验证 |
| recorder 状态机 | `idle → starting → capturing`，`paused` 可自动恢复。单图先写 pending，暂停时放弃在途单图。分段帧在追加成功后登记并幂等提交，入库有独立 10 秒预算。Windows 同步追加成功时保留与停止请求重叠的帧。连续失败保持 `capturing` 并按间隔重试，`GetRecordingState.reason` 只含稳定错误码 / 类别。系统暂停与在途追加串行收尾，收尾失败保留活跃路径、阻止自动恢复、手动 Resume 可重试。唤醒 5 秒、解锁 0.5 秒恢复 | 原状态机经用户确认。停止时入库有普通帧、脱敏帧与 SQLite 夹具，Windows 实测见下。未验证长时间磁盘阻塞或 WC-8 长时观察 |
| 缺帧看门狗（AUD-02） | 独立监控 `capturing`；以进入该状态或帧提交的较晚时间为起点，超过当前间隔 5 倍后发一次 `recording:warning`，`GetRecordingState.warning` 可读；帧提交或离开该状态清除，状态栏与 macOS 面板复用现有警告样式；WebView 订阅 `recording:warning` 并在带 `lastFrameAtTs` 的状态事件时重读清除，侧栏录制控件与时间线今日视图展示分钟级缺帧告警与「查看诊断」跳转 | 匿名阻塞 Capture / 虚拟时钟、Go 绑定 / 原生呈现入口与前端 store / 边界解析夹具；真实故障注入、连续一天的睡眠 / 锁屏 / 暂停 / 隐私占位回归与真实 Wails WebView 呈现未经用户确认 |
| 启动与恢复 | 启动时 `Captures().Reconcile` 先于分析流水线运行：提交已落盘 intent、丢弃缺文件或缺 moov 的残段；`maybeAutoStartRecording` 需捕获所有权、屏幕授权、路由主 Provider 三者齐备；手动停止不跨重启保存（AUD-04，用户决定保持） | 用户确认 |
| macOS 宿主 | 红叉隐藏窗口与 Dock 运行标记、捕获继续；Dock「退出」、Cmd+Q、状态栏退出走同一收尾后终止；普通退出遇收尾失败默认保留应用，关机 / 注销独立放行且不触发授权自重启；状态栏不可用时保留 Dock 恢复入口；激活策略以主线程读回值判断成功；登录启动推迟首次建窗，红叉隐藏 120 秒后按请求与前端可恢复状态回收窗口（包括可恢复的空闲设置分区，编辑中保留原窗口），确认可回收后清除 Wails 鼠标引用、解除窗口键盘焦点，再拆除 `WKWebView`（System ABI 1.9），请求关闭后清空 Go 缩略图与 favicon 成功缓存，旧请求不可回填内存（并发夹具验证）；页面暂不能回收时上报封闭原因供诊断显示（见 [preferences](preferences.md)）；隐藏期间健康帧不唤醒窗口 | 11-08 关窗 / 退出与 11-20 Wails v3.1.0 宿主有匿名真实宿主回归（见下）；时间线、设置页与焦点回收有匿名宿主测量（见下）。均**未经用户确认**；正式安装身份下的真实鼠标关窗、旧 WebContent 退出与持续捕获未验证 |
| macOS 状态栏 | 状态首行与五类图标（启动 / 录制 / 暂停 / 空闲 / 警告），只读 / 不可用禁用操作，相同快照不重建菜单；12-02 起左键打开 264 pt SwiftUI `NSPanel`（录制状态、四档暂停、今日目标或已记录时长、最多三条计划可勾选），右键 / Ctrl+左键打开原生菜单；面板按凌晨 4 点逻辑日取数，关闭期间不查 SQLite，打开 / 语言更新 / 勾选串行刷新，计划写入核对逻辑日、原状态与写入所有权 | 菜单部分用户确认。12-02 面板有 race 定向测试、匿名原生 smoke 与匿名 Wails 夹具，**未经用户确认**；实际宿主的外部点击收起、完整退出收尾、浅深色视觉与已安装版本重启读回未验证 |
| 原生文案 | `SetNativeUiLabels` 下发应用选择器标题 / 过滤器名、更新拒绝说明；菜单与状态栏文案九语言 | 用户确认 |
| 测试专用绑定 | `production` 且无 `daygo_test_tools` 时 `CaptureTest`、`OpenCaptureTestFolder`、`ClearHistoryData` 返回 `permission_denied`，`PollSystemEvents` 返回空列表；`VITE_DAYGO_TEST_TOOLS=1` 构建保留测试页 | 三种构建标签下 `internal/app` 测试通过；Windows 构建脚本断言未在 Windows 主机运行，未在已安装正式包上实测 |
| Windows 录制目录迁移 | 停写、分段收尾后复制到空目录，状态与有效目录持久化，重启续做复制或旧目录清理；recorder 以 `storage_migration` 停止并按原状态恢复，`GetRecordingState.stopCause` 仅在 `idle` 时提供；持写锁宿主按设置代次缓存已校验的媒体根 | 用户确认；11-21 媒体根缓存只有 Go 夹具 |

**未实现**：真实空闲采样（分段与 legacy 路径都写 NULL，AUD-01）；Linux System（nil：系统事件、通知、自启、
显示器枚举）、Linux 画面级应用排除、GNOME 46 以外的 Linux 捕获（X11、其它 GNOME 版本与桌面）；
darwin `System.Displays` / `FrontmostApplication` 返回 `ErrCapabilityUnavailable`（无业务消费者）。

**已知未解决问题**：2026-10-01 用户报告“红叉关窗 → Dock 软退出 → 重开 → 切到其他应用 →
在调度台选中窗口”时窗口闪现回后台。当时修正了策略恢复失败后重复 Show 的分支，但用户反馈
**并未修复**；根因与真实 Wails 操作序列仍待确认。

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

1. 空闲采样：先在 `System` 或 `Capture` 端口落定采样决策（09 §9.8），再按 AUD-01 的输入验证。
2. 缺帧看门狗：后端、原生状态栏与 WebView 告警呈现已接入，待实机故障注入与连续一天回归验收（AUD-02）。
3. Linux：GNOME 46 试点先做真实桌面 G-host 验收（关窗十分钟、托盘重开、锁屏 / 睡眠、多屏）；
   System 与其它桌面按 [Linux 截图决策](../decisions/recording-screen-capture-linux.md) 逐项推进。
4. 状态栏正式形态：补 09 §9.8 #5 决策记录，并对 12-02 面板做真实宿主回归。

## 验收、阻塞与回退

完成要求：用户闭环与 IT-1–14 中本模块路径、相关 MC 门禁通过，真实媒体产物可读、
可恢复，隐私双保护和状态栏可操作。fake 仅证明契约，不证明像素、身份、耗电。
G-host / G-native 失败限制原生接入与大规模 UI；核心状态机、fixture 和其他模块仍可推进。

待决：宿主 / 适配形态、系统事件、解码、状态栏正式形态与协议；负责人为 recording 工程，
身份协同 delivery，见 09 §9.8。
回退：停止新增 Capture 调用，清理未提交 staging 文件并保留数据库；撤销未启用的接入改动可
恢复外壳。禁止以清空数据目录代替恢复。修改共享原生 ABI 后须重建静态库 / DLL。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **原生内存门禁（macOS）**：`native/darwin/build.sh` 后运行
  `DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNative|^TestScaledDecode' -count=1 -v`。
  合成 1080p 分段逐帧改变色块，用不同帧的像素检查缩放前后的帧索引。
  `TestNativeScaledDecodeMemory` 在写入进程外用 `/usr/bin/time -l` 测量峰值，每档独立启动 3 次、每次解码 120 帧，
  要求 256 和 720 px 两档峰值中位数均低于同次原尺寸解码。一次本机测量的原尺寸、256、720 px
  中位数分别为 15.59、13.78、14.36 MiB，仅比较同一构建的不同尺寸，无法推算版本间的整机节省量。
  解码夹具要求 300→600 次解码 footprint 增量 ≤5 MiB；writer 夹具要求 8→16 段后残留 writer ≤1、
  增量 ≤8 MiB。2026-10-20 修复前 writer 由 8 增至 16、footprint 298→600 MiB，修复后三进程增量 ≤0.6 MiB、
  writer 为 0。只证明匿名合成帧下的原生保留被消除，不是整个应用的内存预算。
- **Wails v3.1.0 宿主（2026-11-20，`c07a0cc`，macOS 26.0.1 arm64）**：独立身份 + 匿名库，
  ScreenCaptureKit 只截生成的测试窗口。关窗 600 秒内提交 60 帧、最大间隔 10 秒；状态栏重开恢复
  regular 且窗口可见（需显式 Focus）；状态栏退出完成分段收尾并只清理一次；收尾故障注入下默认保留进程。
  授权重启、正式更新器、实际关机与已安装版本 TCC 未验证。
- **关窗与退出（2026-11-08）**：匿名 Wails 包经 Accessibility 操作，红叉后同一 PID 存活、窗口与
  Dock 运行标记消失并可重开；三种退出入口均终止进程；固定 Dock 图标时只去掉运行标记。该夹具关闭了截图，
  未覆盖真实录制。
- **窗口回收**：11-23 / 24 匿名 Wails 宿主每 5 秒写合成 1080p 帧，红叉后约 10 分钟进程组物理内存
  仅隐藏为 212.4 MiB、回收后 71.6 MiB；10 次回收 / 重开均恢复时间线，重开到页面就绪 P95 257 ms；
  回收前后录制持续写入。另用隔离 Wails 宿主从空闲通用设置页点原生红叉，按秒汇总宿主和关联
  WebKit 进程的 physical footprint，关窗后第 100–119 秒中位数 206.1 MiB（19 次），第 129–139 秒
  为 123.9 MiB（11 次）。120 秒时确认回收，WebContent 退出，重开恢复原分区。原生写入器每 5 秒
  追加合成 1080p 帧，共收尾 32 帧。设置页单轮只验证窗口与独立写入器，未覆盖录制调度、
  真实屏幕像素、正式安装身份和长期使用。
  周报页在窗口失去 key 状态后关窗，旧实现已收到页面确认并拆除视图，AppKit 仍引用原先接收键盘输入的
  WebView。`bash native/darwin/system-smoke.sh` 验证隐藏时保留焦点、确认回收后在拆视图前解除焦点。
  macOS arm64 上修复前后各测一个隔离 Wails 宿主，均以程序点击原生红叉，每 5 秒写合成 1080p 帧。
  关窗后第 190–209 秒宿主及关联 WebKit 合计 physical footprint 中位数由 155.8 降至 70.1 MiB
  （各 39 次采样）。修复版约第 120 秒测到 WebContent 退出，约第 180 秒 GPU 进程退出，重开恢复周报，
  47 帧均可解码。未验证真实捕获、模型分析和长时内存上限。
- **状态栏面板（2026-12-02）**：`CGO_ENABLED=1 go test -race -count=1 ./internal/app -run TestStatusPanel`
  覆盖 4 点换日、跨界裁剪、取消与过期写入、串行刷新和完成排序；`native/darwin/system-smoke.sh`
  覆盖面板对齐、收起、陈旧快照丢弃与勾选回调。未验证边界见上表。
- **Linux（2026-12-01–03）**：
  - 本仓库（macOS arm64，Go 1.26.10）合入后：`./scripts/gate.sh` 通过，其中含 9 项扩展 Node 夹具与
    前端服务不可用 / 缺帧优先级夹具；`GOOS=linux GOARCH=amd64|arm64 CGO_ENABLED=0 go vet ./internal/...`
    通过，`internal/platform/linux` 与 `internal/app` 的 Linux 测试二进制可编译。`internal/platform/linux`
    的 Go 测试只能在 Linux 主机运行，此处**未运行**。
  - 协作者在 Ubuntu 24.04 amd64 / Go 1.26.11 上报告（详细记录见 `f376572` 版本的本执行册，该段后被
    `8c7599c` 移除）：Go 夹具覆盖 JPEG / 尺寸上限 / 取消 / 不覆盖 / 令牌 / 脱敏段，以及真实 SQLite +
    recorder + Media 闭环；无头 GNOME 46 虚拟桌面中扩展启用后生成可解码非黑 JPEG，错误令牌与非空
    隐私名单被拒绝；在其日常会话短时运行时录制处于 capturing 且一分钟落库 2 帧；本机 desktop entry
    读取 72 个应用；托盘菜单夹具通过。这些不替代 G-host 关窗十分钟、真实睡眠 / 锁屏与多屏验收。
- **Windows**：Windows 11 双屏机器完成过原生与 Go cgo 的非黑 JPEG smoke；其余 Windows 已实现能力为
  历史用户确认，未附 WC 矩阵逐项结果。硬编选择有 C++ 回退夹具和 Windows x64 合成帧
  [分段回读对照](../decisions/recording-windows-segment-codec.md#7-验证状态)，未覆盖无硬编设备、驱动故障与长期功耗。
  匿名 Wails 宿主使用隔离空库、真实 Vue 前端、模拟通知区与 1080p 合成帧。关闭后等待 120 秒，
  时间线确认快照，WebView2 子进程从 6 个降至 0，进程组私有工作集从约 155 MiB 降至约 52 MiB。
  释放后新帧继续提交，模拟打开操作重建页面并取走快照，录制仍为 `capturing`。短计时夹具另覆盖
  提前重开与两轮回收。该夹具未使用真实屏幕或系统托盘点击。
  测试宿主退出时 WebView2 报窗口类注销错误 1412，未触发回收的对照宿主也出现该错误。

  同一台 Windows x64 机器另用隔离库做两轮真实主屏录制，1080p、每 10 秒一次，保留应用屏蔽，
  无历史数据和模型任务。测试窗口保持不可见，第 16 秒触发标题栏关闭，第 137 秒释放 WebView2。
  按秒汇总宿主与 WebView2 的私有工作集。两轮在回收前的均值分别为 168.9、161.5 MiB，
  回收后分别为 67.4、64.2 MiB（每轮 72 个样本）。该对照只反映各轮关窗回收效果。
  首轮停止时库中 21 帧、分段可读 22 帧。修复后在第 22 帧追加期间停止，确认调用上下文已取消，
  库中与原生回读均为 22 帧，索引连续。未覆盖十分钟滚动、长期负载、真实安装与手动重开。
