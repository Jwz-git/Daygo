# 09 功能模块开发路线

> 用户功能模块是设计、开发和验收单位。各模块可同时推进，接入顺序由**具体能力**决定，
> 不要求先完成某个完整模块。公共规范仍以 01–08 为准，接口语义以 05 为准，方法签名与 DTO 字段形状以代码与生成绑定为准。
> 2026-11-30 起项目按渐进式开发：不以版本号分期划定交付范围，各能力只按实现与验证状态描述。

## 9.1 模块总表

模块标识用于开发协作，不是发布版本或运行时 feature flag；表格顺序不代表开工顺序。
“部分实现”只表示有代码；页面骨架、编译探针和 fake 均不等于用户闭环可用。

**验收口径**：表中“已实现”列的能力截至 2026-12-16（`c8d8c9c`）均为用户确认已验收，
没有逐项运行记录；之后的增量须独立验证。“缺口”列只列未实现、未决定或未核验的项，
范围与边界见 [§9.1.1](#911-本轮验收记录与证据边界)。

| 模块 / 执行册 | 已实现（摘要） | 缺口 |
|---|---|---|
| [recording 常驻录制](modules/recording.md) | macOS ScreenCaptureKit 离散截图 + HEVC 分段；Windows DXGI/WGC + HEVC → H.264 → JPEG 降级（按能力允许硬编）、关窗后按状态回收 WebView2；recorder 与 pending 对账、隐私双保护、自启、系统暂停收尾、状态栏 / Dock / 关窗留后台与真退出、Windows 录制目录迁移、独立缺帧看门狗后端、状态栏与 WebView 告警呈现（AUD-02）；Linux GNOME 46 扩展截图试点、XDG 应用列表、托盘恢复入口与捕获服务不可用状态（12-01–03）、HEVC / H.264 分段与 JPEG 降级（12-06）；macOS 空闲采样（AUD-01） | Windows / Linux 空闲采样、Linux System、GNOME 46 以外的 Linux 捕获未实现；macOS 调度台窗口闪回问题未解决（见执行册） |
| [providers AI 接入](modules/providers.md) | 五种协议（OpenAI Chat / Responses、Anthropic、Gemini 含 MP4 输入、ChatGPT 订阅 OAuth）、重试与有序回退链、三平台凭据存储、CRUD / 模型列表 / 连接测试 / 模型试用、Token 用量开关（默认关） | 订阅长期调用与额度消耗未验收 |
| [timeline 自动时间线](modules/timeline.md) | 两阶段分析（转录 → 卡片）、分批与积压调度、失败批次重试 / 删除、卡片编辑 / 删除 / 合并 / 审阅 / 重处理、人工卡片保留、分类、帧回放、跨 4 点投影、真退出取消手动分析、卡片搜索存储、绑定与时间线搜索界面（AUD-07，12-02） | 搜索的 CLI / MCP / Chat 入口未实现 |
| [daily 每日复盘](modules/daily.md) | 日记 / 目标、日报手动生成与后台补生成 / 当天刷新、工作流与指标、日记提醒（macOS / Windows 原生投递）、Token 图 | 录制后即时日报、通知点击唤回暂缓 |
| [weekly 每周复盘](modules/weekly.md) | `GetWeeklyDashboard` 只读聚合（周一 4 点）、六张周报图、Token 图 | 更丰富图表待 §9.8 #13 决策 |
| [data 数据管理与诊断](modules/data.md) | db-core、实例锁与只读降级、迁移链（当前 v28）、备份 7 份 / 损坏恢复、磁盘上限、1 GiB 回落空间与后台分批整段清理、诊断计数 | 遥测消费者未实现；已提交意图与软删截图的物理留存策略未定（§9.1.3 P0-1） |
| [preferences 应用偏好](modules/preferences.md) | 外壳 / 路由、九语言、外观、偏好持久化、隐藏媒体暂停、设置搜索、macOS / Windows 空闲设置分区关窗回收 | 统一错误模型、遥测消费者、`apiRevision` 生产检查未完成 |
| [delivery 安装与更新](modules/delivery.md) | 首次引导、GitHub Actions 安装器与签名 appcast、Sparkle / WinSparkle、安装前收尾、九语言 NSIS、核心 CI 与 macOS 编译检查、构建版本注入、Linux `.deb` 打包（12-03） | 版本注入待发布包与 Windows 主机核对（AUD-06）；Developer ID / 公证 / Authenticode 材料未独立核验 |
| [plan 计划与提醒](modules/plan.md) | 计划时间块、完成 / 跳过、派生分钟、绑定与外部写操作、提醒对账、两平台通知、检查器面板与时间栏标记、12-02 状态栏勾选 | 通知点击唤回不在范围内 |
| [agent 对外程序化接口](modules/agent.md) | CLI 读写、`agent.sock` 共享执行器、本机共享 HTTP / stdio MCP 六读十一写（含 `card_merge`）、来源审计 | search 与 Windows 终端 CLI（§9.8 #25）未实现 |
| [chat 应用内对话](modules/chat.md) | 多会话、会话级 Provider / 模型、16 个封闭工具的 agent 循环、只读双门禁、调用预算 / 取消、`llm_calls` 审计元数据 | search / status 工具、独立写入审计与诊断计数未实现；消息留存待 §9.8 #23 |
| [play 拼岛小游戏](modules/play.md) | 仅策划案 | 玩法与是否随应用提供待用户确认（§9.8 #26） |

### 9.1.1 本轮验收记录与证据边界

| 日期 / 代码范围 | 用户确认内容 | 限制 |
|---|---|---|
| 2026-12-16 / `c8d8c9c` 及此前 | 此前全部未覆盖增量：11-07 转录提示词、11-08 关窗 / Dock 退出、Wails v3.1.0 宿主、11-21 起性能 / 请求编码 / 窗口回收、Gemini 流式上传、12-01 转录调整 / 测试专用绑定拒绝 / 构建版本注入 / 设置搜索、12-02 状态栏面板 / 缺帧告警 / 时间线搜索、Linux GNOME 试点 / 应用列表 / 托盘 / 分段编码 / `.deb`、Windows arm64 安装器与硬编、性能诊断、图片流式请求、共享 HTTP MCP | 订阅长期调用、未运行的自动化（如 Windows 主机 `test-build-flags.ps1`）与签名材料不在确认范围内 |
| 2026-11-30 / `2e2438a` | ChatGPT 订阅 OAuth 真实授权与使用、模型候选下拉多选、`card_merge` 真实客户端 / Wails 流程、日视图一键删除失败批次、真退出取消手动分析 | 只覆盖所列 5 项，不外推到同期其他增量（11-07 转录提示词、11-08 关窗 / Dock 退出、11-21 请求编码、窗口回收与性能改动）；订阅长期调用未验收 |
| 2026-10-13 / `bf49b34` 及此前 | 当时全部已实现能力，含真实 Wails / Provider / 外部客户端闭环、两平台通知、安装升级、长期观察与 G-native 正式身份；更早 09-26 / 09-22 已确认既有功能与 G-host / G-data / G-loop | 签名、公证、Authenticode 证书与 CI Secrets 未独立核验 |

共同边界：

- 所有确认都没有逐项步骤、环境、版本、时长或测量值，不据此补写数据。
- 只覆盖已实现能力：模块不因此变为“实现齐备”，待定设计不因此变为已决定。
- 不自动覆盖之后的增量；历史自动化失败 / 跳过 / 未运行记录不改写为通过。
- 用户确认不等于 Gatekeeper / 签名身份认证，也不授权生成或发布 release 产物。

**尚未被用户确认覆盖的增量**（`c8d8c9c` 之后）：

- `26c99f3`：删除未使用代码并整理文档，预期无行为变化。
- recording：停止后重试收尾、滚动分段记账重试，macOS 空闲采样（AUD-01）。
- chat：会话不存在时返回 `not_found`，不再误报为未知供应商。
- delivery：macOS 桌面编译检查工作流。

验证边界见各模块执行册；以上均未在安装版本上验收。

### 9.1.2 当前不足与改进清单

| ID / 优先级 | 模块 / 能力 | 现状 | 下一步与完成标准 |
|---|---|---|---|
| AUD-01 / 高 | recording 空闲采样；timeline 空闲短路 | macOS 已采样并接入判定，离席、阅读、视频与不可用输入有 Go 夹具；Windows / Linux 仍写 NULL，短路不生效；调用量未量化。见 [决策](decisions/recording-idle-sampling.md) | macOS 真实离席、静态阅读与播放器验收并记录调用次数；Windows 真机确认显示器唤醒信号后接入；不可用时保持 NULL |
| AUD-02 / 高 | recording 捕获健康；data 诊断 | 独立看门狗在 `capturing` 中超过 `interval × 5` 无帧提交时发 `recording:warning`，绑定、原生状态栏与 WebView 可见，12-16 用户确认 | 写入方静默失败与诊断计数仍待处理 |
| AUD-03 / 已关闭 | delivery 工程门禁 | 2026-12-01 起 `gate.sh` 对未格式化 Go 文件失败、列出跳过项，[`core-checks.yml`](../.github/workflows/core-checks.yml) 在 Ubuntu 干净检出运行 | 无剩余代码项；发布打包是否依赖该检查需用户另行决定 |
| AUD-04 / 已关闭 | recording 停止意图 | 2026-11-30 用户决定保持现状：手动停止不跨重启保存 | 若改变语义须重新决策并补契约 / 迁移夹具；系统事件仍不得把 `idle` 变为 `capturing` |
| AUD-05 / 已关闭 | agent / chat 范围 | 2026-11-30 用户决定不按版本分期，文档已与代码一致 | 外部写入仍受 `agentEditsEnabled`（默认关）门禁 |
| AUD-06 / 中 | delivery 构建版本 | `appVersion` 已由 `build-desktop.sh` / Windows 构建入口经 `-ldflags -X` 注入（开发构建为 `0.0.0`）；Windows 脚本与 `test-build-flags.ps1` 未在 Windows 主机运行 | 在发布包上核对 `Info.plist` / Windows 版本资源与 `GetCapabilities.appVersion` 一致，并在 Windows 主机运行 `test-build-flags.ps1` |
| AUD-07 / 中 | timeline 搜索；daily 即时触发与点击唤回；recording Linux；agent Windows CLI | 时间线搜索已实现只读存储、分页、绑定与时间线界面（快捷键、跳转定位），匿名功能、20 万卡性能与前端夹具通过。其余未实现；Linux 已接入 GNOME 46 扩展 Capture 试点（扩展未启用时 unsupported）与分段编码，System 为 nil | 搜索待接 CLI / MCP / Chat 入口。其余暂缓，Linux 按各自决策推进 |
| AUD-08 / 中 | timeline 识别质量；daily 摘要；providers 调用量 | 缺识别准确率、摘要事实错误率、统计偏差和单位时间调用量指标 | 建小规模匿名人工标注集与固定场景，对模型 / 提示词变更比较分类错误、时间偏差、遗漏与调用量 |

其他已知缺口：`Media.EncodeVideo` 未实现；版本字段与 `apiRevision` 没有前端消费者。

源码复核入口：[`recorder`](../internal/recorder/recorder.go)、[`DetectIdle`](../internal/analysis/idle.go)、
[`auto_start`](../internal/app/auto_start.go)、[`GetCapabilities`](../internal/app/backend.go)、
[`gate.sh`](../scripts/gate.sh)、[Linux Capture 适配器](../internal/platform/linux/capture_linux.go)、
[Linux System 桩](../internal/platform/factory/system_unavailable.go)。

建议顺序：AUD-06 发布包核对 → 空闲采样真机验收（AUD-01）；产品增量中时间线搜索的 CLI / MCP / Chat 入口优先，其余暂缓项不排期。
先落盘相关未决设计，不把建议当作已决定方案。

### 9.1.3 2026-11-21 性能审查进度

基线为 Gemini 审查的 `8035d6f`；已落地增量写在各执行册，这里只列剩余工作：

- **P0-1 清理与表增长**：已提交意图和软删截图的物理留存先定保留期、稳定 ID 与重放规则，再用匿名旧库验证外键、重复提交和库大小（[data](modules/data.md)）。
- **P0-2 Windows 媒体**：关键帧 seek、轻量容器探查、去除临时 JPEG 往返、DXGI 管线复用及超时、窗口身份重复查询与编码质量模式，需 Windows 采集机。
- **P0-3 / P1-8 转录与分析**：真实 Gemini 上传的识别质量、延迟与用量；分析请求已免复制（12-15），剩余瓶颈需真实负载分配曲线。
- **P0-4 / P0-5 / P1-11 / P2 前端**：已安装 WebView 的转场、长周热力图、渲染帧耗时、隐藏十分钟的 WebView 唤醒与 CPU、日报整页补读的可感知影响、玻璃模糊 GPU 耗时。
- **P1-6 冷启动**：历史 MP4 对账、Windows 迁移尾部校验仍同步；调整启动依赖前需证明恢复早于捕获与分析。
- **P1-7 回放**：macOS 单帧仍单独创建 reader；需在不同机器和真实高熵匿名画面核对连续拖动、长段与内存曲线。
- **P1-9 数据库**：observations 缺等价最大跨度保证；PRAGMA 与读写排队调整需先测吞吐、内存与争用。
- **P1-10 图标**：Windows 枚举仍会抽取图标；macOS 首次未缓存图标仍需原生解析。
- **P2 后台 / Agent**：HTTP 错误体 / SSE 提前返回的连接复用、原生隐私查询与低频计时需真实网络追踪；MCP 同步标准输入的进程退出边界待验证。

## 9.2 执行与状态规则

每个模块使用 [执行册模板](modules/_template.md)，保持实现进度与验证状态分开：
实现进度为“未开始 / 部分实现 / 实现齐备”；验证状态按能力写最高已达层级
（单元 / fake 契约 / 匿名原生 smoke / 真实集成 / 用户确认 / 长期观察）及仍未验证的边界。
**“完成”要求实现齐备且该模块的真实用户闭环验收通过。**

每个实现切片先写可观察结果和失败条件，有风险的行为先固定输入与期望，再做最小实现、
契约测试、真实接入。纯前端偏好等无需原生能力的功能可用实际持久化交互验收；
涉及 OS 的行为必须在真实目标平台上验收。不得用 mock 截图或心跳代替捕获证明。

依赖未实现时可基于公共契约提供测试 fake；它只能证明调用、状态、数据形状和既定行为，
不能证明原生授权、画面隐私、身份、网络可达性、持久化恢复或耗电。生产绑定不返回测试数据，
能力集合只报告真正可用的功能。能力具备独立证据后即可供消费者接入，无须等待负责模块全部完成。

同一共享接口、schema 或设置机制的变更以关注点清晰的提交依次合入；消费者围绕已确认契约
并行开发。破坏性契约修改须同提交更新 05、双侧测试与消费者；禁止各模块私建替代数据库、
复制 DTO 或拥有第二套设置事实来源。

## 9.3 能力接入表

本表是能力与消费者的关系，不是新的串行阶段。能力负责人负责公共边界的统一接入；
业务模块仍交付自身的表、repository、绑定和 UI。所有新表均走统一迁移链。

| 能力 | 唯一负责模块 | 契约与独立验收条件 | 解锁的消费者 |
|---|---|---|---|
| db-core | data | 03 §3.3、05 §5.6.2；连接、PRAGMA、迁移、只读连接、写入与捕获锁；DB-1/2/4/6/7/8、IT-13 对已实现范围通过 | 所有需要持久化的模块；不等维护 UI |
| settings-store | data | `app_settings` repository 在 `internal/storage`；往返、事务、迁移与错误路径通过 | preferences 的类型化访问 |
| settings-access | preferences | 05 §5.6.3；类型化读取、patch、规范化及变更事件契约；持久化接入需 settings-store | recording / providers / daily / data / delivery 的设置 |
| ui-bridge | preferences | 05 §5.5.5；生成 DTO、薄 wrapper、事件订阅与错误解析、前端测试运行器；各功能接入自己的绑定 | 所有界面 |
| time | timeline | 03 §3.2/3.5；4 点逻辑日、日历日、时钟串、周边界、五时区夹具与属性测试按子能力验收 | recording 日期消费者、daily / weekly 及查询 |
| host | recording | 06 §6.6；窗口、状态栏、激活策略；G-host 实机证据 | 各模块的大规模 UI 扩张；不要求 timeline 已完成 |
| capture | recording | 05 §5.7；单次 Capture fake / 真实契约、隐私双保护、pending 对账；真实落库需 db-core | timeline 的帧输入、data 的后续媒体生命周期 |
| media-read | recording | 03 §3.4、05 §5.7；分段格式决策、探测、单帧与批量解码；IT-2/3/4 与崩溃夹具 | timeline 帧条及资源处理器、data 恢复与清理 |
| provider-client | providers | 05 §5.6.4；文本 / 图片 / JSON Schema、各协议客户端、路由、取消、错误与重试、Secrets、纯元数据审计；匿名 TLS HTTP 夹具后再做用户配置服务的真实测试 | timeline 分析、daily 文本生成 |
| cards | timeline | 05 §5.6.2；卡片 / 分类 repository、范围串行化与事务、分类重命名、跳过计数、查询契约 | daily / weekly；不等时间线视觉打磨 |
| notifications | daily | System 通知端口、权限、提醒设置与取消；fake 后真实系统提醒验证 | 每日提醒与首次运行说明 |
| diagnostics | data | GetDiagnostics 及可观测封装；各模块提供匿名计数和耗时，字段与脱敏测试通过 | 所有功能的故障可见性、data 页面 |
| update | delivery | Updater 契约、状态事件、签名身份、收尾后重启、干净机器升级证据 | 完整应用升级 |

`Media.EncodeVideo` 与有界媒体缓存由 timeline 随媒体展示交付；端口仍由 recording 负责协调，
编码格式由共同决策冻结。录制无需等待 timelapse。System 的捕获 / 状态栏 / 自启 / Dock 能力归
recording，通知归 daily；共享类型的变更由 recording 协调，不能分别改出不兼容端口。

### 依赖示意

```mermaid
flowchart LR
    DB["data: db-core"] --> SET["data: settings-store"]
    SET --> ACC["preferences: settings-access"]
    DB --> CAP["recording: capture / media-read"]
    ACC --> CAP
    DB --> PRO["providers: provider-client"]
    ACC --> PRO
    CAP --> TL["timeline: 分析与卡片"]
    PRO --> TL
    TM["timeline: time"] --> TL
    TL --> DAY["daily: 摘要与日记"]
    PRO --> DAY
    TM --> DAY
    TL --> WEEK["weekly: 周聚合"]
    TM --> WEEK
    CAP --> MAINT["data: 清理与恢复"]
```

图中 data 的基础连接与后续维护是不同能力，不形成“data 整模块 ↔ recording 整模块”循环。
UI、平台探针、解析器和聚合逻辑均可使用契约输入独立推进。周模块不等待每日模块完成。

## 9.4 全局门禁与阻塞范围

| 门禁 | 限制的工作 | 仍可推进 | 解锁证据与当前状态 |
|---|---|---|---|
| G-host 宿主 | 大规模 UI 扩张、宣称常驻录制可用 | 限时宿主探针、核心逻辑、契约与必要验证界面 | 真实 macOS：关窗后至少 10 分钟进程存活且**持续离散捕获**，状态栏重开、激活策略切换；IT-14。09-22 实测验收，后续已实现增量至 10-13 用户确认（无逐项记录） |
| G-native 原生与身份 | 未决能力的大规模原生实现、对应正式身份声明 | 候选实验、fake、与实现形态无关的消费者 | 原生能力、授权 / 密钥、通知 / 更新、真实安装升级与正式身份于 10-13 用户确认；证书 / 公证 / CI 材料未独立核验，见 §9.1.1 |
| G-data 真实数据接入 | 将未验证链路用于真实记录或宣称数据安全 | 匿名夹具、受控集成实验、其他独立能力 | 隐私双保护、唯一 writer / capture owner、连接层只读、pending 对账、幂等提交与媒体恢复；对应 DB / IT / MC 测试。09-22 实测验收 |
| G-core 可移植核心 | 合入破坏纯 Go 或 Linux 核心门禁的变更 | 隔离实验、定位失败及重新决策 | 08 §8.8 的构建、测试、契约门禁；SQLite 实验失败不得自动切换为 cgo 驱动（持续性不变式） |
| G-loop 用户闭环 | 标记录制到自动时间线闭环验收完成 | 单模块验收、故障修复、其他模块开发 | 真实配置 provider，连续 7 天自用，无未解释捕获缺口，失败可见且可操作。09-22 实测验收 |
| G-stability 长期稳定性 | 宣称长时间 / 边界稳定性完成 | 模块交付、累计观察和修复 | 10-13 用户确认，无逐项时长 / 测量值；08 §8.6.5 的 14 天、DST、跨周与 A/B 仍作为复核要求 |

门禁失败记录到对应能力：负责人、失败输入、观察、影响消费者、下一项验证。
G-host 是统一限制 UI 扩张的例外，其余失败只限制相关能力，不重建全项目串行等待。
有限探针允许用隔离的测试目录和匿名数据验证前提；不得在真实用户数据上试迁移。

## 9.5 共享职责与隐私归属

- **存储**：data 维护唯一连接、事务与可观测封装、迁移编号和锁；各功能实现自己的业务
  repository，SQL 始终只在 `internal/storage`。不要求一次创建未来功能的全部表。
- **设置**：data 交付 SQLite repository；preferences 交付类型化访问、生成绑定接入和页面容器；
  功能模块提出自身键、默认值、校验和行为，公共定义同步 03 / 05。按功能迁移旧 localStorage，
  验证落库和重启读回后切换来源，避免两处同时写；失败保持旧来源可恢复。密钥不走这条迁移。
- **基础类型与端口**：消费者侧接口、生成 DTO 和公共端口只有一套。平台 fake 与真实能力随
  使用方交付，不要求先实现所有平台端口。日期能力统一复用 `internal/timeutil`。
- **隐私**：recording 负责捕获双保护；providers 负责明确的数据目的地与密钥；
  timeline / daily 负责模型输出校验；data 负责诊断、备份与留存脱敏；delivery 负责发布身份与
  崩溃上报接入安全。07 的约束适用于所有模块，任何模块不得以“不是我的隐私功能”豁免。

## 9.6 集成检查点与证据

检查点按能力就绪触发，不是版本，也不要求所有模块同时结束。

| 检查点 | 参与能力 | 结果 |
|---|---|---|
| 持久化设置 | db-core + settings-store + settings-access + 一个功能分区 | 保存 → 事件 → 重拉 → 重启读回；无双写、密钥泄漏 |
| 安全录制 | host + capture + media-read + db-core | IT-1–14 相关路径、MC 矩阵；真实帧可读、可恢复、可清理 |
| 自动时间线 | capture + provider-client + time + cards | 帧 → 分批 → 分析 → 卡片 → UI；G-loop，解析错误计数、重试不重复 |
| 洞察消费 | cards + time，daily 另需文本生成 / 通知 | 每日 / 每周可分别验收；日期、分类和空态正确 |
| 安装与升级 | 已完成的发布范围模块 + update | 干净机器安装授权到首条时间线、真实升级保留数据与身份、停止路径收尾 |

**证据写在哪里**：一次验证的日期、commit、环境、命令 / 人工步骤、输入夹具、期望、实际结果与限制
写进对应提交说明（纯文档提交也一样）。模块执行册只保留各能力**当前**的实现与验证状态和仍未验证的边界，
新证据覆盖旧描述而不是追加日期段落；失败、跳过、未运行在解决前必须保留在状态里，不得改写为通过。
敏感画面和密钥不入库。发布只收集已完成模块及验证状态，不决定开工顺序；未经明确要求不生成或发布 release 产物。

## 9.7 需求、接口与测试归属

| 模块 | 用户故事 / 功能需求（01） | 主要接口、数据与测试责任 |
|---|---|---|
| recording | U6/8/10；F-C1–9、F-S5/8、F-L1/2/3 | 录制 / 授权 / System 绑定，screenshots、Capture/Media；IT-1–11/14、MC、WC 候选矩阵；C-1/2/3/4、H-3、M-5 |
| providers | U7；F-S1–4 | Provider / Secrets、协议客户端、providers 表、路由；协议 / 脱敏 / 密钥契约；C-3、M-6 的调用端 |
| timeline | U1/2/3；F-A1–6、F-V1–3、F-S7 | 时间线 / 分类 / 媒体绑定、批次 / observations / 卡片 / llm_calls；08 行为 1–6/8/9、DB-5、资源契约；H-2/4、M-2/4/6 |
| daily | U4；F-V4 | 每日 / 日记 / 目标、通知，03 §3.3.4 的日记与目标数据；日期、文本生成和提醒测试 |
| weekly | U5；F-V5 | WeeklyDashboard、卡片 / 分类只读聚合；08 行为 7、周边界测试 |
| data | U9；F-S6/9 的设置及数据处理 | GetDiagnostics、存储与维护；DB-1–9、IT-12/13；C-4、M-1、L-2，崩溃上报实现协同 delivery |
| preferences | F-V6/7；各功能共用的前端与设置契约 | GetCapabilities、Get/UpdateSettings、DTO / 错误 / 事件接入；主题 / 语言 / 重启读回；L-1 |
| delivery | F-L4；安装引导串联 U1/6/7/8 | Updater、签名、公证、身份与安全升级；C-3、M-3、L-2 |

H-1（UI 范围）归每个界面模块；各模块承担自身的 i18n、空态 / 错误态 / 加载态和取消测试。
05 §5.5.1 给出每个绑定的负责模块，能力依赖见 §9.3；05 §5.10.3 的公共契约由能力负责人维护、
消费者执行。UI shell 的遗留测试和 wrapper 归 preferences，不再作为独立阶段。
卡片审阅判定（`card_reviews`）与摘要拇指评分（`card_ratings`）已由 timeline 的卡片审阅流与
详情页接入；其他未有完整用户交互 / 绑定的目标数据仍归各模块设计跟踪，
必须补齐范围与契约后才实现，不能仅因 03 列了表就暴露新功能。

## 9.8 待定设计清单

本清单是尚未定或需追认的设计决策；标 **已决定** 的给出结论与依据。截止点是首次需要该决策的
实现 / 接入动作，不是日历版本。**多平台适配相关项（#1 / #18 / #24）已提上日程**，
须尽快落各自决策记录并按 G-host / G-native 门禁推进，不再无限期搁置。

| # | 待定项 | 负责模块 / 决定者 | 必须决定的时机与规范 |
|---|---|---|---|
| 1 | 平台适配形态及宿主 | recording / 工程，delivery 协作 | 大规模原生实现前；06 §6.6、G-host/G-native。现状：macOS / Windows 以进程内 cgo 静态库（Windows 另含 DLL）桥接，相关能力已经用户确认验收；形态总记录 `recording-native-adapter.md` 未落盘，其它候选不删除 |
| 2 | 屏幕捕获方式 | recording / 工程 | **已决定**：macOS 用 ScreenCaptureKit 离散单帧截图（`CaptureOnce`，无持续流），Windows 用 DXGI/WGC，见 [屏幕截屏决策](decisions/recording-screen-capture.md)；适配形态本身仍是 #1 |
| 3 | 系统事件订阅方式 | recording / 工程 | 06 §6.2。现状：macOS / Windows 原生事件与 Go 状态机已接入并经用户确认验收（[04 §4.1.5](04-data-flow.md#415-睡眠--唤醒--锁屏)）；正式订阅选型汇总的决策记录仍待补，Linux System 未实现 |
| 4 | 钥匙串访问方式与身份 | providers / 工程，delivery 协作 | **访问方式已决定**：macOS 用 `security` CLI，Windows 用 Credential Manager，Linux 用 Secret Service / `secret-tool`，见 [macOS 决策](decisions/providers-secrets-keychain.md) 与 [Linux 决策](decisions/providers-secrets-linux.md)；签名、升级与真实桌面身份行为仍属 G-native |
| 5 | 状态栏与激活策略 | recording / 工程 | G-host 已于 2026-09-22 实测验收；正式形态仍待定，需尽快落决策记录（12-02 已实现 macOS 原生面板，尚无对应决策记录） |
| 6 | 适配协议（若进程外） | recording / 工程 | 两侧实现前；05 §5.8。现有平台均为进程内桥接，暂不涉及 |
| 7 | 分段容器与编码格式 | recording / 工程 | **已决定**：HEVC 帧段（捕获时直接追加，免 JPEG staging），见 [decisions/recording-frame-segments-hevc.md](decisions/recording-frame-segments-hevc.md) |
| 8 | 帧解码与视频合成 | recording / 工程协调，timeline 消费 | 分别在 media-read / EncodeVideo 实现前；06 §6.2 |
| 9 | 自动更新链路 | delivery / 工程 | **已决定并实现**：GitHub Actions 在 Release 发布后补齐两端安装器，资产齐备并签名后上传 appcast；客户端为 macOS Sparkle 2 / Windows WinSparkle + NSIS，见 [macOS 决策](decisions/delivery-auto-update.md)与 [Windows 决策](decisions/delivery-auto-update-windows.md) |
| 10 | 数据库备份保留份数 | data / 工程 | **已决定：7 份**，见 [decisions/data-backup-retention.md](decisions/data-backup-retention.md) |
| 11 | 解析失败的提示与处置体验 | timeline / 产品 | 禁止静默丢弃已是硬约束。现状：按 `kind` 本地化的失败详情、失败批次重试与按日删除已实现（一键删除 11-30 用户确认），见 [timeline 执行册](modules/timeline.md)；产品层决策记录未落盘，改动交互前先补 |
| 12 | 统一重试后的用户可观察行为 | timeline / 产品，providers 协作 | 现状：自动重试 / 冷却、显式重试与重处理已实现，auth 类失败的 UI 提示与 `RequeueFailed` 行为仍有已知边界（见 [timeline 执行册](modules/timeline.md)）；改动重试入口或策略前先补决策记录 |
| 13 | 每周丰富图表与 DTO 子模型 | weekly / 产品 + 设计 | 热力图、应用关系或流向图进入范围前；现有聚合首屏不扩 DTO，见 05 §5.11 |
| 14 | 导出与批量删除入口 | data / 产品 | 新入口实现前；不据此自动扩大范围 |
| 15 | llm_calls 与卡片留存上限 | data / 产品 | 相关留存策略实现前；07 §7.6 |
| 16 | 已实现的 Chat 是否单独分期交付 | delivery / 范围 | **已决定（2026-11-30）**：不以版本号分期，Chat 与其他模块一样按实现与验证状态描述，见 [modules/chat](modules/chat.md) |
| 17 | apiRevision 的生产检查 | preferences / 工程 | 前后端版本不一致处理接入前；05 §5.10 |
| 18 | Windows 发布范围 | delivery / 范围，recording 提供证据 | 已实现能力于 10-13 用户确认；Authenticode 材料未独立核验，发布授权仍须用户明确给出。[WC](08-testing-strategy.md#863-wc真实-windows-捕获矩阵)、[WD](08-testing-strategy.md#864-wd真实-windows-分发矩阵)与 DB-8 保留为可复核矩阵 |
| 19 | 每日摘要 / 日记 summary 的生成触发、刷新与失败交互 | daily / 产品 + 工程 | 若新增绑定先补 05 与双侧契约。现状：日报手动生成、后台补生成与当天刷新已实现，日记 AI summary 已于 v19 移除；录制后即时生成暂缓（AUD-07），见 [daily 执行册](modules/daily.md)；扩展触发方式前先补决策记录 |
| 20 | 多显示器是否恢复"跟随光标的活跃显示器" | recording / 产品 + 工程 | 多显示器支持进入范围前；当前冻结为系统主显示器（[04 §4.1.2](04-data-flow.md#412-只截一块显示器系统主显示器)） |
| 21 | Windows 截图是否合成鼠标指针 | recording / 工程 | **已决定**：`ShowsCursor` 为平台尽力而为；Windows 当前不合成指针，置位为 no-op。见 [Windows 决策记录 §3](decisions/recording-screen-capture-windows.md#3-与-macos-的差异四条不能忽略) |
| 22 | MCP 传输与进程模型 | agent / 工程，delivery 协作 | **已决定并实现**：本机共享 Streamable HTTP（默认关闭）与 stdio `daygo mcp`，读走只读 DB、写走 socket；来源封闭为 `agent.sock` / `cli` / `mcp`，只为审计标签。见 [决策](decisions/agent-mcp-transport.md)与 [05 §5.9.3](05-interface-contract.md#593-mcp-服务器) |
| 23 | Chat 会话模型、流式输出、消息留存与 provider 路由 | chat / 产品 + 工程 | **会话模型、流式、provider 路由已决定**，见 [decisions/chat-session-model.md](decisions/chat-session-model.md)；消息留存与审计来源标记仍待定，与 #15 / #22 一并定 |
| 24 | Linux 适配器形态 | recording / 工程，delivery 协作 | **已排期**。Secrets 已决定用 Secret Service / `secret-tool`，见 [Secret Service 决策](decisions/providers-secrets-linux.md)；[Linux 截图决策](decisions/recording-screen-capture-linux.md)已落定 GNOME 46 配套扩展截图试点（§7）与 Wails 托盘恢复入口（§8），发布包先做 Ubuntu 24.04 `.deb`（[决策](decisions/delivery-linux-packaging.md)）；X11 / 其它桌面捕获、System 与其它分发形态仍在决策中 |
| 25 | Windows 终端 CLI 入口（发布构建为 GUI 子系统，终端无输出；候选：附带控制台子系统的 `daygo-cli.exe`，或维持仅 MCP） | agent / 工程，delivery 协作 | **待定**（2026-09-25 用户确认暂缓）；决策前不改安装包内容，见 [agent 执行册](modules/agent.md) |
| 26 | play 小游戏范围：玩法选型、是否随应用提供、`play.enabled` 默认值与可选扩展「今日拼图」 | delivery / 范围，play 协作 | **提议，待用户确认**。见 [决策记录](decisions/play-game-style.md)与 [play 执行册](modules/play.md)；确认前不实现代码、迁移或绑定 |
| 27 | 空闲采样信号 | recording / 工程 | **macOS 已决定并实现**，见 [决策](decisions/recording-idle-sampling.md)。Windows 待真机确认哪个接口能反映播放器阻止显示器休眠，Linux 随 System 端口；决策前保持 NULL |

决定写入 `docs/decisions/<module>-<topic>.md`，记录候选、实验、结果、边界与回退，
同步相应公共规范。无证据不标为已决定。

## 9.9 开始与结束一次工作

1. 选择功能模块及具体能力，读执行册与引用的公共规范，检查代码事实及阻塞条件。
2. 写出本次输入、可观察结果、失败条件和最小切片；有风险先补匿名夹具。
3. 按契约实现并验证；共享边界的小提交依次合入，其他模块按已确认契约继续推进。
4. 改写执行册中受影响能力的当前状态与未验证边界（覆盖旧描述，不追加日期段落），
   同步能力接入状态与待决项；保持“fake 通过”和“真实集成通过”分开。
5. 完成一个内部一致、可独立验证的成果后提交；验证命令、结果、限制与回退写进提交说明。

不为贴合功能执行册而迁移现有代码目录；功能模块是协作单位，02 的技术分层仍然适用。
