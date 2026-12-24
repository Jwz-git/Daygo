# recording Windows 分段编码：运行时探测与 HEVC → H.264 → 逐帧 JPEG 降级

> **状态：已决定并实现（2026-09-20）。** Windows 分段录制不得假定 HEVC 编码器存在：首次建段时探测一次，
> 按 `HEVC → H.264 → 逐帧 JPEG` 取第一个真正可用的编码，缓存到进程结束。探测与降级全部落在 Windows 原生适配层内部。
> 段契约见 [HEVC 帧分段](recording-frame-segments-hevc.md)，调用链见 [屏幕截屏（Windows）](recording-screen-capture-windows.md)。

## 1. 问题

HEVC 由 OEM 预装或商店扩展提供，缺失时创建 writer 可能返回 `MF_E_TOPO_CODEC_NOT_FOUND`。
recorder 会保持 `capturing` 并重试，但重试无法补齐缺少的组件，因此需要编码探测与降级。

## 2. 决策

1. **运行时探测，不写死**：取第一个能真正建起 writer 并写出一帧的编码，后续段复用结果。
2. **偏好顺序 HEVC → H.264 → 逐帧 JPEG**：
   - `HEVC`：体积最优；
   - `H.264`：Media Foundation 自带编码器，非 N 版 Windows 开箱可用；
   - **逐帧 JPEG**：WIC 是系统组件，是一定能成的下限。每帧自成一个单帧段，`frame_index` 恒为 0。

   对两种视频格式，先用 `MFTEnumEx` 检查是否有对应解码器；存在时允许 Media Foundation 自行选择硬件编码
   （[`MF_READWRITE_ENABLE_HARDWARE_TRANSFORMS`](https://learn.microsoft.com/en-us/windows/win32/medfound/mf-readwrite-enable-hardware-transforms)），
   未找到解码器、属性设置失败或建流失败时先用同一格式的默认配置，再按顺序降级。不按显卡厂商分支，也不要求安装组件；
   允许硬件加速不等于实际启用了硬编。
3. **探测要有实证**：必须走完 `BeginWriting` 并写入一帧。商店版 HEVC 编码器正是能建流却在使用时失败的类型。
4. **首帧写失败也要降级**：删除空段后按序重试同一份已执行隐私保护的像素，单次追加最多四个视频配置，最后写 JPEG，不重复截屏。
   **只有首帧可以降级**；段内已有帧后再换编码，会让该段没有单一解码器能完整读出。
5. **降级是能力选择，不是隐私放宽**：任何一级都完整保留屏蔽名单语义。

## 3. 否决的备选

- **默认改用 H.264**：没有下限，N 版或裁掉 Media Feature Pack 的镜像仍会失败；只作中间档。
- **引导用户安装 HEVC 扩展**：把平台能力缺失转嫁给用户。
- **在 Go 层降级**：`internal/recorder` 跨平台，会同时改变 macOS 行为。
- **整个录制退回逐帧 JPEG**：放弃帧间编码；JPEG 只是编码器不可用时的下限。
- **完整探测后再建真实段**：与直接把首次建段当作探测成本等价，只多一次文件往返。

## 4. 与既有契约的一致性

JPEG 段只是「帧数为 1 的段」，寻址、清理、均摊与 recorder 滚动都无需特殊处理：写完即完整，没有未收尾容器；
`Reconcile` 的 moov 检测只对 `.mp4` 生效。因此 ABI、`internal/storage`、`internal/recorder` 与 macOS 均不改动。

## 5. 编码端内部不变量

- **行序**：采集与 WIC 产出自上而下的 BGRA，而 Media Foundation 把不带 stride 的 RGB32 输入按**自下而上**读。
  `build_writer` 必须显式声明 `MF_MT_DEFAULT_STRIDE = width × 4`，否则每段都被写成上下镜像，且不会报错。
  镜像已烘进编码帧，读取端无法补救；解码端按行线性拷贝是正确的，**不要**在读取端翻转。
- **编码尺寸**：`dg_segment_probe` 返回的尺寸会向上取整到编码器块粒度（64×36 读回 64×48），不能假定等于采集尺寸。
- **读取**：建 Source Reader 时必须启用 `MF_SOURCE_READER_ENABLE_ADVANCED_VIDEO_PROCESSING`。HEVC 解码输出 NV12，
  否则 `SetCurrentMediaType(RGB32)` 返回 `MF_E_INVALIDMEDIATYPE`，分段被误判为不可读。

## 6. 边界与回退

- 探测结果不落盘、不进设置，重启后重新探测。`DAYGO_CAPTURE_DEBUG=1` 只输出 `codec.*` 阶段，不含路径或图像内容。
- GPU 编码可能增加显存使用与笔记本功耗；枚举到解码器也不保证所有驱动的回放兼容性。
- 已有帧的段发生写入或收尾错误仍按原契约报告，不丢弃该段或切换格式。
- 回退：撤销硬件优先选择，恢复默认配置及格式降级链，无需迁移数据。

## 7. 验证状态

**真机闭环。** Windows 11 build 26200、RTX 3050 Laptop GPU、安装 HEVC 扩展的机器通过
`native/windows/build.ps1 -RunSmoke`，选中 HEVC，成功写入、探测并解码多帧 MP4。

**行序反例。** 将上亮下暗的 BGRA 经 H.264 和 HEVC 编码，分别读回 NV12 与 RGB32。
未声明 stride 时两种读回结果都上暗下亮，声明 `+width × 4` 后均恢复正向。尽管探针推算的 RGB32 stride 为 −256，
实际内存行序与画面一致，因此只修写入端。smoke 比较解码图像上下各四分之一的亮度，去掉声明会失败，恢复后通过。

**硬件优先与回退。** `segment_writer_test.cpp` 覆盖同格式回退、首帧拒绝、缓存与非空段保护。
Windows x64 独立进程对每种配置写 16 张匿名明暗分区帧。720p、1080p 各测 HEVC 和 H.264 的默认与允许硬件配置，
另测 JPEG，十组的收尾、探测、帧数和末帧方向检查均通过。每帧写入后等待 160 ms 采样，最后 8 次升序取第 5 个值。

| HEVC 编码测试进程的私有工作集 | 默认配置 | 允许硬件 |
|---|---:|---:|
| 720p | 124.4 MiB | 36.5 MiB |
| 1080p | 248.4 MiB | 48.0 MiB |

数字仅适用于该测试环境。临时测试副本让首帧 `WriteSample` 连续拒绝 1–4 次，四组均在同一次追加内降级并各读回 4 帧。
人工指定分支未覆盖真实组件缺失或驱动故障。arm64 和其他显卡的同类实测仍缺记录。
