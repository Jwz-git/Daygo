# recording 图片存储流水线：staging、分段、清理与发送

> **状态：边界已决定，原先的 staging 构建方案已被后续决策取代。** 本文仍固定“像素不进 SQLite、
> 整段清理、解码后以内存 image parts 发送”的边界。分段容器与编码参数
> **已冻结并实现**：采纳 Dayflow 式 HEVC 帧段（捕获时直接追加、免 JPEG staging），见
> [recording-frame-segments-hevc.md](recording-frame-segments-hevc.md)（其 §3 否决了本文的
> staging 构建方案；其余边界不变）。Windows 分段降级见
> [Windows 分段编码](recording-windows-segment-codec.md)。站点图标的 favicon 回退另见
> [timeline-favicon-fetch.md](timeline-favicon-fetch.md)。

## 1. 结论

1. **图片像素不写入 SQLite BLOB。** SQLite 保存结构化事实、相对路径、帧序号和生命周期状态；
   像素保存在 `recordings/` 下的文件中。
2. macOS `Capture.Capture` 当前直接把像素追加到活跃 HEVC/MP4 分段并返回帧序号；旧 JPEG 仅走兼容读取。
3. 活跃分段在尺寸变化、600 帧、600 秒、暂停或退出时收尾；未收尾段可能不可读，不得冒充完整媒体。
4. 清理只删除已关闭的完整 segment；绝不删除 staging、正在构建、活跃或被 pending/processing
   分析批次租用的 segment。
5. 发给 LLM 时不上传 segment，也不制作 zip：analysis 先采样帧引用，批量调用
   `Media.DecodeFrames` 得到有界内存图片，再交给 provider client 编码为对应协议的 image parts。

## 2. 为什么不把图片存进 SQLite

截图是体积大、写入频繁、写后基本不可变的数据；SQLite 更适合它的索引和状态，而不是像素本体。
把 JPEG/BLOB 写进数据库会：

- 放大 WAL、checkpoint、`VACUUM INTO` 备份和恢复成本；
- 让每次截图像素写入占用唯一 writer，增加设置、批次和时间线事务的争用；
- 让数据库损坏的影响同时覆盖结构化历史与全部像素；
- 清理一批旧截图后仍需额外 vacuum 才可能归还文件空间；
- 最终发送 provider 时仍要把 BLOB 读回内存，不能省掉解码和边界检查。

因此文件系统存大块不可变媒体，SQLite 存可事务查询的索引与状态。数据库备份只备份结构化数据；
录制像素留存由独立的 segment 清理策略负责。

## 3. 当前磁盘布局

```text
<user-config>/Daygo/
├── daygo.sqlite
├── recordings/
│   ├── staging/                 # legacy JPEG 兼容路径
│   └── segments/
│       └── <segment-id>.<ext>    # 活跃与已收尾段共用目录，无独立状态子目录
└── backups/
```

数据库只保存相对 `recordings/` 的规范路径。任何删除或读取操作都必须由 Go 将相对路径解析到
固定 root，并确认解析后的绝对路径仍在 root 内。数据库内容、原生返回值和文件名都不能绕过
这项校验。

## 4. 状态模型与当前取舍

`screenshots` 表表示已提交帧，`pending_captures` 保存追加意图及 `frame_index`。当前实现没有
`recording_segments` 表，段生命周期由路径、pending、截图行与分析租用关系共同表达；这是当前
实现事实；被否决的 staging 方案曾规划的 `recording_segments` 表不是现行 schema。

`screenshots` 继续用 `(segment_path, frame_index)` 唯一寻址。是否增加显式 segment 外键仍需另行
决定；现行 pending 表名称与列以
[03 数据模型](../03-data-model.md) 和版本化迁移夹具为准。

## 5. 被取代的 staging 方案

2026-09-16 前的候选流程是先写 staging JPEG、到边界后一次性构建分段，以多占一份磁盘换取恢复确定性；
它已被 [HEVC 分段决策](recording-frame-segments-hevc.md) §3 的捕获时直接追加取代，对应的启动对账表与
`SegmentBuilder` 接口草图不再保留，需要时见 Git 历史。

## 6. 清理流程

当前实现没有 `recording_segments` 表，按 `screenshots.segment_path` 聚合整段；只删除完整、非活跃、未被分析租用的分段。

1. 计算有效 screenshots 行的 `SUM(file_size)`，不用目录扫描计算容量；
2. 排除 pending / blocked 捕获、未收尾 MP4，以及被 `pending` / `processing` 分析批次引用的段；
3. 每小时检查，严格超过 `storage.recordingsLimitBytes` 后，从最旧 segment 开始清到上限减去 `min(1 GiB, 上限 / 2)`；每批最多 32 段或 64 MiB（单个超大段可独占一批），批间释放录制锁并可取消地等待 100 ms，详见[回落空间决策](data-recording-cleanup-headroom.md)；
4. 每批重新检查活跃集合，并在短事务内复查捕获 / 分析引用，软删除实际可删除段的 screenshots 行；
5. 提交后在事务外删除这些完整段文件，不删除事务跳过的段；
6. 删除失败或取消留下的无引用文件，由后续孤儿清扫在满足年龄条件且重新核对引用、身份后删除。软删除的逻辑字节不等于已回收的物理空间。

时间线卡片和 observations 不因像素被清理而删除；UI 应显示“该时段媒体已清理”。

## 7. 分析与打包发送

```text
AnalysisRepo 选出一批未分批帧并建批
  → AnalysisRepo.FramesForBatch 返回该批按 captured_at 排序的帧引用
  → analysis 等距采样到最多 15 帧，并受当前 Provider 图片上限约束；确定 max pixel size
  → Media.DecodeFrames 批量解码 JPEG/PNG/WebP bytes
  → 校验单张 ≤ 5 MiB、合计 ≤ 20 MiB
  → 构造 internal/ai.Request 的有序 text/image parts
  → provider client 按对应协议编码并发送
  → 请求结束后释放内存 bytes
```

不创建持久 zip、不复制到数据库、不把本地路径交给 provider，也不记录请求正文或图片。采样应在
解码前完成，避免先解码数百张再丢弃；同一 batch 内可用有界内存缓存，但它不是持久事实来源。

## 8. 验收条件

现行直接追加的恢复与收尾条件见 [HEVC 分段决策](recording-frame-segments-hevc.md) 和
[recording 执行册](../modules/recording.md)。本文边界的验收条件：

- 清理不删除活跃、pending 或分析租用中的 segment，崩溃后可继续；
- 录制占用最终收敛到上限，时间线文字仍保留；
- LLM 输入满足采样与 Provider 图片上限、单张 5 MiB / 原始合计 20 MiB，图片和路径不进入日志、审计表或备份；
- 各平台使用同一 repository / recorder 测试，只替换 Capture / Media 适配实现。
