# delivery — 安装与更新

## 用户结果与范围

用户能在干净机器上安装应用，经授权、Provider 配置、分类初始化产出首条时间线，
并安全升级且保留数据与授权身份。负责 F-L4、首次运行引导、分发验收、工程门禁与配套网页。
签名、公证、身份和更新可行性要早做有限实验，完整发行只组合已验收模块。
本执行册不授权生成、修改或发布 release 产物；实际发布须用户明确要求。
CLI / agent socket / MCP 归 [agent 模块](agent.md)，Chat 归 [chat 模块](chat.md)。

依据：[06 选型问题](../06-native-integration.md#66-选型时要回答的问题)、
[05 更新绑定](../05-interface-contract.md#权限系统与更新)、
[07](../07-privacy-security.md)、[风险 C-3 / M-3](../10-risks.md)、
[macOS 更新决策](../decisions/delivery-auto-update.md)、
[Windows 更新决策](../decisions/delivery-auto-update-windows.md)、
[macOS 签名身份决策](../decisions/delivery-macos-signing-identity.md)、
[Wails v3 GA 迁移](../decisions/wails-v3-migration.md)、
[Linux 安装包决策](../decisions/delivery-linux-packaging.md)。

## 当前状态与证据

实现进度：**部分实现**。除注明外，下表能力均在 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界) 的用户确认范围内
（无逐项记录）；**签名、公证、Authenticode 材料与 CI Secrets 未独立核验**。第三列只写自动化证据的边界与仍未验证的部分。

| 能力 | 当前实现 | 证据边界与未验证 |
|---|---|---|
| 工具链与构建 | Go 1.26.10、Wails v3.1.0；macOS `scripts/build-desktop.sh`（`DAYGO_DEV=1` 为 ad-hoc 签名开发包）；Windows `scripts/dev.ps1` 启动开发宿主，`scripts/build.ps1` 校验 EXE 与 `daygo_windows_native.dll` 同时产出，amd64 用 GCC MinGW、arm64 用 LLVM MinGW 与 MSVC ARM64，静态链接 C++ 运行时并检查 PE 导入与架构；Linux 默认 GTK4 / WebKitGTK 6.0，`DAYGO_LINUX_WEBKIT_TAG=gtk3` 回退旧栈 | — |
| 打包 | macOS：`scripts/package-macos.sh` 产出 Universal DMG，发布 job 用固定自签名证书（GitHub `release` 环境 Secret），上传前检查主程序与 Sparkle 架构、证书指纹与应用 DR。Windows：分架构 NSIS 安装器；`scripts/package-windows.ps1` 仅配置 Authenticode 时在封装前签 EXE 和两份 DLL、封装后签安装器，未配置时可生成未签名包，输出含 commit、大小、SHA-256 的清单 | v1.0.0–v1.0.2 发布任务的架构检查通过，[ARM64 CI](https://github.com/Jwz-git/Daygo/actions/runs/47036325134/job/144013330270) 检查了主程序与两份 DLL 的 PE 架构；发布身份与目标设备录屏无逐项记录 |
| macOS 应用图标 | 同包 `Resources/iconfile.icns` 为非空普通文件时留给 AppKit 加载，避免 Wails 再用内嵌 PNG 覆盖；路径未知、裸程序、资源缺失或空文件回退 PNG | 匿名 arm64 宿主两种路径各启动三个进程，缩短关窗等待后，主进程 footprint 中位数 79 → 45 MiB，写入合成 1080p 帧时 99 → 66 MiB（只计主进程）；真实 Dock 各缩放档位与损坏资源未核验 |
| Linux 桌面运行环境 | GTK 应用 ID 为 `io.github.jwz-git.Daygo`，GTK4 / GNOME 通过同名 desktop entry 找图标，本地构建用 [`install-linux-desktop.py`](../../scripts/install-linux-desktop.py) 注册。运行时需要 `secret-tool` 与 Secret Service 钥环（API key）、显式启用的 GNOME 46 捕获扩展（录制）、AppIndicator / StatusNotifier 宿主（托盘）；WebKit 沙箱被 AppArmor 拦截时见 [脚本说明](../../scripts/README.md#linux-startup-apparmor-and-webkit-sandbox) | GTK3 / GTK4 入口与 CLI 标签夹具在 `gate.sh` 中运行；desktop entry 注册夹具只能在 Linux 主机运行 |
| Linux 安装包 | [`package-linux.sh`](../../scripts/package-linux.sh) 仅生成 `Daygo-X.Y.Z-ubuntu-24.04-<arch>.deb`（amd64 / arm64），含桌面入口和图标，版本写入包与应用；不启用 GNOME 扩展，不实现应用内更新，见 [分发决策](../decisions/delivery-linux-packaging.md) | Debian 13 arm64 容器的替身程序打包夹具确认仅生成 `.deb`。[双架构 CI](https://github.com/Jwz-git/Daygo/actions/runs/47036264794)（`56198b3`）的真实打包、SHA-256、安装、动态依赖检查与卸载通过；真实桌面 G-host / G-native 无逐项记录 |
| 发布工作流 | [`publish-release.yml`](../../.github/workflows/publish-release.yml) 在 Release 发布后补齐缺失的 DMG / NSIS / `.deb`；正式版 macOS 与 Windows 资产齐备并用 Ed25519 签名后上传 `appcast.xml`，预发布跳过；缺 `SPARKLE_ED25519_PRIVATE_KEY` 时不上传 feed；手动重跑旧 tag 时沿用该 tag 的文件名和架构。appcast 发布不以 Developer ID、公证或 Authenticode 为前置条件，见[更新决策](../decisions/delivery-auto-update.md) | 资产选择与 appcast 字段有匿名夹具；[v1.0.0](https://github.com/Jwz-git/Daygo/actions/runs/47352952525)、[v1.0.1](https://github.com/Jwz-git/Daygo/actions/runs/49706790491)、[v1.0.2](https://github.com/Jwz-git/Daygo/actions/runs/49795579074) 由 Release 事件触发并成功，附件齐全。附件内容、签名与旧版原地更新未逐项验证 |
| 应用内更新 | macOS Sparkle 2（仅带 `daygo_updater` 标签的发行构建，开发构建显示不可用），询问、检查、下载、安装与失败都在 [Daygo 自绘的更新窗口](../decisions/delivery-auto-update.md#31-更新窗口)里，跟随应用语言与主题；Windows WinSparkle + NSIS，按 `windows-x64` / `windows-arm64` 分发。检查、下载与等待决定期间继续录制，真正安装重启前才复查所有权并收尾，失败拒绝重启（macOS 在更新窗口里说明原因）；Windows 更新模式最多等待 30 秒释放文件，UAC 取消或启动失败恢复录制；只有捕获所有者才能安装更新 | macOS 回调与更新窗口夹具、Windows x64 / ARM64 的匿名覆盖安装夹具通过；更新窗口另用匿名测试应用、本地 feed 与真实 Sparkle 2.10.0 走通升级、错签名拒绝、已是最新、取消下载、收尾失败与首次询问，未在 Daygo 发行包中验收；已发布旧版对新签名资产的实机升级无逐项记录 |
| Windows 安装器 | NSIS Modern UI 2，九语言；桌面快捷方式为完成页可选项，静默安装不新建；卸载只移除安装包拥有的文件，保留数据库、录制、设置、凭据与未知文件；依赖不可用返回 20、文件占用返回 10、更新缺目标返回 30；按安装注册表恢复旧目录，显式 `/D=` 优先 | [x64 / ARM64 CI](https://github.com/Jwz-git/Daygo/actions/runs/47036325134) 的匿名安装、原地升级、占用处理与卸载通过；真实设备上按安装范围验收无逐项记录 |
| 首次引导 | 新装且为写入实例时依次为欢迎 → 职业分类预设 → AI 服务（可跳过）→ 外观 / 语言 / 截图间隔 / 开机启动 → 屏幕录制授权（仅 macOS，触发重启前先写完成标记）→ 完成；任一步可跳过，读取失败或只读实例不显示；已有数据的库预置完成标记；测试页可预览且不写入 | 预览与入口样式只有前端单测 |
| 工程门禁 | `gate.sh` 与 [`core-checks.yml`](../../.github/workflows/core-checks.yml) 运行同一套检查，内容与跳过规则见 [08 §8.8](../08-testing-strategy.md#88-ci-门禁) | NSIS 编译与 Windows 执行不在该 CI 覆盖内 |
| macOS 编译检查 | [`macos-desktop-check.yml`](../../.github/workflows/macos-desktop-check.yml) 于 `macos-15` 以发行标签编译双架构宿主，再编译开发宿主与带 cgo 的测试 | 托管 runner [首跑](https://github.com/Jwz-git/Daygo/actions/runs/51042072414)（`ce82971`）通过。只证明编译与链接，不运行原生 smoke 与分段编解码测试 |
| 构建版本 | `internal/app.appVersion` 由 `build-desktop.sh`（`DAYGO_VERSION`）与 `Build-DaygoWindowsDesktop -Version` 以写包元数据的同一版本经 `-ldflags -X` 注入，版本只接受 `[0-9A-Za-z][0-9A-Za-z.+-]*`；开发构建为 `0.0.0` | **AUD-06 待核对**：发布包 `Info.plist` / Windows 版本资源与 `GetCapabilities.appVersion` 一致性未核对；Windows 脚本与 `test-build-flags.ps1` 未在 Windows 主机运行 |
| 配套网页 | `web/` 首次导入上游 `20d938c`，随后在 `4957729` 同步到 [`712b864`](https://github.com/AwayC/daygo-website/tree/712b864)。中英双语，下载按钮匹配最新正式版的 macOS 与 Windows 资产，失败时回退到 Release 页面。[部署](../../.github/workflows/deploy-web.yml)只手动触发 | 网页单测与无头浏览器测量见下。用户实际 Edge 环境的 CPU 占用与 macOS / Safari 未核验 |
| 仓库与文档 | 根 README 为简体中文，`readme/` 下另有八种语言；构建产物规则见 [构建目录说明](../../build/README.md)，Windows 构建依赖见 [脚本说明](../../scripts/README.md#windows-build-dependencies) | 翻译未做母语审校 |

**未实现**：opt-in 崩溃报告与遥测消费者；Linux 更新引擎（另行决策）；Windows 终端 CLI（§9.8 #25）。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| recording: 宿主 / 原生候选、收尾协议 | 桩适配层、签名布局、更新重启有限实验 | 06 §6.6 相关证据；原生形态决定前验证分发可行性 |
| providers: Secrets / 配置；data: 持久化 / 恢复 | 匿名安装状态、升级故障 fixture | 同签名重启 / 升级后的密钥与数据保留 |
| 已交付模块的状态 / 设置契约 | 引导编排和 Updater fake | 实际授权、Provider、分类、时间线能力均已验收 |
| 签名身份、干净设备及发布授权 | 只读检查和无发行副作用的实验设计 | 缺少任何必要条件时记录对应阻塞，不伪造通过 |

输出 update；交付 Updater fake / 原生、绑定、设置和事件 UI，app 编排更新停机。
recording 决定如何安全收尾，data 提供恢复能力；delivery 不重复实现捕获 / 数据库状态机。
首次引导调用各功能已有绑定，不新建另一套设置或授权路径。
data 负责遥测设置和载荷边界，delivery 接入 opt-in 崩溃报告及版本 / 会话关联，
禁止附带真实屏幕或 LLM 内容。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 提前身份 / 分发探针 | 记录身份和候选产物布局，具备授权后验证签名 / 公证及干净机器 Gatekeeper | 实际产物验证通过，捕获 / 钥匙串身份稳定 | 缺签名材料、未测机器或仅本机启动不能通过 G-native |
| 更新可行性 | 宿主候选下触发检查、取消、失败及更新重启 | 有可行更新路径，状态明确，先收尾或安全移交 | 关窗口被当退出、未收尾即重启失败 |
| 完整安装 | 干净机器安装 → 用户授权 → 配置 Provider → 首条时间线 | 功能真实可用，无默认服务或隐式上传 | 跳过必要能力验收、fixture 卡片冒充真实产出失败 |
| 真实升级 | 在旧构建中存匿名记录及测试密钥，再升级；插入失败 / 中断 | 数据、密钥和授权身份保留，失败路径可恢复 | 丢数据、重复授权未解释、无法恢复失败 |
| 崩溃报告 | opt-out / opt-in 下触发匿名故障 | 默认不上传，只含许可元数据，可关联版本 / 会话 | 屏幕、窗口标题、路径、密钥、payload 出现在报告失败 |

## 实现切片与集成

1. AUD-06：在下一个发布包上核对版本一致性，并在 Windows 主机运行 `test-build-flags.ps1`。
2. 崩溃报告：与 data 先定遥测设置和载荷边界，再接 opt-in 上报。
3. 发布打包是否依赖核心 CI 通过：属于发布流程变更，需用户另行决定。

## 验收、阻塞与回退

完成要求：签名、公证、干净机器安装与真实升级全部通过，更新路径不丢分段，
数据和身份保留，用户可关闭遥测。原生可行性探针通过仅解锁相应实现，不等于可发布。
签名身份 / 设备 / 发布授权缺失只阻塞相关实验或分发，其他模块可按契约继续开发。

回退：停止不可用的更新入口，按已验证更新恢复方案返回可运行构建；
schema 版本变动必须走 data 的备份恢复计划，不能仅替换二进制或删除数据库。
任何回退保留 pending 截图、已发布媒体与用户配置。

### Windows 打包验收单

以下各项必须记录 Windows build、CPU、commit、证书主体（不记录私钥信息）和产物清单 SHA-256；
任一项未执行都只能记为“入口已实现”，不能记为 Windows delivery 通过：

1. 在干净检出上按目标运行 `scripts/package-windows.ps1 -Version <x.y.z> -Arch <arch> -RunSmoke`。
   核对 `dist/Daygo-<x.y.z>-<arch>-installer.exe` 与对应清单（amd64 为 `dist/windows-package.json`，arm64 为 `dist/windows-package-arm64.json`）。
2. 有签名材料时，对构建目录的 `Daygo.exe`、`daygo_windows_native.dll` 和最终安装器分别运行
   `signtool verify /pa`；随后安装并对安装目录中的 EXE / DLL 再次验证，证明 NSIS 内层确实是
   已签字节。无签名材料只能验收 unsigned 本地测试路径。
3. 在对应架构的 Windows 11 干净用户上分别验证交互安装与 `/S` 静默安装；启动后确认
   DLL 可加载、通知区可重开窗口、录制可提交一帧。机器级与用户级安装范围若都准备提供，分别运行。
4. 退出 Daygo 后运行卸载（含 `/S`），确认二进制、快捷方式和卸载注册表项移除；应用支持目录、
   SQLite 和 Credential Manager 密钥必须保留，除非另有经过确认的数据删除入口。
5. 用前一版本写入匿名卡片、设置与测试凭据，再安装新版本；确认 schema 迁移、数据读回、密钥读取、
   捕获所有者锁和回退路径。升级中断必须能恢复，不得用删除数据库作为恢复办法。

此清单即 [08 §8.6.4 WD](../08-testing-strategy.md#864-wd真实-windows-分发矩阵) 的人工执行细化，
只覆盖 delivery 产物。Windows 发布还必须同时通过 recording 的 WC-1–8、DB-8 长时并发、
真实 Provider / Credential Manager 身份和长期观察；安装成功不能替代这些门禁。

## 验证记录

运行记录分别说明检查范围和跳过项。编译、安装器夹具与安装版升级各自验收。

- **核心 CI**。[Ubuntu 24.04 干净检出首跑](https://github.com/Jwz-git/Daygo/actions/runs/46607221703)（`51ee642`）成功。
  安装器 16 项中 12 项因 runner 无 `makensis` 或非 Windows 跳过，不记为通过。
- **Windows 安装器夹具**：`python scripts/windows-installer/test_installer.py` 在 Windows CI
  （[`windows-installer-check.yml`](../../.github/workflows/windows-installer-check.yml)）实跑，覆盖文件解锁后替换、
  占用超时保留、注册表目录恢复、显式 `/D=` 优先、缺目标返回 30、静默安装 / 卸载保留未知文件与 WebView2
  失败处理；非 Windows 主机上执行类用例跳过。载荷为匿名字节，不证明真实 WinSparkle / UAC / 跨版本升级。
- **macOS 更新回调**：[`native/darwin/updater-smoke.sh`](../../native/darwin/updater-smoke.sh) 用匿名回调调用
  生产 delegate 与更新窗口驱动，由 [`macos-updater-check.yml`](../../.github/workflows/macos-updater-check.yml) 下载固定 Sparkle
  框架执行；覆盖发现新版时继续录制、安装前收尾、失败拒绝与只恢复一次，以及驱动的每个状态、按钮回复、焦点策略和
  下发内容的字段类型。不启动真实安装器，窗口由录制器替代。
- **macOS 更新窗口**：[`native/darwin/update-window-smoke.sh`](../../native/darwin/update-window-smoke.sh) 用匿名文案绘制
  每个状态，检查按钮、尺寸与主题，可另存截图供查看；手动运行，不在 CI 与 `gate.sh` 内。
- **Linux 打包**：[`linux-package-check.yml`](../../.github/workflows/linux-package-check.yml) 在 `test`、`codex/**`
  推送与 PR 上于 Ubuntu 24.04 amd64 / arm64 运行 `test-linux-package.py` 与 `package-linux.sh 0.0.0`，检查元数据、
  安装、动态依赖与卸载。`test-linux-package.py` 与 `test-linux-desktop.py`
  不在 `gate.sh` 内，在 macOS 上因临时目录 `/private/var` 解析与 Linux 主机检查而失败。
- **构建参数与入口**：`python3 scripts/test-build-flags.py`（版本注入、非法版本拒绝、QA 标签）与
  `python3 scripts/test-entrypoints.py`（gofmt 门禁、文档检查范围、开发脚本清理范围）由 `gate.sh` 运行。
- **配套网页**：`npm --prefix web run test:unit` 与 `npm --prefix web run build`。2026-10-14 的 Edge 无头测量中，
  60 次滚轮的单核等效占用约 112% → 79%、周报悬停约 90% → 27%（每逻辑核计量，不是任务管理器整机 CPU%）。
