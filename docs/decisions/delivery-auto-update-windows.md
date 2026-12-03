# Windows 自动更新：WinSparkle 0.9.4 + NSIS

> **最新验收确认（2026-10-13，`test` / `bf49b34` 工作树）**：本文涉及的已实现能力及后续增量，
> 此前仍待验收的项目均由用户确认已验收，未附逐项运行记录；未实现项与待定设计保留。
> 下文旧日期的失败 / 跳过 / 未运行结果是历史记录，不倒填为通过；后续新改动需独立验收。
> 正式身份与签名材料的证据边界、统一范围见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

> 状态：GitHub Actions 已实现 Windows 安装器自动构建与上传；WinSparkle 客户端适配器已落盘。
> 发布工作流与客户端旧版到新版升级是两项独立验收，后者未附逐项运行记录。

## 决策

Windows 使用 WinSparkle 0.9.4、与 macOS 共用 HTTPS appcast 和 Ed25519 更新签名。更新载荷是现有
`package-windows.ps1` 生成的 NSIS 安装器；不新增第二套安装格式。构建脚本固定下载版本和 SHA-256，
NSIS 将 `WinSparkle.dll` 与 `Daygo.exe`、`daygo_windows_native.dll` 一起安装，三者在有 Authenticode
证书时均先签名再封装。

同一份 appcast 以 `windows-x64` 和 `windows-arm64` 分别提供目标安装器，沿用已发布版内置的更新地址和公钥。
旧 x64 进程继续原地升级到 x64；ARM64 首次安装独立包，后续由 ARM64 WinSparkle 选择同架构载荷。
WinSparkle 0.9.4 按当前进程构建架构匹配条目。 [选包源码](https://github.com/vslavik/winsparkle/blob/v0.9.4/src/appcast.cpp#L97-L124)

## 生命周期与安全

`win_sparkle_set_can_shutdown_callback` 只允许同时持有写锁和捕获锁的实例安装，并在返回允许前同步
停止 recorder、收尾活跃分段；随后 `win_sparkle_set_shutdown_request_callback` 走 Wails 真退出。
**2026-10-05 交接修正**：WinSparkle 0.9.4 的安装顺序是先启动安装器，再请求宿主退出，
不是等待宿主退出后才启动（[固定版本源码](https://github.com/vslavik/winsparkle/blob/v0.9.4/src/ui.cpp)）。
继续使用 WinSparkle 的下载、验签与原生 UI；`user_run_installer` 回调仅负责通过 ShellExecute
传入 `/DAYGO_UPDATE /D=<当前 EXE 目录>`，保持 NSIS 要求的 `/D=` 最后且不加引号。
启动失败（含 UAC 取消）立即解除更新录制闸门并恢复此前录制，不放行真退出；错误、取消和
关闭更新弹窗也清除检查状态，重复回调只恢复一次。成功启动后才接受 shutdown 请求，且只执行一次。
NSIS 更新模式在写入任何载荷前等待旧 EXE / DLL 释放，100 ms 重试，共享 30 秒预算；
超时保留旧文件并报原有占用错误，不强制结束进程。普通安装和卸载仍立即拒绝占用文件。
appcast 的 Windows enclosure 带 `/DAYGO_UPDATE`，让旧适配器也进入安装器等待路径；未显式
传入 `/D=` 时，在该安装包的注册表范围内恢复 `InstallLocation`，旧记录回退到 `DisplayIcon`
的目录，找不到有效旧安装则以 30 退出，不能在默认目录另建一份安装。
当前发布工作流提供 machine 安装包；此修正不将 user → machine 的跨范围迁移视为已验收，
也不从提权安装器自动启动常驻 Agent。安装后继续由用户从开始菜单打开。
更新安装器必须通过 Ed25519 验证；有 Authenticode 证书时再提供平台签名。2026-09-25 用户决定
不申请正式平台签名材料，发布工作流不再以 Authenticode 验证阻止 appcast 生成。
Ed25519 私钥只在本机钥匙串和受保护的 GitHub Actions Secret，客户端只包含公钥。无 Authenticode
时的真实安装与升级及后续安装交接增量于 10-13 用户确认已验收，未附逐项记录；feed 可用仍不能替代真机证据。

## 回退与验收

缺 DLL、公钥不合法或发布配置不完整时 factory 返回 nil，设置页明确显示此构建未配置安全更新，
不回退到未验签下载。完成状态要求 Windows 真机执行旧正式版 → 新正式版，验证 NSIS 替换、分段收尾、
锁重获、数据库、Credential Manager 密钥、通知区和卸载保留策略。
