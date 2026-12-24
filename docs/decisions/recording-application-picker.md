# recording 跨平台应用身份解析与 ABI

> **状态：已决定并实现**（macOS / Windows 原生 ABI；Linux 见
> [Linux 单帧捕获](recording-screen-capture-linux.md)）。本文冻结「选择一个平台应用」「枚举已安装应用」与
> 「用已配置 ID 回查展示身份」的边界，不决定截图过滤本身。

## 1. 决定

### 1.1 选择路径

`PickApplication` 经 Wails 原生文件面板取得一个路径，再交给平台应用检查器校验。非应用输入会被拒绝。
路径只用于识别，不写入设置、不返回前端、不写日志。可本地化的面板文案由前端经 `SetNativeUiLabels` 下发
（[05 §5.5.1](../05-interface-contract.md#551-绑定方法目录)）。

- **macOS** 默认打开 `/Applications`，不指定标题或文件过滤器。旧版 Wails v2 面板加 `*.app` 过滤器时曾出现应用包灰显、不可选。
- **Windows**：Explorer 对话框以 `*.exe` filter 帮助选择，inspector 二次校验绝对路径、文件类型与存在性。
- **Linux** 使用 `*.desktop` 过滤器。[XDG 解析器](../../internal/platform/linux/application_linux.go)只接受已登记的桌面文件，返回 desktop ID 与名称，当前不返回图标。

macOS 和 Windows 的 `ApplicationInspector.InspectApplication` 调用 [`daygo_application.h`](../../native/include/daygo_application.h) ABI，
只返回 `ApplicationIdentity{ID, Name, IconPNG}`：

| | macOS | Windows |
|---|---|---|
| ID | `CFBundleIdentifier` | `win32.exe.sha256:<hex>`（规范化 `.exe` 最终路径的 SHA-256，路径本身不跨边界） |
| 名称 | 本地化显示名称 | 版本资源 `FileDescription` → `ProductName` → 文件名 |
| 图标 | `NSWorkspace.icon(forFile:)` | Shell + WIC |

这两端的图标格式为 64×64 PNG。`ListInstalledApplications` 只返回 ID 和名称，界面再按需分批调用 `DescribeApplications`。
截图端按同一种 ID 匹配。macOS 用 `SCRunningApplication.bundleIdentifier` 与 `NSRunningApplication.bundleIdentifier`，
Windows 对运行进程的规范路径计算同一哈希。

### 1.2 回查路径

设置只持久化 ID（[03 §3.3.5](../03-data-model.md#335-设置与-provider)），名称与图标每次读取时由
`ApplicationInspector.DescribeApplications` 解析：

- 解析不到的 ID **保留在列表中**，只回 `{id, name: "", iconDataUrl: ""}`，前端显示 ID 本身，不伪造名称；
- Windows 依次查本进程缓存、运行进程、`App Paths` / `Uninstall` 注册表。便携应用既未运行又无注册表记录时
  降级为 ID-only，不保存或猜测路径。

### 1.3 图标边界

图标是装饰，不是身份：无图标、编码失败或超过缓冲区时 `icon_png.len` 为 0，调用仍成功。
图标在离主线程的私有 bitmap 上绘制，不用 `DispatchQueue.main.sync`，避免与宿主主线程死锁。

### 1.4 Windows 枚举去重

ID 是规范化路径的哈希，同一程序在磁盘上存在两份时会产生两个条目，其中只有进程实际运行的那条能被截图端匹配。
枚举按以下规则收敛：

1. **来源优先级**：`App Paths` 先于 `Uninstall`。后者的 `DisplayIcon` 常被厂商钉在带版本号的目录上。
2. **先到者胜**：同一 ID 只保留一次，判定为同一程序的候选整条丢弃。
3. **「同一个程序」须三个条件同时成立**：显示名称、**文件名**、字节内容都相同。
   - 要求字节相同，使 Edge Stable 与 Edge Beta 保持可分别屏蔽；
   - 要求文件名相同，使字节相同的 `idle3.11.exe` 与 `pythonw3.11.exe` 不被合并；
   - 显示名称与文件大小作为前置条件，绝大多数候选无需读取内容。
4. **读不出来的候选不占位**，后面的同名路径仍会尝试。

判定不写入设置、不入库，只影响这一次枚举的输出。

### 1.5 Windows 名称读取

`VerQueryValue` 的 `puLen` **不是可靠的字数**：有的程序返回字节数，有的返回字符数。把它当字数会读过终止符，
名称带出相邻的字符串值。名称必须读到 NUL 为止，`puLen` 只用来限定读取范围。

## 2. 为什么不校验代码签名

签名完整性与截图过滤身份是两个问题。`SecStaticCodeCheckValidity` 验证 bundle 的 sealed resources，扩展或本地定制
修改过资源就会失败，而应用仍有稳定的 `CFBundleIdentifier`。实例：VS Code 被界面扩展修改资源后签名校验失败，
旧实现因此错误拒绝了仍能被 ScreenCaptureKit 识别并排除的应用。

[Dayflow 同类实现](https://github.com/JerryZLiu/Dayflow/blob/09b9c7eb8c738bbbaa504a6d285ef3d9c76d0af8/Dayflow/Dayflow/Core/Recording/RecordingPrivacyPreferences.swift)
同样直接使用 bundle identifier。Daygo 的截图函数在枚举可共享内容前后各检查一次前台，分段入口另做预检，见[隐私双保护](recording-screen-capture.md#62-隐私双保护)。

## 3. 职责与 ABI

- 原生层只做身份解析；对话框、取消、超时、DTO、去重和设置写入归 Go / Wails。
- 应用 ABI 为 **2.1**：调用方提供 identifier / name / icon buffer，原生层只写实际长度，不跨语言分配字符串，也不保留路径或指针。
  major 不匹配时 Go 侧握手明确拒绝旧 archive。
- 结果码为参数错误、ABI 不匹配、非应用、未找到和未分类原生错误；业务只按 `ApplicationError.Code` 分支。
  `ApplicationNotFound` 在 `DescribeApplications` 内部降级为 ID-only 条目，不上抛。
- macOS / Windows 禁用 cgo 时原生检查不可用，回查保留 ID。Linux 通过独立的 Go 实现枚举与回查，无须 `System`。

## 4. 验证边界

- **macOS** 以 `DAYGO_APPLICATION_SMOKE_PATH` 指定被测应用运行 [`TestApplicationInspectorSmoke`](../../internal/platform/darwin/application_smoke_test.go)。
  ABI 2.0 基线中，Calculator 返回 `com.apple.calculator` 与 6045 字节 PNG，按 ID 回查一致。
  被扩展修改资源的 VS Code 恢复识别为 `Code` / `com.microsoft.VSCode`，另有未签名测试包防止重新引入签名门槛。
- **Windows** ABI 2.1 选取 Edge 后按 ID 回查通过，图标为 2849 字节 PNG。同一窗口两张 1280×720 非黑 JPEG 对照中，
  基线可见 Edge，带该 ID 的 WGC 截图露出底层窗口。
- **枚举回归** 在 Windows 11 build 26200、RTX 3050 Laptop 上，两个 Edge 文件内容相同但文件 ID 和路径不同。
  进程实际使用 `App Paths` 的路径，选中 `Uninstall` 的版本目录副本无法屏蔽该进程。196 条候选在修复前后得到 87 → 86 项，
  唯一保留的 Edge 与运行进程 ID 一致，四个 Python 启动器仍各自独立。修正名称读取后，含非打印字符的名称从 3 个降到 0。
- [绑定夹具](../../internal/app/application_binding_test.go)覆盖取消、非应用输入、未解析 ID 与无 store。
  原生面板、真实列表、缺失 Bundle ID、helper / XPC、多 Space、多屏与快速切换只有[用户确认](../09-roadmap.md#911-本轮验收记录与证据边界)，无逐项记录。
  便携应用重启后未运行时的回查、图标分辨率和暗色观感未验收。主应用与 helper 可能使用不同 ID。

## 5. 回退

回退时同步撤销前端入口、`PickApplication`、`GetBlockedApplications`、`ListInstalledApplications`、`DescribeApplications`
及对应端口和应用 ABI，重新生成绑定。保留 `privacy.blockedApplicationIds` 和截图端的过滤逻辑，不清空屏蔽名单。
