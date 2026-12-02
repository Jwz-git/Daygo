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
| Windows 捕获与分段 | DXGI / WGC；Media Foundation HEVC → H.264 → 单帧 JPEG 降级，Source Reader 按帧读取，单帧命中后停止读取；build 26100+ 用 WGC `SetWindowExclusionList` 排除屏蔽窗口，更旧系统返回 `privacy_unsupported`；无旋转 / 缩放时复用 BGRA；不合成鼠标指针 | 已实现能力用户确认；11-21 单帧停止、BGRA 复用只有提取生产代码的 C++ 替身夹具，Windows 真机解码、旋转与延迟未验证 |
| Windows 系统能力 | 睡眠 / 唤醒 / 锁屏 / 解锁 / 屏保、`WM_DISPLAYCHANGE`、通知区；隐私应用从 App Paths 与 Uninstall 注册表枚举，图标经 `IShellItemImageFactory` 取 96px，DLL 图标缓存上限 256 条 / 8 MiB；`LockFileEx` 实例锁；`SetActivationPolicy` 为幂等等价语义 | 用户确认；图标缓存上限仅匿名 C++ 夹具，真实提取耗时未测 |
| recorder 状态机 | `idle → starting → capturing`，`paused` 可自动恢复；Capture 前写 pending intent，完成后幂等提交；暂停时在途帧 `Abandon`；连续失败保持 `capturing` 并按间隔重试，`GetRecordingState.reason` 只含稳定错误码 / 类别；系统暂停与在途追加串行收尾，收尾失败保留活跃路径、阻止自动恢复、手动 Resume 可重试；唤醒 5 秒、解锁 0.5 秒恢复 | 用户确认；真实 Windows 捕获故障的根因与 WC-8 长时观察无记录 |
| 缺帧看门狗（AUD-02） | 独立监控 `capturing`；以进入该状态或帧提交的较晚时间为起点，超过当前间隔 5 倍后发一次 `recording:warning`，`GetRecordingState.warning` 可读；帧提交或离开该状态清除，状态栏与 macOS 面板复用现有警告样式；WebView 订阅 `recording:warning` 并在带 `lastFrameAtTs` 的状态事件时重读清除，侧栏录制控件与时间线今日视图展示分钟级缺帧告警与「查看诊断」跳转 | 匿名阻塞 Capture / 虚拟时钟、Go 绑定 / 原生呈现入口与前端 store / 边界解析夹具；真实故障注入、连续一天的睡眠 / 锁屏 / 暂停 / 隐私占位回归与真实 Wails WebView 呈现未经用户确认 |
| 启动与恢复 | 启动时 `Captures().Reconcile` 先于分析流水线运行：提交已落盘 intent、丢弃缺文件或缺 moov 的残段；`maybeAutoStartRecording` 需捕获所有权、屏幕授权、路由主 Provider 三者齐备；手动停止不跨重启保存（AUD-04，用户决定保持） | 用户确认 |
| macOS 宿主 | 红叉隐藏窗口与 Dock 运行标记、捕获继续；Dock「退出」、Cmd+Q、状态栏退出走同一收尾后终止；普通退出遇收尾失败默认保留应用，关机 / 注销独立放行且不触发授权自重启；状态栏不可用时保留 Dock 恢复入口；激活策略以主线程读回值判断成功；登录启动推迟首次建窗，红叉隐藏 120 秒后按请求与前端可恢复状态回收窗口（复杂编辑保留原窗口），回收前清除 Wails 鼠标引用并释放 `WKWebView`（System ABI 1.9）；隐藏期间健康帧不唤醒窗口 | 11-08 关窗 / 退出与 11-20 Wails v3.1.0 宿主有匿名真实宿主回归（见下）；11-23 / 11-24 窗口回收有匿名 Wails 宿主测量。均**未经用户确认**；正式安装身份下的真实鼠标关窗、旧 WebContent 退出与持续捕获未验证 |
| macOS 状态栏 | 状态首行与五类图标（启动 / 录制 / 暂停 / 空闲 / 警告），只读 / 不可用禁用操作，相同快照不重建菜单；12-02 起左键打开 264 pt SwiftUI `NSPanel`（录制状态、四档暂停、今日目标或已记录时长、最多三条计划可勾选），右键 / Ctrl+左键打开原生菜单；面板按凌晨 4 点逻辑日取数，关闭期间不查 SQLite，打开 / 语言更新 / 勾选串行刷新，计划写入核对逻辑日、原状态与写入所有权 | 菜单部分用户确认。12-02 面板有 race 定向测试、匿名原生 smoke 与匿名 Wails 夹具，**未经用户确认**；实际宿主的外部点击收起、完整退出收尾、浅深色视觉与已安装版本重启读回未验证 |
| 原生文案 | `SetNativeUiLabels` 下发应用选择器标题 / 过滤器名、更新拒绝说明；菜单与状态栏文案九语言 | 用户确认 |
| 测试专用绑定 | `production` 且无 `daygo_test_tools` 时 `CaptureTest`、`OpenCaptureTestFolder`、`ClearHistoryData` 返回 `permission_denied`，`PollSystemEvents` 返回空列表；`VITE_DAYGO_TEST_TOOLS=1` 构建保留测试页 | 三种构建标签下 `internal/app` 测试通过；Windows 构建脚本断言未在 Windows 主机运行，未在已安装正式包上实测 |
| Windows 录制目录迁移 | 停写、分段收尾后复制到空目录，状态与有效目录持久化，重启续做复制或旧目录清理；recorder 以 `storage_migration` 停止并按原状态恢复，`GetRecordingState.stopCause` 仅在 `idle` 时提供；持写锁宿主按设置代次缓存已校验的媒体根 | 用户确认；11-21 媒体根缓存只有 Go 夹具 |

**未实现**：真实空闲采样（分段与 legacy 路径都写 NULL，AUD-01）；Linux Capture（`unsupported`）/ System（nil）；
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
3. Linux Capture / System：按 [Linux 截图决策](../decisions/recording-screen-capture-linux.md) 逐项推进。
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
  `DAYGO_NATIVE_MEMORY=1 go test -a ./internal/platform/darwin -run '^TestNative' -count=1 -v`。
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
- **窗口回收（2026-11-23 / 24）**：匿名 Wails 宿主每 5 秒写合成 1080p 帧，红叉后约 10 分钟进程组物理内存
  仅隐藏为 212.4 MiB、回收后 71.6 MiB；10 次回收 / 重开均恢复时间线，重开到页面就绪 P95 257 ms；
  回收前后录制持续写入。真实屏幕像素与正式身份未参与。
- **状态栏面板（2026-12-02）**：`CGO_ENABLED=1 go test -race -count=1 ./internal/app -run TestStatusPanel`
  覆盖 4 点换日、跨界裁剪、取消与过期写入、串行刷新和完成排序；`native/darwin/system-smoke.sh`
  覆盖面板对齐、收起、陈旧快照丢弃与勾选回调。未验证边界见上表。
- **Windows**：Windows 11 双屏机器完成过原生与 Go cgo 的非黑 JPEG smoke；其余 Windows 已实现能力为
  用户确认，未附 WC 矩阵逐项结果。11-21 之后的 Windows 改动只有 macOS 上的替身夹具与交叉编译。
