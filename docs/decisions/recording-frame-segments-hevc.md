# recording 帧存储：像素与数据库分离，HEVC 分段直接追加

> **状态：已决定并实现。** 2026-09-16 确定像素与数据库分离，macOS 采用直接追加 HEVC 的方案。
> 本文合并原图片存储决策，保留 staging 的取舍与旧文件兼容约定。Windows 与 Linux 的编码探测及降级分别见
> [Windows 分段编码](recording-windows-segment-codec.md)和 [Linux 分段编码](recording-linux-segment-codec.md)；
> 实现与验证现状见 [recording 执行册](../modules/recording.md)。

## 1. 决策

1. **像素不写入 SQLite BLOB。** SQLite 只存结构化事实、相对 `recordings/` 的路径、帧序号与生命周期状态。
   读取和删除前必须由 Go 把相对路径解析到固定 root，并确认结果仍在 root 内。
2. **直接追加**。macOS 通过 VideoToolbox / `AVAssetWriter` 将离散截图写入 HEVC MP4。
3. **macOS 段参数**：
   - 编码质量 `0.55`，最大关键帧间隔设为 30 帧。未测量随机读取实际解码的帧数；
   - 追加下一帧时，若已有 600 帧、距建段达到 600 秒或尺寸变化，先收尾再开新段。没有独立的 600 秒计时器；
   - presentationTime = 段内序号（1 fps 压缩时间线），真实时刻只在 `screenshots.captured_at`，两者不混用。
4. **寻址**。分段捕获成功后，Go 用返回的 `(segment_path, frame_index)` 登记 `pending_captures`，再提交到 `screenshots`。
   没有 `recording_segments` 表，段生命周期由路径、pending、截图行与分析租用共同表达。
5. **读路径**。`Media.DecodeFrame(s)` 按段和帧号读取，兼容旧 JPEG。macOS 的 [`SegmentReader`](../../native/darwin/Sources/SegmentReader.swift)
   按最近使用时间缓存至多四组资源和视频轨道，每帧新建 `AVAssetReader`，用 `maxPixelSize` 限制缩略图尺寸。
   [批量接口](../../internal/platform/darwin/media.go)逐项调用单帧读取。
6. **活跃段不可读**：未收尾的段可能完全不可读，分析与媒体读取只引用已收尾段。
7. **清理以完整段为单位**。保留活跃段、有 `pending` / `blocked` 捕获意图的段，以及被 `pending` / `processing` 分析批次引用的段。
   阈值与分批见[回落空间决策](data-recording-cleanup-headroom.md)，步骤见 [03 §3.4](../03-data-model.md#34-帧与分段)。
8. **转录输入**。截图路径先采样再解码，每张 ≤ 5 MiB，每请求图片合计 ≤ 20 MiB。当前路由为 Gemini 时，
   可在请求中内联一个已收尾、整段样本均属于本批且通过校验的原始 MP4（≤ 8 MiB），不合格则回退截图。
   [视频决策](providers-gemini-video.md)规定完整性和回退规则。两条路径均不传本地路径、不创建持久 zip、不记录请求正文或媒体。

## 2. 依据

**像素与数据库分离**：截图体积大、写入频繁且写后不变。放进 SQLite 会放大 WAL、checkpoint 与 `VACUUM INTO` 备份，
让像素写入争用唯一 writer，把一次损坏的影响扩大到全部像素，清理后还要额外 vacuum 才能归还空间，
而发送 Provider 时仍须读回内存。因此数据库备份只覆盖结构化数据，像素留存由段清理单独负责。

**帧间编码**：相邻截图高度重复。历史 JPEG 基线为 2,584 张 1080p 约 1.0 GB（约 390 KB/张），素材未重新取得。
若假设 HEVC 平均 20–60 KB/帧，同等帧数约 51.7–155.0 MB；这只是条件估算，不承诺固定倍数，
曾由此得出的「10–30 倍」结论已撤回。硬件编码也不能单独证明录制 CPU 开销可忽略。
Linux 的匿名实测与限制见[量化证据与对外口径](recording-linux-segment-codec.md#量化证据与对外口径)，不与 macOS 参数互相替代。

## 3. 否决的备选

- **逐帧 JPEG staging 作为长期格式**：无法利用相邻截图的时序冗余。
- **先写 JPEG、批后构建分段**。独立落盘的单帧使崩溃恢复更确定，代价是编码前额外占用一份空间、重复读写和清理。
  直接追加省去中间副本，代价是进程中断时可能丢失整个未收尾段。
- **按卡片合成 timelapse**。这属于回放或导出需求。Gemini 直接读取合格原段，不依赖 `Media.EncodeVideo`。

## 4. 兼容与迁移

- 旧 JPEG 行不做一次性转码，由既有清理策略逐步消化。
- v15 为 `pending_captures` 增加 `frame_index`；v16 对历史多帧 MP4 段执行 `file_size` 均摊。
  录制端追加帧时写入增量，段滚动与收尾时由 `AmortizeSegment` 均摊。
- 进程中断后，`Reconcile` 用 `moov` 检查 MP4 是否收尾，不逐段解码。可恢复范围见 [04 §4.1.6](../04-data-flow.md#416-崩溃恢复)。

## 5. 平台差异

各平台共用 `(segment_path, frame_index)` 寻址。MP4 的 1 fps 表示帧序号，降级为单帧 JPEG 时索引固定为 0。

- **Windows**：DXGI / WGC 单帧经同一隐私路径后交给 Media Foundation Sink Writer；中间 JPEG 只在调用期间存在，
  成功或失败均删除。HEVC 不是 Windows 必装组件，因此运行时探测并可降级。
- **Linux**：FFmpeg 子进程编码，按 VAAPI / 软件编码探测并可降级。
- 编码降级沿用同一隐私判定。适配器拒绝捕获时不写真实画面，各平台的占位和拒绝条件见 [07 §7.2](../07-privacy-security.md#72-捕获侧的两层保护)。

## 6. 验证边界

原生 smoke 覆盖追加 / 解码往返、段滚动、尺寸变化与 legacy 读取；v14→v15 迁移夹具、整段清理与崩溃对账有自动化测试。
各平台复用 repository 与 recorder 契约测试，替换 Capture / Media 适配器验证追加、对账和整段清理。
真机磁盘曲线、文字可读性、CPU 与内存须在同一素材和可接受画质下另行对照，macOS 结果不能替代 Windows 或 Linux 验收。
