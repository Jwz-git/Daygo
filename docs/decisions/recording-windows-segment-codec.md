# recording Windows 分段编码：运行时探测与 HEVC → H.264 → 逐帧 JPEG 降级

> **最新验收确认（2026-10-13，`test` / `bf49b34` 工作树）**：本文涉及的已实现能力及后续增量，
> 此前仍待验收的项目均由用户确认已验收，未附逐项运行记录；未实现项与待定设计保留。
> 下文旧日期的失败 / 跳过 / 未运行结果是历史记录，不倒填为通过；后续新改动需独立验收。
> 正式身份与签名材料的证据边界、统一范围见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

> **状态：已决定（2026-09-20）。** Windows 分段录制不得假定 HEVC 编码器存在：
> 编码格式在**首次需要建段时探测一次**，按 `HEVC → H.264 → 逐帧 JPEG` 取
> 第一个真正可用的编码，并把结果缓存到进程结束。探测与降级**全部落在
> Windows 原生适配层内部**，ABI、Go 层与 macOS 实现均不变。
>
> 背景规格见 [HEVC 帧分段](recording-frame-segments-hevc.md)（§「Windows 对齐」），
> Windows 原生调用链见 [屏幕截屏（Windows）](recording-screen-capture-windows.md)。

## 1. 问题

[HEVC 帧分段](recording-frame-segments-hevc.md) 把 Windows 段编码定为
`MFVideoFormat_HEVC`（`native/windows/Sources/daygo_segment.cpp`）。但 HEVC **不是
Windows 的必装组件**：它来自 OEM 预装或商店里的「HEVC 视频扩展」，大量机器上没有。
缺失时 `MFCreateSinkWriterFromURL` / `AddStream` / `BeginWriting` 返回
`MF_E_TOPO_CODEC_NOT_FOUND`（`0xC00D5212`）或等价的失败码。

后果不是「画质差一点」，而是**录制永久停止**：

1. `dg_frame_append` 每帧返回 `DG_CAPTURE_E_IO`；
2. `internal/recorder` 的 `capture()` 把每次失败计入 `consecutiveFailures`；
3. 连续 3 次（`captureFailureLimit`）后 `run()` 返回，状态回到 `idle`；
4. `idle` 的语义是「用户主动关闭」，**没有任何自动恢复路径**，录制就此结束。

默认采集间隔下这大约发生在十几秒内，表现为「点了开始录制，过一会就停了」。
这与代码签名、开发者身份、管理员权限都无关——Windows 截屏本身不要求这些。

## 2. 决策

1. **编码在运行时探测，不写死。** 首次需要建段时按偏好顺序尝试，取第一个能
   真正建起 writer 并写出一帧的编码，结果缓存在进程内；后续段复用该结果，
   不重复探测。
2. **偏好顺序：HEVC → H.264 → 逐帧 JPEG。**
   - `HEVC`（`MFVideoFormat_HEVC`）：体积最优，保留原有默认行为。
   - `H.264`（`MFVideoFormat_H264`）：Media Foundation 自带
     `CLSID_MSH264EncoderMFT`，非 N 版 Windows 开箱可用，覆盖面远高于 HEVC。
   - **逐帧 JPEG**：WIC 是系统组件，任何机器都有，是**一定能成的下限**。
     每帧写入 `segments/daygo-<ms>-<pid>-<seq>.jpg`，即**每帧自成一个单帧段**，
     `frame_index` 恒为 0。

   对两种视频格式，先用 `MFTEnumEx` 检查系统读取路径上是否有对应的解码器。存在时，
   建段允许 Media Foundation 自行选择硬件编码（[`MF_READWRITE_ENABLE_HARDWARE_TRANSFORMS`](https://learn.microsoft.com/en-us/windows/win32/medfound/mf-readwrite-enable-hardware-transforms)）。
   未找到解码器、属性设置失败或建流失败时，使用同一格式的原有默认配置，再按上述顺序降级。
   不按显卡厂商分支，也不要求用户安装组件。允许硬件加速本身不能证明实际启用了硬编。
3. **探测要有实证。** 仅确认「writer 建得起来」不足以证明编码可用；探测必须
   走完 `BeginWriting` **并写入一帧**才记为可用。商店版 HEVC 编码器正是能建流、
   却在使用时失败的类型。
4. **首帧写失败也要降级。** 真实段的第一帧若 `WriteSample` 失败（探测未能覆盖的
   残余情形），收尾并删除空段，按 §2.2 的顺序重试同一份已执行隐私保护的像素。
   单次追加最多尝试四个视频配置，最后写单帧 JPEG，不重复截屏。**只有首帧可以降级**：段内已有帧之后再换编码，会让这个段
   没有单一解码器能完整读出。
5. **降级是能力选择，不是隐私放宽。** 任何一级都完整保留屏蔽名单语义；
   不允许为了让 Windows 出图而回到「只检查前台」或忽略名单。
6. **边界：只改 Windows 原生适配层。** ABI 字段与函数签名不变
   （`dg_frame_append` / `dg_frame_decode` / `dg_segment_probe` /
   `dg_segment_close_active` 全部保持），`internal/platform/windows` 之上的
   Go 层、`internal/recorder` 与 macOS 的 `SegmentWriter.swift` 均不改动。

## 3. 为什么不用其它方案

- **默认改用 H.264。** 能解决绝大多数机器，但没有下限：N 版 Windows 或
  裁掉 Media Feature Pack 的镜像仍会失败，且我们无法预知。作为**中间档**保留，
  不作为唯一。
- **引导用户安装 HEVC 扩展。** 把平台自带能力的缺失转嫁给用户，且对已装
  Daygo 的用户不产生任何正向效果；不采用。
- **在 Go 层做降级。** `internal/recorder` 是跨平台代码，在那里分支会同时改变
  macOS 行为，也违反「可移植逻辑不进适配层」的依赖规则（`AGENTS.md`）。
- **把整个录制退回逐帧 JPEG 逐帧 staging。** 这正是
  [HEVC 帧分段](recording-frame-segments-hevc.md) §2 要消除的 10–30× 磁盘开销；
  JPEG 只作为**编码器不可用时的下限**，不是常态路径。
- **完整探测后再建真实段（两遍编码）。** 探测本身需要一次真实编码，与直接把
  首次建段当作探测在成本上等价；分开做只是多一次文件往返。

## 4. 与既有契约的一致性

逐帧 JPEG 段只是「一个段的帧数为 1」，既有寻址与清理契约无需改动：

| 契约 | JPEG 段的满足方式 |
|---|---|
| `(segment_path, frame_index)` 寻址 | 每帧独立路径，`frame_index` 恒为 0 |
| `dg_frame_decode` 的 `.jpg` 分支 | 已存在，直接读文件返回 JPEG 字节 |
| `dg_segment_probe` 的 `.jpg` 分支 | 已存在，返回 `frame_count = 1` |
| 活跃段不可读 | 单帧 JPEG 写完即完整；无未收尾容器 |
| 清理以完整段为单位 | 按 `segment_path` 删除，单帧段即单文件 |
| `screenshots.file_size` 均摊 | `AmortizeSegment` 对单帧段为 `total / 1`，与 `Commit` 写入值一致 |
| `Reconcile` 的 moov 检测 | 仅对 `.mp4` 后缀生效（`internal/storage/captures.go`），不适用于 `.jpg` |
| recorder 的段滚动摊销 | 路径每帧变化 → 上一帧段被摊销，帧增量取该文件全量，与单帧语义一致 |

`internal/storage` 与 `internal/recorder` 因此**不需要任何改动**。

容器段另有一个既存但此前未记录的性质：`dg_segment_probe` 返回的是**编码尺寸**，
Media Foundation 会把它向上取整到编码器的块粒度——64×36 的合成帧在 HEVC 段里读回 64×48。
`dg_frame_append` 报告的则始终是采集尺寸，两者只在尺寸恰为块粒度整数倍时相等
（真实桌面常见的 1280×720 即如此）。当前没有生产代码消费 `SegmentInfo.Width/Height`
（只有 darwin 的 smoke 测试），因此不构成缺陷，但读回尺寸**不能假定等于采集尺寸**。

写入端的**行序**是同一类内部不变量，而且漏掉它不会报错。`append_pixels` 交出的缓冲区是
自上而下的 BGRA（采集与 WIC 都按这个方向产出），而 Media Foundation 把不带
`MF_MT_DEFAULT_STRIDE` 的 RGB32 输入按**自下而上**读：系统内存里的 RGB 图像通常就是自下而上的，
`MFGetStrideForBitmapInfoHeader` 对 RGB32 也返回负 stride。因此 `build_writer` 必须在输入类型上
显式声明 `MF_MT_DEFAULT_STRIDE = width × 4`，不能依赖默认值。漏掉的结果是每一段都被写成上下
镜像，且**读取端无法补救**：`read_video_frame` 按行线性拷贝 RGB32 解码输出（实测该输出的内存
行序与画面行序一致，即解码器交回的是正向行序），所以它忠实读出同一份镜像画面，而不是把它翻
回来；镜像已经烘进编码帧，外部播放器与后续的转封装同样看到倒置画面。H.264 与 HEVC 行为一致
（两者都由 sink writer 插入的 video processor 做 RGB32 → NV12 转换，该转换按声明的 stride 取行），
原生 smoke 用「合成帧上亮下暗」的断言守住这一点。

## 5. 实现切片

| 切片 | 内容 | 验收 |
|---|---|---|
| A 探测与降级 | `daygo_segment.cpp` 内编码偏好链、一次性探测、JPEG 单帧段写入路径与 WIC 编码 | 无编码器机器上录制不中断（真机） |
| B 可观测 | `DAYGO_CAPTURE_DEBUG=1` 输出选中/降级到的编码，不输出路径或图像内容 | 日志可见 `codec.*` 阶段 |
| C 原生 smoke | `native/windows/smoke.cpp` 的分段断言同时接受多帧 MP4 与单帧 JPEG 两种形态，并断言合成帧解码后仍然上亮下暗 | build.ps1 -RunSmoke 通过 |

## 6. 边界与回退

- 探测结果在进程内缓存，**不落盘、不进设置**：适配层不读设置替自己决策，
  重启后重新探测（与 `AGENTS.md` 的平台适配层约束一致）。
- GPU 编码可能增加显存使用和笔记本功耗。枚举可用解码器无法保证所有驱动的回放兼容性。
  已有帧的段发生写入或收尾错误仍按原契约报告，不丢弃该段或切换格式。
- 回退：撤销硬件优先选择，恢复原有 Media Foundation 默认配置及格式降级链。无需迁移数据。

## 7. 验证状态

2026-09-20（macOS 开发主机）：决策落盘与原生实现完成，`./scripts/gate.sh` 通过
（含 Windows `CGO_ENABLED=0` Core 交叉构建）。**编码探测、降级链与 JPEG 单帧段
均未在 Windows 真机运行**：Windows 原生构建（`native/windows/build.ps1`）、
`-RunSmoke` 与「移除 HEVC 后的降级」都必须在 Windows 主机上补做，才能从
「已实现」提升为「已验证」。在此之前不得宣称 Windows 录制不再因编码器缺失中断。

2026-09-20（Windows 11 build 26200，RTX 3050 Laptop GPU）：在 Windows 真机补跑
`native/windows/build.ps1 -RunSmoke` 通过。`DAYGO_CAPTURE_DEBUG=1` 显示
`codec.resolved codec=0`（HEVC，本机装有 HEVC 视频扩展），`container segment ok: 2 frames`
证明多帧 MP4 的写入、探测与解码闭环成立；Go 层与 macOS 未改动。

硬件优先选择使用 `segment_writer_test.cpp` 验证同格式回退、首帧拒绝、缓存和非空段保护。
Windows x64 上，独立进程以 720p、1080p 各写入 16 张匿名明暗分区帧，HEVC 和 H.264
分别允许硬件和使用默认设置，另指定 JPEG。十组均完成收尾、探测、帧数及末帧方向检查。
在每次写入后等待 160 ms 采样。HEVC 后 8 次私有工作集采样按升序取第 5 个值，
720p 为 124.4 → 36.5 MiB，1080p 为 248.4 → 48.0 MiB。另用临时测试副本让首帧
`WriteSample` 连续拒绝 1 至 4 次，四组均在同一次追加内降级，最终各读回 4 帧。
数字仅适用于这台机器的编码测试进程。人工指定分支不覆盖缺少组件或驱动实际故障的自动降级。

2026-09-20（同一台机器）：用户报告 Windows 上取回的图片是倒着的。根因是 §4 记录的行序
不变量没有被声明——`build_writer` 未在输入类型上设置 `MF_MT_DEFAULT_STRIDE`，于是每个分段
都被写成上下镜像。定位用一个独立探针完成，而不是靠推理：探针把「上半白、下半黑」的自上而
下缓冲区经 sink writer 写入后，分别用 NV12（YUV 在内存中恒为自上而下）与 RGB32 读回。
结果对 H.264 与 HEVC 一致：

| 输入类型 | NV12 回读 | RGB32 线性拷贝回读 |
|---|---|---|
| 无 `MF_MT_DEFAULT_STRIDE` | 顶行暗、底行亮 → 画面倒置 | 首行暗 → 倒置 |
| `MF_MT_DEFAULT_STRIDE = +width × 4` | 顶行亮、底行暗 → 画面正向 | 首行亮 → 正向 |

同一探针否定了「读取端也要翻回来」的假设：解码器的 RGB32 输出类型不带 stride 属性，
`MFGetStrideForBitmapInfoHeader` 报 −256，但实测该缓冲区**内存行序与画面行序一致**，
即按行线性拷贝是正确的。因此改动只在写入端一处，`read_video_frame` 不动。

验证方式不是人工看图：合成帧改为上亮下暗后，smoke 的分段断言解码回读的 JPEG 并比较
上下四分之一的亮度。把 `MF_MT_DEFAULT_STRIDE` 那行去掉重跑，smoke 如实失败
（`segment frame came back flipped`）；恢复后通过。改动只在
`native/windows/Sources/daygo_segment.cpp` 与 `native/windows/smoke.cpp`，ABI、Go 层与
macOS 未改动。当时的 smoke 使用 64×36 合成帧，较大合成帧的验证见本节硬件优先选择。
