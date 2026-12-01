# delivery — 安装与更新

## 用户结果与范围

用户能在干净机器上安装应用，经授权、Provider 配置、分类初始化产出首条时间线，
并安全升级且保留数据与授权身份。负责 F-L4、首次运行引导与分发验收。
签名、公证、身份和更新可行性要早做有限实验，完整发行只组合已验收模块。
本执行册不授权生成、修改或发布 release 产物；实际发布须用户明确要求。
Chat 已有部分实现，见 [chat 模块](chat.md)；
Windows 安装器、安装升级及原待验收身份于 10-13 用户确认已验收，Authenticode 材料本轮未独立核验。CLI / agent socket / MCP 已移交
[agent 模块](agent.md)（基础实现已落盘）。

依据：[06 选型问题](../06-native-integration.md#66-选型时要回答的问题)、
[05 更新绑定](../05-interface-contract.md#权限系统与更新)、
[07](../07-privacy-security.md)、[风险 C-3 / M-3](../10-risks.md)。

## 当前状态与证据

2026-11-24 macOS 开发启动脚本将清理范围限定到当前检出的开发可执行文件。
在含空格的临时目录中以相对路径启动三个同名进程，分别模拟本检出、安装版和另一检出。
用真实 `lsof` 运行脚本，替换 Go / npm 启动步骤，只有本检出实例收到 SIGTERM。
入口夹具另校验匹配路径和信号目标。回退可撤销该启动脚本提交。

2026-11-20 Wails GA 迁移工具链基线（基于 `15b5b17`）：`go.mod` 和两端发布构建统一到
Go 1.26.10，桌面宿主此阶段仍用 Wails v2.15.0。macOS 26.0.1 arm64 / Go 1.26.10
在独立检出副本用 `npm ci` 和 `./scripts/gate.sh` 验证，Go overlay 仅隔离 v2 绑定生成的应用数据目录，
使用匿名目录与 `dist` 占位。Go 测试、三平台纯 Go 交叉构建、格式检查、300 项前端测试及
文档检查通过。Windows 安装器夹具 6 项通过，10 项需 Windows 主机而跳过。另在 Linux arm64
容器 / UTC / Go 1.26.10 以 `CGO_ENABLED=0 go test ./internal/...` 通过。此记录覆盖构建基线，
不作为 v3 宿主、发布签名或安装升级验收。回退可还原工具链提交后按旧 Go 版本重建。

2026-10-22 引导预览修正：测试页打开的引导预览在 AI 服务步骤按首次运行呈现——进入该步骤时已有的
服务不列出、直接显示两项选择，预览期间新添加的服务才计入；非预览行为不变。新增 2 条夹具
（预览 / 非预览），299 项前端单测与 `vue-tsc` 通过；未做浏览器视觉核对，真实 Wails 未运行。

2026-10-22 订阅入口调整：选择首屏两项加图标（订阅用已打包的 ChatGPT 标志，经 `DgIcon` 以模板色渲染；API Key 用现有 `key`）；
首次引导无服务时直接列出两项选择，绑定不可用的纯浏览器预览也一样；设置页 AI 服务列表分为
「ChatGPT 订阅」「API Key 服务」上下两组，订阅行不再显示固定端点；新增 `columnApi`、
`columnEmpty` 文案并同步九语言；新增 1 条引导页夹具，`providerSetup` 测试的文本读取忽略 svg 节点。
297 项前端单测与 `vue-tsc` 通过；未做浏览器视觉核对，真实 Wails 授权未运行。

2026-10-22 订阅表单样式统一：`ChatGPTForm` 与 `ProviderForm` 共用同一套卡片、标题
（添加 / 编辑 AI 服务）、两列网格、提示与带分隔线的底栏；选择首屏改为同样的卡片，返回行不再
重复标题。仅改样式与布局，不新增文案，授权 / 保存路径不变。296 项前端单测与 `vue-tsc`
通过；首次引导经同一 `ProviderSetup` 获得同样的订阅入口，其外层包裹卡片去掉边框与底色，
避免卡片套卡片。未做浏览器视觉核对（视觉由用户人工查看），真实 Wails 授权未运行。

2026-10-20 订阅直达授权：首次引导选择「ChatGPT 订阅」即调用授权，不再要求点击订阅
表单里的“继续”；同时移除“管理用量”链接。返回取消未完成授权；引导步骤自身的导航、
套餐使用确认与服务保存保持原有职责。与设置共用实现，夹具 / 浏览器及门禁记录见
[providers 验证记录](providers.md#验证记录)；真实 Wails OAuth 本轮未运行。

2026-10-20 选择层修正：首次引导的 AI 服务首屏只显示「ChatGPT 订阅」「配置API Key」，
点击后才挂载对应配置，返回恢复两项选择；与设置页共用 `ProviderSetup`。
293 项前端单测与两入口匿名浏览器检查记录见 [providers 验证记录](providers.md#验证记录)，
真实 Wails 与实际账号未在此次 UI 修正中运行。


2026-10-20 首次引导 AI 服务步骤改为复用 `ProviderSetup`，与设置页共用
「ChatGPT 订阅 / 配置API Key」和同一 Go 授权 / 保存路径；不另建设置或授权状态。
订阅入口及验证边界见 [providers 执行册](providers.md#当前状态与证据) 和
[接入决策](../decisions/providers-chatgpt-subscription.md)。此次不生成 release 产物，
真实 Wails 授权、升级后重启与长期调用单独待验收。


2026-10-13 审查补充：常规 push / PR 完整核心 CI 未接入；现有门禁的 `gofmt -l .`
不自动拒绝未格式化文件（AUD-03）。原 agent / chat 范围差异（AUD-05）
已于 2026-11-30 随取消版本分期关闭。能力接口版本固定为
`0.0.0`，未贯通包版本（AUD-06）。后续固定格式失败夹具、补 Linux 核心 / 前端 CI 与
生产入口 / 版本一致性验证；本次不修改发布配置、不生成或发布产物。

2026-12-01 门禁更新（`test` 工作树，macOS arm64）：`gate.sh` 改用 `scripts/check-gofmt.sh`，
Git 跟踪及未忽略的新增 Go 文件任一未格式化即非零退出，`.tmp/` 等忽略目录不计入；缺 `python3`
时末行列出跳过项；新增 `git diff --check HEAD`。先写 `test-entrypoints.py` 的 `GofmtCheck`
匿名临时仓库夹具（脚本缺失时 2 项失败），实现后 2 项通过，并在 `/bin/bash` 3.2 上复核失败 /
通过路径。新增 [`core-checks.yml`](../../.github/workflows/core-checks.yml)，在 Ubuntu 24.04
干净检出运行同一 `gate.sh`；本机无可用容器，Linux 实际运行待推送后由 CI 首跑记录。本机完整
`./scripts/gate.sh` 退出 0：Go build / internal 测试 / vet、`gofmt: clean (418 files)`、三平台核心构建、
前端 320 项 / typecheck / build、`git diff --check`、文档 0 问题、入口夹具 5 项；安装器 16 项中
10 项需 Windows 主机而跳过，不记为通过。发布工作流、
release 产物与签名配置未改（AUD-03）。回退为撤销本次 `build:` 提交。

2026-12-01 核心 CI 首跑（[run 46607221703](https://github.com/Jwz-git/Daygo/actions/runs/46607221703)，
`test` 推送 `51ee642`）：`ubuntu-24.04`（runner image 20261122.23.1）、go1.26.10 linux/amd64、Node
v22.23.5，`gate.sh` 用时约 4 分钟通过。Linux 主机 `CGO_ENABLED=0 go test ./internal/...` 中 26 个有测试
的包 ok、0 失败；`gofmt: clean (423 files)`；三平台无 cgo 核心构建；前端 320 项 / 0 失败 / 跳过、
typecheck、build；`git diff --check` 无输出；`check-docs` 74 篇 0 问题；入口夹具 5 项、构建参数夹具
4 项通过；安装器 16 项中 4 项源码契约通过、12 项因 runner 无 `makensis` 或非 Windows 跳过，不记为
通过。AUD-03 关闭；Windows 构建脚本、NSIS 编译与安装执行不在该 CI 覆盖范围内。

2026-12-01 文档检查范围：本机 `check-docs.py` 原用 `rglob` 扫全部 Markdown，把忽略目录 `.tmp/` 中
374 篇草稿一并检查计数（本机 448 篇、CI 74 篇）。现改为 Git 跟踪及未忽略的新增文件，不在 Git 工作树时
回退为全量遍历。`test-entrypoints.py` 新增 `CheckDocsScope` 匿名临时仓库夹具：忽略草稿带坏链接时
改前计 5 篇、报 1 处问题而失败，改后 4 篇 / 0 问题通过；未忽略的新增文档仍被检查。本机现为 74 篇，
与 CI 一致，macOS 自带 Python 3.9 可运行；非 Git 目录手动复核仍全量遍历。回退为撤销本次提交。

2026-12-01 构建版本注入（`test` 工作树，macOS arm64）：`internal/app` 的 `appVersion` 由常量改为
变量；`build-desktop.sh` 在设置 `DAYGO_VERSION` 时、`Build-DaygoWindowsDesktop` 总是以写包元数据的
同一版本追加 `-X github.com/Jwz-git/Daygo/internal/app.appVersion=<版本>`，版本只接受
`[0-9A-Za-z][0-9A-Za-z.+-]*`，否则在编译前失败。先写夹具：`TestCapabilitiesReportLinkerStampedVersion`
在 `-ldflags -X …=9.9.9-fixture` 下对常量实现失败（读到 `0.0.0`），改后通过，普通运行固定 `0.0.0`；
`test-build-flags.py` 新增注入与非法版本 2 项（改前失败），改后 3 项通过。用脚本生成的
`-s -w -X …=9.9.9-e2e` 实际链接 cgo `daygo_desktop,production` 宿主到 `.tmp/`，二进制含该值。
Windows 侧改动与 `test-build-flags.ps1` 新断言**未在 Windows 主机运行**；发布包中
`Info.plist` / 版本资源与能力接口一致性待下一个发布包核对（AUD-06）。v0.6.2 及更早安装包仍报告
`0.0.0`。未生成或发布 release 产物。回退为撤销本次提交。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

**当前“自动更新”的实现形式**：GitHub Actions 的 [发布工作流](../../.github/workflows/publish-release.yml)
在 Release 发布后检查资产，缺少时构建并上传 macOS DMG 与 Windows NSIS 安装器；正式版在两端资产
齐备并完成 Ed25519 签名后生成、上传 `appcast.xml`。预发布跳过 appcast；手动触发支持处理已有
Release。应用内 Sparkle / WinSparkle 是另一条客户端检查与安装路径，不能用工作流源码或资产上传
代替真实升级记录。

**配套网页（2026-10-07）**：`web/` 已替换为 AwayC/daygo-website 的固定源码版本，
包含静态匿名交互演示、本地字体与图标；按用户要求不扩展多语种，保留来源中英切换。
公开文案将 Dayflow 定位为设计参考，模型配置介绍为「自定义模型 / Custom models」。
下载按钮读取最新正式 Release，直接绑定已上传的 macOS arm64 DMG / Windows amd64 EXE；
发布新版本后刷新网页更新链接，资产未齐或接口失败时回退到最新 Release 页面。
构建 / Pages 项目路径与浏览器验证范围见本册验证记录和 [网页说明](../../web/README.md)。
网页构建独立于桌面应用交付。2026-11-07 将网页部署改为仅手动触发，刷新网页仍可获取最新正式版下载链接。

**2026-10-13 分支整合后的网页状态**：合入 `main` 的 `4957729`，保留 10-12 同步的来源
`712b864`；Dayflow 独立设计参考章节与图片已移除，页尾致谢保留。Release 下载与隐私文案
沿用本仓库实现，Pages 工作流新增手动部署所选分支的入口，普通 push 仍不触发部署。
范围见 [网页说明](../../web/README.md)，本轮整合验证见 [09 当前代码证据](../09-roadmap.md#当前代码证据)。

**2026-10-14 配套网页资源优化**：页面与时间线按需调度，重建销毁旧任务，离屏 / 页面隐藏
暂停动画、时间线生成与播放器；星空改为尺寸变化时绘制，标题渐变静态，状态灯使用透明度动画。
实现与专项验证范围见本册验证记录及 [网页说明](../../web/README.md#动画与资源占用)。
同日滚动增量将天空改为两个固定渐变层，日月位置通过 transform 移动，逐帧更新隔离在
背景叶节点；太阳 / 光晕 / 地平线雾固定暖色，不再写根节点天空变量。
后续 Edge 交互反馈增量移除 Lenis，使用原生滚动与约 30Hz 演示更新，时间线取消第二层缓动；
滚动时暂停循环装饰、停止流水线，静止 160ms 恢复。周报提示框内容与位置更新复用 / 合并，
高亮改为透明度；实测进程 CPU 与验收边界见本册最新记录。

实现进度：部分实现。已有 [Wails 开发配置](../../build/config.yml)、macOS / Linux 开发构建链，
以及 Windows 的 `scripts/dev.ps1` / `scripts/build.ps1` 入口；Windows 构建会校验 EXE 与必需的
`daygo_windows_native.dll` 同时产出。打包入口方面，`scripts/package-macos.sh` 产出签名 DMG，
`scripts/package-windows.ps1` 编译 Wails v3 宿主，按现有配置用 `signtool` 签 EXE 与 DLL，再由 NSIS 封装并签安装器。
Windows 流程先签 EXE 与原生 DLL，再用仓库内 NSIS 模板重新封装最终字节并签安装器；模板显式安装
`daygo_windows_native.dll`，同时输出带源码 commit、文件大小与 SHA-256 的验收清单。
`package-windows.ps1` 已在真实 Windows 上产出 v0.1.0 amd64 NSIS 安装包，并与 macOS arm64 DMG
一同发布到 GitHub Releases。该事实只证明发布资产存在，不自动证明其签名、安装、卸载或升级行为；
安装升级及后续已实现增量、安装程序内容、静默安装 / 卸载与干净机启动于 10-13 用户确认已验收；
逐项可复现证据未补录，正式签名材料本轮未独立核验。
2026-09-21 本机已安装的 Windows EXE 导入 `libwinpthread-1.dll` 并请求 `clock_gettime64`，
启动时出现入口点缺失；同一工作区当前 `build/bin/Daygo.exe` 的 PE 导入表不含该依赖。
Windows 开发构建和打包入口现用 `objdump -p` 拒绝导入未随包提供的 MinGW 运行时 DLL，
当时只验证构建产物的直接导入；重新构建与干净机器安装启动于 10-13 用户确认已验收，未附逐项记录。
2026-09-21 GitHub Actions 的 MinGW 构建被该检查拦下：EXE 仍导入 `libwinpthread-1.dll`。
Windows cgo 链接现将 `libwinpthread` 与 `libstdc++` 一起静态链接；本机强制重新链接的
`Daygo.exe` 导入表不含这三个被检查的 MinGW 运行时。CI 打包与干净机器启动的后续验收于 10-13 用户确认完成，未附 CI / 真机逐项记录。
Updater 已按 [macOS 决策](../decisions/delivery-auto-update.md)和
[Windows 决策](../decisions/delivery-auto-update-windows.md)接线：fake 契约、绑定、事件泵、设置 UI、
Sparkle / WinSparkle 适配器、共用 Ed25519 appcast、安装前 owner / recorder 收尾和 GitHub Release workflow
均已落盘。普通 macOS 开发构建不带 `daygo_updater` tag，诚实显示不可用；发行脚本才嵌入 Sparkle。
客户端 feed 指向同一正式 Release 的 `appcast.xml`。发布到 appcast 上传之间可能短暂返回 404；
2026-10-05 macOS 更新收尾延后：检查、下载、解压和等待更新决定继续录制，仅真正安装重启前
重新检查所有权并收尾，失败拒绝该次重启。匿名原生回调增量通过；真实下载 / 安装重启于 10-13 用户确认已验收（无逐项记录），
详见本册验证记录与 [macOS 更新决策](../decisions/delivery-auto-update.md#4-生命周期更新重启前的收尾硬约束)。
2026-10-05 修正 Windows 安装交接：自定义启动回调传入当前目录，安装器在更新模式下共享
30 秒文件释放等待预算；旧客户端由 appcast 更新参数进入同一路径，按安装注册表恢复旧目录。
UAC 取消 / 启动失败恢复此前录制，错误 / 取消 / 关闭回调解除检查状态；增量证据见本册验证记录。
预发布提升为正式版后，可按同一 tag 手动触发工作流并核验资产。现有身份下安装升级与首次引导
及原待验收正式身份的用户确认状态见本节开头；签名 / 公证材料本轮未独立核验；历史运行记录仍按下文原日期保留。
捕获文档历史静态库编译探针不构成发行身份或升级证据。
**2026-09-21：更新弹窗中属于我们的那句文案接入 i18n**（“只有持有捕获所有权的 Daygo 实例
才能安装更新”，此前是 `updater_bridge.m` 里的硬编码英文）。它随
[05 §5.5.1](../05-interface-contract.md#551-绑定方法目录) 的 `SetNativeUiLabels` 下发，
darwin 适配器经 `platform.UpdateCopySink` 接收并推给 Sparkle 的 delegate；`daygo_updater`
构建（含 Sparkle 链接）的 `go test` 当时通过；**真实拒绝路径的弹窗文案于 10-13 用户确认已
视觉验收**，未附逐语言截图或步骤。Sparkle / WinSparkle 自有对话框的文案由框架的 lproj 提供，按系统语言渲染，
不随应用内语言设置变化；本通道不覆盖它们。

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

1. 与 recording / providers 为 06 §6.6 的身份、签名、公证、升级问题建立可复现实验；
   用有限桩验证宿主形态是否可分发，不拖到完整产品交付。
2. 在更新方案决定前补 Updater fake、取消 / 失败 / 状态事件契约，
   固定安全重启调用顺序和中断 fixture。
3. 接真实 Updater，与 recording 收尾和 data 恢复共同验收；命令与产物操作遵循发布授权边界。
4. 复用已验收功能实现首次引导、更新设置 / UI 与 opt-in 崩溃接入，
   完整覆盖拒绝授权、无 Provider、只读实例和失败状态。
5. 明确本次发布范围，只收集完成模块；执行干净机器安装和一次真实升级，
   附长期验证状态，不按版本倒逼未完成模块伪报可用。

## 验收、阻塞与回退

完成要求：签名、公证、干净机器安装与真实升级全部通过，更新路径不丢分段，
数据和身份保留，用户可关闭遥测。原生可行性探针通过仅解锁相应实现，不等于可发布。
签名身份 / 设备 / 发布授权缺失只阻塞相关实验或分发，其他模块可按契约继续开发。

macOS Sparkle 与 Windows WinSparkle + NSIS 均已定稿并实现；真机可行性、原待验收签名身份与真实升级
G-native / WD 于 10-13 用户确认已验收，未附逐项运行或签名核验记录。Linux 引擎另行决策。后续 Chat / CLI 范围仍单独决定。
回退：停止不可用的更新入口，按已验证更新恢复方案返回可运行构建；
schema 版本变动必须走 data 的备份恢复计划，不能仅替换二进制或删除数据库。
任何回退保留 pending 截图、已发布媒体与用户配置。

### Windows 打包验收单

以下各项必须记录 Windows build、CPU、commit、证书主体（不记录私钥信息）和产物清单 SHA-256；
任一项未执行都只能记为“入口已实现”，不能记为 Windows delivery 通过：

1. 在干净检出上运行 `scripts/package-windows.ps1 -Version <x.y.z> -RunSmoke`；确认
   `dist/Daygo-<x.y.z>-amd64-installer.exe` 与 `dist/windows-package.json` 一致。
2. 有签名材料时，对构建目录的 `Daygo.exe`、`daygo_windows_native.dll` 和最终安装器分别运行
   `signtool verify /pa`；随后安装并对安装目录中的 EXE / DLL 再次验证，证明 NSIS 内层确实是
   已签字节。无签名材料只能验收 unsigned 本地测试路径。
3. 在未安装 Daygo 的 Windows 11 amd64 干净用户上分别验证交互安装与 `/S` 静默安装；启动后确认
   DLL 可加载、通知区可重开窗口、录制可提交一帧。机器级与用户级安装范围若都准备提供，分别运行。
4. 退出 Daygo 后运行卸载（含 `/S`），确认二进制、快捷方式和卸载注册表项移除；应用支持目录、
   SQLite 和 Credential Manager 密钥必须保留，除非另有经过确认的数据删除入口。
5. 用前一版本写入匿名卡片、设置与测试凭据，再安装新版本；确认 schema 迁移、数据读回、密钥读取、
   捕获所有者锁和回退路径。升级中断必须能恢复，不得用删除数据库作为恢复办法。

此清单即 [08 §8.6.4 WD](../08-testing-strategy.md#864-wd真实-windows-分发矩阵) 的人工执行细化，
只覆盖 delivery 产物。Windows 发布还必须同时通过 recording 的 WC-1–8、DB-8 长时并发、
真实 Provider / Credential Manager 身份和长期观察；安装成功不能替代这些门禁。

## 验证记录

- 2026-11-20 Wails v3.1.0 构建切片（基于 `c07a0cc`，Go 1.26.10）。从独立干净源码档案
  执行 `npm ci` 和 `./scripts/gate.sh`，含 304 项前端单测、三平台 Go 核心交叉构建、
  文档、入口分派和 NSIS 匿名夹具，结果通过。NSIS 6 项通过，10 项需 Windows 而跳过。
  Linux arm64 容器 UTC 纯 Go 测试通过。macOS 26.0.1 arm64 的 `DAYGO_DEV=1
  ./scripts/build-desktop.sh` 通过，ad-hoc 签名校验和 Bundle ID 核对通过。Windows amd64
  的 `CGO_ENABLED=0` v3 宿主交叉构建、资源生成和平台测试交叉编译通过。
  Debian 13 arm64 容器使用 GTK4 4.18.6 和 WebKitGTK 2.54.0 执行带 cgo 的
  `go build -tags production,daygo_desktop ./cmd/daygo`，输出可执行文件。
  匿名 macOS 开发包的 v2 → v3 → v2 演练在同一测试库中通过，v2 写浅色主题，
  v3 读回并写深色，再换回 v2 读到深色。覆盖设置库回读，安装、更新器、通知、
  TCC 和正式签名身份仍需安装版验收。

- 2026-11-20，`test` 的 `bc616cf` 在 Windows CI 上通过
  [安装器 16 项匿名夹具](https://github.com/Jwz-git/Daygo/actions/runs/44701388270)及
  [通知契约](https://github.com/Jwz-git/Daygo/actions/runs/44701388334)。同一提交的既有
  macOS 工作树保留了 v2 的 `node_modules`，首次 `./scripts/gate.sh` 因缺少 `@wailsio/runtime`
  而在 typecheck 失败。门禁增加直接依赖检查后，在同一工作树自动执行 `npm ci`，全套门禁
  通过，含 304 项前端单测。Windows CI 夹具使用匿名载荷，正式安装升级验收独立记录。

- **2026-11-07（Pages 改为手动部署；基于 `18162aa` 的 `test` 工作树，macOS arm64）**：
  网页工作流只订阅 `workflow_dispatch`，检出触发提交。核对桌面 Release 工作流无差异；
  `actionlint v1.7.12`、网页 24 项单测和构建、文档检查与 `git diff --check` 通过。
  未发布 Release 或触发真实 Pages 部署。后续从包含本次修改的提交创建发布 tag，
  撤销本次提交可恢复 Release 部署触发器。

- **2026-10-20（引导订阅入口；基于 `4e71575` 的 `test` 工作树，macOS arm64）**：
  输入为同一 `ProviderSetup` 在 AI 服务页与首次引导中的匿名 Wails 状态；预期同名入口、
  相同 OAuth / 首次套餐说明 / 模型选择 / 保存行为，不另建设置。
  真实 SFC 的 Chrome 匿名夹具分别完成保存读回，未确认时保存禁用，页面异常 0、无横向溢出，
  浅 / 深色截图已查看；九语言键检查与前端 290 项单测 / typecheck / build 通过。
  完整门禁、格式输出边界、凭据 smoke、真实账号 / Wails / Windows / 长期未验证项统一见
  [providers 验证记录](providers.md#验证记录)。未替换已安装应用，不生成 release。
  回退：先断开订阅，再撤销本次提交，无 schema 迁移。


2026-10-20（Windows 构建依赖文档，基于 `test` 的 `1a75381` 隔离工作树，Windows）：
核对 `windows-common.ps1`、`build.ps1`、`dev.ps1`、`native/windows/build.ps1`、
`package-windows.ps1`、Wails 配置及发布工作流，在 [脚本说明](../../scripts/README.md#windows-build-dependencies)
补全现有双编译器依赖（MinGW-w64 / binutils 与 MSVC C++）、SDK 26100、PowerShell、WebView2，
区分 NSIS / signtool / Python 的使用范围，并补充 PATH / SDK 检查和自动下载的 Wails / WinSparkle 说明；
根 README 增加入口。未调整工具链版本、构建脚本或依赖锁文件。
`python scripts/check-docs.py` 检查 71 个 Markdown、0 问题；`git diff --check` 通过。
本次仅核对源码与文档，未安装工具、执行完整原生编译或生成 release 产物，不新增 G-native 验收结论。
回退：撤回本次文档提交，不影响构建行为或用户数据。


2026-10-14（delivery 配套网页交互 CPU，`test`、基于 `fe01446` 的工作树，Windows，
Node 24.15.0 / npm 11.12.1，Edge 151.0.4129.86 无头，1440×900）：
用户报告实际 Edge 交互时 CPU 20%+；上一轮只量化主线程，不能据此认定该反馈已解决。
本轮用浏览器 CDP `SystemInfo.getProcessInfo` 的累计 cpuTime，读取独立测试 Edge 实例的
renderer / GPU / browser 等进程；不是 GPU 利用率。API 使用与字段通过实际返回值核验。
滚动先依次经过章节并等待，再输入 60 次、每次 120px 的滚轮事件，间隔至少 50ms，
最后等 500ms；周报悬停使用 90 次鼠标移动、每次等待 30ms，在可见格子之间切换。
实际采样时间受浏览器命令响应影响而不同，校验滚动确实发生。原 Lenis 的 0.9 倍滚轮
系数使路径末尾约 6469px，原生路径约 7200px；不把它们描述成同一距离 / 时长的严格实验。
一次性诊断脚本、CPU 输出与浏览器 smoke 只在本地 `.tmp/`，未纳入提交。

| 交互输入 | 基线采样毫秒 / renderer CPU 毫秒 / GPU 进程 CPU 毫秒 | 优化采样毫秒 / renderer CPU 毫秒 / GPU 进程 CPU 毫秒 |
|---|---|---|
| 60 次滚轮 | 6775 / 3896 / 3437 | 5293 / 1374 / 2292 |
| 90 次周报鼠标移动 | 4509 / 1780 / 1984 | 4099 / 484 / 478 |

按测试实例全部进程 CPU 秒除以实际墙钟秒计算的单核等效占用，滚轮约 112% → 79%，
悬停约 90% → 27%；这是每逻辑核计量，**不是 Windows 任务管理器整机归一化的 CPU%**。
GPU 进程 CPU 仍有消耗；无头 / GPU 渲染环境与用户浏览器可能不同，不据此推断用户
报告的 20%+ 已降至某个值。对照也尝试关闭视觉效果，收益不能归因到某个单独滤镜；
本轮保留既有静态玻璃 / 阴影，主要减少 JS 平滑滚动、重复提示内容与动画式高亮。

先固定限频只绘最终状态、隐藏恢复、滚动装饰合并 / 恢复与 tooltip 复用 / 销毁夹具，
首次分别因未限频 / 缺模块或导出而失败，未改这些期望；实现后
`npm --prefix web run test:unit` 24 项通过、0 失败 / 跳过，`npm --prefix web run build` 通过。
`npm --prefix web uninstall lenis --ignore-scripts --offline --cache .tmp/npm-cache`
按现有 npm 工具链同步 package / lock；未新增依赖或其它锁文件。
原生滚轮未 preventDefault、滚动装饰暂停 / 恢复、周报 tooltip 不重复插入内容 / 移出隐藏、
语言 / 尺寸重建后只有一个 tooltip 的本地真实浏览器检查通过；原有时间线生成 / 详情 /
播放器离屏、合成后台恢复、中英 / 紧凑布局与减少动态效果回归也通过，无 pageerror。
静止位置均为 0 个 rAF 回调、0 次 Canvas 重绘。限频是演示渲染预算，原生滚动不限制显示帧率。
生产 bundle 预览的桌面导航、语言持久化、下载回退与手机布局 smoke 通过，无 pageerror；
宿主 Python 文档检查（71 篇、0 问题）、`git diff --check` 与诊断路径忽略检查通过。
此前临时脚本关于 Lenis 实例的断言明确改为其不存在；生产 API 没有该调试对象契约。

本轮不运行 Go / 桌面前端完整门禁、macOS / Safari 或真实后台切换；不改变 G-native /
长期观察状态，未部署 Pages。回退：普通 revert 本次 `frontend:` 提交，恢复原锁文件与
滚动 / 悬停实现，无数据库迁移。用户 Edge 上的实际 CPU 阈值仍待同样交互复测。

2026-10-14（delivery 配套网页滚动开销，`test`、基于 `595aae1` 工作树，Windows，
Node 24.15.0 / npm 11.12.1，Edge 151.0.4129.86 无头，1440×900）：
输入为本地匿名页面，先到页尾等待 3.5 秒、回首页等待 1.5 秒，再从首页以 4 秒线性平滑
滚动至时间线舞台末尾 / 整页末尾；每条路径采样 4.6 秒，并校验实际滚动完成。
一次性 Playwright / CDP 脚本和 trace 仅保留在本地 `.tmp/`，不纳入仓库。
初次诊断直接调用睡眠中的 Lenis、未唤醒帧循环，实际没有滚动；该次指标无效，
修正唤醒并添加终点断言后才采集下列有效结果，不将无效样本记为通过。

| 4.6 秒滚动采样 | 基线主线程任务 / 样式重算（毫秒） | 优化主线程任务 / 样式重算（毫秒） |
|---|---|---|
| 首页 → 时间线舞台末尾 | 4280 / 3095 | 1250–1365 / 136–145 |
| 首页 → 整页末尾 | 4261 / 3243 | 1938–2083 / 791–809 |

临时冻结根节点天空变量的对照将时间线段样式重算降至 159ms，支持把该路径作为本轮重点；
移除 backdrop-filter 的对照没有显示额外主线程收益，保留现有玻璃效果。
实现只让背景叶节点逐帧变更 transform / opacity，跨色阶才替换两层背景；色阶区间
正反向与边界、重复帧不写样式、两层复用、日月运动 / 可见性先写正式夹具，模块缺失时
失败，实现后通过；另补 CSSOM 将 0 规范化为 0px 后仍不重复写 transform 的夹具，
最终 17 项单测通过、0 失败 / 跳过，未改既有期望。`npm --prefix web run build` 通过。
本地临时浏览器回归验证滚轮 / 导航唤醒、中英 / 宽窄重建、卡片生成 / 停滚后详情展开、
播放器离屏停止、合成后台暂停恢复、减少动态效果的手机布局；无 pageerror。
首页 / 重建后首页 / 夜景 / 手机的静止采样均为 0 个 rAF 回调、0 次 Canvas 重绘；
人工检查桌面时间线和夜景截图；生产预览验证桌面导航、语言持久化、下载回退与手机布局，
无 pageerror。文档检查（宿主 Python，71 篇、0 问题）与
`git diff --check` 通过，`git check-ignore` 确认诊断脚本被忽略。
基线采样一轮、双层优化采样两轮，表中范围体现波动；指标为本机浏览器主线程任务，
并非整机 CPU、GPU 或内存测量 / 性能保证；
仍有图表初次入场、时间线移动、绘制和合成开销。双层渐变改为叠层混色，太阳 / 光晕 /
地平线雾固定暖色；不是原逐帧配色的像素级等价。macOS / Safari、真实后台切换和
线上部署未复测，不提升 G-native / 长期观察。回退：普通 revert 本次 `frontend:` 提交。

2026-10-14（临时诊断清理，`test`、基于 `2a35294` 的工作树，Windows）：
按用户要求，将一次性浏览器性能诊断脚本移到本地忽略的 `.tmp/`，从跟踪文件中移除；
删除 README 中的仓库诊断入口，并将“不提交临时诊断脚本”写入 `AGENTS.md`。
性能优化实现与正式单元测试保留。`npm --prefix web run test:unit` 12 项通过、0 失败 / 跳过，
宿主 Python 执行文档检查（71 篇、0 问题），`git diff --check` 通过；
`git check-ignore` 确认本地诊断脚本被忽略。未改产品代码，未重跑构建 / 浏览器或部署。

2026-10-14（delivery 配套网页资源优化，`test`、基于 `9e83949` 的工作树，Windows，
Node 24.15.0 / npm 11.12.1，Edge 151.0.4129.86 无头，桌面 1440×900 / 手机 390×844）：
输入为匿名网页演示，预期为静止后无持续 JS 帧 / 画布重绘、反复重建不累积旧循环，
滚动与生成完成仍触发原演示，离屏 / 页面隐藏暂停后可恢复。先固定帧调度 / 任务所有权
夹具（实现缺失时失败），实现后 12 项单测全部通过，未修改这些期望；另一个新浏览器用例
暴露“停滚后新卡片不再展开”（0 个播放器，期望 1），补生成完成回调后通过；
该临时浏览器断言在本地诊断脚本中保留，正式单元夹具保留在 `web/tests/motion.test.js`。

基线与优化均由本地临时 Playwright 诊断脚本在 Vite 开发服务采样，先等 2.5 秒，
再用 3 秒窗口统计 rAF 回调 / Canvas clearRect / CDP `TaskDuration` 增量；Release API
用 503 匿名夹具替代，排除外部网络波动。基线只采集指标，优化同时执行新增行为断言；
每侧一轮对照如下，重复优化测量有波动，不视为统计性能保证。诊断脚本曾随 `2a35294`
提交，随后按用户要求移到本地忽略目录，不再跟踪；本条保留实际运行方法与测量结果。

| 位置 / 输入 | rAF 回调（基线 → 优化） | 画布重绘（基线 → 优化） | 主线程任务毫秒（基线 → 优化） |
|---|---|---|---|
| 首页静止 | 362 → 0 | 181 → 0 | 604 → 19 |
| 6 次中英切换、4 次跨紧凑断点调整后回首页 | 2160 → 0 | 180 → 0 | 634 → 4 |
| 下载区夜景静止 | 2184 → 0 | 182 → 0 | 762 → 4 |
| 手机、减少动态效果 | 未采基线 → 0 | 未采基线 → 0 | 未采基线 → 1 |

`npm --prefix web ci`、`npm --prefix web run test:unit`（12 通过、0 失败 / 跳过）、
`npm --prefix web run build` 通过。浏览器脚本验证滚轮 / 导航唤醒、反复重建、流水线页面隐藏
暂停与恢复、时间线积压卡片完成、停滚后展开、播放器离屏停止、手机与减少动态效果，
无 pageerror；页面隐藏为合成 `document.hidden` / `visibilitychange`，不替代真实后台切换。
另以生产 bundle 预览验证桌面导航、中英切换持久化重载、下载失败回退和手机重建，
无 pageerror。临时生产脚本最初要求锚点误差 <5px，在周报出现 28.8px 偏移而失败；
明确改为章节标题位于视口顶部 ±100px 的可见性要求，原因是匿名异步演示会改变章节高度，
页面没有像素对齐契约；此检查通过，不能据此声称精确锚点对齐。
`scripts/check-docs.py` 经宿主 Python 执行（71 篇、0 问题），`git diff --check` 通过。

证据仅量化本机浏览器主线程任务时间，未测整机 CPU / GPU / 内存；优化保留有限的可见动画。
未运行完整 Go / 桌面前端门禁（本次只改独立 `web/` 与文档）、macOS / Safari、真实后台切换
或 Pages 部署；不改变 G-host / G-native / 长期观察状态。回退：普通 revert 本次 `frontend:`
提交，无数据库迁移；网页需部署后线上才生效。

2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
安装 / 升级、macOS 延后收尾、Windows 安装交接与取消 / 失败恢复、安装器、CI / feed / 网页部署和此前待验收的 G-native 身份，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

2026-10-09（仓库 README，`test`、基于 `6123710` 的工作树，macOS arm64）：
下载与上手步骤前置，精简重复介绍，按现有打包入口修正 Windows 安装包名与模型试用入口；
官网入口按仓库主页 / Pages 配置改为 `https://jwz-git.github.io/Daygo/`，HTTP HEAD 为 200。
根目录保留简体中文，`readme/` 收纳英文并新增繁体中文、日文、韩文、德文、法文、
西班牙文与巴西葡萄牙文。九页均用居中的语言导航，当前语言加粗；移动后的图片、设计文档、
许可与开发脚本链接同步修正。Dayflow 仅在页尾作为启发来源提及，不再作为项目定位。

`python3 scripts/check-docs.py` 检查 69 篇 Markdown、0 处问题，`git diff --check` 通过。
临时标准库 HTMLParser 检查九页共 135 个本地 HTML 引用均存在，逐页验证语言栏居中、
八个跳转目标完整、当前语言唯一、图片具有 alt 及 Dayflow 只出现在页尾。
模型试用标签按各语言包核对，参数 / 文件名与当前设置、发布脚本及公开 Release 资产核对。
本轮是文档与检查入口路径调整，未重跑完整 Go / 前端门禁、真实桌面或安装升级；
不改变模块及 G-native 验收状态。翻译未作母语审校；回退可独立撤销本次提交。

2026-10-07（网页下载，delivery 配套网页能力，`test`、基于 `d054d69` 的工作树，
macOS 26.0.1 / arm64，Node 25.2.1 / npm 11.6.2）：下载按钮自动读取最新正式 Release，
按现有发布命名绑定 macOS arm64 DMG 与 Windows amd64 EXE；初始化、资产未齐或接口失败
均保留最新 Release 页面回退。仅发一次公开元数据请求，不带凭据，8 秒超时，不固定版本。

先添加匿名输入 / 期望夹具，首次运行因生产模块尚未创建失败；实现后未修改期望，
`npm --prefix web run test:unit` 7 项通过、0 失败 / 跳过，覆盖新版本、平台与资产状态、
错误地址、草稿 / 预发布及网络 / JSON / HTTP 失败。`npm --prefix web run build` 通过。
`gh release view --repo Jwz-git/Daygo --json tagName,isPrerelease,url,assets` 确认当前为 v0.3.2，
生产解析函数请求真实公开接口取得两个资产地址；对地址仅执行 HEAD、跟随重定向后均为 HTTP 200，
大小分别为 13,416,591 与 16,362,747 字节，未下载或运行安装包。

Codex 内置浏览器在 `/Daygo/#download` 检查首页与页尾共三处链接，均指向 v0.3.2 对应资产；
中英切换保留绑定，下载区截图布局通过，英文 Windows 按钮的实际标签为 `Windows`。
初次英文等待探针用了不存在的 `Download for Windows` 标签而超时，改按实际 DOM 文案核对，
未改页面文案迎合探针。部署工作流新增网页单测后再构建，仍仅由正式 Release 发布触发。

`./scripts/gate.sh` 通过：Go build / internal 测试 / vet、三平台核心交叉构建、
前端 257 项单测（0 失败 / 跳过）/ typecheck / build、Markdown 与安装器匿名夹具检查；
Windows 安装器 5 项通过、10 项执行检查因非 Windows 主机跳过。单独 `gofmt -l .` 无输出。
真实新版本发布、Pages 部署与安装未执行，不提升桌面 G-native 验收状态。
后续安装器命名改变须同步解析规则；接口限流 / 不可用时可从 Release 页面下载。
回退可撤销本次网页下载提交，线上回退仍重跑旧 Release 的网页部署工作流。

2026-10-07（配套网页文案，`test`、基于 `8a3a9ce` 的工作树，macOS 26.0.1 / arm64，
Node 25.2.1 / npm 11.6.2）：按用户澄清，将介绍区、首页、页脚与 HTML description 统一为
「设计参考 / design inspiration」，卡片标签改为「设计参考 / 本项目」，保留 Dayflow 致谢链接。
模型介绍标题改为「自定义模型 / Custom models」，中英及 HTML 静态回退一起更新。
`npm --prefix web run build`、`python3 scripts/check-docs.py`、`git diff --check` 通过。
在 Codex 内置浏览器刷新 `/Daygo/` 生产预览，核对两种语言的介绍正文、标签、首页与页脚；
隐私区显示「自定义模型 / Custom models」，截图检查文字与卡片布局通过。
本轮 Dayflow 文案修改后执行 `./scripts/gate.sh` 通过（前端 257 项单测，0 失败 / 跳过；
安装器 5 项通过、10 项 Windows 执行跳过）；其后仅追加模型标题与文档，重新验证网页构建与文档。
本次只改配套网页文案，真实 Pages 部署未执行；回退可撤销本次文案提交。

2026-10-07（配套网页替换，`test`、基于 `5148917` 的工作树，macOS 26.0.1 / arm64，
Node 25.2.1 / npm 11.6.2，Chrome 154.0.8037.98）：导入
[AwayC/daygo-website 固定 commit](https://github.com/AwayC/daygo-website/tree/20d938c354bdf02c142f89a98d01ee2be7461287)
的页面、17 个源码 / 字体 / 图标文件与 18 个 public 资源，删除旧 WebGL / GSAP 页面实现。
源码仅调整中英隐私说明，明确截图发送给用户配置的 AI；public 逐文件字节与来源一致。
按用户本次明确要求不扩展多语种；保留来源中英切换及本机记忆，更新锁文件，移除来源的
本地 `gh-pages` 推送命令，沿用现有正式 Release 的 Pages 部署入口。

`npm --prefix web ci`、`npm --prefix web run build` 通过；产物放在本地静态服务器的
`/Daygo/` 子路径，用系统 Chrome / Playwright 无头检查 1440×1000 与 390×844 视口：
一级章节、卡片点击详情、日报匿名内容、周报图表悬停、对话匿名应答、中英切换后的刷新读回、
三处 Release 链接、手机紧凑布局与全页无横向溢出通过，0 脚本错误 / HTTP 失败。
普通动画下另核对首屏下载按钮、下载导航、夜间天空与应用深色外观；截图人工检查首屏、
时间线详情、周报与手机首屏。验收计数限于 `body > main > section`（演示内部另有 main），
下载导航按下载区进入视口验收，不要求文档底部严格吸顶；初始探针的更严定位断言超时，
实际桌面定位距顶 20px、下载区可见，未修改页面代码以迎合探针。

首次完整门禁因新增设计说明文件缺失而在文档链接检查失败，补齐文件后重跑
`./scripts/gate.sh` 通过：Go build / internal 测试 / vet、三平台核心交叉构建、
前端 257 项单测（0 失败 / 跳过）/ typecheck / build、60 篇 Markdown 检查；
Windows 安装器 15 项夹具中 5 通过、10 项执行检查因非 Windows 主机跳过。
单独 `gofmt -l .` 无输出、`git diff --check` 通过。网页演示不访问真实活动、数据库或 Provider；
真实 Pages 部署、Safari / Firefox 及移动设备未运行，不提升 G-native 或桌面用户闭环状态。
回退可撤销本次网页替换提交；线上回退仍重跑已验证旧 Release 的部署工作流。

2026-10-05（macOS 更新收尾时机，`test`、基于 `9b7d1be` 的工作树，macOS 26.0.1 /
arm64、Apple clang 17.0.0、Sparkle 2.10.0）：用户要求更新等待期间不禁止录制。先添加
[`native/darwin/updater-smoke.sh`](../../native/darwin/updater-smoke.sh)，用匿名回调输入调用
生产 Objective-C delegate；旧实现失败于“发现新版必须保持录制与启动闸门不变”，期望未修改。
修正后后台 / 交互 / 信息检查、下载 / 解压选择、等待退出安装、跳过 / 取消、安装前收尾、
收尾失败拒绝与可重试、安装所有权复查、报错后只恢复一次的断言通过。
`go test -tags daygo_updater ./internal/platform/darwin ./internal/app` 通过，实际链接固定框架。
框架内部安装驱动的动态 selector 实验因方法未暴露失败，已移除，不计为驱动运行通过；
实际调用次序只按固定版本官方源码核对。夹具没有启动更新调度器或安装进程，不访问网络、
屏幕、真实数据库或密钥。最终 `6c9036b` 工作树的 `./scripts/gate.sh` 通过：Go build /
internal 单测 / vet、三平台核心交叉构建、前端单元 / typecheck / build、59 篇 Markdown 检查
与 15 项安装器夹具（5 通过、10 项 Windows 执行跳过）；单独 `gofmt -l .` 无输出，
`git diff --check` 通过。新增 macOS 回调 CI 入口，YAML 解析与 shell 语法检查通过；
提交 `0ef97f7` 的 [运行 37326739692](https://github.com/Jwz-git/Daygo/actions/runs/37326739692)
在 `macos-15-arm64` runner 成功下载固定 Sparkle 框架、编译并执行全部匿名回调断言。
该 CI 仍未启动安装器或真实捕获。真实 Wails 检查 / 下载 / 安装重启、
持续截图与 G-native 增量尚未运行，不提升历史用户验收范围。回退可还原本次桥、夹具与文档，
不改变 schema、设置、证书或 feed；本次不替换已安装应用、不生成或上传 release 产物。

2026-10-05（Windows 更新交接，`test`、基于 `051bc5f` 的工作树，macOS arm64 / Go 1.25.6，
NSIS 3.12、Python 3.9.6）：核对 WinSparkle 0.9.4 固定版本源码，确认其先启动安装器、后请求
宿主退出，且启动失败不触发 error callback。先固定 owner / 收尾失败拒绝、启动失败恢复一次、
成功交接不恢复、取消后可重试、检查复位与并发发现 / 关闭的匿名 Go 夹具；新增 session 实现前
测试因缺类型失败。先固定 appcast 更新参数和五项 Windows 运行夹具，原生成器因缺
`sparkle:installerArguments` 失败，未改期望。修正后 `CGO_ENABLED=0 go test
./internal/platform/windows ./internal/app`、`go test -race ./internal/platform/windows`、
`GOOS=windows CGO_ENABLED=0 go test -c -o /tmp/daygo-windows-updater.test.exe
./internal/platform/windows` 与完整 `./scripts/gate.sh` 通过：Go / vet / 无格式输出、三平台
核心构建、前端类型 / 255 项单元（0 失败 / 跳过）/ 构建、59 篇 Markdown 链接检查均通过；NSIS 两种范围编译、
缺 DLL 拒绝封装、九语言与 appcast 夹具通过（共 15 项，10 项 Windows 执行夹具在本机跳过）。
更新期占用等待、超时保留、InstallLocation / 旧 DisplayIcon 恢复、显式路径优先与缺目标拒绝
已接入 Windows CI；结果见同日下方追加记录。未运行真实 WinSparkle 下载 / 验签、
UAC 与旧正式版 → 新正式版升级，不提升 G-native / WD；当前机器级 feed 不构成跨安装范围迁移
验收，成功安装后仍由用户启动应用。回退可反向应用本次 updater / NSIS / appcast 补丁；
不变更数据库或凭据，不生成 / 上传发行产物。

同日补充（更新回调 ABI）：提交 `eecc934` 后追加 `GOOS=windows CGO_ENABLED=0 go vet
./internal/platform/windows`，发现 installer callback 的 `uintptr → unsafe.Pointer` 转换
被目标平台 vet 拒绝。改用与 WinSparkle `const wchar_t *` 一致的 `*uint16` 入参，补充通过
Windows 系统回调跳板解码含空格 / 中文的路径及空指针恢复夹具；不调用真实安装器 / 原生 UI。
该项纳入 Windows CI 的测试与 vet；本机交叉 vet / 测试编译通过，Windows 执行结果见下方追加记录。

同日 Windows CI 追加（`eecc934`，`windows-2025` amd64 / Go 1.25.0 / Python 3.12.10 /
NSIS 3.13.0，[运行 37320678692](https://github.com/Jwz-git/Daygo/actions/runs/37320678692)）：
PowerShell 打包脚本语法检查、`python scripts/windows-installer/test_installer.py` 的 15 项全部
通过（0 失败 / 跳过），包括实际等待文件解锁后替换、持续占用超时保留三个旧文件、
InstallLocation 与旧 DisplayIcon 恢复含空格目录、显式 `/D=` 优先、缺目标返回 30；
`CGO_ENABLED=0 go test ./internal/platform/windows` 通过。载荷为临时目录里的匿名字节，
注册表与快捷方式采用唯一夹具身份并清理；此运行不证明真实 WinSparkle / UAC / Wails 退出
与完整 WD 升级，也不将 user-scope 运行夹具写为 machine-scope 实际安装通过。

同日最新代码复验（`339a8cd`，同类 Windows 环境，
[运行 37321051595](https://github.com/Jwz-git/Daygo/actions/runs/37321051595)）：15 项安装器夹具
再次全部通过（0 失败 / 跳过）；`CGO_ENABLED=0 go test ./internal/platform/windows` 与
`go vet ./internal/platform/windows` 通过，包含实际调用 Windows 回调跳板传递 UTF-16
空格 / 中文路径，以及空指针拒绝并恢复录制的两项夹具。该运行使用本次修正后的指针入参；
仍未调用真实 WinSparkle / ShellExecute 安装器，不扩大上述真实升级验收范围。
最终文档同步另跑 `python3 scripts/check-docs.py` 与 `git diff --check`，均通过。

2026-10-03（仓库忽略规则，`feature/plan`、基于 `31cf614` 的未提交工作树，macOS arm64，
Git 2.50.1 / Python 3.9.6）：移除整目录 `build/` 忽略，按实际输出目录排除构建产物；
依赖 / 缓存规则覆盖 `web/`，收窄 `testdata/` 例外并补齐 SQLite 旁路文件与签名材料忽略。
先固定 187 条匿名路径的忽略 / 可跟踪预期，再在临时 Git 仓库运行
`git check-ignore --no-index --verbose --non-matching -z --stdin` 与 `git add --all`；
修改前发现依赖漏忽略、构建资源误忽略及夹具例外过宽，修改后全部预期通过，845 个已跟踪
路径均未被新规则隐藏。真实工作区未暂存，`web/` 的未跟踪依赖噪声消失，其磁盘文件未改动；
`python3 scripts/check-docs.py`（57 个 Markdown，0 处问题）与 `git diff --check` 通过。
仅覆盖 delivery 工程规则，不运行完整应用 / 原生门禁，不改变 G-native / WD 验收状态，
不读取真实数据或密钥、不生成发行产物。规则边界与复核命令见 [构建目录说明](../../build/README.md)；
回退仅需反向应用本次 `.gitignore` 与说明文档的补丁，不涉及用户数据。

2026-10-02（macOS，`test` 未提交工作树，配套网页）：新增
[网页部署工作流](../../.github/workflows/deploy-web.yml)，正式 Release 发布后检出对应 tag 的
`web/`，独立构建并通过 Pages artifact 部署；草稿、预发布、普通 push 不部署。
删除本地强制推送 `gh-pages` 的入口；配置与回退见 [网页说明](../../web/README.md)。
本次不发布 Release；代码按用户要求提交到 `test` 并将 `main` 快进到同一提交。
GitHub Pages 设置、环境 tag 放行及真实部署仍未验证，
不提升 G-native 或应用安装升级验收状态。
本机命令：`npm --prefix web ci`、`npm --prefix web run build`、
`python3 scripts/check-docs.py`（57 个 Markdown、0 处问题）和 `git diff --check` 通过；
构建 HTML 的脚本与 favicon 为相对路径。首次 `actionlint` 下载未完成而停止；改用
`GOPROXY=https://proxy.golang.org` 后，`actionlint v1.7.12` 检查网页工作流通过。
正式 / 预发布事件分流与 Pages 部署未在 GitHub Actions 实跑。
提交前 `./scripts/gate.sh` 通过（208 项前端测试、类型检查、构建、Go 检查、三平台核心
交叉构建及文档检查）；安装器夹具 4 项通过、5 项因需要 Windows 跳过。
macOS 构建仍出现原生库目标 14.0 与链接目标 11.0 的版本警告。

2026-10-02（macOS「安装并重启」不重启）：用户反馈点击 Sparkle 的「Install and Relaunch」后应用
不重启，手动从状态栏退出后才完成重启。根因：macOS 适配层的 `SetInstallCallbacks` 丢弃了
`requestShutdown`，Sparkle 代理也未实现决策 §4 指定的 `updaterWillRelaunchApplication:`；
Sparkle 随后的 `-[NSApp terminate:]` 经 Wails 进入 `OnBeforeClose`，`quitAllowed()` 为 false，
被当作 Cmd+Q 软退出只隐藏窗口，进程不退出，安装器一直等待。修复：新增可选端口
`UpdateRelaunchAuthorizer`，Sparkle 在 `updaterWillRelaunchApplication:` 时经 cgo 回调
`authorizeUpdateRelaunch`，只把这一次终止标为真退出并解除待执行的授权重启（避免与 Sparkle 重启
各起一个实例），不额外触发第二次退出；Windows WinSparkle 的 `requestShutdown` 路径不变。
验证：先写失败夹具 `TestUpdateRelaunchAuthorizesRealQuit`（修复前失败，修复后通过）、
`CGO_ENABLED=0 go test ./internal/app`、`go vet`；以固定哈希的 Sparkle 2.10.0 执行
`go build / go vet -tags daygo_updater ./internal/platform/darwin ./internal/platform/factory ./internal/app`
通过。限制：未发布真实新版本做端到端升级，Sparkle 回调顺序、录制收尾与锁移交仍需 macOS
真机升级验收。

2026-09-26（Windows 安装界面优化）：NSIS 模板迁移到 Modern UI 2，增加九种语言的安装器
文案（独立于 Vue，跟随 Windows 界面语言，英文回退），不增加自定义图片。安装详情默认收起但
可展开，成功直接进入完成页；新增桌面快捷方式为完成页可选项，静默安装不创建新的桌面快捷方式，
覆盖升级保留已有快捷方式。卸载增加确认 / 完成页，只移除安装包拥有的文件，保留数据库、录制、
设置、凭据及安装目录里的未知文件。安装范围、产品身份、两次封装与签名顺序不变。
全机安装不从提权进程启动应用；用户级安装仅在非管理员运行时提供启动选项。WebView2 检测拒绝
空值 / `0.0.0.0`，安装依赖后重新检查；依赖不可用返回 20，文件不可访问 / 占用返回 10。
文件检查不强杀 Agent，也不是原子升级：检查后的并发启动或写入失败仍需 WD-5 中断恢复验证。
匿名夹具覆盖双方安装范围编译、缺失 DLL、数据保留、文件占用及依赖失败 / 假成功；非 Windows
仅编译和静态契约检查，Windows 执行由独立 fixture workflow 提供。待验证：九种语言的真实窗口、
100% / 150% / 200% 缩放、键盘操作、用户级非提权启动和真实常驻应用覆盖升级；不提升 G-native / WD
验收状态，不生成或发布实际 release 产物。回退可还原本次安装器源码与打包输入，不变更用户数据。
本机验证：在隔离检出运行 `./scripts/gate.sh` 通过（Go 核心测试 / 三平台纯 Go 构建、前端 168 项
测试 / 类型检查 / bundle、文档检查）；NSIS 3.12 对 machine / user 匿名夹具以警告视为错误编译
通过，安装器测试 4 项通过、5 项因需 Windows 执行而跳过。
Windows 自动化验证：[fixture run 36224660273](https://github.com/Jwz-git/Daygo/actions/runs/36224660273)
在 `windows-2025` runner 对源码 `f35d6be` 实跑通过；PowerShell 打包脚本解析无错误，9 项安装器
测试全部通过、无跳过（6.273 秒），包括 user `/S` 安装 / 卸载、保留未知文件、文件占用不改写、
WebView2 bootstrap 失败 / 假成功及 `0.0.0.0` 拒绝。machine 范围仅编译；实际应用、真实依赖下载、
签名身份、交互界面与跨版本升级未在该匿名夹具中运行，因此不提升对应 WD / G-native 门禁。

2026-09-25（macOS 本机，release 身份准备）：生成一张固定的 Daygo 自签名证书，使用兼容 macOS
钥匙串的加密 PKCS#12 并导入本机及临时钥匙串；临时可执行文件以证书哈希签名，`codesign -dr -`
显示固定 Bundle ID 与 certificate leaf。两个证书 Secret 已写入 GitHub `release` 环境，macOS
发布 job 现在引用该环境，缺证书即失败，并在上传前检查证书指纹与最终 DMG 内应用的 DR。
尚未触发使用该配置的 CI 打包或真实升级，首次自签名版本仍预计需要一次屏幕录制重授权；
不提升 G-native 分发验收状态。

2026-09-25：移除正式 Release appcast 前的 macOS Developer ID / 公证和 Windows Authenticode
验证任务；两端安装器齐备后仍用既有 Ed25519 密钥签最终资产并生成 `appcast.xml`。这恢复了客户端
发现更新所需的 feed，不证明无正式平台证书时 Sparkle / WinSparkle 的真实安装升级可用。
GitHub Actions 实跑、干净机安装和升级仍待验证；缺少 `SPARKLE_ED25519_PRIVATE_KEY` 时 appcast
任务失败且不上传 feed。

2026-09-25：修复更新与权限重启的失败关闭路径。`Recorder.Stop` 现在把活跃段收尾及均摊失败返回给调用方；macOS Sparkle 在可拒绝的 `shouldProceedWithUpdate` 阶段准备更新，失败即拒绝，取消或下载失败后解除录制闸门并恢复此前正在捕获的录制。此策略会在发现可用更新后暂停捕获，直到更新完成或用户取消；仍需 macOS 真机验证 Sparkle 回调顺序与这一暂停窗口。授权重启若收尾或 relaunch 调度失败会保留当前进程，绑定返回错误。曾添加正式平台签名验证作为 appcast 前置，但本日按用户无正式平台证书且需维持更新源的要求移除；源码和夹具验证不代替真实安装、升级或权限真机验收。

2026-09-23：Windows WinSparkle 发现更新回调记录“版本未知”的可用状态并发送事件；Windows 测试源码通过 `GOOS=windows CGO_ENABLED=0 go test ./internal/platform/windows -run '^$' -exec true` 交叉编译。尚未在 Windows 真机触发回调；WinSparkle 回调不提供版本字符串，界面使用无版本号的本地化文案。

更新适配器源码、设置 UI、签名 appcast 生成器和 Release workflow 已做本地静态 / 契约验证；
签名、公证、干净机器、真实升级与崩溃上报实验仍未运行。
记录 commit、构建身份、设备、步骤及匿名结果；证书、密钥、用户数据不入库。

2026-09-21（macOS arm64 本机）：`./scripts/gate.sh` 全部通过；带 `daygo_updater` tag 的 Wails
应用完成编译，并用 `otool` 确认 Sparkle 依赖与 `@executable_path/../Frameworks` rpath；Windows
更新适配器完成 amd64 交叉编译。另用 Sparkle 官方 `sign_update` 对匿名 macOS / Windows 夹具
签名，并验证生成 appcast 同时包含两个平台项目。上述结果只验证源码、链接布局、签名格式与
发布编排；尚未使用 Developer ID / Authenticode 正式证书，也未执行 macOS / Windows 真机升级，
因此不提升 G-native 或 WD 状态。

2026-09-20：GitHub Release `v0.1.0` 已发布为预发布版本，包含
`Daygo-0.1.0-arm64.dmg` 与 `Daygo-0.1.0-amd64.exe`。此记录证明两个资产可从公开 Release 获取；
缺少签名 / 公证、干净机安装、卸载、真实升级和 WD 完整记录，因此不提升 delivery 验收状态。

2026-09-20（Windows 11 amd64、Windows PowerShell 5.1）：`package-windows.ps1` 明确保存为
带 BOM 的 UTF-8，避免 Windows PowerShell 5.1 按本地代码页误解脚本中的 Unicode 输出字符，
并在后续 ASCII 字符串处误报 `MissingArgument`；同时在 `PATH` 未因 winget 安装而刷新的终端中，
自动探测 NSIS 的 machine / 32-bit machine / per-user 标准安装目录。已用 5.1 parser 验证脚本无
语法错误，并验证已安装的 `makensis.exe` 可被发现。Windows 入口也会在 Wails 绑定生成前重建
原生静态库，避免旧 archive 缺少新增 ABI 符号而让绑定生成在链接阶段失败；尚未完成 NSIS 封装、
签名、安装或升级，因此不提升 WD 状态。

2026-09-14（Windows 11 amd64）：通知区适配器把 `NOTIFYICON_VERSION_4` 的
`NIN_SELECT`（并兼容传统 `WM_LBUTTONUP`）映射到既有 open 动作，普通左键单击不再要求先打开
右键菜单。`system_smoke.cpp` 新增 Explorer 回调消息夹具；状态栏源文件通过 `g++ -Wall -Wextra
-Wpedantic` 编译，`go test ./internal/platform/windows -run 'TestSystem|TestStatus' -count=1` 与
`go test ./internal/app -count=1` 通过。因验证时 Daygo 开发实例正占用通知区注册，完整
`system_smoke` 实机交互留待该实例退出后补跑；本记录不提升 Windows 发布状态，也不构成
G-host 通过。

2026-09-12（Windows 11 amd64、go1.25.4）：Wails 2.15 debug+cgo 构建触发 Go
[链接器缺陷 #75077](https://github.com/golang/go/issues/75077)，坏 PE 的 header/file alignment 为
1352/512。`scripts/dev.ps1` 临时启用 `GOEXPERIMENT=nodwarf5` 后变为 1536/512，Windows loader
可启动；Windows 无状态栏适配器时的 nil `System` 启动 panic 也已失败关闭。此记录只证明本机
开发构建可启动，不构成签名、安装、升级或 Windows 发布证据。

- **2026-10-17（`test`）首次引导与启动动画**：新装（`system.onboardingCompleted` 未设置）且为写入实例时，
  启动动画（图标落定，Instrument Serif 斜体字标逐字模糊上浮、扫光与细线展开后淡出；减少动态效果时缩短为淡入淡出）之后显示全屏引导：欢迎 → 职业分类
  （Dayflow 七个角色的预设，经仅限引导的 `ApplyCategoryPreset` 整套替换，可保留默认）→ AI 服务（复用设置页添加表单与 providers store，可跳过）→
  外观 / 语言 / 截图间隔 / 开机启动（复用现有设置写路径）→ 屏幕录制授权（仅 macOS；会触发重启的操作前先写入完成标记）→
  完成（可直接开始记录）。任一步可「跳过引导」；读取失败、只读实例一律不显示，写入失败只会让引导下次再出现。
  v25 迁移为已有 provider / 截图 / 卡片 / 任一设置的库预置完成标记，升级用户不会看到引导。未新建设置或授权路径。
  已过首次运行的用户可在测试页「预览引导」：预览不写分类预设、不改完成标记，AI 服务与偏好照常写入。
  证据：匿名 `v24-onboarding-source.db` 升级后写入标记、全新库保持未设置（`go test ./internal/storage`）；
  `onboarding.test.ts` 覆盖显示条件与写入失败放行；九语言文案经 i18n 键一致与漏译检查。引导与分类向导按钮 hover 只变色与阴影、按下整像素位移，不再缩放（缩放会让 WebKit 重绘字形，表现为文字抖动）。外观由用户人工检查；
  真实 macOS 授权 / 重启路径、Windows 首装与升级路径未实测。
