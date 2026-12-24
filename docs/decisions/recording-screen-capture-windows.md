# recording 屏幕截屏（Windows）：DXGI/WGC 实现、差异与限制

> **状态：已决定并实现，Windows 为一等发布目标。** 用户确认的范围与限制见
> [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)，无 WC 逐项运行记录；发布授权仍须用户明确给出
> （[09 §9.8 第 18 项](../09-roadmap.md#98-待定设计清单)）。
>
> 本文只记录 Windows 的实现、与 macOS 不能忽略的差异以及缺口。ABI 字段以
> [`daygo_capture.h`](../../native/include/daygo_capture.h) 为准，跨平台单次调用契约见
> [屏幕截屏决策](recording-screen-capture.md)，分段编码见 [Windows 分段编码](recording-windows-segment-codec.md)。

## 1. 调用链

```text
platform.Capture.Capture(ctx, request)          与 macOS 相同的端口
  └─ internal/platform/windows                  cgo 桥
       └─ dg_capture_once(...)                  与 macOS 共用的 ABI
            ├─ 屏蔽名单为空：DXGI Desktop Duplication（不可用时回退 GDI BitBlt）
            └─ 屏蔽名单非空且 build 26100+：MSVC C++/WinRT helper，WGC SetWindowExclusionList
```

请求校验复用 `CaptureRequest.Validate()`，错误映射到同一套 `CaptureErrorCode`。
**平台差异全部落在原生层的能力上，不落在契约上。**

## 2. 已落盘的行为

1. 主监视器由 `EnumDisplayMonitors` + `MONITORINFOF_PRIMARY` 解析，再匹配 `IDXGIOutput1`；调用方不传显示器 ID。
2. `DuplicateOutput` → `AcquireNextFrame`。pointer-only 且像素全零的更新会被释放，并在**同一 timeout 预算**内继续等待，
   避免首次调用看似成功却得到黑帧。
3. 按 `DXGI_OUTPUT_DESC.Rotation` 旋转，再等比缩放到 `target_height`。
4. **GDI 回退**仅适用于空屏蔽名单。无法建立 DXGI 会话、单次 `AcquireNextFrame` 返回等待超时或有效桌面更新全零时可回退。
   循环开始时总预算已耗尽则返回超时，会话建立后的其他错误照常上报。仅光标更新全零时继续等桌面更新。
5. WIC 编码 JPEG；同目录 `.partial` 写入并 flush 后用 `MoveFileExW` 发布，**不覆盖已有路径**，目标存在时映射为 `io`
   （[单次调用契约 §3.1](recording-screen-capture.md#31-调用不变量)）。
6. 全部 C++ 异常在 ABI 边界内截获；`DAYGO_CAPTURE_DEBUG=1` 的阶段日志不含路径、窗口标题、应用标识或图像内容。
7. 名单非空时先检查 helper 与系统版本，不满足要求即 `privacy_unsupported`。支持时前台命中返回 `blocked`，
   后台目标窗口写入 `SetWindowExclusionList`，只接受达到配置 iteration 的帧。捕获前后 HWND 集合变化则丢弃并返回 `blocked`。
   [`blocked_process`](../../native/windows/Sources/daygo_windows_native.cpp) 按进程路径识别，不要求 AUMID。
   路径读取失败时函数返回未命中，不能假定所有身份解析失败都会触发拒绝。该情形须单独验证。
8. `windows && !cgo` 构建返回 `unsupported`。

## 3. 与 macOS 的差异——四条不能忽略

| 项 | macOS | Windows | 后果 |
|---|---|---|---|
| 画面级屏蔽 | `SCContentFilter(excludingApplications:)` | build 26100+ 的 `SetWindowExclusionList` | 更旧系统返回 `privacy_unsupported` 且不产生图片 |
| 前台应用标识 | Bundle ID | 规范化 exe 路径的 SHA-256 | picker 与运行进程使用同一算法，原始路径不进入前端或设置 |
| 屏幕录制授权 | TCC 预检 | 系统无对应授权 | 不会产生 `permission_denied` |
| 光标 | 尊重 `showsCursor` | **忽略** `DG_CAPTURE_SHOWS_CURSOR` | 不要假定 Windows 截图包含光标 |

旧系统按[单次调用契约 §2.3](recording-screen-capture.md#23-隐私失败关闭)失败关闭：不降级为只检查前台、不忽略屏蔽名单，
也不用 GDI 伪造窗口排除。

光标处置已决定（[09 §9.8 #21](../09-roadmap.md#98-待定设计清单)）：`ShowsCursor` 为**平台尽力而为**，Windows 置位是 no-op 且不报错。
合成 `PointerPosition` 留作可选增强。

**系统能力**：屏保状态经 `SPI_GETSCREENSAVERRUNNING` 观察转换，显示器变化用 `WM_DISPLAYCHANGE`。
Windows 没有 `NSApplicationActivationPolicy` 的同构 API，激活策略请求只做参数校验与幂等记录，窗口可见性由 app / Wails 层处理。
应用枚举与去重见[应用身份解析 §1.4](recording-application-picker.md#14-windows-枚举去重)。

**实例锁**：`LockFileEx` 实现与 POSIX `flock` 相同的两把非阻塞排他锁，争用映射为 `ErrLockBusy`，上层无需 Windows 分支
（[data 实例锁](data-locking.md)）。

## 4. 构建

命令、参数与依赖见 [`scripts/README.md`](../../scripts/README.md)。以下约束不能从命令看出：

- **工具链**：cgo ABI 用 MinGW-w64 C++17；WGC / 应用身份 helper 用 VS 2022 MSVC C++20 + Windows SDK 26100。
  单独构建原生库时可以跳过缺少 SDK 的 helper，`scripts/build.ps1` 和打包入口均要求 DLL 产出。
- **MinGW C++ 运行时必须静态链接**，否则 EXE 在加载期依赖不随包分发的 `libstdc++-6.dll`，在没有 MinGW 的机器上以
  `0xC0000135` / `0xC0000139` 启动失败。含 `-lstdc++` 的每一处 `#cgo LDFLAGS` 都要包在 `-Wl,-Bstatic … -Wl,-Bdynamic` 里，
  因为 cgo 会合并同包的 LDFLAGS；`-static-libstdc++` 对显式写出的 `-lstdc++` 无效。
- **DLL 与 EXE 同目录**：`daygo_windows_native.dll` 必须随安装器封装，宿主把 DLL 搜索路径限制在应用目录与 System32。
  配置 Authenticode 后，先签 EXE 和两份 DLL，再运行 makensis，最后签安装器。无证书时跳过平台签名。

## 5. 验证边界

两台 Windows 11 build 26200 开发机提供了不同的故障样本。

| 环境 | 观察与判断 |
|---|---|
| RTX 4060 Laptop | 首次为仅光标更新的全零纹理。在同一预算内继续等待，DXGI 返回 3840×2160 非零 BGRA，未走 GDI。 |
| RTX 3050 Laptop，装有虚拟 / 流式显示适配器 | 主输出 `DuplicateOutput` 返回 `DXGI_ERROR_UNSUPPORTED`（`0x887A0004`），空名单下经 GDI 取得非黑 JPEG。这只证明该机触发了回退。 |

WGC 实测中，屏蔽 Edge 后窗口从画面消失，露出底层窗口。另有分段写入、探测与解码闭环，以及静态链接后在不含 MinGW 的 PATH 下启动的记录。

未逐项验证：多屏切换与旋转、HDR、受保护内容、GDI 是否绕过保护、会话建立后的 `AcquireNextFrame` 错误码、全部 WC 竞态、
24 小时资源，以及干净机器上的安装与启动。矩阵见 08 [§8.6.3 WC](../08-testing-strategy.md#863-wc真实-windows-捕获矩阵)与[§8.6.4 WD](../08-testing-strategy.md#864-wd真实-windows-分发矩阵)。

## 6. 边界与回退

- 不得为了让 Windows 出图而放宽隐私规则：把 `privacy_unsupported` 降级成「只检查前台」或「忽略屏蔽名单」都直接否决。
- 不得为 Windows 引入第二套 `Capture` 契约、第二个 ABI 或平台专用 DTO。
- 回退：composition root 不注入 `windows.NewCapture()`，走 `unsupported` 路径。单独回退 GDI 时，把
  `DuplicationResult::kUnavailable` 当作 `kFailed` 处理即可。
