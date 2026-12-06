# Linux 离散截图的多帧分段编码

状态：用户选择推进 HEVC / H.264 多帧分段；实现与验证边界见 recording 执行册。

## 决策

- 保留 GNOME 扩展的按需单张截图及隐私拒绝策略。仅替换取得像素后的存储；不启用连续捕获。
- Linux 适配层调用系统 FFmpeg / ffprobe 子进程，不使用 shell，不引入 cgo。依次实测 VAAPI HEVC、VAAPI H.264、软件 H.264（libx264）；缺依赖或探测全部失败回退独立 JPEG。软件编码限两线程、CRF 23 / veryfast；VAAPI 使用 QP 24（与 macOS 质量值不等价），均须真机验收文字可读性；不使用软件 HEVC，以控制常驻 CPU 成本。
- 探测用匿名合成帧，不发送屏幕数据；外部工具的 stderr 不进入日志或绑定错误。编解码输入仅为本地像素 / 已验证文件描述符，禁止网络协议。
- 每段一个有明确所有者的编码进程，逐帧写入，禁止在 Go 堆中攒满整段。偶数尺寸走 YUV420；奇数尺寸保留 JPEG，不裁剪像素。段内 1 fps，真实时间仍存数据库；关键帧间隔 30，600 帧 / 600 秒或尺寸 / 目录变化时收尾。
- 沿用普通非 fragmented MP4 与 `(segment_path, frame_index)`，活跃段禁止读取，收尾后按实际文件大小均摊。桥拒绝截图时收尾已接受帧；暂停 / 退出关闭输入并限时等待编码器；失败必须返回错误，不把损坏段标为成功。宿主退出时子进程必须退出。
- 旧 JPEG 可读，缺工具时旧 MP4 明确报不可读，不伪装为 JPEG。`EncodeVideo`（用户视频合成）仍未实现。
- 不自动转码历史文件，不修改数据库 schema、清理所有权或采样间隔。需要回退写入时，在 `NewCapture` 中将 `segments.disabled` 初始化为 `true`，保留 Linux `Media` 与 FFmpeg，直到历史 MP4 清理完毕；不要整体回退为只能读取 JPEG 的工厂。

## 验收

先使用匿名帧验证序号、分辨率滚动、脱敏帧、收尾超时、编码器不可用降级、旧 JPEG 与路径边界，再做真实 FFmpeg 编解码与 recorder / SQLite 闭环。纯 Go 门禁必须通过。GNOME 真机长时录制、VAAPI 驱动、CPU / RSS、屏幕文字可读性与实际压缩率须独立验收，不能从合成帧推定。

1.1 GB / 8 小时是按 390 KB × 2,880 帧估算的磁盘量，不是 RSS。帧间压缩收益依画面变化决定，不承诺 macOS 的估算体积；同一匿名序列比较 JPEG 和 MP4 字节数才是有效对照。

## 依据

- [FFmpeg 编码器文档](https://ffmpeg.org/ffmpeg-codecs.html)：VAAPI HEVC / H.264 与 libx264。
- [FFmpeg 容器文档](https://ffmpeg.org/ffmpeg-formats.html)：rawvideo 输入及普通 MP4 收尾。
- [已有分段契约](recording-frame-segments-hevc.md)、[Linux 捕获边界](recording-screen-capture-linux.md)。
