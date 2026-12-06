# Linux 离散截图的多帧分段编码

状态：已实现，匿名 FFmpeg / libx264 及 recorder 闭环已验证；VAAPI 与真实桌面验收未完成。
当前能力以 [recording 执行册](../modules/recording.md)为准。

## 结论与合理性

**作为减少相邻截图重复存储的方案，方向合理；现有证据不足以证明整体运行内存下降、同画质下固定压缩率或生产桌面验收完成。**

| 选择 | 当前实现与理由 | 代价与证据边界 |
|---|---|---|
| 离散截图后直接追加 MP4 | 保留 GNOME 按需捕获，逐帧通过管道写入；避免先持久化 JPEG 再转码，复用 `(segment_path, frame_index)`、整段清理和收尾计费 | Go 不积攒整段像素，但 PNG 解码、当前像素、编码器缓冲仍占内存；普通 MP4 异常退出可损失活跃段 |
| VAAPI HEVC → VAAPI H.264 → libx264 → JPEG | 按优先级用同尺寸匿名黑帧实际探测；无需 cgo，系统工具缺失时保留 JPEG | 探测只编码一帧到 null 输出，不证明生产 RGBA 管道、MP4 写盘或长时间运行可用；硬件总预算耗尽可能跳过后续候选 |
| libx264 CRF 23 / veryfast / zerolatency | 编码参数限制为两线程，滤镜线程设置为 1，不采用软件 HEVC；在兼容性与编码成本间取折中 | 不是整个子进程只有两线程，也不是 CPU / 内存上限；与 JPEG quality 85、VAAPI QP 24、macOS quality 0.55 不构成同画质比较 |
| 同尺寸 RGBA 借用 | `resizeCapture` 对原点为零且尺寸相同的 RGBA 直接返回原图，由本次同步编码消费 | 仅消除这一份 RGBA 副本；缩放、NRGBA 转换、PNG 解码、JPEG 编码和 FFmpeg 内存不因此归零 |
| 兼容旧 JPEG | 无 schema 迁移、不批量转码历史文件；所有像素仍经 `platform.Media` 读取 | JPEG 回退只影响后续写入，旧 MP4 仍依赖 FFmpeg / ffprobe；移除读取依赖会让历史段不可读 |

## 实现语义

实现入口为 [`capture_linux.go`](../../internal/platform/linux/capture_linux.go)、
[`segments_linux.go`](../../internal/platform/linux/segments_linux.go) 和
[`media_linux.go`](../../internal/platform/linux/media_linux.go)。

- 不使用连续屏幕捕获，不改变采样间隔、隐私名单或数据库所有权。`blocked` 写脱敏占位帧，绝不沿用上一张真实画面；桥调用拒绝或失败会尝试收尾已有段。Linux `System` 仍为 nil，这不等价于真实睡眠 / 锁屏事件已完整接入。
- 探测每候选最多 2 秒，硬件候选合计预算 4 秒，还受当前捕获 context 约束；正常完成的选择按最近一次尺寸缓存，重启或尺寸变化可重试。安装工具后不能假定同一实例、同一尺寸会即时重新探测。
- **JPEG 是探测阶段的兼容回退，不是运行时无损容错承诺。** 缺工具、探测无可用编码器或尺寸为奇数时走 JPEG；启动失败返回错误。已有编码进程退出、管道写入失败或收尾失败会保留错误，不在同一 writer 中自动换编码器。`failure` 不随再次关闭清除；正常恢复需要重建适配器（当前宿主通常通过重启），由启动对账处理残段。
- 偶数尺寸走 YUV420，奇数尺寸回退 JPEG，避免裁掉像素。段内时间戳为 1 fps 的帧序号，真实捕获时间仍在数据库；关键帧间隔设置为 30，禁用 B 帧。
- **滚动在下一次追加时检查**：已有 600 帧、距段建立达到 600 秒、尺寸或目录变化时先关闭旧段。没有独立的 600 秒定时器；捕获中断时不能据此声称文件一定在第 600 秒关闭。
- 每段一个编码子进程。管道写入成功只证明输入被接受，不证明媒体已持久化或可解码；活跃段不得用于分析。recorder 逐帧登记索引，滚动或收尾后按实际文件大小均摊；媒体和 SQLite 不在同一原子事务中。
- 开始写 rawvideo 后，写入阶段保留原 deadline，并最多给 8 秒，避免普通取消留下半帧；不继承普通取消信号。关闭输入后等待编码器退出的预算为 10 秒，超时则 kill 并等待回收，随后 `Sync`。**10 秒不是包含 kill 后回收、磁盘 Sync 和锁等待在内的严格总耗时上限。**
- 子进程设置 `Pdeathsig=SIGKILL`，正常路径由所有者关闭并 `Wait`。Go 对该字段的定义是创建线程退出触发，可能早于整个进程退出；尚未做宿主异常退出与创建线程退出的专项夹具，不能把配置本身当作完整生命周期验收。
- MP4 读取通过 `os.OpenRoot` 约束路径、只接受普通文件，用已打开的文件描述符传给子进程，并限制协议与输出字节数。`DecodeFrame` 每次运行 ffprobe，再从段首解码并筛选帧；`DecodeFrames` 逐项调用，未做段级批量读取缓存。**关键帧间隔 30 不代表 Linux 读取最多解码 30 帧**，批量读取耗时和子进程成本需另测。
- 外部工具 stderr 不进入日志或绑定错误；`EncodeVideo`（用户视频合成）仍未实现。分段格式沿用普通非 fragmented MP4，不修改既有残段恢复规则。

## 量化证据与对外口径

以下磁盘估算统一使用十进制 KB / MB / GB；分配基准为 Go 的 B/op，二者不可混用。

| 量 | 可复核结果 | 可据此判断的范围 |
|---|---|---|
| 默认采样数量 | 10 秒一张，8 小时约 2,880 张，24 小时约 8,640 张 | 采样数量估算，不计暂停、拒绝或失败 |
| JPEG 磁盘基线 | 假设平均 390 KB / 张，8 小时约 1.12 GB，24 小时约 3.37 GB | 历史单帧大小假设，不是 Linux 当前实测均值，更不是运行内存 |
| 匿名静态序列 | 60 张相同 640×360 合成图：JPEG quality 85 共 997,680 B；FFmpeg 6.1.1 / libx264 CRF 23 段 98,569 B，减少约 90.1% | 证明该序列可以明显节省磁盘；未匹配画质，不能外推滚动、视频、小字 UI 或 HEVC / VAAPI 收益 |
| 同尺寸缩放 | 1920×1080 RGBA 复制路径约 8.3 MB/op（约 7.9 MiB），借用路径 0 B/op | 仅该函数分配；不是整个截屏流程零分配，也不是进程 RSS 实测降幅 |

推荐说明：默认每 10 秒离散截图；Linux 优先把截图写入 HEVC / H.264 分段，依赖或尺寸不满足时回退 JPEG。实际磁盘量由画面变化、尺寸、编码器和画质决定，当前没有真实桌面 8 小时体积承诺。评估资源必须同时统计 Daygo、FFmpeg / ffprobe 和相关 WebView 进程；只看 Go 堆可能把成本转移误认为节省。

## 验证与未完成项

已存在的匿名夹具见 [`segments_linux_test.go`](../../internal/platform/linux/segments_linux_test.go)、
[`capture_recorder_linux_test.go`](../../internal/platform/linux/capture_recorder_linux_test.go) 和
[`capture_linux_test.go`](../../internal/platform/linux/capture_linux_test.go)。它们覆盖真实 libx264 往返、帧号对应像素、缩略图、600 帧 / 时间 / 尺寸 / 目录滚动、奇数尺寸回退、脱敏、桥拒绝收尾、阻塞写入取消、关闭超时、路径逃逸、旧 JPEG 与 SQLite 闭环。

已有 `TestSegmentFallbackWithoutTools` 使用目标高度 3（奇数），会在探测前进入尺寸回退；不能单凭其通过声称偶数尺寸下的缺工具探测路径已被独立测试。

本轮文档复核在 Linux amd64 使用本地临时目录中的 Ubuntu FFmpeg 6.1.1 重新运行下列目标夹具与分配基准：12 项目标测试通过，复制路径 8,298,560 B/op、借用路径 0 B/op；缺工具夹具的证明范围仍受上文限制。结果不替代真实 GNOME / VAAPI 验收。本轮仅改文档，未重跑全量门禁或 race；此前门禁记录保留，不扩展其验收范围。正式环境应安装系统工具，不依赖本地 `.tmp` 目录：

```bash
ffmpeg -version
ffprobe -version
CGO_ENABLED=0 go test -count=1 ./internal/platform/linux \
  -run 'TestFFmpeg|TestSegmentFallbackWithoutTools|TestEncoder|TestLinuxMediaRejectsEscapes|TestResize' \
  -bench BenchmarkResizeCapture -benchmem -benchtime=100ms -v
```

待完成项及失败条件见 [Linux 分段优化验证](../08-testing-strategy.md#linux-分段优化验证)。优先补充偶数尺寸缺工具 / 无编码器夹具、真实 VAAPI 写入及进程生命周期故障注入，再做等可读性下的磁盘与进程组 CPU / 内存对照。现有同步错误和 sticky failure 是保守保护，不代表故障后自动恢复已完成。

## 回退

不自动转码历史文件。需要回退写入时，在 `NewCapture` 中将 `segments.disabled` 初始化为 `true`，重新构建并重启；这是代码级回退，不是现成设置开关。保留 Linux `Media` 与 FFmpeg / ffprobe，直到历史 MP4 清理完毕；不要整体回退为只能读取 JPEG 的工厂。

## 依据

- [FFmpeg 编码器文档](https://ffmpeg.org/ffmpeg-codecs.html)：VAAPI HEVC / H.264 与 libx264 参数。
- [FFmpeg 容器文档](https://ffmpeg.org/ffmpeg-formats.html)：rawvideo 输入及普通 MP4 收尾。
- [Go SysProcAttr 文档](https://pkg.go.dev/syscall#SysProcAttr)：`Pdeathsig` 的线程退出语义。
- [已有分段契约](recording-frame-segments-hevc.md)、[Linux 捕获边界](recording-screen-capture-linux.md)。
