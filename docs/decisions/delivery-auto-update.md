# delivery 自动更新：Sparkle 2 + GitHub 静态 appcast + Daygo 更新窗口

> **状态：已决定；客户端适配器与 GitHub Actions 发布自动化均已实现。** 本文只定 macOS；Windows 见
> [WinSparkle + NSIS 决策](delivery-auto-update-windows.md)，Linux 更新引擎仍待定。
> 用户确认的范围与限制见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)，运行证据见
> [delivery 验证记录](../modules/delivery.md#验证记录)。工作流实现不直接证明旧版到新版的客户端升级；
> 实际发布须用户明确要求。

## 1. 决策

| 维度 | 决定 | 理由 |
|---|---|---|
| 更新引擎 | **Sparkle 2**（经 `platform/darwin/sparkle` cgo 适配到冻结的 `Updater` 端口） | 自带 appcast 解析、EdDSA 校验、后台 / 交互检查、原子替换与安全重启 |
| feed 托管 | **每个正式 GitHub Release 自带 `appcast.xml`** | 客户端访问 `https://github.com/Jwz-git/Daygo/releases/latest/download/appcast.xml`，无需独立 `updates` tag 或 Release |
| 更新 UI | **Daygo 自绘的原生窗口**（自定义 `SPUUserDriver` + SwiftUI），取代 Sparkle 标准 UI | 标准 UI 与主窗口外观不一致，文案跟随系统而不是应用语言，状态分散在多个对话框里；`UpdaterStateDTO` 仍不变 |

Daygo 是单进程 `.app`，更新只替换一个 bundle，不协调独立 helper；但更新重启前必须安全收尾当前录制分段（§4）。

用户不准备申请正式平台签名材料但要求保留更新源，因此 Developer ID / 公证 / Authenticode **不是** appcast 的前置条件；
更新归档仍必须通过 Ed25519 签名。这只改变 feed 发布条件，不改变平台签名的验证状态。

## 2. 检测机制（detection）

**feed。** Release 发布后由[发布工作流](../../.github/workflows/publish-release.yml)构建并上传安装器，仅在正式版两端安装器齐备、
签名与 XML 生成成功后上传 `appcast.xml`。因此 Release 成为 latest 到上传完成之间存在短暂的 404 窗口。
预发布不生成 appcast；提升为正式版后须对同一 tag 手动触发工作流，在 appcast 可访问前不能认定更新源就绪。
[生成脚本](../../scripts/generate-appcast.py)写入版本、发布日期与发布页链接。每个 enclosure 携带目标平台、归档 URL、
长度、类型和 `sparkle:edSignature`，Windows 还带安装参数。当前没有最低系统版本字段。

**触发。** `CheckForUpdates(ctx, interactive)`：`true` 对应 `-checkForUpdates`（无更新时也给反馈），
`false` 对应 `-checkForUpdatesInBackground`（仅在有更新时打扰）。

**开关。** `SetAutomaticChecks(enabled)` 映射 `automaticallyChecksForUpdates`。首启不静默开启，沿用 Sparkle 的询问，
检查间隔沿用 Sparkle 默认值。

**隐私。** `SUEnableSystemProfiling = NO`。检测只对静态 appcast 发起 HTTPS GET，除标准 HTTP 头外不发送可识别信息，
也不发送屏幕内容、窗口标题、路径、密钥或 LLM 载荷；它不是[屏幕数据离开设备](../07-privacy-security.md)的路径。

## 3. 更新机制（apply）

Sparkle 负责下载 → 校验 EdDSA → 验证应用代码签名 → 原子替换 bundle → 重启。Daygo 只负责提供
`SPUUpdater` 的 delegate 与用户驱动、在重启前挂钩里完成收尾与锁移交，并把「已发现新版本」经 `update:available` 冒泡为次要提示。

两套签名正交：Developer ID / 自签名身份管 Gatekeeper 与 TCC（见[签名身份决策](delivery-macos-signing-identity.md)），
EdDSA 管 feed 完整性。公钥编入 `Info.plist` 的 `SUPublicEDKey`；**私钥绝不入库**，只存本机钥匙串与 GitHub Actions Secret。

### 3.1 更新窗口

首次询问、检查中、发现新版本、下载、准备安装、等待重启、安装中、已是最新与失败都在同一个窗口里切换。
驱动只把 Sparkle 的状态翻译成窗口内容，把按钮翻译成 Sparkle 的回复；窗口（`UpdateWindowView.swift`）不含更新逻辑。

- **文案与主题由 Go 下发**：`platform.UpdateWindowSink` 接收九语言文案和 `appearance.theme`，适配器不持有 locale、不读设置。
  Go 在更新器启动前先下发一次。失败原因等 Sparkle 自己产生的说明仍由框架本地化，只作为次要文字显示。
- **不抢焦点**：用户主动检查时窗口到前台。后台发现新版本时，仅菜单栏运行的应用显示窗口但不取焦点，
  普通应用等用户回到 Daygo 再显示；只有启动或改动更新设置后 3 秒内，或 Daygo 在前台而用户已离开 5 分钟时，才取焦点。与 Sparkle 标准驱动一致。
- **每个回复只发一次**：关闭窗口等于「以后再说」。重要更新不提供跳过与推迟按钮。「退出时安装」不停止录制。
- **更新内容**：appcast 不含更新说明，窗口只在发布页为 HTTPS 时给出链接。
- **拒绝重启时说明原因**：`updaterShouldRelaunchApplication` 返回 `NO` 后，Sparkle 不带错误地结束会话，只调用
  `dismissUpdateInstallation`。驱动因此保留窗口并显示原因：录制收尾失败用 `saveFailedBody`，失去所有权用 `updateOwnerRequired`。
  会话此时已结束，关闭说明不再答复 Sparkle，再次检查会直接替换它。已解压的更新仍会在应用退出后安装。
- **框架升级时**须对照 Sparkle 的 `SPUStandardUserDriver` 重新核对焦点策略与各回调的回复方式。

## 4. 生命周期：更新重启前的收尾（硬约束）

「更新重启」是区别于关窗留后台与普通退出的[独立生命周期事件](lifecycle-quit-model.md)。

- `shouldProceedWithUpdate` 在展示 / 下载新版之前执行，只检查安装所有权，不调用 `Recorder.Stop`。
  检查、下载、解压、等待用户决定及选择稍后更新期间，录制继续。
- 真正请求安装重启时，在 `updaterShouldRelaunchApplication` 重新检查所有权并收尾当前分段、准备释放写入锁与捕获所有者锁；
  失败返回 `NO`，中止该次安装并解除更新闸门。收尾失败后录制停在 `idle`，不自动恢复；用户重新开始录制时会先重试收尾。
- 准备之后更新报错或取消，恢复此前正在进行的录制。
- 后台下载后等待应用退出的更新不提前收尾，普通真退出仍走宿主既有收尾协议。
- 重启后重新获取锁、重新下发捕获配置，并按[启动对账](../04-data-flow.md#416-崩溃恢复)处理已登记意图。未收尾的 MP4 可能无法恢复。

**只有捕获所有者实例执行安装重启。** 只读实例（`not_capture_owner`）可检查更新，但不得安装，避免两个进程同时替换 bundle。
收尾逻辑归 recording，由 `internal/app` 编排，delivery 不重复实现。

挂钩时机依赖固定的 Sparkle 2.10.0（[安装器源码](https://github.com/sparkle-project/Sparkle/blob/2.10.0/Sparkle/SPUInstallerDriver.m)）：
`installWithToolAndRelaunch` 在发送安装请求前检查 `updaterShouldRelaunchApplication`。**框架升级时必须重新核对该顺序**；
`willInstallUpdate` 只是通知，不能用来拒绝安装。

## 5. 与冻结端口的映射（不改 `Updater` 端口 / DTO）

| [端口](../05-interface-contract.md#57-b4platform-端口契约)方法 / DTO 字段 | Sparkle 承载 |
|---|---|
| `CheckForUpdates(ctx, interactive)` | `-checkForUpdates` / `-checkForUpdatesInBackground`；更新器未能启动时返回错误 |
| `SetAutomaticChecks(enabled)` | `automaticallyChecksForUpdates` |
| `State() → {Automatic, Checking, AvailableVersion, LastCheckedAt}` | `automaticallyChecksForUpdates` / `sessionInProgress` / 最近 appcast item / `lastUpdateCheckDate` |
| `Events()`（有界 ≥8，合并） | 发现新版本时投递一次，app 层转 `update:available`（状态广播，幂等覆盖） |

下载进度、「就绪重启」等富状态由更新窗口承载，**不进入 DTO**。文案与主题走可选端口 `UpdateWindowSink`。

## 6. 架构落点

- 实现在 `internal/platform/darwin/sparkle`（Objective-C / cgo），确定性 fake 在 `internal/platform/fake`；业务只面向 `Updater` 端口，
  Go Core 保持 `CGO_ENABLED=0` 可构建。单独成包是因为 cgo 编译参数按包生效：这里需要 ARC，而 `darwin` 包的其余代码手动管理引用计数。
- 窗口在 `native/darwin/Sources/UpdateWindow*.swift`，经 `native/include/daygo_update_window.h` 与驱动通信，编入 `libdaygo_capture.a`。
  内容是 JSON 且严格解码：类型不符会整体拒收，窗口停在上一个状态。
- 发行脚本以 `daygo_updater` tag 构建并嵌入固定版本框架；普通开发构建不嵌入 Sparkle，`factory.NewUpdater` 返回
  `nil`，由绑定层返回 `native_unavailable`。

## 7. 验证要求

| 场景 | 预期 | 失败条件 |
|---|---|---|
| feed 解析 | 正确解析版本，有 / 无更新状态明确 | 解析失败、状态不明 |
| EdDSA 校验 | 错误 / 缺失签名的归档被拒绝，不落地 | 接受未签名或错签名包 |
| 更新窗口 | 每个状态都显示，每个按钮只回复一次，后台检查不抢焦点 | 内容被拒收、窗口停住、重复回复 |
| 更新重启收尾 | 分段先收尾，锁释放并重获，未确认帧重放 | 未收尾即重启、重启后拿不到锁 |
| 真实升级保留 | schema 迁移、数据与密钥读回、录制授权保留 | 丢数据、重复授权未解释、无法恢复 |

匿名原生回调夹具覆盖收尾时机与窗口状态；真实 Sparkle 下载与安装重启须在真实 macOS 完整观察，未做的增量不得宣称通过。

## 8. 回退

停用更新入口后可手动下载新版本。`Updater` 缺实现时绑定返回 `native_unavailable`，设置页显示更新服务不可用。
schema 变动必须走[数据备份恢复](data-backup-retention.md)，不能仅替换二进制或删库；任何回退都保留 pending 截图、已发布媒体与用户配置。
