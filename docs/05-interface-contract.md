# 05 接口契约

> **状态：规范草案。** 本文把 [02 §2.1](02-architecture.md#21-模块图) 的模块边界收敛为可实现、
> 可测试的契约：方法签名、字段级 DTO、错误码、事件语义、版本与兼容性规则。
>
> 本文把正式绑定、临时联调绑定和端口形状分开描述。**实现与验证的当前状态以
> [09 §9.1](09-roadmap.md#91-模块总表) 的模块总表为唯一权威**，本文不维护状态快照，
> 只在必要处标注「规划中」以区分已交付契约与目标契约。
> 平台适配边界（§5.8）仍为 **待定设计**：只定义任何实现都必须满足的要求，不定义协议本身。

## 5.1 本文的定位

| 文档 | 回答的问题 | 与本文的关系 |
|------|-----------|-------------|
| [02](02-architecture.md) | 有哪些模块、依赖方向、目录结构 | 本文的接口必须落在这些边界上 |
| [03](03-data-model.md) | 数据长什么样 | DTO 字段注释用 `→ 列名` 指向来源 |
| [04](04-data-flow.md) | 行为规则与常量 | 本文只定义*形状*，行为以 04 为准 |
| [08](08-testing-strategy.md) | 如何证明行为正确 | 本文每条契约都指向 §5.10 的测试门禁 |
| **本文** | **签名、字段、错误、事件、版本** | 实现与评审时的接口唯一出处 |

规则同 [AGENTS.md](../AGENTS.md)：若实现发现契约与代码事实冲突，**以可复现实验和当前代码
为准，并在同一个 commit 内修正本文**。不要让文档和绑定层各自漂移。

## 5.2 边界总览

```mermaid
flowchart TD
    VUE["Vue 3 + TypeScript"]
    B1["B1 绑定 API · 事件 · 资源 URL"]
    APPL["internal/app"]
    B2["B2 消费者侧服务接口"]
    SVC["services: analysis / ai / insight"]
    B3["B3 storage · settings 接口"]
    FOUND["foundation: storage / settings / domain / timeutil"]
    B4["B4 platform 端口"]
    ADAPT["平台适配层（形态待定设计）"]
    B5["B5 适配边界（待定设计）"]
    OS["宿主系统能力（macOS 主线 · Windows/Linux 排期中）"]
    B6["B6 对外接口：CLI / agent.sock / MCP（推迟）"]
    EXT["外部 agent · 用户脚本"]

    VUE --> B1 --> APPL
    APPL --> B2 --> SVC
    SVC --> B3 --> FOUND
    SVC --> B4
    APPL --> B4
    B4 --> ADAPT --> B5 --> OS
    EXT --> B6 --> APPL
```

| 边界 | 参与方 | 形态 | 状态 | 规范位置 |
|------|--------|------|------|----------|
| B1 | Vue ↔ `internal/app` | 生成的 Wails 绑定 + 事件 + HTTP 资源 | 形态已定，方法随功能能力接入 | §5.5 |
| B2 | `app` ↔ services | Go 方法调用，接口定义在消费者侧 | 已定 | §5.6 |
| B3 | services ↔ foundation | Go 接口，纯值语义 | 已定 | §5.6 |
| B4 | Go ↔ `platform` | Go 接口 + channel | 已定 | §5.7 |
| B5 | 适配层 ↔ 系统能力 | — | **待定设计** | §5.8 |
| B6 | 外部 ↔ Daygo | CLI JSON / NDJSON socket / MCP 工具面 | 已定，部分实现 | §5.9 |

### 5.2.1 按功能能力的可用性

绑定随具体能力接入。负责模块与依赖见 [09](09-roadmap.md#93-能力接入表)，不等待该模块
所有功能同时完成。模块标识不是新的 CapabilitiesDTO.Features 值，现有字段与版本语义保持。

| 负责模块 | 绑定能力 | 真实接入条件 |
|---|---|---|
| preferences | GetCapabilities、GetSettings / UpdateSettings、设置搜索、公共前端 wrapper | 功能与锁状态真实提供。设置读写需 settings-store / settings-access。搜索匹配界面文案 |
| recording | 录制开关 / 暂停 / 状态、权限与系统入口 | System / Capture、G-host / G-native / G-data |
| providers | Provider 配置、路由、密钥与连接测试 | db-core、settings-access、Secrets、真实协议客户端 |
| timeline | GetDayContext、时间线 / 分类 / 搜索、媒体、重试和重处理 | 各自需要的 time / cards / capture / media-read / provider-client |
| daily | 每日摘要、日记、目标 | time / cards、持久化；生成需文本客户端，提醒需 notifications |
| weekly | 每周聚合 | time 周边界 / cards，不依赖 daily 完成 |
| data | GetDiagnostics | 可观测封装及各功能真实诊断来源 |
| delivery | 更新状态和检查 | Updater、安全重启与身份 / 分发验证 |

当前挂在 `Backend` 上、属于正式契约的绑定方法仍按 §5.2.1 计数；另有明确标注为临时用途的
`CaptureTest` 与 `OpenCaptureTestFolder` 联调绑定，用于隔离验证真实 Capture ABI。它们不读写
数据库、不读取正式配置，且不应被正式产品页面依赖。前端 `__DAYGO_TEST_TOOLS__` 只移除测试页，
绑定仍注册在 Wails 上，因此 Go 侧另设构建门：带 `production` 且不带 `daygo_test_tools` 标签的
正式构建中，`CaptureTest`、`OpenCaptureTestFolder` 与 `ClearHistoryData` 在执行任何操作前返回
`permission_denied`，`PollSystemEvents` 返回空列表；开发 / 测试构建及 `VITE_DAYGO_TEST_TOOLS=1`
的 QA 构建（构建脚本同时加 `daygo_test_tools`）保持可用。录制联调面板与设置页共用
`PickApplication`（正式绑定）打开原生应用选择器。
Windows 联调面板另通过正式 recording bindings 驱动共享 recorder，以验证文件与数据库提交闭环。

| 模块 | 已实现的绑定 | 真实程度 |
|---|---|---|
| agent | `GetAgentConnection` | 读写实例启动时监听 `agent.sock`（0600），写入经与 chat 同源的共享执行器（同校验、同事件），每次请求服务端校验 `agentEditsEnabled`，成功写入追加 `agent-writes.log`；绑定只报告可执行路径、socket 状态与共享 MCP 监听地址 |
| preferences | `GetCapabilities`、`GetSettings / UpdateSettings`、`GetSettingsSearchCatalog`、`SearchSettings`、`SetWindowBackground`、`GetUIVisibility` | 真实读写 `app_settings`。`canWrite` / `isCaptureOwner` 来自真实实例锁。设置搜索基于静态条目与当前语言文案。`SetWindowBackground` 把 `#rrggbb` 颜色刷到原生窗口背景，供前端跟随主题过渡 |
| timeline | `GetDayContext`、`GetTimelineDay`、`SearchCards`、`GetCardMedia`、卡片写操作、`SaveCategories`、`RetryBatches`、`StopRetries`、`DeleteBatches`、`DeleteDayFailures`、`ReprocessDay`、`ReprocessCard`、`SaveCardReview`、`ClearCardReview`、`GetCardVerdict`、`GetReviewTotals`、`SaveCardRating`、`ClearCardRating`、`GetCardRating` | 真实 4 点边界与周边界计算；卡片查询 / 写操作走 `timeline_cards`，写后发合并的 `timeline:updated`；失败批次可手动重试、停止自动重试或软删除，可按所选逻辑日批量软删除，整日按批次重处理，单张卡片重写其自己的时间窗；审阅判定持久化在 `card_reviews` 并可按卡片读回 / 按日聚合，摘要拇指评分持久化在 `card_ratings` 并可按卡片读回（两者都不改写卡片，因此都不发事件）；`GetCardMedia` 返回卡片时间窗内的帧引用（上限 600，经固定尺寸预览或原帧资源回放，§5.5.4）。`SearchCards` 在只读实例中也按相同规则查库和分页。`ClearHistoryData` 是开发测试入口，详见下文 |
| daily | `GetDailyRecap`、`GenerateDailyRecap`、`SaveDailyRecap`、`GetJournalDay`、`SaveJournalDay`、`GetDayGoal`、`SaveDayGoal` | 真实读写 `journal_entries` / `day_goals` / `daily_standup_entries`；`GenerateDailyRecap` 走分析 Provider 生成并覆盖重写；日报站会即当日 AI 摘要，日记不再单独存 AI summary |
| daily / weekly | `GetTokenUsage` | 全部已记录模型尝试的只读用量；逻辑日按小时、周按逻辑日，统一缓存口径并提示未报告数量 |
| weekly | `GetWeeklyDashboard` | 真实只读聚合（`CategoryMinutesInRange` + `CardSpansInRange` + insight 排除 System / isIdle，含按日明细与洞察）；周边界周一 4 点对齐（decisions/weekly-boundary-monday） |
| data | `GetDiagnostics` | 真实数据库统计；无数据源的字段经 `unavailable` 说明原因 |
| recording | `GetRecordingState`、`SetRecording`、`PauseRecording`、`ResumeRecording`、`GetRecordingDirectory`、`SetStatusItemLabels`、`SetNativeUiLabels`、`GetPermissionState`、`RequestScreenRecordingPermission`、`OpenSystemSettings`、`SetPermissionRestartArmed`、`RelaunchForPermission`、`PickApplication`、`GetBlockedApplications`、`DescribeApplications`、`ListInstalledApplications`、`GetPrivacyCompatibility` | recorder 使用当前平台 Capture、正式 settings 与 CaptureStore；Windows 无 macOS TCC 提示时只对录制状态报告 `granted`；Linux 无 System 时录制权限由 Capture 的可选 `CapturePermissionReporter` 报告；`SetPermissionRestartArmed` / `RelaunchForPermission` 承载授权后的完全退出 + 自动重启（见权限组说明）；隐私名单读取 `privacy.blockedApplicationIds`，名称与图标由 `ApplicationInspector` 解析，未解析到的条目只回 ID；`ListInstalledApplications` 供隐私页应用网格枚举（只含 ID 与名称，不含图标，图标经 `DescribeApplications` 按批解析；优先使用 `ApplicationInspector` 的可选 `ApplicationLister`（Linux），否则回退 System；两者都没有时返回 `native_unavailable`，前端保留 picker 兜底）；Windows 设置页同时显示真实系统 build 与 26100 隐私能力门禁 |
| recording（联调） | `CaptureTest`、`OpenCaptureTestFolder`、`PollSystemEvents` | 直接调用平台 `Capture` 或排空系统事件广播缓冲；均不接 recorder / storage / config。`PollSystemEvents` 是共享广播缓冲的排空口（recorder 与测试页都要观察全部原生事件，直接消费会互相抢），**会消费缓冲**，正式产品页面不得调用。正式构建中前两者返回 `permission_denied`，`PollSystemEvents` 返回空列表（见上文构建门） |
| providers | `ListProviders / AddProvider / UpdateProvider / DeleteProvider`、`GetProviderRouting / SetProviderRouting`、`DeleteProviderSecret`、`ListProviderModels`、`TryProvider` | 真实读写 `providers` 表与路由链；密钥随新增 / 更新经 Secrets 端口进钥匙串；模型列表单次请求无缓存；`TryProvider` 单次发送用户图文并返回文本，只保存 attempt 元数据 |
| chat | `ListChatConversations`、`CreateChatConversation`、`DeleteChatConversation`、`RenameChatConversation`、`SetChatConversationProvider`、`SetChatConversationModel`、`GetChatMessages`、`SendChatMessage`、`CancelChatTurn` | 真实多会话读写 v4/v6 表；`SendChatMessage` 异步发起工具循环回合（信封解析、`chat.editMode` 门禁、8 次调用 / 64 KiB / 120 s 预算），回合内每条消息落库后发 `chat:updated`；写工具经与绑定同源的共享路径；HTTP attempt 计入 `llm_calls`（purpose=`chat`） |

没有数据库时（第二实例或打开失败），设置值与诊断返回 `database_error`，设置搜索可独立调用。
上表只说明绑定与本地实现已存在。2026-10-13 用户确认此前仍待验收的已实现能力及后续增量、
长期观察与真实安装升级均已验收；未附逐项运行记录，未实现功能与待定设计保持原状态。
原待验收正式身份按用户确认已验收，证书 / 公证 / CI 材料本轮未独立核验或补录。
确认代码范围与历史证据边界见 [09 §9.1.1](09-roadmap.md#911-本轮验收记录与证据边界)。
fake 的覆盖以 §5.7.4 为准。

> **绑定对象上的导出方法就是前端 API。** Wails 绑定会导出绑定对象的**每一个**导出方法，
> 因此“顺手导出一个装配用的 helper”等于无声地改了契约。这已经发生过一次：
> `SetEventEmitter` 与 `Store` 曾因为导出而进入生成的 `Backend.d.ts`，后者还把
> `storage.Store` 拉进了生成的 `models.ts`——把一个前端永远不该持有的数据库句柄
> 变成了它的类型。两者已改为非导出，并由 `internal/app/bindings_test.go` 用反射断言
> `*Backend` 的导出方法集合恰好等于上表，改动契约必须同时改文档、改这张表和改那份清单。

**未实现的方法不要先放一个返回假数据的桩。** 前端据 CapabilitiesDTO.Features
决定渲染什么，而不是靠调用失败试探；测试 fake 不进入正式绑定。
签名、DTO、事件及错误码的公共规范仍由本文唯一维护。

## 5.3 通用约定

### 5.3.1 命名

- Go 绑定方法：动词开头的 PascalCase。`Get*` 单值、`List*` 集合、`Update*` 局部改、
  `Save*` 整体覆盖、`Set*` 开关、`Delete*` 删除、`Request*` 触发系统交互。
- DTO：仅 `internal/app` 使用 `*DTO` 后缀；服务层与 foundation 返回 `internal/domain` 类型。
  **DTO 不得泄漏到服务层，domain 类型不得直接绑定给前端**——否则内部重命名会变成前端
  破坏性变更。
- 绑定 JSON 字段：`lowerCamelCase`，**每个字段都必须写显式 `json` tag**，不依赖框架的
  默认导出名推导。
- 对外接口（§5.9）使用 `snake_case`。这是两套独立命名域，不要为了"统一风格"去改 CLI 输出。

### 5.3.2 时间与日期

时间表示是本项目最容易出错的地方（[风险 H-2](10-risks.md#h-2时钟串解析偏差)）。
跨 B1 只允许下列五种表示：

| 语义 | 线上类型 | 格式 | 边界 | 用途 |
|------|----------|------|------|------|
| 逻辑日 `day` | `string` | `yyyy-MM-dd` | **凌晨 4 点** | 时间线、日记、目标、卡片归属 |
| 日历日 `standupDay` | `string` | `yyyy-MM-dd` | 午夜 | 每日站会摘要 |
| 时刻 `*Ts` | `number`（int64） | Unix 秒，UTC | — | 范围查询、排序、派生计算 |
| 时钟串 `start` / `end` | `string` | 本地化 `h:mm a` | — | LLM 原始输出，仅展示与解析源 |
| 时长 | `number` | 单位写进字段名：`*Seconds` / `*Minutes` | — | 展示与聚合 |

三条硬规则：

1. **绑定层不传 `time.Time`。** 它会被序列化成带时区的 RFC3339 字符串，前端再解析一次，
   等于引入第二个时区来源。统一用 Unix 秒 + 逻辑日字符串。
2. **`day` 只能由 `internal/timeutil` 生成。** 前端**不得**用 `Date` 自行推算逻辑日；
   午夜到凌晨 4 点之间自算必然错一天。需要"今天"时调用 `GetDayContext("")`。
3. **`start`/`end` 与 `startTs`/`endTs` 同时返回，且不得由前端互相推导。** 字符串来自
   LLM，整数由 Go 按 [03 §3.5](03-data-model.md#35-时钟串派生) 的锚点规则派生；
   任何一方在前端重算都会产生偏移。

`GetDayContext("")` 返回当前逻辑日以及当前日历日；显式传入 `yyyy-MM-dd` 时，`day` 与
`standupDay` 都使用该日期键，而逻辑日的真实起止时刻仍只由后端返回。这样 Timeline 与 Daily
可以共享历史日期选择，且历史 Daily 不会误读当天的日报。

### 5.3.3 可空、枚举、集合

- 可空：Go 用指针，TS 侧为 `T | null`。**禁止 `0`、`""`、`-1` 哨兵值**。
  唯一例外是 `AppearanceSettingsDTO.Language` 的空串——它表示"跟随系统"，是一个真实取值
  而非缺失，并且在 §5.5.2 显式说明。
- 枚举：一律字符串常量，Go 侧 `type XxxState string`。跨界不使用整型枚举。

  | 枚举 | 取值 |
  |------|------|
  | `RecordingState` | `idle` `starting` `capturing` `paused` |
  | `PermissionState` | `granted` `denied` `not_determined` |
  | `BatchStatus` | `pending` `processing` `succeeded` `failed` `failed_empty` `skipped_short` |
  | `JournalStatus` | `draft` `intentions_set` `complete` |
  | `ProviderProtocol` | `openai`（Chat Completions） `openai_responses` `anthropic`（Messages） `gemini`（Google Gemini） |
  | `AppTheme` | `system` `light` `dark` |

- 集合方法必须有**确定的排序**和**明确的上限**，否则黄金测试无法比较：

  | 集合 | 排序 | 上限 |
  |------|------|------|
  | 时间线卡片 | `startTs ASC, id ASC` | 一个逻辑日 |
  | 分类 | `sortOrder ASC, name ASC` | 无（用户量级） |
  | Provider | `sortOrder ASC` | 无 |
  | 搜索结果 | `startTs DESC, id DESC` | 默认 50，最大 200 |
  | 卡片帧引用（`GetCardMedia`） | `capturedAtTs ASC` | 最大 600 |
  | 帧条（`GetFrameStrip`，规划中） | `capturedAtTs ASC` | 最大 240 |

### 5.3.4 粒度与副作用

- **每屏一次调用。** `GetTimelineDay` 要一次带回卡片、合计、分类和失败分组，而不是让前端
  拼装四次调用。
- 写方法必须声明：是否幂等、触发哪些事件、需要哪种所有权。§5.5.1 的表格逐方法给出。
- **写方法不返回被写实体的全量快照**，除了 `UpdateSettings`（返回生效后的完整
  `SettingsDTO`，因为设置存在跨键规范化和夹取，前端无法自行预测结果）。其余写操作靠事件
  触发前端重新拉取。

## 5.4 错误模型

Wails 只把 `error` 的 `Error()` 文本传给前端，结构会丢失。因此约定**单一编码规则**：
所有绑定方法返回的错误都由 `internal/app/apperr` 构造，文本形如 `daygo:<code>: <message>`。

```go
package apperr

type Code string

// Error 是绑定层唯一允许跨界的错误类型。
type Error struct {
    Code    Code
    Message string // 面向用户、不含敏感数据、不本地化
    err     error  // 内部链，仅用于日志，不跨界
}

func (e *Error) Error() string { return "daygo:" + string(e.Code) + ": " + e.Message }
func (e *Error) Unwrap() error { return e.err }

// E 包装内部错误并附加对外码。绑定方法的每个返回路径都必须经过它。
func E(code Code, msg string, err error) *Error
```

前端薄 wrapper 解析首段，未匹配的一律降级为 `internal`：

```ts
const RE = /^daygo:([a-z_]+): ([\s\S]*)$/

export function toApiError(e: unknown): ApiError {
  const raw = e instanceof Error ? e.message : String(e)
  const m = RE.exec(raw)
  return m ? { code: m[1] as ApiErrorCode, message: m[2] } : { code: 'internal', message: raw }
}
```

### 5.4.1 错误码表（封闭集合）

`retryable` 与 `report` 是**静态映射**，两侧都按此表处理，不通过负载传递。

| code | 含义 | 可重试 | 上报 | 前端处理 |
|------|------|:------:|:----:|----------|
| `invalid_argument` | 参数格式或取值非法 | 否 | 否 | 表单内联报错；属于前端 bug |
| `not_found` | 目标不存在或已软删除 | 否 | 否 | 空态；刷新当前视图 |
| `not_capture_owner` | 捕获所有者锁被另一实例持有 | 否 | 否 | 只读查看器模式提示 |
| `permission_denied` | 屏幕录制等系统授权缺失 | 否 | 否 | 引导到系统设置 |
| `provider_not_configured` | 未配置 provider 或密钥缺失 | 否 | 否 | 跳转 provider 设置 |
| `provider_failed` | provider 调用失败（含限流、超时） | **是** | 采样 | 可重试提示，保留失败批次 |
| `native_unavailable` | 平台适配层不可用或正在重启 | **是** | 是 | 稍后重试；录制状态标为未知 |
| `media_decode_failed` | 帧或分段无法解码 | 否 | 采样 | 占位图，不阻塞列表 |
| `conflict` | 写入争用（`SQLITE_BUSY`、卡片改写串行化超时） | **是** | 采样 | 自动重试一次后提示 |
| `database_error` | 数据库损坏、不可用、磁盘问题 | 否 | 是 | 阻塞态错误页 + 诊断入口 |
| `canceled` | 调用方或上下文取消 | 否 | 否 | 静默 |
| `internal` | 未分类缺陷 | 否 | 是 | 通用错误提示 + 反馈入口 |

三条约束：

1. **`message` 绝不包含屏幕内容、窗口标题、文件路径、API key 或 LLM 负载**
   （[07 隐私与安全](07-privacy-security.md)）。需要定位信息时放进内部错误链，只进日志。
2. 表内每个 code 都必须有测试覆盖：绑定层错误路径必须返回 `*apperr.Error`，且 code
   属于本表（见 §5.10）。
3. §5.9 的对外错误码集合与本表**语义对齐但物理独立**：`protocol_error` / `edits_disabled`
   属于对外协议，不因内部改名而变动。

---

## 5.5 B1：前端 ↔ Go

### 5.5.1 绑定方法目录

签名以 `internal/app` 的目标绑定方法给出（当前绑定对象名为 `Backend`）。
“负责模块”协调实现，“接入条件”列出需要的能力；它们不改变方法签名或承诺已实现。
正式契约方法见 §5.2.1；临时 `CaptureTest` / `OpenCaptureTestFolder` 联调方法另列于录制表中。

#### 会话与能力

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetDayContext(day string) (DayContextDTO, error)` | timeline | time 日期子能力 | 读 | — | `invalid_argument` |
| `GetCapabilities() (CapabilitiesDTO, error)` | preferences | 实际功能 / 锁状态 | 读 | — | — |
| `GetUIVisibility() UIVisibilityDTO` | preferences | UI 宿主 | 读 | `ui:visibility-changed` | — |
| `ConfirmWindowRelease(token, state)` / `TakeWindowResumeState()` | preferences | UI 宿主 | 确认回收 / 一次性读取内存快照 | `ui:prepare-window-release` | — |
| `ReportWindowReleaseHold(token, reason, sequence)` | preferences | UI 宿主 | 诊断：记录页面暂不能回收的封闭原因，不影响回收决定 | `ui:prepare-window-release` | — |
| `TakeStatusPanelPlanDay() string` | plan | macOS 状态栏 | 一次性读取内存中的逻辑日，无待办跳转时返回空串 | `ui:show-status-panel-plans` | — |
| `GetDiagnostics() (DiagnosticsDTO, error)` | data | diagnostics / db-core | 读 | — | `database_error` |

`day` 传空串表示"当前逻辑日"。其余所有接受 `day` 的方法**必须**收到合法 `yyyy-MM-dd`，
否则返回 `invalid_argument`——`"today"` 这类别名只在 `GetDayContext` 和 CLI 存在。

#### 时间线

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetTimelineDay(day string) (TimelineDayDTO, error)` | timeline | time / cards | 读 | — | `invalid_argument` `database_error` |
| `GetCard(cardID int64) (TimelineCardDTO, error)` | timeline | cards | 读 | — | `not_found` |
| `SearchCards(req CardSearchRequestDTO) (CardSearchResultDTO, error)` | timeline | cards 搜索 | 读（含只读实例） | — | `invalid_argument` `database_error` |
| `UpdateCardCategory(cardID int64, category string) error` | timeline | cards / 分类 / 写入锁 | 写·幂等 | `timeline:updated` | `not_found` `invalid_argument` |
| `UpdateCardTitle(cardID int64, title string) error` | timeline | cards / 写入锁 | 写·幂等 | `timeline:updated` | 同上 |
| `UpdateCardSummary(cardID int64, text string) error` | timeline | cards / 写入锁 | 写·幂等（空串清除） | `timeline:updated` | `not_found` |
| `UpdateCardDetailedSummary(cardID int64, text string) error` | timeline | cards / 写入锁 | 写·幂等（空串清除） | `timeline:updated` | `not_found` |
| `DeleteCard(cardID int64) error` | timeline | cards / 写入锁 | 写·幂等（软删除） | `timeline:updated` | `not_found` |
| `MergeCards(input MergeCardsInputDTO) (MergeCardsResultDTO, error)` | timeline | cards / 分类 / 写入锁 / 分析串行化 | 写·非幂等（原 ID 重放返回 `not_found`） | `timeline:updated` | `invalid_argument` `not_found` `not_capture_owner` `database_error` |
| `RetryBatches(batchIDs []int64) error` | timeline | 批次 / provider-client / media-read | 写·非幂等 | `timeline:updated` `batch:failed`（`batch:progress` 规划中） | `not_found` `conflict` |
| `StopRetries(batchIDs []int64) error` | timeline | 批次 / 写入锁 | 写·幂等（封顶 attempts） | `timeline:updated` | `not_found` `invalid_argument` |
| `SaveCategories(categories []CategoryDTO) error` | timeline | 分类 / 写入锁 | 写·幂等（全量覆盖） | `timeline:updated`（仅改名触及的日期） | `invalid_argument` `not_capture_owner` |
| `ApplyCategoryPreset(categories []CategoryPresetDTO) error` | timeline | 分类 / 设置 / 写入锁 | 写·幂等（仅首次引导：按名更新 / 新建预设行，删除无引用的其余用户分类；引导完成后拒绝） | —（匹配保留存储名，不改写卡片） | `invalid_argument` `conflict` `not_capture_owner` |
| `DeleteBatches(batchIDs []int64) error` | timeline | 批次 / 写入锁 | 写·幂等（软删除） | `timeline:updated` | `not_found` `invalid_argument` |
| `DeleteDayFailures(day string) error` | timeline | time / 批次 / 写入锁 | 写·幂等（软删除） | `timeline:updated` | `invalid_argument` `not_capture_owner` `database_error` |
| `ReprocessDay(day string) error` | timeline | 批次 / 写入锁 | 写·非幂等（终态批次重置回 pending） | `timeline:updated` `batch:failed`（`batch:progress` 规划中） | `invalid_argument` `conflict` |
| `ReprocessCard(cardID int64) error` | timeline | observations / cards / 写入锁 | 写·非幂等（重写该卡片自己的时间窗） | `timeline:updated` | `invalid_argument` `conflict` `provider_failed` `provider_not_configured` `not_found` |
| `GetCardVerdict(cardID int64) (string, error)` | timeline | card_reviews | 读 | — | `invalid_argument` `database_error` |
| `SaveCardReview(cardID int64, verdict string) error` | timeline | card_reviews / 写入锁 | 写·幂等 | — | `invalid_argument` `not_capture_owner` |
| `ClearCardReview(cardID int64) error` | timeline | card_reviews / 写入锁 | 写·幂等 | — | `invalid_argument` `not_capture_owner` |
| `GetReviewTotals(day string) (ReviewTotalsDTO, error)` | timeline | time / card_reviews | 读 | — | `invalid_argument` `database_error` |
| `GetCardRating(cardID int64) (string, error)` | timeline | card_ratings | 读 | — | `invalid_argument` `database_error` |
| `SaveCardRating(cardID int64, rating string) error` | timeline | card_ratings / 写入锁 | 写·幂等 | — | `invalid_argument` `not_capture_owner` `not_found` |
| `ClearCardRating(cardID int64) error` | timeline | card_ratings / 写入锁 | 写·幂等 | — | `invalid_argument` `not_capture_owner` |
| `ClearHistoryData() error`（测试专用） | timeline | storage / 写入锁 / 录制空闲 | 写·非幂等 | `timeline:updated` `journal:updated` `goal:updated` | `permission_denied`（正式构建） `not_capture_owner` `conflict` `database_error` |

- `SearchCards` 的空白查询、查询超长、拆词超限、非法日期、倒序日期、越界页大小或非法游标
  返回 `invalid_argument`。读库失败返回 `database_error`。
  匹配、排序、分页与片段规则见 [时间线搜索决策](decisions/timeline-search.md)。
- `UpdateCardCategory` 的 `category` 必须是现有**用户**分类**名称**；不存在或为内置
  分类（`System` / `Idle`，由流水线赋值）时返回 `invalid_argument`，**不得**自动创建
  分类。
- `DeleteCard` 是软删除并返回可清理的 timelapse 路径给内部维护；对前端只是 `error`。
- `RetryBatches` / `ReprocessDay` 立即返回，结果经 `timeline:updated` / `batch:failed` 通知后重新拉取（`batch:progress` 规划中，当前不发送）：
  `RetryBatches` 重置 `attempts` 并清空失败信息后回到 `pending`；调用方传入的
  id 里只要有一个不是失败终态的批次，整个调用返回 `invalid_argument` 且不落任何改动。
- 真正退出（macOS Dock / Cmd+Q、状态栏退出、更新重启、系统退出）取消本次进程的手动 `RetryBatches` /
  `ReprocessDay` / `ReprocessCard` 任务。先取消请求并等待写入任务结束，再恢复未完成手动批次的
  原终态；失败批次封顶 `attempts`，下次启动不会自动继续。已成功结果保留，未完成任务不改卡片。
  关闭窗口后继续后台任务。手动批次原状态只保存在本次进程内存，强杀 / 崩溃仍沿用
  `processing` 启动恢复；自动新分析批次也沿用恢复规则。退出恢复写入失败时记录诊断，不能保证取消持久化。
- `StopRetries` 是 `RetryBatches` 的反向操作：把失败批次的 `attempts` 封顶到
  `MaxBatchAttempts`（不改状态、不删行、不发 LLM 调用），于是冷却重排（`RequeueFailed`）
  跳过它、失败面板不再宣称「将自动重试」。批次保持失败终态且可见，之后 `RetryBatches`
  仍能重置计数覆盖本操作，因此停止可逆。与 `RetryBatches` 同样要求所有 id 均为失败终态，
  否则返回 `invalid_argument` 且不落任何改动。
- `ReprocessCard` **同步**执行且**只重写这张卡片自己的时间窗**（[04 §4.3.5](04-data-flow.md#435-单卡重写)）：
  它复用该窗内已存的 observations 重跑一次 LLM，在 `[card.start, card.end)` 内重建卡片，
  两侧相邻卡片不受影响，也不产生 `batch:progress`。调用方必须按长任务设置超时
  （绑定层 5 分钟）。卡片没有来源批次、或该窗内没有 observations 时返回 `invalid_argument`；
  该窗仍有批次在 `pending` / `processing` 时返回 `conflict`；模型三次都给不出合法输出、
  或 provider 调用失败时返回 `provider_failed` 且**不写入任何改动**。
- `DeleteBatches` 软删除失败批次（`is_deleted = 1`）：行与 `batch_screenshots`
  成员保留，帧不会重新进入未分批集合被再次分析。对时间线表现为失败面板条目消失。
- `DeleteDayFailures` 以数据库时区的凌晨 4 点计算所选逻辑日，原子软删除与该日窗口相交且
  写入时仍为 `failed` / `failed_empty` 的批次。保留原活动卡片（包括由被软删除批次生成的旧卡）、
  截图及批次成员。跨 4 点的失败批次在两侧日期一起消失，均发 `timeline:updated`。没有匹配项时直接成功。
- `ClearHistoryData` 一键清空录制与分析历史（帧 / 批次 / 观测 / 卡片 / 日记 / 目标 /
  聊天 + recordings 文件），**保留** `app_settings`、`providers`、`categories` 等配置；
  仅限开发测试场景（正式构建返回 `permission_denied`，不删除任何数据），录制运行中返回 `conflict`。
- 审阅判定与摘要评分**不发** `timeline:updated`：两者都不改写任何卡片、分类或帧，
  时间线数据未失效。前端局部更新自己的状态即可（审阅判定另需重拉当日统计，
  由详情页向父级发内部事件完成，见 [modules/timeline](modules/timeline.md)）。

#### 帧与媒体

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetCardMedia(cardID int64) (CardMediaDTO, error)` | timeline | cards / captures 帧索引 | 读 | — | `invalid_argument` `not_found` `database_error` |
| `GetFrameStrip(fromTs, toTs int64, count int) ([]FrameRefDTO, error)`（规划中） | timeline | 帧索引 / 资源入口 | 读 | — | `invalid_argument` |

`GetCardMedia` 返回**引用**而非像素：卡片时间窗内的帧列表（`CardMediaFrameDTO`：数字
`screenshotID` + `capturedAtTs`），按时间升序，上限 600（与 storage 层一致）。像素在浏览器
按预览或原帧资源请求时才解码（§5.5.4）；无帧的卡片返回空列表而不是错误，播放器
渲染占位。规划中的 `GetFrameStrip` 是按时间窗（而非卡片）取帧引用的泛化形式，`count`
上限 240，超出即 `invalid_argument`。

#### 录制

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetRecordingState() (RecordingStateDTO, error)` | recording | System 或 CapturePermissionReporter / recorder 实际状态 | 读 | — | — |
| `GetRecordingDirectory() (string, error)` | recording | recording path resolution | 读 | — | `database_error` |
| `GetRecordingDirectoryMigration() (RecordingDirectoryMigrationDTO, error)` | recording / data | Windows 迁移状态 | 读 | — | `database_error` |
| `PickRecordingDirectory() (string, error)` | recording | Windows 原生目录选择器 | 用户交互 | — | `native_unavailable` |
| `MoveRecordingDirectory(target string) error` | recording / data | Windows 写入与捕获锁；完整迁移历史录制 | 写·非幂等 | `settings:changed` | `not_capture_owner` `invalid_argument` `conflict` `canceled` |
| `CancelRecordingDirectoryMove() error` | recording / data | 取消进行中的 Windows 复制 | 写·幂等 | — | — |

Windows 的有效录制目录由 `app_settings.storage.recordingsDirectory` 决定，空值回退到默认目录；迁移状态由 `storage.recordingsMigration` 保存。macOS 不提供迁移入口，继续使用默认目录。流程见[决策](decisions/recording-directory-windows.md)。
`RecordingDirectoryMigrationDTO` 返回 `source`、`target`、`phase` 和 `available`；`available=false` 表示自定义录制目录当前不可访问。`phase=copying` 可继续复制，`phase=committed` 表示新目录已生效但旧文件清理待重试。
| `CaptureTest(request CaptureTestRequestDTO) (CaptureTestResultDTO, error)` | recording（联调） | Capture 适配器 | 写·测试 | — | `invalid_argument` `permission_denied`（含正式构建拒绝） `native_unavailable` |
| `OpenCaptureTestFolder(path string) error` | recording（联调） | 系统文件管理器 | 写·测试 | — | `permission_denied`（正式构建） `invalid_argument` `not_found` `native_unavailable` |
| `PickApplication() (*ApplicationDTO, error)` | recording | Wails picker / ApplicationInspector | 写·用户交互 | — | `invalid_argument` `not_found` `native_unavailable` |
| `GetBlockedApplications() ([]ApplicationDTO, error)` | recording | settings-access / ApplicationInspector | 读 | — | `database_error` |
| `GetPrivacyCompatibility() (PrivacyCompatibilityDTO, error)` | recording | CapturePrivacyReporter | 读 | — | `native_unavailable` |
| `SetRecording(enabled bool) error` | recording | capture / db-core / 授权 | 写·幂等 | `recording:state` | `permission_denied` `not_capture_owner` `native_unavailable` |
| `PauseRecording(minutes int) error` | recording | recorder / 所有权 | 写·幂等 | `recording:state` | `invalid_argument` `not_capture_owner` |
| `ResumeRecording() error` | recording | recorder / 所有权 | 写·幂等 | `recording:state` | 同上 |
| `SetStatusItemLabels(labels StatusItemLabelsDTO) error` | recording | 平台状态栏 | 写·幂等 | — | `invalid_argument` |
| `SetNativeUiLabels(labels NativeUiLabelsDTO) error` | recording / delivery | 原生应用菜单、选择面板、平台更新弹窗 | 写·幂等 | — | — |

`PauseRecording` 的 `minutes` 取值 `15` `30` `60`，`0` 表示无限期暂停，其余值返回
`invalid_argument`。取正值时 recorder 在时长结束后自动恢复（守卫同系统事件恢复：其间的
手动 `Resume`、`Stop` 或系统事件都会取消挂起的定时器）；到点时若屏幕仍处于锁定 / 睡眠等
系统阻塞态，则先解除用户暂停但保持 `paused`，待系统解除阻塞再恢复捕获。
**用户暂停与系统事件导致的 `paused` 是不同状态，DTO 必须分开表达**
（`userPaused` 字段），否则唤醒后会误恢复用户主动关闭的录制。

`GetRecordingState` 不因录制权限查询失败而报错：查询失败（如 Linux GNOME 扩展未启用、
平台服务不可用）时仍返回 recorder 状态、所有权、暂停与最近帧信息，`permission` 为 `unknown`，
`reason` 为脱敏错误码（无法归类时为 `permission_unavailable`）；recorder 自身的 `LastError`
仍优先写入 `reason`。`unknown` 只表示无法确认，不代表已授权：前端显示「服务不可用」并提供
重新检查入口，不发送开始 / 恢复请求；`GetPermissionState` 保留原有错误语义。

`SetStatusItemLabels` 由前端在加载与语言切换时下发整套已本地化的菜单栏文案（原生状态栏在
webview 之外渲染，vue-i18n 无法直达）；后端存储该 bundle 并按 recorder 状态映射到状态栏
表面（录制中显示暂停时长项，macOS 平铺、Windows 子菜单；其余状态显示单一主操作），再转发
给平台适配层。适配层不持有产品状态或 locale；没有适配层时只缓存 bundle。
只读 / 不可用实例禁用录制操作，系统阻塞暂停不允许手动恢复；`starting` 与捕获重试失败分别
呈现忙碌与警告图标。macOS 菜单首行显示当前状态，完全相同的快照不重建菜单。

`StatusItemLabelsDTO` 必须全量下发，包含操作、状态、错误反馈、收尾失败的退出选择文案及
macOS 状态栏 Popover 短文案（`panelToday` 含 `{date}`、`panelMorePlans` 含 `{count}`、
`panelPause15`/`30`/`60`/`Indefinite`、`panelFocus`/`Distraction`/`Tracked`、
`panelPlanTitle`/`Active`、`panelQuitShort` 和复用 `common.duration` 的三个时长模板）。
每项须为非空 UTF-8、无 NUL、最多 4096 字节，`keepOpen` 与 `quitAnyway` 不得相同；不合格
返回 `invalid_argument` 且保留上一套文案。`pausedUntil` 使用 `{time}` 占位符，前端通过
vue-i18n 保留该字面 token，再由 Go 替换为本地 `HH:mm`。`GetRecordingState.userPaused` 和
`pauseEndsAtTs` 读取 recorder 实际暂停元数据；停止后清除，系统阻塞期间用户计时到期也会刷新。

`SetNativeUiLabels` 是**其余原生界面**的同一条通道：处理状态栏之外、同样在 webview 之外渲染
的文案。

```go
type NativeUiLabelsDTO struct {                                     // §5.5.1
    ApplicationPickerTitle  string `json:"applicationPickerTitle"`  // 原生应用选择面板标题
    ApplicationPickerFilter string `json:"applicationPickerFilter"` // 面板的可执行文件过滤器名称
    UpdateOwnerRequired     string `json:"updateOwnerRequired"`     // 更新弹窗：本实例不是捕获所有者，拒绝安装
    ApplicationMenu platform.ApplicationMenuLabels `json:"applicationMenu"` // macOS 应用 / 编辑 / 窗口菜单
    JournalReminderTitle    string `json:"journalReminderTitle"`    // 日记提醒通知标题
    JournalReminderBody     string `json:"journalReminderBody"`     // 日记提醒通知正文
    PlanStartTitle          string `json:"planStartTitle"`          // 计划开始通知标题，含 {title}
    PlanStartBody           string `json:"planStartBody"`           // 计划开始通知正文，含 {start} {end}
    PlanDistractionTitle    string `json:"planDistractionTitle"`    // 计划进行中分心提醒标题
    PlanDistractionBody     string `json:"planDistractionBody"`     // 同上正文，含 {title} {minutes}
    DayDistractionTitle     string `json:"dayDistractionTitle"`     // 当日分心超过目标上限提醒标题
    DayDistractionBody      string `json:"dayDistractionBody"`      // 同上正文，含 {minutes} {limit}
}
```

- `PickApplication` 在调起面板时读取前两个字段；面板不渲染标题的平台（macOS）不下发标题，
  过滤器只是可用性提示，权威校验始终在 `ApplicationInspector`。
- `updateOwnerRequired` 转发给实现 `platform.UpdateCopySink` 的更新适配器（§5.7）；由平台
  自行渲染安装提示的适配器不实现该端口，下发被跳过。
- `applicationMenu` 经可选 `ApplicationMenuCopySink` 下发 20 个标题（完整字段见
  `internal/platform/types.go`），仅替换既有菜单项文案，保留 selector、快捷键和 responder chain。
  Cmd+Q 的应用菜单标题为“退出 Daygo”（`quit`）；Dock 的“退出”由 macOS 渲染。
- `journalReminderTitle` / `journalReminderBody` 是**日记提醒通知**的文案。提醒的重复语义由 Go
  拥有（端口 `ScheduleNotification` 是一次性通知，见 §5.7），调度器在读写实例上运行、按设置对账、
  以稳定 id `journal-reminder` 覆盖或取消；提醒设置提交 / 原生文案变化立即唤醒对账，
  启动时若关闭则取消一次前进程遗留排程。文案随语言变化一并重排。决策与门禁见
  [日记提醒决策](decisions/notifications-journal-reminder.md)。
- `plan*` / `dayDistraction*` 是**计划通知**的文案，前端以字面占位符（`{title}` `{start}` `{end}`
  `{minutes}` `{limit}`）下发，Go 在投递时替换；调度与阈值见 [plan 执行册](modules/plan.md)。

与状态栏文案一样：后端只存 bundle 并按表面路由，不持有 locale，也不做翻译。每个字段在后端
都有一份 zh-CN 默认值——这些表面除下发外没有第二个文案来源，空值会渲染出无标题或无说明的
原生对话框。默认值在 `newBackend` 里随状态栏文案一起种下，`configureUpdateInstall` 另在
安装回调接入时补推一次更新文案：拒绝安装可能早于前端的首次下发。下游对空值的处理不同：
面板标题为空即不渲染标题，而更新文案为空时适配器**保留上一份**而不是清空 Sparkle 的错误
说明。**平台完全自行渲染的文案（系统授权框、钥匙串授权、WinSparkle 的安装提示）不在本通道
内，也不做应用内语言适配**——它们的语言只由系统决定。

#### 设置与分类

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetSettings() (SettingsDTO, error)` | preferences | settings-store / settings-access | 读 | — | — |
| `UpdateSettings(patch SettingsPatchDTO) (SettingsDTO, error)` | preferences | settings-access / 写入锁 | 写·幂等 | `settings:changed` | `invalid_argument` |
| `GetSettingsSearchCatalog() []SettingsSearchItemDTO` | preferences | 无 | 读 | — | — |
| `SearchSettings(query string, messages map[string]string) []SettingsSearchItemDTO` | preferences | 当前界面语言已解析的文案 | 读 | — | — |
| `GetAgentConnection() (AgentConnectionDTO, error)` | agent | 宿主 agent.sock 接线 | 读 | — | — |

- 设置搜索条目包含稳定定位 `id`、分区 `section`（`general` / `recording` / `providers` /
  `storage` / `agentAccess`）、`titleKey`，以及可省略的 `hintKey`、`keywordKeys`。视图从目录收集
  这些 key，将当前语言的翻译以 `messages[key] = t(key)` 传入 `SearchSettings`。语言切换后重建映射。
  条目须有标题文案才能参与匹配。录制目录迁移条目仅 Windows 返回。更新操作与测试工具取决于
  宿主接线或构建标签。对于运行时暂未渲染的条目（例如无 Provider 时的使用顺序），视图可定位到所属分区。
- 查询在本机内存匹配标题、说明和关键词。忽略大小写、全半角和拉丁字母变音符号，空白和标点分词，
  每个词都需匹配。依次返回标题完全匹配、标题前缀匹配、仅标题匹配和依赖说明或关键词的条目，
  同级按目录顺序。空白、仅标点或无命中返回 `[]`。搜索过程中不读取设置值或记录查询。

- `SaveCategories` 已随时间线绑定实现（§5.2.1 timeline 表）：整体覆盖，重命名在
  同一事务内同步改写已有卡片的 `category` 字符串并按触及日期触发 `timeline:updated`。
  分类列表本身随 `GetTimelineDay` / `GetDayContext` 返回，不再单设 `GetCategories`。

- `GetAgentConnection` 只报告连接信息，不读设置：`executablePath` 是当前进程可执行文件的绝对路径
  （解析符号链接；系统无法给出时为空，前端回退为 `daygo`），`socketActive` 表示本实例正在监听
  `agent.sock`。只有读写实例启动 socket，只读第二实例恒为 false。
  `mcpHttpUrl` 为当前可用的本机共享端点，未监听时为空。凭据不经绑定。
  外部写入门禁仍是每次请求时
  服务端校验的 `agentEditsEnabled`（§5.9.2）。
- `UpdateSettings` 是**局部补丁**：只有出现在负载中的键被应用（Go 侧字段用指针区分
  "未提供"与"置空"）。返回值是规范化、夹取后的完整设置，`settings:changed` 的 payload
  只带被改动的键名。
- `SaveCategories` 是整体覆盖，按 ID 更新而不删除重建保留的分类。重复 ID 或冒用内置 ID
  被拒绝；未改动、改名与名称互换保留目标 / 计划引用。真正删除被目标引用的分类由外键拒绝，
  删除其他分类时计划引用置空。**重命名分类必须在同一事务内同步改写已有卡片的
  `category` 字符串**，因此它也触发 `timeline:updated`。

#### Provider

ChatGPT 订阅实现与安全边界见 [接入决策](decisions/providers-chatgpt-subscription.md)。
`chatgpt` 固定官方 endpoint，生成采用 SSE、`store:false` / `stream:true`，不发送
`max_output_tokens`；只有 `response.completed` 且完成状态通过检查才成功。
正文按索引从流事件收集，终态未重复携带 output 时补入；终态完整 output 优先，避免重复。
允许缺少 Content-Type 的有效事件流，显式非 SSE 类型仍拒绝；失败或中断不返回局部正文。
`subscription_sharing_usage_limit_exceeded` 沿用外部 `rate_limited`，附加不可原样重试原因并
暂停本订阅的新请求，既有用户配置的回退链继续适用。模型目录为独立的 `models[].slug` /
`visibility` 形状。订阅 token 不经 `ProviderInputDTO.Secret`；API Key CRUD 拒绝创建或
改写订阅，清密钥入口也拒绝它。删除已连接订阅返回 `conflict`，须先断开并显示远端撤销结果。


| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `ListProviders() ([]ProviderDTO, error)` | providers | Provider repository / settings-access | 读 | — | — |
| `BeginChatGPTLogin(providerID string) (string, error)` | providers | 写入与捕获所有权 / 系统凭据 / 浏览器 | 写·非幂等（空 ID 新建待授权连接；已有 ID 重新授权；最多一个待完成流程，5 分钟超时） | —（轮询状态） | `not_capture_owner` `conflict` `invalid_argument` `native_unavailable` |
| `GetChatGPTConnection(id string) (ChatGPTConnectionDTO, error)` | providers | 待授权流程或已保存订阅 / 凭据状态 | 读（不刷新 token） | — | `not_found` `invalid_argument` `native_unavailable` |
| `CancelChatGPTLogin(id string) error` | providers | 写入与捕获所有权 / 待授权流程 | 写·幂等（取消并等待回调退出；未保存的新连接尽力撤销与删除凭据） | — | `not_capture_owner` |
| `ConfirmChatGPTPlan(id string) error` | providers | 写入与捕获所有权 / 凭据 | 写·幂等（首次套餐使用说明已确认） | — | `not_capture_owner` `not_found` `native_unavailable` |
| `SaveChatGPTProvider(id, name string, models []string) error` | providers | 写入与捕获所有权 / 完成授权 / Provider repository | 写·幂等（首次保存要求确认套餐使用及目录中的模型；首个服务成为路由主项） | `settings:changed` | `not_capture_owner` `invalid_argument` `conflict` `database_error` |
| `DisconnectChatGPT(id string) (bool, error)` | providers | 写入与捕获所有权 / 凭据 | 写·幂等（尝试撤销 renewable session 后清除本地 token、保留 client 映射；bool 表示远端撤销已确认） | `settings:changed` | `not_capture_owner` `invalid_argument` `not_found` `native_unavailable` |
| `ResumeChatGPTSubscription(id string) error` | providers | 写入与捕获所有权 / 凭据 | 写·幂等（用户检查用量后显式解除暂停，不承诺额度已恢复） | `settings:changed` | `not_capture_owner` `invalid_argument` `not_found` `native_unavailable` |
| `AddProvider(p ProviderInputDTO) (string, error)` | providers | Provider repository / settings-access | 写·非幂等 | `settings:changed` | `invalid_argument` `native_unavailable` |
| `UpdateProvider(id string, p ProviderInputDTO) error` | providers | Provider repository / settings-access | 写·幂等 | `settings:changed` | `not_found` `invalid_argument` `native_unavailable` |
| `DeleteProvider(id string) error` | providers | Provider repository / settings-access；连带剪除路由链、钥匙串条目与会话级 provider 绑定 | 写·幂等 | `settings:changed` | `not_found` |
| `GetProviderRouting() (ProviderRoutingDTO, error)` | providers | settings-access | 读 | — | — |
| `SetProviderRouting(r ProviderRoutingDTO) error` | providers | Provider repository（逐对校验 providerId 存在、model 属于该 provider 或为空，按对去重） | 写·幂等 | `settings:changed` | `invalid_argument` |
| `DeleteProviderSecret(id string) error` | providers | Secrets（删不存在的条目不是错误） | 写·幂等 | — | `invalid_argument` `native_unavailable` |
| `ListProviderModels(req ProviderModelsRequestDTO) (ProviderModelsResultDTO, error)` | providers | provider-client / Secrets | 读·有网络副作用 | — | `invalid_argument`（无密钥）`native_unavailable` |
| `TryProvider(req ProviderPlaygroundRequestDTO) (ProviderPlaygroundResultDTO, error)` | providers | 已保存 Provider / Secrets / 持锁读写实例 | 写 attempt 元数据·有网络副作用 | — | `invalid_argument` `not_found` `not_capture_owner` `native_unavailable` `database_error`；网络失败在结果中分类 |

旧的固定探针绑定 `TestProvider` / `TestProviderConnection` 自 2026-09-27 起已无产品入口，
与同样无调用方的 `SetProviderSecret` 一起于 2026-10-02 移除；用户测试统一走 `TryProvider`，
密钥随 `AddProvider` / `UpdateProvider` 的 `secret` 字段写入钥匙串。

**密钥只写不读。** 没有任何绑定方法返回密钥内容；前端只能通过 `ProviderDTO.hasSecret`
知道是否已配置。`TryProvider` / `ListProviderModels` 的返回里也不得回显密钥或完整请求体。

2026-09-27 默认输入增量：进入模型测试与试用页时，预填随包内置的 Daygo 软件图标 PNG 和当前界面的本地化描述提示词（简体中文为「请描述这张图片的内容」）。图标以打包内联 data URL 同时用于预览和请求字节，无需联网加载；用户可移除或替换图片、编辑文字。仅点击发送才调用模型，重新进入页面恢复默认值；切换语言不覆盖正在编辑的文字。

**可视化模型测试与试用（2026-09-27 统一入口）**：产品测试全部使用 `TryProvider`，不再执行固定探针。
设置中的「模型测试与试用」进入 `#/model-tests`，可通过 `providerId` / `model` 查询参数预选已保存模型；
参数须属于当前配置，不能指定任意 endpoint 或传入密钥。输入为用户主动选择的一张 PNG/JPEG
（原始字节最多 5 MiB、最多 2000 万像素；校验 base64、图片头与声明 MIME 一致性）和 / 或文字
（最多 16000 个 Unicode 字符，空白文本不单独构成请求）。图片以纯 base64 跨界，不接受路径 / URL。
固定模型单次调用，不附带聊天历史、不重试、不回退、不强制 JSON Schema；
操作 context 最长 30 秒，输出上限 2048 tokens；非流式返回。`ok` 仅表示收到非空文本，不代表质量合格。
只有读写且拥有捕获锁的实例允许调用，`llm_calls` 沿用 attempt 元数据记录，不保存输入 / 回复 / 图片。
回复正文只返回试用页面，由 Vue 转义为纯文本，不执行 HTML、远程图片或工具；防止供应商直接回显
当前密钥的过滤发生在 attempt 观察器之前。网络失败只返回错误分类，不返回供应商错误正文。
页面卸载清空输入 / 结果并丢弃迟到响应，不声称取消在途请求；在途请求由超时或宿主 context 取消终止。

```go
type ProviderPlaygroundRequestDTO struct {
    ProviderID string `json:"providerId"`
    Model string `json:"model"` // 必填且属于 provider
    Text string `json:"text"`
    ImageType string `json:"imageType"` // 空 / image/png / image/jpeg
    ImageBase64 string `json:"imageBase64"`
}
type ProviderPlaygroundResultDTO struct {
    OK bool `json:"ok"`
    Text string `json:"text"` // 成功时实际回复；仅已存密钥的直接回显被脱敏
    Model string `json:"model"` // 实际模型；供应商省略时使用请求模型
    LatencyMs int64 `json:"latencyMs"`
    ErrorCode string `json:"errorCode"` // 沿用 ai 错误分类；失败时无 Text
}
```

`ProviderInputDTO.secret` 为空串时表示"保持不变"，不是"清空"。清空只能经
`DeleteProviderSecret`。

#### 洞察

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetDailyRecap(standupDay string) (DailyRecapDTO, error)` | daily | time / standup repository | 读 | — | `invalid_argument` |
| `GenerateDailyRecap(standupDay string) (DailyRecapDTO, error)` | daily | cards / 分类 / providers / 写入锁 | 写·幂等（覆盖重生成） | `recap:updated` | `not_capture_owner` `invalid_argument` `provider_not_configured` `provider_failed` |
| `SaveDailyRecap(recap DailyRecapDTO) error` | daily | standup repository / 写入锁 | 写·幂等 | `recap:updated` | `not_capture_owner` `invalid_argument` |
| `GetJournalDay(day string) (JournalDayDTO, error)` | daily | time / 日记 repository | 读 | — | `invalid_argument` |
| `SaveJournalDay(entry JournalDayDTO) error` | daily | 日记 repository / 写入锁 | 写·幂等 | `journal:updated` | `invalid_argument` |
| `GetDayGoal(day string) (DayGoalDTO, error)` | daily | time / 目标 repository | 读 | — | `invalid_argument` |
| `SaveDayGoal(goal DayGoalDTO) error` | daily | 目标 / 分类 / 写入锁 | 写·幂等 | `goal:updated` | `invalid_argument` |
| `GetTokenUsage(period, day string) (TokenUsageDTO, error)` | daily / weekly | time / llm_calls | 读 | — | `invalid_argument` `database_error` |
| `GetPlanDay(day string) (PlanDayDTO, error)` | plan | time / 计划 repository / cards / 目标 | 读 | — | `invalid_argument` |
| `SavePlanBlock(input PlanBlockInputDTO) (int64, error)` | plan | 计划 / 分类 / 写入锁 | 写（id 0 新增，否则整块替换可编辑字段） | `plan:updated` | `not_capture_owner` `invalid_argument` `not_found` |
| `SetPlanBlockStatus(id int64, status string) error` | plan | 计划 / 写入锁 | 写·幂等（`planned`/`done`/`skipped`） | `plan:updated` | `not_capture_owner` `invalid_argument` `not_found` |
| `DeletePlanBlock(id int64) error` | plan | 计划 / 写入锁 | 写 | `plan:updated` | `not_capture_owner` `not_found` |
| `GetWeeklyDashboard(weekStart string) (WeeklyDashboardDTO, error)` | weekly | time 周边界 / cards | 读 | — | `invalid_argument` |

`GetDailyRecap` 的参数是**日历日**而不是逻辑日（见 §5.3.2）。这是唯一的例外，字段名
`standupDay` 就是提醒。

**日报补生成触发（后台）。** 除上表由用户主动调用的 `GenerateDailyRecap` 外，读写实例
在启动时以及此后每小时后台扫描一次，从最早一条活动卡片所在日历日起、直到今天，逐日检查
`daily_standup_entries`。语义约束：

- **仅读写实例执行**：补生成的写入需要写入锁与捕获所有者锁，只读第二实例不做任何事。
- **已结束完整日**（< 今天）：只对没有站会行的日生成，生成后**绝不覆盖**；生成前再查一次
  存在性，避免与手动保存竞态覆盖已存内容。
- **今天**：仍在累积活动，因此按刷新周期（缺失或 `generated_at` 早于 4 小时）(重)生成，
  允许覆盖旧值。用户手动"重新生成"会更新 `generated_at`，从而重置该 4 小时窗口。
- **空活动日跳过**：当日无用户活动卡片（排除 System / Idle）时不写行、不调用 provider（今天同理）。
- **无 provider 时静默等待**：`provider_not_configured` 中止本轮，等下一轮；连续失败达阈值也中止本轮。
- **刷新语义**：每(重)生成一天发一次 `recap:updated` 失效事件；前端仍只从 `GetDailyRecap` 渲染，
  当前打开的日被更新时靠该事件重拉（§5.5.5），补生成本身不推送日报内容。

该触发是后台行为，不新增绑定方法：它复用 `GenerateDailyRecap` 的生成与写入路径，
错误码集合一致。

#### 权限、系统与更新

| 方法 | 负责模块 | 接入条件 | 类型 | 事件 | 主要错误码 |
|------|----------|----------|------|------|-----------|
| `GetPermissionState() (PermissionDTO, error)` | recording | System 授权；Linux 为 Capture 权限报告 | 读 | — | `native_unavailable` |
| `RequestScreenRecordingPermission() error` | recording | System 授权交互 | 写·系统交互 | — | `native_unavailable` |
| `OpenSystemSettings(pane string) error` | recording | System 面板入口 | 写·系统交互 | — | `invalid_argument` `native_unavailable` |
| `SetPermissionRestartArmed(armed bool) error` | recording | System 生命周期 | 写·幂等 | — | — |
| `RelaunchForPermission() error` | recording | System 自重启 | 写·系统交互 | — | `native_unavailable` |
| `GetUpdaterState() (UpdaterStateDTO, error)` | delivery | Updater | 读 | — | `native_unavailable` |
| `CheckForUpdates(interactive bool) error` | delivery | Updater / G-native | 写 | `update:available` | `native_unavailable` |
| `SetAutomaticUpdateChecks(enabled bool) error` | delivery | Updater / G-native | 写·幂等 | — | `native_unavailable` |

Linux 没有 System：`GetPermissionState` 只在 Capture 的权限报告成功时返回，`screenRecording`
为 `granted`（扩展已启用且令牌匹配）或 `denied`，`notifications` 固定 `denied`，`canRequest=false`；
扩展不可达时返回 `native_unavailable`。不伪造其它系统能力。

`OpenSystemSettings` 的 `pane` 是封闭枚举：`screen_recording` `notifications` `login_items`。
**不接受任意 URL**，避免绑定层变成通用的系统跳转能力。

`SetPermissionRestartArmed` 武装 / 解除「授权重启」意图（进程内标志，重启后自然复位）：前端在授权引导层
出现时武装、关闭时解除。武装后的下一次退出——包括 macOS 授权后自弹的「退出并重开」——是**完全退出 +
自动重启**，与平时关窗留后台的路径分离（见
[生命周期退出模型](decisions/lifecycle-quit-model.md) 与
[屏幕录制授权](decisions/recording-screen-recording-permission.md)）。`RelaunchForPermission`
直接执行「收尾录制 → 调度自重启 → 真退出」，供引导层的「重启使授权生效」按钮调用；无桌面外壳时返回
`native_unavailable`。macOS 在启动时缓存 TCC 授权，只有完全重启才能让新授权生效，这两个方法即为此存在。

更新弹窗中**属于我们的**那句文案（本实例不是捕获所有者，因此拒绝安装）由前端经
`SetNativeUiLabels` 下发（§5.5.1），适配器经 `UpdateCopySink` 接收；Sparkle 与 WinSparkle
自己的对话框文案不由本应用提供，跟随系统语言。

macOS 检查、下载、解压、等待更新选择或稍后安装期间继续录制，不设置更新录制闸门。
只有真正请求安装重启前才重新检查所有权并收尾，收尾失败拒绝该次重启；后台等待退出安装
仍由宿主真退出协议收尾。回调时机依赖固定 Sparkle 版本，见
[macOS 更新决策](decisions/delivery-auto-update.md#4-生命周期更新重启前的收尾硬约束)。

Token 用量只读绑定：`GetTokenUsage(period, day)`，period 为 `day` 或 `week`；
day 必须为 yyyy-MM-dd，week 还须周一，否则 `invalid_argument`。读库失败为 `database_error`。
返回 `TokenUsageDTO { period, timeZone, buckets }`；timeZone 经 `timeutil.ZoneName` 输出
浏览器可接受的 IANA 标识（不返回 Go 的 Local）；前端仍经 `safeTimeZone` 校验，
无法识别时用桌面运行环境本地时区。buckets 按时间递增且为空时补零，
每项 `TokenUsageBucketDTO { startTs, endTs, inputTokens, outputTokens, calls, unknownCalls }`，
数值均为整数。day 按凌晨 4 点逻辑日分实际小时（DST 可为 23/25 桶），
week 为周一 4 点至下周一 4 点，分七个逻辑日。前端不推导边界。
按 `llm_calls.started_at` 的左闭右开范围读取全部已记录尝试（包括失败、重试、测试），
不限定目的或当前报告生成任务。输入统一含缓存：Anthropic 加缓存读/写，
OpenAI 输入已含缓存不再加；输出独立相加。NULL 不伪造估算，
任一 input/output 未报告的调用计入 unknownCalls；合计仅含已知部分。
这不是价格或账单接口。不暴露 provider 密钥、请求、屏幕或文件路径。
日报 / 周报页面最末尾的卡片共用此绑定，默认折线，可切柱状/扇形；
卡片是否渲染由 `llm.showTokenUsage` 决定（默认关，见 §5.5.2，开关在设置「AI 服务」分区）；
关闭只影响渲染，绑定本身始终可调用。
扇形展示输入/输出占比。折线 / 柱状在绘图区悬停时按横向时间槽选中一桶，
显示 1px 竖线、完整起止时间（含时区）与输入 / 输出 / 合计 / 调用次数 / 未报告提示；
坐标经 SVG 屏幕变换映射，离开绘图区、切换图表或数据重拉时清除悬停。
每分钟在组件存活期间重拉，卸载取消计时；
失败仅影响用量卡片，不影响报告。

### 5.5.2 DTO 目录

字段注释中 `→ 列名` 指向 [03 数据模型](03-data-model.md) 的数据库列，`→ 键名` 指向
`app_settings` 的键。

```go
package app

// ---------- 会话与能力 ----------

type DayContextDTO struct {
    Day             string `json:"day"`        // 逻辑日，凌晨 4 点边界
    StandupDay      string `json:"standupDay"` // 日历日，午夜边界
    WeekStart       string `json:"weekStart"`  // 周一 yyyy-MM-dd（周报导航起点，前端不自算）
    DayStartTs      int64  `json:"dayStartTs"` // 逻辑日窗口 [start, end)
    DayEndTs        int64  `json:"dayEndTs"`
    NowTs           int64  `json:"nowTs"`
    TimeZone        string `json:"timeZone"`        // IANA 标识符
    DayBoundaryHour int    `json:"dayBoundaryHour"` // 恒为 4；显式暴露以便 UI 文案与测试断言
}

// CapabilitiesDTO 让 UI 由数据驱动，而不是由构建期开关驱动。
type CapabilitiesDTO struct {
    CanWrite        bool     `json:"canWrite"`        // 是否持有写入锁
    IsCaptureOwner  bool     `json:"isCaptureOwner"`  // 是否持有捕获所有者锁
    Features        []string `json:"features"`        // 当前值："settings"；有数据库加 "storage","timeline"；有原生投递加 "notifications"
    AppVersion      string   `json:"appVersion"`
    APIRevision     int      `json:"apiRevision"` // 见 §5.10.1
}

// notifications 仅表示当前构建 / 环境有投递实现，并依赖数据库打开；不表示获准投递。
// Windows 需同目录 DLL 的通知 ABI 与当前用户桌面身份初始化成功；旧 / 缺 DLL 保持不可用。
// System 的可选 NotificationAvailability 无授权副作用地报告此能力；无 reporter 视为不可用。
// UI 无能力时禁用日记 / 计划提醒，已有偏好保留；授权状态仍由 GetPermissionState 查询。

type DiagnosticsDTO struct {
    DatabasePath      string `json:"databasePath"`
    DatabaseBytes     int64  `json:"databaseBytes"`
    RecordingsBytes   int64  `json:"recordingsBytes"` // 逐行 file_size 求和，见 03 §3.4
    LastCaptureAtTs   *int64 `json:"lastCaptureAtTs"`
    PendingBatches    int    `json:"pendingBatches"`
    FailedBatches     int    `json:"failedBatches"`
    NativeState       string `json:"nativeState"` // "ok" | "restarting" | "unavailable"
    CaptureOwnerPID   *int   `json:"captureOwnerPid"`
    SkippedCardsToday int    `json:"skippedCardsToday"` // 时钟串解析失败计数，见 03 §3.5
    StorageHealth *StorageHealthDTO `json:"storageHealth"` // 无计数 observer 时为 null

    // 以下两项由 data 在实现诊断时新增，属非破坏性扩张：既有字段的名称与
    // 语义均未改变。目的见下方说明。
    DBStatus    string            `json:"dbStatus"`              // "ok" | "read_only" | "unavailable"
    Unavailable map[string]string `json:"unavailable,omitempty"` // 字段名 → 不可用原因

    // 损坏恢复后写回被还原的备份文件名，未恢复时为空。
    RecoveredFromBackup string `json:"recoveredFromBackup,omitempty"`

    // 最近一次隐藏窗口未能回收的原因；完成回收后为 null。仅本进程内存。
    WindowReleaseHold *WindowReleaseHoldDTO `json:"windowReleaseHold"` // {reason, atTs}
}

`StorageHealthDTO` 为 `{slowQueries, queryErrors, busyErrors, maintenanceErrors}` 四个整数。
由同一个 store observer 累计本进程的慢查询（≥250ms）、查询失败、SQLite 争用失败与
checkpoint / backup / cleanup 失败；计数可重叠，不能相加为失败总数。内存定长，不保留
操作 / 错误文本、SQL 参数或 breadcrumb 内容，不持久化、不上传；进程重启清零。
没有数据库或 observer 不提供快照时 `storageHealth = null`，不可显示为四个零。
Wails 将 Go 指针生成成可选字段，`api/diagnostics` 统一将缺失值转为 `null`。
设置页首屏拉取；诊断详情默认折叠，展开后支持显式刷新，失败保留上次结果且提示过期。
备份恢复警示与刷新失败提示不随详情折叠隐藏。

`DBStatus` 与 `Unavailable` 的存在理由：`RecordingsBytes`、`PendingBatches`、`FailedBatches`
与 `LastCaptureAtTs` 的数据源分属 recording 与 timeline，在其表落盘前这些字段只能是 0。
裸零会被读作"没有活动"，与实际含义"数据源尚不存在"相反。`Unavailable` 显式列出后者及其
原因，前端据此区分空态与不可用态。`DBStatus` 让只读降级与"数据库未打开"在界面上可辨
（`07 §7.5` 的连接层只读要求需要一个可观察的出口）。

// ---------- 时间线 ----------

type TimelineDayDTO struct {
    Day              string               `json:"day"`
    DayStartTs       int64                `json:"dayStartTs"`
    DayEndTs         int64                `json:"dayEndTs"`
    Cards            []TimelineCardDTO    `json:"cards"`
    Categories       []CategoryDTO        `json:"categories"`     // 随屏返回，省一次往返
    TrackedMinutes   int                  `json:"trackedMinutes"` // 不含 category = "System"
    IdleMinutes      int                  `json:"idleMinutes"`
    Failures         []TimelineFailureDTO `json:"failures"`         // 失败批次分组，60 秒容差合并
    ProcessingRanges []RangeDTO           `json:"processingRanges"` // 正在分析的区间，UI 显示骨架
    GeneratedAtTs    int64                `json:"generatedAtTs"`
}

type TimelineCardDTO struct {
    ID                    int64            `json:"id"`              // → timeline_cards.id
    BatchID               *int64           `json:"batchId"`         // → batch_id
    Day                   string           `json:"day"`             // 卡片归属日；跨 4 点的次日时间片仍保留原归属日
    Start                 string           `json:"start"`           // → start，时钟串
    End                   string           `json:"end"`             // → end
    StartTs               int64            `json:"startTs"`         // GetTimelineDay 裁剪到所请求日窗口
    EndTs                 int64            `json:"endTs"`           // 原始时间戳仍在数据库中
    Category              string           `json:"category"`        // → category（名称字符串）
    Subcategory           string           `json:"subcategory"`     // → subcategory
    Title                 string           `json:"title"`           // → title
    Summary               string           `json:"summary"`         // → summary
    DetailedSummary       string           `json:"detailedSummary"` // → detailed_summary
    VideoSummaryURL       *string          `json:"videoSummaryUrl"` // 资源 URL 而非磁盘路径
    OtherVideoSummaryURLs []string         `json:"otherVideoSummaryUrls"`
    AppSites              *AppSitesDTO     `json:"appSites"`          // → metadata.appSites
    Distractions          []DistractionDTO `json:"distractions"`      // → metadata.distractions
    IsIdle                bool             `json:"isIdle"`            // 分类 isIdle 或 metadata.idle
    DurationMinutes       float64          `json:"durationMinutes"`   // 当前日可见时间片的分钟数
}

// SearchCards 的匹配与分页规则见时间线搜索决策。
type CardSearchRequestDTO struct {
    Query    string `json:"query"`    // 去首尾空白后 1–100 rune，按空白拆分后最多 8 个词
    FromDay  string `json:"fromDay"`  // 可空，包含当天，yyyy-MM-dd 逻辑日
    ToDay    string `json:"toDay"`    // 可空，包含当天，不能早于 fromDay
    Category string `json:"category"` // 可空，按存储名精确匹配
    Limit    int    `json:"limit"`    // 0 表示 20，显式上限允许 1–50
    Cursor   string `json:"cursor"`   // 不透明串，空表示第一页
}

type CardSearchResultDTO struct {
    Items      []CardSearchHitDTO `json:"items"`      // 没有命中时为 []
    NextCursor string             `json:"nextCursor"` // 空表示没有更多
}

type CardSearchHitDTO struct {
    CardID     int64  `json:"cardId"`
    Day        string `json:"day"`     // 卡片归属逻辑日
    StartTs    int64  `json:"startTs"` // 直接返回持久化时间戳
    EndTs      int64  `json:"endTs"`
    Category   string `json:"category"`
    Title      string `json:"title"`
    MatchField string `json:"matchField"` // title | summary | detailedSummary | appSite | category | subcategory
    Snippet    string `json:"snippet"`    // 最多 160 rune，截断处含 …
}

type DistractionDTO struct {
    ID              string  `json:"id"`        // metadata 中缺失时由 Go 生成，保持稳定
    StartTime       string  `json:"startTime"` // 时钟串
    EndTime         string  `json:"endTime"`
    Title           string  `json:"title"`
    Summary         string  `json:"summary"`
    VideoSummaryURL *string `json:"videoSummaryUrl"`
}

type AppSitesDTO struct {
    Primary   *string `json:"primary"`
    Secondary *string `json:"secondary"`
}

// TimelineCardDTO 的三个装饰字段（appSites / distractions / activityPoints）自
// timeline_cards.metadata 而来，该列的存储形状是**表侧的契约**：模型输出不直接落库，
// 映射由管线（生产者）负责，消费端不认模型的字段名。
//
//   metadata 键       存储形状                                     模型输出（映射前）
//   appSites          {primary, secondary} 或 null                 扁平字符串数组
//   distractions      DistractionDTO 对象数组（startTime/endTime/   {start, end, title,
//                     title/summary；id 缺失时由绑定层生成），       summary} 对象数组
//                     空列表存 []（不是 null：消费端会读 .length）
//   activityPoints    {time, description} 对象数组                 同形状
//
// 映射前的形状一旦漏进 metadata，绑定层就解不开：parseCardMetadata 逐字段解码，
// 解不开的字段被丢弃（不会连坐兄弟字段，也不会拿猜测值顶替）。2026-09-16 与
// 2026-09-20 两次「时间线完全没有图标」都是这条缝上的漂移，见 docs/modules/timeline.md。

type TimelineFailureDTO struct {
    BatchIDs  []int64 `json:"batchIds"`
    StartTs   int64   `json:"startTs"`
    EndTs     int64   `json:"endTs"`
    Kind      string  `json:"kind"`    // 失败类别；前端按类别显示本地化原因，不从 message 猜测来源
    Message   string  `json:"message"` // 已脱敏的诊断文本，不直接呈现在时间线上
    Retryable bool    `json:"retryable"` // 仅描述是否会自动重试；RetryBatches 不受它约束
}

// RangeDTO 是日轨道上的一个窗口，以及拥有它的批次。卡片属于"它的批次改写的那段"，
// 而不是"与窗口相交"：持续窗口会把批次改写范围向前扩到它继续的那张卡，因此将被重写的
// 卡片可能整段落在窗口之前。前端据此判定 is-regenerating，别只按时间戳交集。
type RangeDTO struct {
    StartTs  int64   `json:"startTs"`
    EndTs    int64   `json:"endTs"`
    BatchIDs []int64 `json:"batchIds"` // 拥有该窗口的批次；卡片 batchId 命中即为重写对象
}

// ---------- 帧 ----------

// CardMediaDTO 是一张卡片时间窗内的可回放帧引用，像素经 /media/frame 资源解码。
type CardMediaDTO struct {
    CardID int64               `json:"cardId"`
    Frames []CardMediaFrameDTO `json:"frames"` // capturedAtTs 升序，上限 600
}

type CardMediaFrameDTO struct {
    ID         int64 `json:"id"`         // screenshots.id，即 /media/frame?id=
    CapturedAt int64 `json:"capturedAt"` // Unix 秒
}

// FrameRefDTO 是规划中 GetFrameStrip 的引用形状（按时间窗取帧的泛化形式）。
type FrameRefDTO struct {
    ScreenshotID int64  `json:"screenshotId"`
    CapturedAtTs int64  `json:"capturedAtTs"`
    Redacted     bool   `json:"redacted"` // 隐私占位帧
}

// ---------- 录制 ----------

type RecordingStateDTO struct {
    State           string  `json:"state"`         // idle|starting|capturing|paused
    Reason          *string `json:"reason"`        // 系统暂停原因或脱敏录制失败代码，如 capture_timeout:0x887a0027
    StopCause       *string `json:"stopCause"`     // idle 时最近停止来源：requested|shutdown|update|storage_migration|capture_failure|context_cancelled；启动时清空
    UserPaused      bool    `json:"userPaused"`    // 用户主动暂停，区别于系统事件暂停
    PauseEndsAtTs   *int64  `json:"pauseEndsAtTs"` // 定时暂停到期时刻；无限期为 null
    Permission      string  `json:"permission"`    // granted|denied|not_determined|unknown（权限查询失败，不等于已授权）
    IsCaptureOwner  bool    `json:"isCaptureOwner"`
    ActiveDisplayID *string `json:"activeDisplayId"` // 平台 opaque ID，不解析其格式
    LastFrameAtTs   *int64  `json:"lastFrameAtTs"` // 最近已提交帧的采集时间
    Warning         *RecordingWarningDTO `json:"warning"` // 无告警时为 null
}

type RecordingWarningDTO struct {
    Kind    string `json:"kind"`    // 封闭集：no_frames
    SinceTs int64  `json:"sinceTs"` // 看门狗计时起点的 Unix 秒
}

// ---------- 设置与分类 ----------

type SettingsDTO struct {
    Capture       CaptureSettingsDTO      `json:"capture"`
    Privacy       PrivacySettingsDTO      `json:"privacy"`
    Storage       StorageSettingsDTO      `json:"storage"`
    Notifications NotificationSettingsDTO `json:"notifications"`
    Appearance    AppearanceSettingsDTO   `json:"appearance"`
    LLM           LLMSettingsDTO          `json:"llm"`
    Chat          ChatSettingsDTO         `json:"chat"`
    System        SystemSettingsDTO       `json:"system"`
    Telemetry     TelemetrySettingsDTO    `json:"telemetry"`
}

type CaptureSettingsDTO struct {
    IntervalSeconds int `json:"intervalSeconds"` // → capture.intervalSeconds；1,5,10,20,30,60
    CaptureHeight   int `json:"captureHeight"`   // → capture.heightPixels；720 或 1080
}

type PrivacySettingsDTO struct {
    BlockedApplicationIDs []string `json:"blockedApplicationIds"` // → privacy.blockedApplicationIds
}

// ApplicationDTO 是 picker 与隐私名单的展示身份（§5.5.1 录制组）。
// Name 与 IconDataURL 是展示数据，不是产品状态：设置只持久化 ID，名称与图标每次读取时
// 经 ApplicationInspector 解析。IconDataURL 是 `data:image/png;base64,` 前缀的方形 PNG，
// 系统没有图标时为空串。Name 为空串表示平台无法解析该应用，调用方回退显示 ID。
type ApplicationDTO struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    IconDataURL string `json:"iconDataUrl"`
}

type PrivacyCompatibilityDTO struct {
    Platform     string `json:"platform"`
    Version      string `json:"version"`
    Build        uint32 `json:"build"`
    MinimumBuild uint32 `json:"minimumBuild"`
    Supported    bool   `json:"supported"`
}

type StorageSettingsDTO struct {
    RecordingsLimitBytes int64 `json:"recordingsLimitBytes"` // → storage.recordingsLimitBytes；0 = 不限；超限回落 min(1 GiB, 上限 / 2)
}

type NotificationSettingsDTO struct {
    JournalReminderEnabled bool   `json:"journalReminderEnabled"` // 默认 false
    JournalReminderTime    string `json:"journalReminderTime"`    // "HH:mm"，本地时间；默认 "18:00"
}

type AppearanceSettingsDTO struct {
    Theme    string `json:"theme"`    // "system"|"light"|"dark"
    Language string `json:"language"` // BCP 47；空串表示跟随系统（§5.3.3 的唯一哨兵例外）
}

// LLMSettingsDTO：卡片 / 摘要与 chat 回复的语言跟随 AppearanceSettingsDTO.Language，
// 没有独立设置（llm.outputLanguage 已于 2026-10-03 移除）。
// ShowTokenUsage 决定日报 / 周报末尾的 Token 用量卡片是否渲染（默认 false）：
// 只影响呈现，GetTokenUsage 始终可调用。
type LLMSettingsDTO struct {
    ShowTokenUsage bool `json:"showTokenUsage"` // → llm.showTokenUsage
}

// ChatSettingsDTO.ChatMemory 是全局聊天记忆（decisions/chat-session-model）：
// 用户自定义自由文本（类似 CLAUDE.md），非空时注入每个会话系统提示尾部。
// editMode 随 agent 工具循环切片加入。
type ChatSettingsDTO struct {
    Memory string `json:"memory"` // → chat.memory
}

type SystemSettingsDTO struct {
    LaunchAtLogin     bool `json:"launchAtLogin"`
    ShowDockIcon      bool `json:"showDockIcon"`
    AgentEditsEnabled bool `json:"agentEditsEnabled"` // 控制 agent.sock 写入，见 §5.9
    MCPHTTPEnabled bool `json:"mcpHttpEnabled"` // 允许本机共享监听，默认关闭
    TestToolsEnabled  bool `json:"testToolsEnabled"`  // 显示侧边栏测试页（捕获测试、数据清理）；默认 false
    OnboardingCompleted bool `json:"onboardingCompleted"` // 首次引导完成 / 跳过；v25 为已在使用的库预置 true
}

// AgentConnectionDTO 供设置页生成 MCP 客户端配置与 CLI 示例（§5.9.3）。
type AgentConnectionDTO struct {
    ExecutablePath string `json:"executablePath"` // 空 = 系统无法报告，前端回退 `daygo`
    SocketActive   bool   `json:"socketActive"`   // 本实例正在监听 agent.sock
    MCPHTTPURL string `json:"mcpHttpUrl"` // 没有监听时为空
}

type TelemetrySettingsDTO struct {
    AnalyticsOptIn      bool `json:"analyticsOptIn"`
    CrashReportingOptIn bool `json:"crashReportingOptIn"`
}

// SettingsPatchDTO 的每个字段都是指针：nil 表示"本次不改"。
// 这是唯一能把"未提供"和"设为空/false"区分开的表示方式。
type SettingsPatchDTO struct {
    IntervalSeconds        *int      `json:"intervalSeconds"`
    CaptureHeight          *int      `json:"captureHeight"`
    BlockedApplicationIDs  *[]string `json:"blockedApplicationIds"`
    RecordingsLimitBytes   *int64    `json:"recordingsLimitBytes"`
    JournalReminderEnabled *bool     `json:"journalReminderEnabled"`
    JournalReminderTime    *string   `json:"journalReminderTime"`
    Theme                  *string   `json:"theme"`
    Language               *string   `json:"language"`
    ShowTokenUsage         *bool     `json:"showTokenUsage"`
    ChatMemory             *string   `json:"chatMemory"`
    LaunchAtLogin          *bool     `json:"launchAtLogin"`
    ShowDockIcon           *bool     `json:"showDockIcon"`
    AgentEditsEnabled      *bool     `json:"agentEditsEnabled"`
    MCPHTTPEnabled         *bool     `json:"mcpHttpEnabled"`
    TestToolsEnabled       *bool     `json:"testToolsEnabled"`
    OnboardingCompleted    *bool     `json:"onboardingCompleted"`
    AnalyticsOptIn         *bool     `json:"analyticsOptIn"`
    CrashReportingOptIn    *bool     `json:"crashReportingOptIn"`
}

type CategoryDTO struct {
    ID          string `json:"id"` // UUID
    Name        string `json:"name"`
    ColorHex    string `json:"colorHex"` // "#RRGGBB"
    Details     string `json:"details"`  // 提供给 LLM 的分类说明
    SortOrder   int    `json:"sortOrder"`
    IsSystem    bool   `json:"isSystem"`
    IsIdle      bool   `json:"isIdle"`
    Archetype   string `json:"archetype"` // forge | sanctum | nexus | camp | order；写入空串即 forge
    CreatedAtTs int64  `json:"createdAtTs"`
    UpdatedAtTs int64  `json:"updatedAtTs"`
}

// ApplyCategoryPreset 的一行：只带名称、颜色、说明与元类型；id / 空闲标记 / 顺序由存储层按名匹配决定。
type CategoryPresetDTO struct {
    Name      string `json:"name"`
    ColorHex  string `json:"colorHex"` // "#RRGGBB"
    Details   string `json:"details"`
    Archetype string `json:"archetype"`
}

// ---------- Provider ----------

// Daygo 只有用户自定义 provider：id 是生成的不透明标识，protocol 是独立字段，
// 不由 id 隐含。名称、地址、模型全部由用户填写。无 sortOrder：展示顺序按
// displayName，路由顺序由 ProviderRoutingDTO 表达。
// Anthropic 请求同时接受无版本基地址、末尾 /v1 和完整 /v1/messages / /v1/models；
// 发送前统一为无版本基地址，保留网关前缀，Messages / 模型列表只追加一次 /v1。
// OpenAI 两协议与模型列表接受基地址及完整 /chat/completions、/responses、/models 地址，
// 先去末尾斜杠再去请求路径，并在发送时兼容旧记录；保留版本 / 网关前缀与路径转义。
// 不猜测 /v1；OpenAI 官方地址需配置 https://api.openai.com/v1。
// ChatGPT 订阅是固定官方地址的 OAuth Responses 变体，不经 API Key 草稿创建 / 修改。
// GetChatGPTConnection 不返回 OAuth URL、code、state、nonce 或任何 token。
type ChatGPTConnectionDTO struct {
    ProviderID        string   `json:"providerId"`
    State             string   `json:"state"` // waiting / ready / error / connected / disconnected
    ErrorCode         string   `json:"errorCode"` // 封闭错误标签，无上游正文
    Email             string   `json:"email"` // 仅经 ID token 验证的账号显示信息
    Models            []string `json:"models"` // 可见模型 slug，保持服务端顺序
    Paused            bool     `json:"paused"` // 额度耗尽后暂停，跨重启保留
    NeedsConfirmation bool     `json:"needsConfirmation"` // 首次使用套餐说明，凭据记录持久化
}

type ProviderDTO struct {
    ID          string   `json:"id"`
    DisplayName string   `json:"displayName"`
    Protocol    string   `json:"protocol"` // openai / openai_responses / anthropic / gemini / chatgpt
    Endpoint    string   `json:"endpoint"` // 绝对 http(s) 基地址，不含凭据
    Models      []string `json:"models"`   // → providers.models：有序模型列表，至少 1 个
    MaxImages   int      `json:"maxImages"` // → providers.max_images：单请求图片上限，0 = 默认 15
    UserAgent   string   `json:"userAgent"` // → providers.user_agent：请求携带的 User-Agent 覆盖，空串 = Go/SDK 默认
    HasSecret   bool     `json:"hasSecret"` // 只暴露"是否已配置"，永不返回密钥内容
}

// ProviderInputDTO 是写入形状。Secret 为空串表示"保持不变"，不是"清空"。
// Models 至少一个非空项，逐个 trim、去重，上限 20（decisions/providers-multi-model）。
// UserAgent trim 后非空时只允许 ≤512 个可打印 ASCII 字符；含 CR/LF 或控制字符按 invalid_argument 拒绝。
type ProviderInputDTO struct {
    DisplayName string   `json:"displayName"`
    Protocol    string   `json:"protocol"`
    Endpoint    string   `json:"endpoint"`
    Models      []string `json:"models"`
    MaxImages   int      `json:"maxImages"`
    UserAgent   string   `json:"userAgent"`
    Secret      string   `json:"secret"`
}

// 回退链的一个条目：一个「供应商 + 模型」对（decisions/providers-multi-model）。
// Model 为空跟随该 provider 的首个模型。
type ProviderRoutingEntryDTO struct {
    ProviderID string `json:"providerId"`
    Model      string `json:"model"`
}

// 有序回退链（decisions/providers-fallback-chain）：Chain[0] 是主，其余按序为备用；
// 上限 8 项，按 (providerId, model) 对去重，空 providerId 在写入时归一化掉。同一 provider
// 的不同模型可作为不同条目分别排入。
type ProviderRoutingDTO struct {
    Chain []ProviderRoutingEntryDTO `json:"chain"`
}

// ListProviderModels 的入参：ProviderID 非空时走已保存 provider（密钥从钥匙串取），
// 否则按草稿处理。UserAgent 只作用于草稿分支，已保存分支改用 providers.user_agent。
type ProviderModelsRequestDTO struct {
    ProviderID string `json:"providerId"`
    Protocol   string `json:"protocol"`
    Endpoint   string `json:"endpoint"`
    Secret     string `json:"secret"`
    UserAgent  string `json:"userAgent"`
}

// ListProviderModels 的返回。失败是结果而不是 error（与探针同惯用法）：
// 网关没有 /models 端点时 ok=false，模型字段仍可手填。
type ProviderModelsResultDTO struct {
    OK        bool     `json:"ok"`
    Models    []string `json:"models"`
    ErrorCode string   `json:"errorCode"`
    Message   string   `json:"message"`
}

// ---------- 洞察 ----------

type DailyRecapDTO struct {
    StandupDay      string   `json:"standupDay"` // 日历日
    HighlightsTitle string   `json:"highlightsTitle"`
    Highlights      []string `json:"highlights"`
    TasksTitle      string   `json:"tasksTitle"`
    Tasks           []string `json:"tasks"`
    BlockersTitle   string   `json:"blockersTitle"`
    BlockersBody    string   `json:"blockersBody"`
    GeneratedAtTs   *int64   `json:"generatedAtTs"`
}

type JournalDayDTO struct {
    Day         string  `json:"day"`
    Intentions  *string `json:"intentions"`
    Notes       *string `json:"notes"`
    Goals       *string `json:"goals"`
    Reflections *string `json:"reflections"`
    Status      string  `json:"status"` // draft|intentions_set|complete
    UpdatedAtTs *int64  `json:"updatedAtTs"`
}

type DayGoalDTO struct {
    Day                     string               `json:"day"`
    FocusTargetMinutes      int                  `json:"focusTargetMinutes"`
    DistractionLimitMinutes int                  `json:"distractionLimitMinutes"`
    IsSkipped               bool                 `json:"isSkipped"`
    FocusCategories         []GoalCategoryRefDTO `json:"focusCategories"`
    DistractionCategories   []GoalCategoryRefDTO `json:"distractionCategories"`
    Exists                  bool                 `json:"exists"` // 该日尚未设置目标时为 false
}

type GoalCategoryRefDTO struct {
    CategoryID string `json:"categoryId"`
    Name       string `json:"name"`
    ColorHex   string `json:"colorHex"`
    SortOrder  int    `json:"sortOrder"`
}

// 计划（docs/modules/plan.md）。时间在线上一律是逻辑日 day + 24 小时制 "HH:mm"：
// 04:00–23:59 属当天日历日，00:00–03:59 属次日；结束时刻 "04:00" 表示当日结束。
// 只有 Go 把它们换算成时刻，前端与 agent 不推算 4 点边界。
type PlanBlockDTO struct {
    ID                 int64   `json:"id"`
    Day                string  `json:"day"`
    Start              string  `json:"start"`  // HH:mm
    End                string  `json:"end"`    // HH:mm；当日结束渲染为 "04:00"
    StartTs            int64   `json:"startTs"`
    EndTs              int64   `json:"endTs"`
    Title              string  `json:"title"`  // 1–200 字
    Notes              *string `json:"notes"`  // 可空，≤4000 字
    CategoryID         string  `json:"categoryId"` // 空串 = 未指定；分类删除后变为空
    CategoryName       string  `json:"categoryName"`
    ColorHex           string  `json:"colorHex"`
    Status             string  `json:"status"` // planned|done|skipped（显式完成标记）
    CompletedAtTs      *int64  `json:"completedAtTs"`
    Remind             bool    `json:"remind"` // 开始时发系统通知
    MatchedMinutes     float64 `json:"matchedMinutes"`     // 读时派生：块内同分类卡片分钟（截至此刻）
    DistractionMinutes float64 `json:"distractionMinutes"` // 读时派生：块内分心分钟（截至此刻）
}

type PlanDayDTO struct {
    Day    string         `json:"day"`
    Blocks []PlanBlockDTO `json:"blocks"` // 按开始时间排序；无计划为 []
}

type PlanBlockInputDTO struct {
    ID         int64   `json:"id"` // 0 = 新增
    Day        string  `json:"day"`
    Start      string  `json:"start"`
    End        string  `json:"end"`
    Title      string  `json:"title"`
    Notes      *string `json:"notes"`
    CategoryID string  `json:"categoryId"`
    Remind     bool    `json:"remind"`
}

// Days / Insights 供周报明细图表（2026-09-15 纳入范围）：按日聚合 + 原始卡片
// 时段（分钟粒度足够，不做更细的分桶）+ 派生周洞察。应用关系与流向图仍待定。
type WeeklyDashboardDTO struct {
    WeekStart      string             `json:"weekStart"` // yyyy-MM-dd
    WeekStartTs    int64              `json:"weekStartTs"`
    WeekEndTs      int64              `json:"weekEndTs"`
    TrackedMinutes float64            `json:"trackedMinutes"` // 不含 "System"
    FocusMinutes   float64            `json:"focusMinutes"`   // 不含 isIdle 分类
    Categories     []CategoryTotalDTO `json:"categories"`     // minutes DESC
    Days           []WeeklyDayDTO     `json:"days"`           // 本周周一..周日的 7 行
    Insights       WeeklyInsightsDTO  `json:"insights"`
}

type CategoryTotalDTO struct {
    Name     string  `json:"name"`
    Minutes  float64 `json:"minutes"`
    Share    float64 `json:"share"` // tracked 为 0 时为 0
    ColorHex string  `json:"colorHex"` // categories 表颜色；无分类行时为 ""
}

// 一天的时段裁剪到日窗口；跨 4 点卡片在相邻两日各占自己的时间片，周总量也只计窗口交集；
// segments 含 Idle，System 全部排除。时段数量上限由批次生成节奏天然约束。
type WeeklyDayDTO struct {
    Day            string             `json:"day"` // 逻辑日 yyyy-MM-dd
    TrackedMinutes float64            `json:"trackedMinutes"`
    FocusMinutes   float64            `json:"focusMinutes"`
    Categories     []CategoryTotalDTO `json:"categories"`
    Segments       []WeeklySegmentDTO `json:"segments"` // start_ts 升序
}

type WeeklySegmentDTO struct {
    StartTs  int64  `json:"startTs"`
    EndTs    int64  `json:"endTs"`
    Category string `json:"category"`
    IsIdle   bool   `json:"isIdle"`
    // 卡片 metadata 中的原始应用 / 站点对，形状同 TimelineCardDTO.appSites；两者皆无时为 null。
    // 显示名与图标由前端按时间线卡片同一套规则派生（应用矩形树图 / 桑基图使用）。
    AppSites     *AppSitesDTO        `json:"appSites"`
    // 卡片分心区间，Go 以 timeutil.ResolveClock（三日候选，锚点为时段起点；结束时刻以已解析的
    // 起点为锚）解析为时刻并裁剪到本时段；无法解析、倒置或与本时段不重叠的条目丢弃。无则为 []。
    Distractions []WeeklyIntervalDTO `json:"distractions"`
}

// 半开区间 [startTs, endTs)，Unix 秒。
type WeeklyIntervalDTO struct {
    StartTs int64 `json:"startTs"`
    EndTs   int64 `json:"endTs"`
}

// 无数据用零值表达：空字符串、PeakHour -1；不是 "unknown"。
type WeeklyInsightsDTO struct {
    LongestFocusMinutes  float64 `json:"longestFocusMinutes"`
    LongestFocusDay      string  `json:"longestFocusDay"`
    PeakHour             int     `json:"peakHour"` // 本地时钟小时 0..23
    PeakHourMinutes      float64 `json:"peakHourMinutes"`
    MostActiveDay        string  `json:"mostActiveDay"`
    MostActiveDayMinutes float64 `json:"mostActiveDayMinutes"`
    ActiveDays           int     `json:"activeDays"`
    AvgDailyFocusMinutes float64 `json:"avgDailyFocusMinutes"`
}

// ---------- 权限与更新 ----------

type PermissionDTO struct {
    ScreenRecording string `json:"screenRecording"` // granted|denied|not_determined
    Notifications   string `json:"notifications"`
    CanRequest      bool   `json:"canRequest"` // denied 时只能跳系统设置
}

type UpdaterStateDTO struct {
    Automatic        bool    `json:"automatic"`
    Checking         bool    `json:"checking"`
    AvailableVersion *string `json:"availableVersion"`
    LastCheckedAtTs  *int64  `json:"lastCheckedAtTs"`
}
```

失败时段仅在 `kind` 相同且 `retryable` 相同时按 60 秒容差合并，避免相邻的 Provider 超时与
Daygo 内部错误被合成一条“供应商问题”。`auth`、`rate_limited`、`network`、`timeout`、
`service_unavailable`、`invalid_request`、`invalid_output` 是 Provider 请求相关类别。
`timeout` 表示请求超时；`service_unavailable` 表示 `ai.ErrorUnavailable` 携带 HTTP 5xx，
服务或网关返回错误，不据此确定哪个上游组件故障；其余连接 / 响应读取失败归 `network`。
旧记录的 `network` 也可能包含超时或 5xx，故界面保留宽泛提示，不归因于本机网络。
失败分类沿用回退链最后一个错误，不能代替整轮 attempt 记录。
`no_provider` 表示本机尚无可用配置；`internal` 与其它未知类别
不得归因于服务商。模型连续输出不合法卡片时归 `invalid_output`；卡片存储所有权冲突仍归 `internal`。
`invalid_output` 的详情使用内容生成失败标题，说明响应不完整或不符合卡片要求，并建议重试、
持续失败时尝试其它模型；不套用检查密钥的建议。连接测试成功不证明卡片结构与时间校验通过。

`availableVersion == nil` 表示未发现更新；非空字符串表示已发现且知道版本号；空字符串表示已发现但平台回调未提供版本号（Windows WinSparkle）。前端在空字符串时显示不含版本号的本地化提示。
Windows 的错误、取消与关闭更新弹窗回调均清除 `checking`。安装器启动失败解除录制闸门并
恢复此前录制；只有安装器成功启动后才接受真退出请求，重复终态回调不能重复恢复 / 退出。
安装器先启动、宿主后退出的等待和目录恢复见 [Windows 更新决策](decisions/delivery-auto-update-windows.md)。

### 5.5.3 事件目录

事件只有三类，规则不同。混用是状态分叉的主要来源，所以每个事件必须先归类：

| 类别 | 用途 | 负载规则 | 可靠性要求 |
|------|------|----------|-----------|
| **失效通知** | 告诉前端"某个 key 的数据变了" | 只带定位信息（`day`、`id`），**不带业务数据** | 可丢、可合并；前端靠重新拉取恢复 |
| **状态广播** | 小而完整的当前状态 | 幂等全量小对象 | 可丢；每次收到都覆盖本地副本，另有 `Get*` 兜底 |
| **流式增量** | 长输出 | 带 `seq` 的增量 | 断流后**必须**能通过一次 `Get*` 重建，不做重放协议 |

| 事件名 | 类别 | 负载 | 触发时机 |
|--------|------|------|----------|
| `timeline:updated` | 失效 | `{day: string}` | 卡片写入、删除、重处理完成 |
| `journal:updated` | 失效 | `{day: string}` | 日记保存或 AI 摘要生成 |
| `goal:updated` | 失效 | `{day: string}` | 目标保存或外部写入 |
| `plan:updated` | 失效 | `{day: string}` | 计划块新增 / 编辑 / 标记 / 删除，含 CLI、MCP 与 chat 的外部写入 |
| `ui:show-status-panel-plans` | 导航唤醒 | — | macOS 状态栏请求定位今日计划，前端经 `TakeStatusPanelPlanDay()` 取出目标 |
| `recap:updated` | 失效 | `{standupDay: string}` | 日报生成或保存成功（含后台补生成，见 §5.5.1 补生成触发） |
| `settings:changed` | 失效 | `{keys: string[]}` | 设置、分类或 provider 写入成功后 |
| `chat:updated` | 失效 | `{conversationId: string}` | chat 会话或消息落库（新建 / 删除 / 回合内每条消息 / 回合结束） |
| `recording:state` | 状态 | `{state, lastFrameAtTs?}` | 状态变动、错误及恢复时重读状态。健康帧只携带状态与最新帧时间戳 |
| `batch:progress` | 状态 | `{batchId: number, step: string, day: string}` | 流水线阶段推进（**规划中，当前不发送**） |
| `batch:failed` | 状态 | `TimelineFailureDTO` | 批次进入失败终态 |
| `recording:warning` | 状态 | `{kind: string, sinceTs: number}` | 看门狗置位时发送一次，清除前不重复发送 |
| `update:available` | 状态 | `UpdaterStateDTO` | 发现新版本 |

不设 `capabilities:changed` / `permission:changed`：写入 / 捕获所有者锁只在启动时获取，运行期间能力不变，前端以 `Get*` 返回的 `CapabilitiesDTO` 为准；授权状态由前端在开始录制前经 `GetPermissionState` 主动查询；macOS 新授予的屏幕录制权限要重启进程才生效（`RelaunchForPermission`），会话内没有需要推送的授权变化。`batch:progress` 已定常量但尚无发送方，前端在收到 `timeline:updated` / `batch:failed` 后重新拉取。

捕获看门狗独立于捕获循环，只在 `capturing` 时计时。取最近一次提交帧与最近一次
进入 `capturing` 两者中较晚的时间为 `anchor`。进入包括首次开始、用户暂停到期以及系统唤醒 /
解锁恢复。当 `now - anchor > 5 × captureIntervalSeconds` 时置位 `no_frames`，`sinceTs`
为 `anchor` 的 Unix 秒。修改捕获间隔后按新间隔重新判定。新帧提交或离开
`capturing` 时清除，告警清除无独立事件。前端在本地 `warning` 非空且收到带
`lastFrameAtTs` 的 `recording:state` 时调用 `GetRecordingState` 重读；状态变化沿用既有重读路径。
原生状态栏和 macOS 状态面板在告警中使用现有失败文案与警告图标。置位和清除各记一行，
仅含告警类型和时间。停止录制时看门狗退出。

三条实现约束：

1. **事件名是常量。** Go 侧集中定义在 `internal/app/events.go`，前端从单一常量模块引用；
   字符串字面量不得散落在组件里（测试见 §5.10）。
2. **失效通知必须能合并。** 同一个 `day` 在 200 ms 内的多次通知折叠成一次，避免重处理
   一天时触发上百次全量重拉。
3. **事件不是数据源。** 任何界面都必须能只靠 `Get*` 方法完成首屏渲染；断开事件后功能
   降级为"不自动刷新"，而不是"显示错误"或"数据为空"。

### UI 可见性

`GetUIVisibility() UIVisibilityDTO` 返回 `{visible: boolean}`；`ui:visibility-changed`
同形载荷，仅在有效状态改变时发出。app 维护应用隐藏与窗口 order-out 两个独立来源；
macOS 红叉与 Cmd+H 均由 `didHide` / `didUnhide` 更新应用隐藏状态，红叉另上送 `window_close_requested` 触发 Dock 策略。
普通激活 / 失焦不构成隐藏；隐藏不改变录制状态和业务订阅。前端单一订阅先安装事件，
再读快照；事件或较新的快照请求使旧快照失效，结合 `document.visibilityState` 驱动媒体。
隐藏立即暂停媒体时钟并移除像素元素。macOS 主窗口红叉或 Windows 主窗口关闭（自绘关闭按钮、Alt+F4）隐藏满 120 秒时，宿主可发
`ui:prepare-window-release`（整数 token）。可恢复的时间线日视图、日报、周报可应答，macOS 与 Windows 还允许空闲设置页应答。
`ConfirmWindowRelease(token, state)` 要求本次 token 仍有效且窗口仍隐藏。state 仅含
`route`（timeline / daily / weekly / settings）、ISO 日期或空串、数字卡片 ID、可选的播放器进度百分比、倍速、
已开始 / 播放 / 展开布尔值，以及仅 settings 可用的 `settingsSection`。设置快照只允许
general / recording / providers / storage / agentAccess，日期为空、卡片 ID 为 0、播放器为空。
快照只存宿主内存，重建的窗口调用 `TakeWindowResumeState()` 一次取走，设置页按分区重新读取已提交配置。
表单、未保存编辑、未结束的 store 操作、未知页面或未确认状态保留原窗口。设置页仅放行显式标记且与已提交值一致的控件及空搜索框，
服务配置 / 授权、非空搜索、应用选择器、未结束的设置写入与更新检查等仍阻止回收；Windows 录制目录选择与迁移进行中同样保留窗口。
请求期间，前端在页面状态变化或保存结束后重新检查，窗口仍隐藏且状态可恢复时用同一 token 确认；暂不可恢复时在原因变化时调用
`ReportWindowReleaseHold(token, reason, sequence)`，`reason` 仅限 `startup` / `action` / `route` / `view` / `retained` / `dialog` /
`alert` / `busy` / `editing`，每个 token 的 `sequence` 从 1 递增。宿主只接受当前请求中比已接收序号更大的报告，忽略重复和乱序旧报告。保存最近一次原因与秒级时间供 `GetDiagnostics().windowReleaseHold`
读取（重开窗口后仍保留，完成回收后清空），不含路由参数、文本或卡片。该调用不改变回收决定。重开取消回收，
Cmd+H 与最小化不启动回收。Windows 在请求与确认阶段都要求最近一次通知区图标更新成功。
Linux 设置页、各平台聊天、首次引导和工具窗口沿用隐藏恢复行为。

状态栏「还有 N 项」将 Go 计算的当前逻辑日存入宿主，唤起或重建主窗口，通知前端一次性读出。
前端在 macOS 启动时也主动读取，事件早于订阅时仍能定位到该日时间线的计划区。

### 5.5.4 资源契约

像素**不走 JSON**，通过 Wails 资源处理器以普通 HTTP 资源提供，这样浏览器免费获得
流式传输、缓存和懒加载。

| 资源 | 路径形状 | 内容 | 状态 |
|------|----------|------|------|
| 单帧 | `GET /media/frame?id={screenshotID}` | JPEG | 已实现 |
| 小窗预览 | `GET /media/preview?id={screenshotID}` | 最长边 720 像素以内的等比 JPEG | 已实现 |
| 缩略图 | `GET /media/thumbnail?id={screenshotID}` | 最长边不超过 256 像素的 JPEG，保持比例 | 已实现 |
| Timelapse | `/media/timelapse/{cardID}` | mp4 | 规划中 |

契约：

1. **寻址以数字 ID 完成，路径形状是固定约定**（`/media/frame?id=`、`/media/preview?id=`、`/media/thumbnail?id=`，无其他查询参数）。
   前端从 `CardMediaFrameDTO.id` 生成 URL；"ID → 磁盘路径"的映射只存在于 Go 侧，
   帧寻址方式一旦变化只需改后端与这一处约定。
2. **处理器只接受数字 ID。** 不接受文件路径参数；ID 在数据库中解析为 `segment_path`
   后由 Media 适配器钉在录制根目录内解析，越界即拒绝。这是目录穿越的唯一防线。
3. **缓存**：帧写入后不可变（同一 `screenshotID` 永远是同一张图），返回
   `Cache-Control: private, max-age=86400, immutable`。行可以先于文件被清理移除
   （清理按整段异步进行），此时返回 404，前端渲染占位。
4. **状态码映射**：`404` 行不存在、已软删除或文件已清理（含解码失败——行存在但文件
   不可读等同缺资源，不区分 5xx）；`400` ID 非法。适配层不可用等同资源缺失（404），
   因为无录制目录时本来就没有帧。
5. 小窗封面和播放使用 720 像素预览，放大查看使用原图，帧条使用 256 像素缩略图。
   预加载限接下来三帧，尺寸跟随当前视图。三个资源共用 ID 校验、目录约束、状态码和 HTTP 缓存策略。
6. **解码在请求时发生**：`GetCardMedia` 只返回引用；像素在浏览器请求资源时经
   `platform.Media.DecodeFrame` 解码。规划中的 Timelapse 资源将复用同一处理器约定。

### 5.5.5 前端侧规则

```text
frontend/
├── bindings/          ★ wails3 生成产物
│   └── github.com/Jwz-git/Daygo/internal/app/
│       ├── backend.ts              绑定方法
│       └── models.ts               ★ DTO 类型的唯一来源
└── src/
    ├── api/
    │   ├── desktopBridge.ts ★ 原生环境就绪、绑定访问与事件 data 解包
    │   ├── dto.ts          ★ 生成 DTO 的数据字段派生（枚举 / null 由 wrapper 校验）
    │   ├── providerTest.ts ★ 已有的薄 wrapper（连接探针）
    │   ├── client.ts       ☐ 错误解析（§5.4）、超时、重试策略
    │   ├── events.ts       ☐ 事件订阅与取消订阅，事件名常量
    │   └── <domain>.ts     ☐ 每个域一个薄 wrapper：DTO → 视图模型
    ├── router/            ★ vue-router 路由表（hash 模式）
    ├── i18n/              ★ vue-i18n 实例、locale 解析与规范化
    ├── locales/           ★ <locale>/<domain>.ts 语言包；zh-CN 默认、en 回退
    ├── theme/             ★ 主题解析与 <html data-dg-appearance> 写入
    ├── storage/           ★ 本地偏好适配层，全应用唯一的 localStorage 调用方
    ├── layout/            ★ AppShell、SideRail 等多页外壳组件
    ├── components/        ★ 展示组件
    ├── views/             ★ 每个路由一个目录
    └── stores/            ★ Pinia：数据获取、轮询、聚合、事件响应
```

★ 已落盘，☐ 目标状态。生成产物位于 `frontend/bindings/`。
它与 `frontend/dist/` 都在 `.gitignore` 中，且互为前提（生成绑定要求 Go 树可编译，
而 `go:embed all:dist` 要求 `dist` 存在）。干净检出必须先跑
`scripts/bootstrap-frontend.sh`，否则 `vue-tsc` 与 `go build` 都会失败，原因见
[08 §8.8](08-testing-strategy.md#88-ci-门禁)。

1. **组件不得直接 import 生成绑定，也不得订阅事件。** 数据获取与事件响应只发生在 store
   或 `api/` 中；组件只消费 store。
2. **DTO 类型的唯一来源是生成的 `models.ts`。** 不手写重复的 `interface`。视图模型可以
   另建类型，但必须由 DTO 类型派生。`WireDTO` 表达生成的线协议，接受 Go 指针的
   null；`normalizeDTO` 在读取边界保留标量 null，将空集合转为数组并校验封闭字符串枚举，未知值抛
   `invalid_binding_payload: <固定字段名>`，不包含返回值内容。原生绑定的方法签名
   通过 `GeneratedBindings` 从生成函数派生，不独立手写。模型列表 UI 的两种请求分支允许
   省略无关字段，wrapper 发送完整 Go DTO，缺失字符串为 Go 零值空串；不读取已存密钥。
3. **生成产物不入库**（`frontend/bindings/` 已在 `.gitignore` 中），因此 CI 必须先执行
   绑定生成再跑 `vue-tsc`。
4. **禁止 `any` 跨越 Wails 边界。** 需要逃逸时定义显式的 `unknown` + 解析函数。
5. 所有写操作调用后**不乐观更新**关键数据（卡片、设置、分类），而是等对应事件后重新拉取。
6. **所有用户可见文案经 `vue-i18n`**（规格见 [02 §2.5.1](02-architecture.md#251-i18n-规格)）。
   错误文案按 §5.4 的错误码映射，不本地化后端 `Message`。
7. **localStorage 只能经 `storage/`。** 绑定就绪前的本地偏好以带版本信封的记录存放，
   key 表集中在 `storage/keys.ts`，域名与 `SettingsDTO` 的分组对齐，绑定接管时不必搬 key。
   **密钥不得进入该层**：provider 密钥经 `AddProvider` / `UpdateProvider` 的 `secret` 字段写入系统钥匙串，在此之前只
   驻留进程内存，`hasSecret` 由内存派生而不从磁盘读回。

---

## 5.6 B2/B3：Go 内部接口契约

### 5.6.1 通用

- 接口定义在**消费者一侧**并保持最小；`insight/weekly` 不应能删除批次。
- 所有可能阻塞的方法第一个参数是 `ctx context.Context`，并把取消真正传播到 SQL 与 HTTP。
- 绑定层为每次调用建立超时上下文，默认值：

  | 调用类型 | 超时 |
  |----------|------|
  | 数据库读 | 5 s |
  | 数据库写（含 `ReplaceCardsInRange`） | 10 s |
  | 平台适配调用（权限、状态、钥匙串） | 3 s |
  | 帧解码（单帧 / 批量） | 2 s / 10 s |
  | provider 调用 | 不在绑定层设限，由 `analysis` 的重试与取消策略控制 |

  已落盘的取值与此表一致：`storage` 的 `readTimeout` / `writeTimeout` 为 5 s / 10 s，
  在调用方未给 deadline 时自动套用；`internal/app` 的权限调用 3 s、设置读写 10 s、诊断 5 s。
  模型测试是例外——`TryProvider` 自带 30 秒上限（§5.6.4 第 6 条），
  它是用户主动触发的一次网络往返，不受数据库超时约束。

- 错误一律 `%w` 包装并携带操作与对象上下文；**禁止字符串匹配判断错误类型**。绑定层用
  `errors.Is`/`errors.As` 把内部错误映射到 §5.4.1 的 code，映射表集中在一处，不散落。
- 返回值是纯值：不返回持有连接、文件句柄或未关闭 channel 的对象。

### 5.6.2 storage

```go
package storage

type TimelineRepository interface {
    CardsForDay(ctx context.Context, day string) ([]domain.TimelineCard, error)
    CardsInRange(ctx context.Context, from, to time.Time) ([]domain.TimelineCard, error)
    CardByID(ctx context.Context, id int64) (domain.TimelineCard, error)
    SearchCards(ctx context.Context, req CardSearchRequest) (CardSearchResult, error)

    // 显式单卡重新生成：完整替换所拥有的行，旧卡反馈退出统计。
    ReplaceCardsInRange(ctx context.Context, from, to time.Time,
        cards []domain.CardShell, batchID int64) (ReplaceResult, error)
    // 自动 / 重试 / 整日重分析 / 空闲短路：同一事务内保留人工卡 ID、内容与范围，
    // 扣除受保护区间后插入生成片段。保护含编辑、现存审阅 / 评分与人工删除。
    ReplaceGeneratedCardsInRange(ctx context.Context, from, to time.Time,
        cards []domain.CardShell, batchID int64) (ReplaceResult, error)

    UpdateCardCategory(ctx context.Context, id int64, category string) error
    UpdateCardTitle(ctx context.Context, id int64, title string) error
    SoftDeleteCard(ctx context.Context, id int64) (videoPath string, err error)
}

type ReplaceResult struct {
    InsertedIDs       []int64
    DeletedVideoPaths []string
    SkippedCards      []domain.CardShell // 时钟串无法解析；必须被计入指标
}
```

同样模式还包括 `ScreenshotRepository`、`BatchRepository`、`ObservationRepository`、
`JournalRepository`、`GoalRepository`、`LLMCallRepository`。

七条规则：

1. **`internal/storage` 是 Go 侧唯一包含 SQL、唯一打开业务数据库连接的包。** 其它包看不到
   `*sql.DB`。
2. PRAGMA 组合固定为 `journal_mode=WAL`、`synchronous=NORMAL`、`busy_timeout=5000`。
3. Schema 演进走版本化迁移链（`PRAGMA user_version` 从 1 起），每次迁移必须有
   "旧库 → 新库"的夹具测试。
4. **`ReplaceResult.SkippedCards` 必须被调用方消费并计入指标**（`DiagnosticsDTO.SkippedCardsToday`）。
   静默丢卡是缺陷，不是可接受的默认行为。
5. 错误映射：`SQLITE_BUSY` → `conflict`（可重试）；`SQLITE_CORRUPT` / `SQLITE_NOTADB` →
   `database_error` 并走"打开并恢复"路径；磁盘环境错误不得触发恢复流程（否则会销毁完好文件）。
6. 慢查询、争用与 breadcrumb 属于**可观测性**，实现在读写封装里，**不出现在 repository
   接口签名上**。
7. 第二个实例检测到写入锁被占用时进入只读模式，绑定层的写方法返回 `not_capture_owner`。
   POSIX 使用非阻塞 `flock`，Windows 使用非阻塞排他 `LockFileEx`；两者保持相同的
   `ErrLockBusy`、只读降级和进程退出释放语义。

### 5.6.3 settings

1. 键名是契约（[03 §3.3.5](03-data-model.md#335-设置与-provider)）。Go 侧类型化访问器的
   名字可以变，**键名变更需要迁移**。
2. 规范化与夹取发生在 `internal/settings`，不在绑定层也不在前端：`UpdateSettings` 返回的
   是**生效后**的值，可能与传入的不同。
3. `Watch` 返回的 channel 由实现方在 `ctx` 结束时关闭；消费者必须 `select` 上 `ctx.Done()`。

### 5.6.4 ai / analysis

1. `internal/ai` 暴露统一 `Generate(ctx, Request)`：`Request.Parts` 是有序文本 / 内存图片，
   可附带 JSON Schema；媒体由流水线经 `platform.Media` 准备，provider 不读路径或自行解码。
   帧与原始分段读取成功后，底层字节归调用方所有，读取器不得覆盖或循环使用。转录将其移交给
   `ai.Part`，在重试、模型回退及并发读取期间只读。
   目前图片仅接受 JPEG / PNG / WebP，最多 15 张、单张 5 MiB、原始总量 20 MiB。
   Chat Completions、Responses 和 ChatGPT 订阅将图片按块编码为 data URL，Anthropic 将图片按块
   编码进 `source.data`，由 SDK 序列化 `output_config`（保留数字字段的原有编码），再经中间件替换请求体；均保留请求体的
   `Content-Length`、独立重读与取消语义，不变更回退和重定向策略。
   Chat Completions 的正数 `MaxOutputTokens` 映射到 `max_completion_tokens`（包含推理
   tokens），0 时不发送该字段；不发送已弃用且不兼容 o 系列的 `max_tokens`。
   兼容端若拒绝该参数，按 `invalid_request` 返回；不猜模型别名、不额外重发或移除输出上限。
   Responses 正数映射 `max_output_tokens`，0 时省略；Anthropic 必须传 `max_tokens`，
   0 的卡片请求保留 8192，其它 0 请求为 4096。卡片生成 / 纠错采用 0，不替模型猜统一额度，
   见 [输出预算决策](decisions/timeline-output-budget.md)。
2. API Key 协议均发送原生 schema：openai（Chat Completions）与 openai_responses 分别使用
   `response_format` 和 `text.format`，anthropic 使用 `output_config.format`；返回后仍须
   本地提取 / 修复 JSON 并验证**原始 schema**。Anthropic 发送副本将不支持的数值边界、
   字符串长度、`maxItems` / `uniqueItems` 和大于 1 的 `minItems` 移入字段 description，
   原始约束仍在本地校验；保留原生结构化输出与受支持的 `minItems: 0/1`。
   SDK 不加载环境 / profile 凭据或自定义请求头，仅使用 Daygo 配置的地址与系统密钥。
   Gemini 使用 `generationConfig.responseMimeType` / `responseJsonSchema`。兼容端明确拒绝
   结构化参数时可返回 `unsupported_feature`，各协议均不得静默降级为无约束文本。API Key 协议封闭集为 `openai` / `openai_responses` / `anthropic` / `gemini`，
   由 `internal/ai` 的 `Protocol` 类型与 factory 统一构造。
   生成响应须先检查完成状态，再提取 / 校验正文：Chat Completions 显式 `finish_reason`
   仅接受 `stop`，拒绝非空 `message.refusal`；Responses 显式顶层 / message `status`
   仅接受 `completed`，拒绝非 null `error` 与 `refusal` 内容块；Anthropic 显式 `stop_reason`
   仅接受 `end_turn` / `stop_sequence`。截断、失败、拒绝、未完成工具回合、未知非空状态
   及空白正文统一为 `invalid_output`，即使正文可通过 Schema 也不能接受。
   Responses 非 null `incomplete_details` 同样不得接受，显式 error 优先；
   `reason=max_output_tokens`、Chat 的 `length`、Anthropic 的 `max_tokens` /
   `model_context_window_exceeded` 附带类型化 `ai.ErrTokenLimit` 原因与固定说明。
   不转存未知原因文字，不根据 token 用量是否等于额度猜测。
   兼容端省略状态字段时沿用非空正文 / 本地 Schema 校验；此路径不证明生成完整。
3. 路由是**有序链** `ai.Chain`（decisions/providers-fallback-chain）：每个条目是一个
   「供应商 + 模型」对（decisions/providers-multi-model），预先包 `WithRetry`，先按自身策略
   重试，仍失败才走到链上下一个；环形遍历，一轮最多每条目一次。连续失败 3 次（常量阈值）的
   条目被降级——后续回合从下一个存活条目开始；任何条目成功即清零计数并把游标指向它。状态仅
   存内存、按**（provider ID, model）复合键**计数（同一 provider 的两个模型独立降级），取消不
   计失败；链内编辑（`Rebuild`）按该复合 ID 保留计数。钥匙串与 `llm_calls.provider_id` 仍用裸
   provider ID。链为空时返回 `ai.ErrNoProvider`，绑定层映射 `provider_not_configured`。
4. 默认每个 provider 最多 3 次 attempt；500 ms 指数退避、8 秒封顶并带 full jitter，
   `Retry-After` 等待不超过 30 秒。408 / 429 / 5xx、临时网络错误与超时可重试；认证、404、
   无效参数、取消与 `ai.ErrTokenLimit` 不重试。token 终止直接交给既有回退链，不续写。
   其它结构化输出无效的额外重试仍计入该上限；批次级重试策略不变。
5. 每次真实 HTTP attempt 必须记录 `llm_calls` 脱敏元数据：批次 / purpose、序号、provider、
   协议、模型、时间 / 耗时、结果 / 错误、HTTP 状态和可选 usage。禁止保存 endpoint、正文、图片、
   密钥和费用；匿名人工 fixture 才是解析器黄金测试输入。
   已解码但无效的生成可在错误旁返回已报告 `Usage` 供 attempt 审计，
   `Text` / `JSON` / 响应 `Model` 必须为空（请求模型另有审计字段）；
   未报告 / null 的用量保留 nil，显式 0 与未知不可混用。
6. 产品测试只使用上述 `TryProvider`：单次调用、30 秒上限、不重试、不 fallback，以通过协议
   完成状态检查的非空文字回复为成功标准，不验证结构化输出能力。
   原固定探针（内嵌匿名 PNG + 严格 JSON Schema 的
   `ai.TestConnection` 及其 `TestProvider` / `TestProviderConnection` 绑定）已于 2026-10-02 移除。
   HTTP endpoint 允许使用，仅提示明文传输风险，不强制 HTTPS。
7. 转录可并行，**但卡片的 读取 → 生成 → 改写 序列必须按重叠范围串行化**。
8. `context` 取消必须中止在途 HTTP 与退避；被取消的批次保持 `processing`，下次启动重新拾取。

---

## 5.7 B4：platform 端口契约

端口只声明接口。**实现形态待定设计**（§5.8），但下列语义与实现无关，因此现在就可以冻结。
代码块给出端口签名的核心；封闭集校验与请求边界以 `internal/platform` 代码为准，不重复维护
实现细节。

端口是**跨平台**的：`Capture` 现在有 macOS、Windows 与 Linux（GNOME 46 扩展试点）三个真实实现，共用同一个接口、
同一套 `CaptureRequest.Validate()` 和同一套错误码。平台之间的能力差异落在“某个错误码更常
出现”上，不落在签名上——逐项对照见
[06 §6.7 平台实现状态](06-native-integration.md#67-平台实现状态)。

```go
package platform

// Capture 每次只截取调用时的系统主显示器一次。
type Capture interface {
    Capture(ctx context.Context, req CaptureRequest) (CaptureResult, error)
}

type CaptureRequest struct {
    OutputPath            string // Go 分配的绝对、尚不存在的 .jpg/.jpeg 路径
    SegmentDirectory      string // 分段模式使用的绝对录制根目录
    ImageFormat           CaptureImageFormat
    TargetHeight          int
    JPEGQuality           int
    ShowsCursor           bool
    BlockedApplicationIDs []string
}

type CaptureResult struct {
    Outcome     CaptureOutcome // written 或 blocked
    CapturedAt  time.Time
    Width       int
    Height      int
    FileSize    int64
    SegmentPath string // 分段模式返回的相对路径
    FrameIndex  int
}

type CaptureError struct {
    Code       CaptureErrorCode // 稳定分类，业务只按此字段分支
    NativeCode int64            // 仅本地数值诊断
}


type Media interface {
    DecodeFrame(ctx context.Context, req DecodeRequest) ([]byte, error)   // 返回 JPEG 字节
    DecodeFrames(ctx context.Context, reqs []DecodeRequest) ([][]byte, error)
    EncodeVideo(ctx context.Context, req EncodeRequest) (EncodeResult, error)
    ProbeSegment(ctx context.Context, path string) (SegmentInfo, error)
}

// darwin 的 Displays / FrontmostApplication 尚无业务消费者且未实现，明确返回 ErrCapabilityUnavailable。
type System interface {
    ScreenRecordingPermission(ctx context.Context) (PermissionState, error)
    NotificationsPermission(ctx context.Context) (PermissionState, error)
    RequestScreenRecordingPermission(ctx context.Context) error
    OpenSystemSettings(ctx context.Context, pane SettingsPane) error

    Displays(ctx context.Context) ([]Display, error)
    FrontmostApplication(ctx context.Context) (AppInfo, error)
    InstalledApplications(ctx context.Context, language string) ([]AppInfo, error) // 隐私名单选择器；language 为前端 UI 语言（BCP-47，空串保持平台默认），名称按该语言解析

    LaunchAtLogin(ctx context.Context) (bool, error)
    SetLaunchAtLogin(ctx context.Context, enabled bool) error
    SetActivationPolicy(ctx context.Context, p ActivationPolicy) error
    SetStatusItem(ctx context.Context, s StatusItemState) error

    ScheduleNotification(ctx context.Context, n Notification) error
    CancelNotifications(ctx context.Context, ids []string) error

    // Events 复用一条通道：睡眠、唤醒、锁定、解锁、屏保、显示器变化、
    // 应用激活、深链、状态项点击、通知点击。
    Events() <-chan SystemEvent
}

// Relauncher 是 System 的可选能力：进程退出后重新拉起自身。适配器实现即视为具备；
// app 层类型断言，缺失时退化为普通退出（不自动重启）。用于授权重启——macOS 在启动时
// 缓存 TCC 授权，常驻 Agent 的普通退出只隐藏窗口，只有完全重启才能让新授权生效。
type Relauncher interface {
    Relaunch(ctx context.Context) error
}

// ApplicationLister 是 ApplicationInspector 的可选能力：独立于 System 枚举已安装应用。
// Linux 用它读取 XDG desktop entry（ID 为带 .desktop 后缀的 desktop-file ID）；
// macOS / Windows 不实现，ListInstalledApplications 回退 System.InstalledApplications。
type ApplicationLister interface {
    InstalledApplications(ctx context.Context, language string) ([]AppInfo, error)
}

// CapturePermissionReporter 是 Capture 的可选能力：没有 System 时由独立截图桥报告录制权限，
// 不伪造通知、自启等无关系统能力。Linux GNOME 扩展桥实现它。
type CapturePermissionReporter interface {
    ScreenRecordingPermission(ctx context.Context) (PermissionState, error)
}

// macOS 的可选宿主能力：确认已应用的状态栏恢复入口。仅生命周期动作调用；
// recorder 状态重绘仍异步，不能在其回调中等待主线程。
type StatusItemAvailability interface {
    StatusItemAvailable(ctx context.Context) (bool, error)
}

// Notification 是一次性通知：DeliverAt 为空表示立即投递；端口没有重复 / 周期字段。
// 「每天同一时刻」的重复语义由 Go 拥有——日记提醒调度器在读写实例上按设置对账，
// 以稳定 id 覆盖或取消单条通知，文案随语言变化重排。见 §5.5.1 与
// decisions/notifications-journal-reminder.md；Windows 实现见 decisions/notifications-windows-toast.md。
// Windows 取消同时清理该 ID 的排程与历史，不清空其它通知；关闭适配器保留已排下一次。
type Notification struct {
    ID        string
    Title     string
    Body      string
    DeliverAt *time.Time
}

// 可选 macOS 宿主文案与非阻塞反馈；业务错误映射到本地化文案后才传入平台。
type ApplicationMenuCopySink interface {
    SetApplicationMenuLabels(ctx context.Context, labels ApplicationMenuLabels) error
}
type StatusMessagePresenter interface {
    ShowStatusMessage(ctx context.Context, message StatusMessage) error
}
type StatusMessage struct {
    Title string `json:"title"`
    Message string `json:"message"`
    Button string `json:"button"`
}

// Secrets 是系统钥匙串。service 为 io.github.jwz-git.daygo.apikeys.<provider>。
type Secrets interface {
    Get(ctx context.Context, provider string) (string, error)
    Set(ctx context.Context, provider, secret string) error
    Delete(ctx context.Context, provider string) error
}

type Updater interface {
    CheckForUpdates(ctx context.Context, interactive bool) error
    State(ctx context.Context) (UpdaterState, error)
    SetAutomaticChecks(ctx context.Context, enabled bool) error
    Events() <-chan UpdaterEvent
}

// UpdateCopySink 是可选端口：接收应用下发到更新弹窗的本地化文案。适配器不持有
// locale；文案由前端经 §5.5.1 的 SetNativeUiLabels 下发。弹窗完全由系统渲染的
// 适配器不实现它。
type UpdateCopySink interface {
    // 因本实例无法拥有该安装而拒绝时的说明；空串保留上一份文案。
    SetInstallRefusedMessage(message string)
}
```

macOS System ABI 1.5 新增 `application_hidden` / `application_unhidden` 成对事件
（原生值 9 / 10），与 `application_activated` 独立。观察者随 `dg_system_start` 安装，
随 `dg_system_stop` 移除；不会将 UI 隐藏解释为 recorder 暂停或停止。

macOS System ABI 1.6 增加 `system_shutdown`（原生值 11），来自 NSWorkspace 的
`willPowerOffNotification`，覆盖关机 / 注销意图；app 放行真退出并尽力收尾，禁用授权自重启。
该终态事件在通道满时替换最旧事件，不阻塞 AppKit；其余事件维持现有有界通道行为。
macOS `dg_activation_policy_set` 同步等待主线程并核对实际策略；已处于目标策略亦返回 0，
调用后仍与目标不符返回 -2，未知枚举返回 -1。不能把 AppKit 对重复设置返回的 false 当作拒绝。状态栏新增
`dg_status_item_is_available` 查询，0 为不可用、1 为已安装且可见。重绘 ABI 仍异步。

2026-09-26：状态栏 ABI 升为 **3**（结构新增显式 icon 枚举，禁止按文案猜图标），macOS 与
Windows 的静态库 / DLL 必须与 Go 桥一起重建。System ABI 1.6 另提供应用菜单与操作反馈 JSON
入口：菜单限 8192 字节、恰好 20 项且每项最多 512 字节；反馈限 8192 字节、标题 / 按钮最多
512 字节、正文最多 4096 字节。原生先复制再异步主线程应用。反馈最多一个 modeless 提示，
显示 modeless 提示前显式调用 `NSAlert.layout()`，正文完整换行且只显示配置的一个按钮；
不阻塞系统事件泵，System 关闭时移除；收尾失败的退出选择仍在独立 Wails 退出回调中等待。

2026-10-13：前端设置页已移除 Dock 显示开关；以下后台字段与策略保留，继续尊重已有保存值。

2026-12-02：macOS 左键点击状态栏打开无尖角的 SwiftUI `NSPanel`，其左缘与状态栏图标左缘对齐。
显示空间不足时将面板向左移入可见区域。再次点击、点击外部或按 Esc 收起，右键及 Ctrl+左键打开原生菜单。
可选端口 `StatusPanelHost` 和 macOS 专用 `daygo_status_panel.h` ABI v1 传递会话可见性、计划动作和快照。
JSON 上限 64 KiB，原生只接受当前可见会话的快照。Go 在关闭时取消会话查询，串行发布打开、文案更新和写入后的快照。
勾选写入复核 04:00 逻辑日、写入所有权及数据库中的计划状态。面板目标分类与时间线同口径，
已完成计划按完成时间倒序，超过三条可从折叠入口定位到主窗口的今日计划。

2026-11-23 macOS System ABI 1.9 新增 `dg_main_window_prepare_release(void *window)`。在回收关闭
主窗口前于主线程清除原生关闭按钮关联、左键事件保留引用。仅在宿主接受恢复快照后，
先由窗口通过 `makeFirstResponder(nil)` 解除键盘焦点，再拆除 `WKWebView` 消息处理器和视图，
避免应用失活后 AppKit 仍保留旧焦点视图。单纯隐藏或等待页面确认时不改变焦点。

2026-11-23 macOS System ABI 1.8 新增 `dg_login_launch_languages` 和 `dg_main_window_attach`。
前者只在 AppKit 的打开事件带有登录项标记时返回首选语言列表（调用方释放）；后者在主线程借用
宿主的 NSWindow，为每个新建主窗口接入红叉控制。登录项注册状态仍走原有查询。

2026-11-08：macOS System ABI 1.7 增加红叉事件 `window_close_requested`（原生值 12）。
主窗口红叉隐藏应用后上送，Cmd+H 无此事件。应用菜单 JSON 中 `quit` 对应 Cmd+Q，
替代原 `background` 字段。Go 桥和 macOS 静态库随宿主一起重建。

`system.showDockIcon` 在启动及设置持久化后驱动 macOS 激活策略；关闭时窗口仍可显示，但从
Dock / Cmd+Tab 隐去。红叉隐藏窗口并请求 accessory，重开按已保存偏好恢复策略。
进入 accessory 前确认状态栏恢复入口可用，否则保留 regular；原生失败不记为已应用，并在
下一次显式重开重试。重开仍会显示窗口并清除后台恢复标记，不因 Dock 策略失败而在后续
普通激活时重复显示窗口。设置保存成功而应用失败时提示该区别，不回滚已保存偏好。


### 5.7.1 调用语义

1. **端口只声明接口，不含实现细节。** 任何服务都不得构造 IPC 消息、拼接路径或直接调用
   系统 API。
2. `Capture.Capture` 每次按需捕获主显示器，不拥有 timer、recorder 状态、系统事件流或数据库。
   支持分段的实现可以拥有媒体编码器，并通过 `SegmentCloser` 接受 recorder 的收尾协调。
3. 请求参数全量传入，适配层**不读设置为自己决策**。`blocked` 是没有 error 的控制结果：
   旧单图调用可以不生成文件；分段调用必须交付脱敏占位帧，不允许复用历史真实像素。
4. 单图模式使用绝对 `OutputPath`，在同目录临时写入并排他发布，不覆盖已有文件；分段模式使用
   `SegmentDirectory`，返回规范相对 `SegmentPath` 与 `FrameIndex`。追加成功不代表整段已完成或可读，
   分析只消费已收尾段，不能将旧单图 ABI 的完整文件承诺套用到活跃 MP4。
5. context、隐私双保护、参数边界和同步 C ABI 见
   [截图 v2 实现与调用](decisions/recording-screen-capture-v2.md)；Linux 写入与关闭预算的实际边界见
   [Linux 编码决策](decisions/recording-linux-segment-codec.md#实现语义)。
6. `Media` 负责读取媒体段并兼容历史 JPEG；`EncodeVideo` 不承担录制时批量构段，用户视频合成仍未实现。

### 5.7.2 channel 语义

| channel | 缓冲 | 满时策略 | 关闭时机 |
|---------|------|----------|----------|
| `System.Events()` | 有界（≥ 32） | 合并同类事件；睡眠/唤醒这类**成对事件不得合并** | 关停 |
| `Updater.Events()` | 有界（≥ 8） | 合并 | 关停 |

消费者规则：每个 channel **恰好一个所有者 goroutine**，有明确退出条件，并且 `select` 上
`ctx.Done()`；禁止无法停止的后台 goroutine。Capture 不暴露 channel。

### 5.7.3 截图文件交付与恢复

1. 当前分段路径由 recorder 传入 `SegmentDirectory`，Capture 追加后返回路径、帧号和元数据；
   recorder 再执行 `Begin` / `MarkBlocked` / `Commit`。旧单图路径仍先登记 pending 再调用 Capture。
   Windows 在进入原生追加前检查取消。原生追加已成功时，即使同时收到停止请求，
   也要返回该帧索引，包括脱敏占位帧。recorder 为已返回的分段帧单独给出 10 秒入库预算，
   不继承录制循环的取消信号。收尾等待本次入库完成或失败，预算不含原生捕获和容器关闭。
2. SQLite 只存索引和生命周期，不存像素；媒体 I/O 与数据库提交不是同一事务。未收尾 MP4
   不能作为完整媒体发送，崩溃可能损失活跃段；启动按现有缺文件 / 缺 moov 对账规则处理。
3. 分段路径的 `blocked` 记录脱敏占位帧及 redacted 状态；缺权限或不支持安全排除时返回错误，
   不以未屏蔽画面补齐。旧单图协议的“blocked 不生成文件”不能替代分段隐私语义。
4. recorder 序列化追加与收尾。活跃时的 `FileSize` 只用于暂估增量；滚动 / 收尾后读取实际大小，
   调用 `AmortizeSegment` 均摊。收尾失败保留受保护路径并阻止自动恢复，不提前标记成功。
5. Linux 使用 FFmpeg 直接追加普通 MP4；探测依次考虑 VAAPI HEVC、VAAPI H.264、软件 H.264，
   工具缺失、探测失败或奇数尺寸回退独立 JPEG。运行中编码失败保留错误，不自动换编码器。
   600 帧 / 600 秒边界在下一次追加时判断；10 秒仅是关闭输入后等待进程退出的预算。
6. Linux 像素经扩展的有界 PNG 桥传入，扩展不接收输出路径；`Media` 读取 MP4 并兼容 JPEG。
   读取按帧号从段首筛选，未实现基于关键帧的随机 seek 或段级批量缓存。
7. 数据库状态与清理所有权属于 Go recorder / storage，平台 Capture 仅追加与收尾媒体段。
   现行规则与历史 staging 方案的区别见[图片存储决策](decisions/recording-image-storage.md)，
   Linux 的限制与验收见[分段编码决策](decisions/recording-linux-segment-codec.md)。

### 5.7.4 fake 实现与契约测试

`internal/platform/fake` 随功能使用的能力交付，不要求先补齐全部端口。为了不与真实适配层漂移，
**两者必须通过同一套契约测试**：

```go
// 基础套件：任何 platform.Capture 实现都必须通过。
func Suite(t *testing.T, newCapture func(t *testing.T) platform.Capture)

// 下面三套需要实现方额外暴露一个“可驱动的 OS 状态”入口。fake 直接驱动；
// 真实适配层只能在对应真机条件下手工跑（授权关闭、屏蔽应用前台、无显示器）。
func SuitePermission(t *testing.T, newCapture func(t *testing.T) AuthorizedCapture)
func SuitePrivacy(t *testing.T, newCapture func(t *testing.T) PrivacyCapture)
func SuiteNoDisplay(t *testing.T, newCapture func(t *testing.T) DisplayCapture)

type AuthorizedCapture interface {
    platform.Capture
    SetPermission(platform.PermissionState)
}
type PrivacyCapture interface {
    platform.Capture
    SetFrontmostApplicationID(string)
}
type DisplayCapture interface {
    platform.Capture
    SetNoDisplay(bool)
}
```

已落盘的断言，逐条对应一个可能被悄悄改坏的不变量：

| 套件 / 用例 | 断言 |
|---|---|
| `Suite` / writes one complete JPEG | 返回 `written`；文件可被 `jpeg.DecodeConfig` 解码；解码尺寸、`os.Stat` 大小与 `CaptureResult` 三者一致 |
| `Suite` / does not overwrite output | 目标路径已存在时返回 `io`，**已有文件内容逐字节不变** |
| `Suite` / honors cancellation before capture | 预取消的 ctx 返回 `context.Canceled`，且不创建输出文件 |
| `Suite` / rejects invalid request | 越界请求返回 `invalid_argument`（走 `CaptureRequest.Validate()`，与平台无关） |
| `SuitePermission` | 未授权返回 `permission_denied` 且不产生文件；授权恢复后同一实现能正常出图 |
| `SuitePrivacy` | 前台命中屏蔽名单时返回的结果**恰好是** `CaptureResult{Outcome: blocked}`（其余字段为零值），且不产生文件 |
| `SuiteNoDisplay` | 无主显示器时返回 `no_display` 且不产生文件 |

三条读这张表时容易忽略的语义：

1. **`blocked` 不是 error。** 它是成功的控制结果，调用方不得计入 native 失败。
2. **错误分类在端口层就已封闭。** `permission_denied` / `no_display` / `io` 由适配层返回
   `*platform.CaptureError` 表达，绑定层再映射到 §5.4.1 的对外码；不靠字符串匹配。
3. **“不覆盖已有文件”是隐私与恢复共同依赖的性质**，因此它是契约测试而不是实现细节：
   覆盖会让启动对账无法区分“本次发布”与“上次残留”。

仍待补：执行中（而非调用前）取消、I/O 故障注入、Go 写库侧的幂等提交与对账测试，
以及 `Media` / `System` 的契约套件。

运行矩阵：

| 实现 | 跑哪几套 | 在哪跑 | 现状 |
|---|---|---|---|
| `internal/platform/fake` | 四套全跑 | 任意平台，`CGO_ENABLED=0` | 通过 |
| `internal/platform/darwin` | `Suite`（需真机与授权）、`SuitePermission` / `SuitePrivacy` 需真机构造条件 | macOS + cgo | **未接入套件**；只做过一次人工 smoke，见 [截图 v2 §11](decisions/recording-screen-capture-v2.md) |
| `internal/platform/windows` | 同上 | Windows + cgo | **Capture 契约套件仍未完整接入**；原生 / Go cgo 非黑 JPEG、一次 WGC 后台排除、应用身份、锁与部分系统回调已有实机或夹具证据；完整 WC/WD 矩阵由用户确认验收，未附逐项运行记录，见 [Windows 决策记录](decisions/recording-screen-capture-windows.md) |

**只有 fake 通过、真实适配层没跑同一套测试的接口，不算已验证。** 真机独有的场景
（多屏、旋转、快速切换前台、24 小时资源）由 [08 §8.6.2 MC](08-testing-strategy.md#862-mc真实-macos-捕获矩阵)
与 [§8.6.3 WC](08-testing-strategy.md#863-wc真实-windows-捕获矩阵) 覆盖；最终安装产物另由
[§8.6.4 WD](08-testing-strategy.md#864-wd真实-windows-分发矩阵) 验证。契约套件不替代它们。

`internal/platform/fake` 随能力交付：`Capture` 与 `System` 的 fake 在
`internal/platform/fake`，Secrets 的 fake 在 `internal/platform/secrets/fake.go`，
Media 的文件实现（非 fake，读取录制目录的真实 JPEG）在
`internal/platform/mediafile`；`Updater` 尚无任何实现，由 delivery 跟踪，
见 [09 能力接入表](09-roadmap.md#93-能力接入表)。

---

## 5.8 B5：平台适配边界（待定设计）

> **实现方式未定。** 进程内桥接、独立辅助进程 + IPC、原生宿主都在候选范围内。本节**不**
> 定义协议，只定义任何方案都必须满足的边界要求。选定方案前不得据此大规模实现。

| # | 要求 | 原因 |
|---|------|------|
| 1 | 启动时协商版本，不匹配即**致命并可见报错**，绝不静默降级 | 版本歪掉后的数据损坏比启动失败难查得多 |
| 2 | 请求与响应可配对；事件与响应可区分 | 单连接上区分响应与推送 |
| 3 | 二进制数据平面独立于控制平面 | 缩略图条不能靠 base64 塞进 JSON |
| 4 | 若使用文件系统载体，权限 `0600`；所有输入视为不可信 | 与 §5.9 的 socket 同一安全模型 |
| 5 | 单消息大小上限（控制平面 1 MB），超限即断开 | 防内存放大 |
| 6 | **未知字段忽略，未知操作明确报错** | 前者允许向前兼容加字段，后者避免静默不执行 |
| 7 | 崩溃、断连、宿主重启后可恢复；Go 用 pending 记录对账已发布文件并重新下发调用参数 | [风险 C-2](10-risks.md#c-2静默丢失捕获) |
| 8 | 破坏性变更升 major 版本，并有双端兼容测试 | 两端若分别签名分发，版本必然会错配 |

`native_unavailable` 由 **Go 侧**生成（连接断开、超时、重启中），适配层不自报此码。

适配层**明确不承担**的职责：

- 不打开、不写 SQLite。Go 是唯一写入方。
- 不为自身决策读写设置（配置全量由 Go 下发）。
- 不发起网络请求。
- 不含产品逻辑：不分批、不做空闲判定、不生成卡片。

需要决定的清单见 [09 §9.8](09-roadmap.md#98-待定设计清单)。

---

## 5.9 B6：对外接口

2026-11-30 范围约定：项目按渐进式开发，不以版本号分期划定交付范围，本节与 §5.12 的入口
同样只按实现与验证状态描述。`cmd/daygo/main.go` 直接分派 CLI / MCP，宿主持有 socket，Chat 导航 / 路由始终包含；
外部写入仍受服务端 `agentEditsEnabled`（默认关闭）门禁保护。原范围差异随之关闭，见
[09 AUD-05](09-roadmap.md#912-当前不足与改进清单)；本次不增加或删除绑定、不改变接口版本。

接口形状先于全部实现确定，避免补做时被迫改动数据模型。**尚未发布，因此
现在仍可修改**；首个公开版本发布后按 §5.10.2 的流程处理。

### 5.9.1 daygo CLI

| 约束 | 值 |
|------|-----|
| 命令名 | `daygo` |
| 读命令 | `status` · `timeline [YYYY-MM-DD\|today\|yesterday]` · `card <id>` · `daily` · `weekly` · `categories` · `plan [YYYY-MM-DD\|today\|yesterday]` · `search <text>` |
| 写命令 | `write <operation> '<json arguments>'`（操作集同 §5.9.2）：经 `agent.sock`，不直连数据库；bridge 错误码按同名映射退出码（`invalid_argument`→2、`not_found`→3，其余→1），成功时 `--json` 输出 `{"schema_version":1,"data":...}` |
| 退出码 | `0` 成功 · `1` 意外 · `2` 参数错误 · `3` 未找到 · `5` 无数据 |
| 数据库路径覆盖 | `DAYGO_DB` |
| 连接 | 只读，`SQLITE_OPEN_READONLY` + `PRAGMA query_only` |

JSON 输出（`--json`）规则：

1. 顶层对象一律带 `schema_version`，**初始为 `1`**。
2. 键排序与缩进固定，否则 `diff` 门禁无法为空。
3. 时间格式 `yyyy-MM-dd'T'HH:mm:ssZZZZZ`。
4. 空值省略规则必须明确写死并测试（哪些字段为空时不输出）。
5. 错误输出到 **stderr**，形状 `{"schema_version":1,"error":{"code":...,"message":...}}`。
6. `timeline` 按卡片与逻辑日窗口相交选择，并将输出时间戳及分钟数裁剪到该窗口；
   `daily` 按**日历日**查询；合计一律排除 `category = 'System'`。

### 5.9.2 Agent bridge（写入通道）

| 约束 | 值 |
|------|-----|
| 路径 | `~/Library/Application Support/Daygo/agent.sock` |
| 权限 | `0600`（文件权限就是访问控制） |
| 帧格式 | 一次连接一行 JSON 请求、一行 JSON 响应，然后关闭 |
| 请求 | `{"protocol_version":1,"operation":"...","arguments":{...},"source":"mcp"}`；`source` 可省略 |
| 响应 | `{"ok":true,"data":{...}}` 或 `{"ok":false,"error":{"code":"...","message":"..."}}` |
| 上限 | 请求与响应各 1 MB |
| 门禁 | `system.agentEditsEnabled` 为 false 时返回 `edits_disabled`，且**服务端独立校验**，不信任客户端检查 |
| 操作 | `category_add` `category_update` `category_remove` `card_update` `card_delete` `card_merge` `goal_set` `plan_add` `plan_update` `plan_complete` `plan_delete` |
| 错误码 | `protocol_error` `protocol_mismatch` `edits_disabled` `invalid_argument` `not_found` `unknown_operation` `internal_error` |
| 来源 | `source` 封闭为 `agent.sock` / `cli` / `mcp`，省略默认 `agent.sock`；未知值报 `protocol_error`；仅作审计标签，不是授权证明 |
| 审计 | 每次成功写入追加 `agent-writes.log`，只记时间 / 来源 / 操作，不记参数；UI / chat 当前不经过此日志 |

同一 socket 另有私有握手 `mcp_headers`，仅接受 `source=mcp` 和值为当前共享 URL 的 JSON 字符串
`arguments`。它只为客户端辅助命令返回本次监听的 Authorization 头，不属于写操作、CLI write 或 MCP 工具，
不经过写执行器，不产生写审计。源标签本身不提供鉴权，访问控制仍依赖 socket 权限。

**写入必须与绑定层走同一条服务路径**（同样的校验、同样的事件），否则外部 agent 改了数据
而 UI 不刷新，或绕过了分类名校验。

`card_merge` 与 `MergeCards` 共用宿主执行器、捕获所有权守卫和单事务 repository：

- 输入 `MergeCardsInputDTO`：`cardIds: number[]`（2–32 个不同的正整数，工具边界不超过
  9007199254740991）、`title: string`（1–200 字符）、`summary: string`（1–4000 字符）、
  `category: string`（1–64 字符的既有用户分类名称）、可选 `detailedSummary: string`（最多 16000 字符）。
  必填文本不能全为空白；拒绝额外字段，不接收 AI 推算的时间。
- 先查询实际 ID / 内容，只合并用户指定的卡片。来源与目标均不得是内置分类；所有来源须存活。
  来源范围须连续或重叠、总跨度不超过 4 小时，且不能覆盖未选中的存活卡片；任一拒绝或存储失败
  均整笔回滚。原 ID 重放返回 `not_found`，不能再次合并。
- 时间沿用持久化 `start_ts` / `end_ts`，按凌晨 4 点重算逻辑日，跨日分别发送时间线失效事件。
  新行标记为人工编辑，选中原行软删除并标记人工编辑；不删除原文、metadata、反馈或视频。
  新行继承最早可用批次来源，合并活动点 / 分心记录与最多两个去重应用，不继承旧评分、审阅或视频路径。
  自动分析保护新行；与分析 / 显式重新生成共用串行锁，已被替换的来源重新生成返回 `conflict`。
- 输出 `MergeCardsResultDTO`：`cardId`（新 ID）、`mergedCardIds`（输入顺序）、`day`、
  `startTs`、`endTs`（Unix 秒）；不返回文件路径、raw metadata 或 LLM payload。
- 对话每次执行重读 `chat.editMode`；CLI / MCP 经 socket 每次重读 `system.agentEditsEnabled`，
  仍默认关闭。沿用各自既有权限，不新增开关；外部成功写入审计只记时间 / 来源 / `card_merge`。

### 5.9.3 MCP 服务器

MCP 让外部 LLM 客户端（Claude Desktop、Claude Code 等）把 Daygo 当作工具源：查时间线、
读日报、在授权范围内改卡片与分类。Claude Code 推荐使用宿主内共享服务，保留 stdio 兼容配置
（[决策记录](decisions/agent-mcp-transport.md)）。设置页经 `GetAgentConnection` 生成客户端配置。
开启 `system.mcpHttpEnabled` 后，仅持有写锁且已启动 socket 的实例监听 `http://127.0.0.1:47831/mcp`。
端口冲突不换端口，设置页显示不可用。关闭开关或退出时取消请求并等待读取完成后释放连接。

共享服务每次启动随机生成 Bearer 凭据，每次请求校验。Claude Code 的 `headersHelper` 调用
`<绝对路径> mcp-headers`，以 `CLAUDE_CODE_MCP_SERVER_URL` 经 §5.9.2 的私有握手取头后退出。
只接受匹配 Host 且不带 Origin 的本机请求。无状态 JSON 模式，POST 一条 JSON-RPC 消息，
通知返回 202，GET 返回 405，不提供 SSE。请求和响应各限 1 MiB，最多并发处理 16 条，工具执行预算 10 秒。

已定约束：

| 约束 | 值 | 理由 |
|------|-----|------|
| 工具读面 | 与 §5.9.1 CLI 同源；已实现 timeline / card / daily / weekly / categories / plan 六读，search 未实现 | 一套查询语义，两处实现会漂移；不能把目标 search 写成当前工具 |
| 工具写面 | 操作集不超出 §5.9.2 的十一个操作 | 不为 MCP 引入绑定层没有的写能力 |
| 写入路径 | 与绑定层同一条服务路径：同校验、同事件、同 `edits_disabled` 门禁（服务端独立校验） | 外部写入后 UI 必须刷新；门禁不能靠客户端自律 |
| 输出信封 | 复用 `schema_version`（初始 1），JSON 规则同 §5.9.1（键排序、时间格式、空值省略） | 一个版本域服务所有对外 JSON，diff 门禁共用 |
| 时间与日期 | 同 §5.5.1 五种表示；`today` / `yesterday` 别名只在入口层解析，MCP 客户端不得自行推算逻辑日 | 与前端同一规则：客户端自算 4 点边界必然错一天 |
| 隐私边界 | 工具不暴露原始帧、分段路径、LLM payload、密钥、屏幕内容 | [07](07-privacy-security.md) 的边界对 MCP 同样生效 |
| 核心可测 | MCP 服务代码 `CGO_ENABLED=0` 且在 Linux 下可编译可测试 | §5.10.3 的 CI 门禁反向约束接口设计 |

传输与兼容路径（09 §9.8 #22）

| 决策点 | 实现 | 含义与代价 |
|--------|------|-----------|
| 传输与进程模型 | **stdio**：MCP 客户端拉起 `daygo mcp` 子进程 | 独立进程，与 CLI 同构：读走只读 DB（`SQLITE_OPEN_READONLY` + `query_only`，`DAYGO_DB` 可覆盖），写走 `agent.sock`。无需端口与鉴权，权限模型沿用 0600 socket + `agentEditsEnabled` |
| | **Streamable HTTP**：宿主内共享服务 | 多个会话共用一个本机端点和只读连接池，写走 `agent.sock`。要求宿主在线和支持动态认证头的客户端 |
| 工具粒度与命名 | 已选逐命令映射（`timeline` 等） | 已实现六读十一写；命名进 `schema_version` 冻结范围 |
| 审计归属 | 已实现 `source=mcp` 的外部写入审计 | 仅覆盖 socket / CLI / MCP；UI / chat 独立写入审计仍未实现 |

两种 MCP 传输和 CLI 的写入都只能经 `agent.sock`，不得开第二条直连数据库的写路径。

---

## 5.10 版本、变更流程与测试门禁

### 5.10.1 版本号

`CapabilitiesDTO.appVersion` 来自 `internal/app` 的字符串变量 `appVersion`。桌面构建与写入包元数据
同源：macOS / Linux 的 `scripts/build-desktop.sh` 读取 `DAYGO_VERSION`（`package-macos.sh` 传入发布
版本，同时写 `Info.plist`），Windows 的 `Build-DaygoWindowsDesktop -Version`（同时写版本资源）；
两者都以 `-ldflags "-X github.com/Jwz-git/Daygo/internal/app.appVersion=<版本>"` 注入，只接受
`[0-9A-Za-z][0-9A-Za-z.+-]*`。未注入的开发构建与测试报告 `0.0.0`。2026-12-01 前该值为固定常量，
因此 v0.6.2 及更早的安装包都报告 `0.0.0`（[09 AUD-06](09-roadmap.md#912-当前不足与改进清单)）。
`apiRevision` 仍是独立的接口修订号，生产校验待定，不把软件版本接线当作已实现兼容协商。

| 版本 | 作用域 | 策略 |
|------|--------|------|
| `schema_version` | CLI / MCP JSON | 首个公开版本后冻结，只能加可选字段 |
| `protocol_version` | agent.sock | 首个公开版本后冻结；破坏性变更需新版本并双端兼容 |
| 适配协议版本 | B5 | 启动协商，major 不匹配即失败（§5.8） |
| `apiRevision` | B1 绑定 | 前后端同仓库发布，不做兼容承诺；仅在 `CapabilitiesDTO` 中暴露，用于开发期检测"前端与后端版本不一致" |
| `PRAGMA user_version` | 数据库 | 从 1 起，配套迁移链 |

### 5.10.2 变更流程

改动任何跨界接口时，同一个 commit 必须包含：

1. 本文对应小节的更新（签名、DTO 字段、事件、错误码）。
2. 契约测试的更新（下表）。
3. 若属于用户可观察的行为变更，在提交说明中标注为**行为变更**，而不是混在"重构"里。

### 5.10.3 接口测试门禁

| 契约 | 测试 | 位置 |
|------|------|------|
| 绑定方法集合 | 反射断言 `*Backend` 的导出方法恰好等于 §5.2.1 的清单——Wails 会把任何导出方法变成前端 API | `internal/app/bindings_test.go` |
| DTO JSON 形状 | 黄金 JSON 快照：字段名、可空性、枚举取值 | `internal/app/*_dto_test.go` |
| 错误码封闭集 | 遍历绑定方法的错误路径，断言均为 `*apperr.Error` 且 code 在表内 | `internal/app/apperr_test.go` |
| 事件名与负载 | 事件常量与负载结构快照；前端常量与 Go 常量一致 | `internal/app/events_test.go` + 前端单测 |
| 时间表示 | `day` 边界、DST、半小时/45 分钟时区夹具 | `internal/timeutil` |
| schema 迁移 | 每个版本的"旧库 → 新库"夹具 | `internal/storage/migrate_test.go` |
| platform 端口 | 同一套 `platformtest.Suite` 跑 fake 与真实适配层 | `internal/platform/platformtest` |
| 资源处理器 | 路径穿越、404/403/502/503、缓存头 | `internal/app/assets_test.go` |
| Agent bridge | 双端协议测试：操作 + 错误码 + 大小上限 + 门禁 | `internal/agentbridge` |
| MCP 服务器 | 工具清单与 §5.9.1 读命令 / §5.9.2 操作集同源断言、`schema_version` 快照、错误码封闭集、隐私字段排除 | 包位置随 §5.9.3 传输决策定 |

CI 门禁：

```bash
CGO_ENABLED=0 go build ./... && CGO_ENABLED=0 go test ./internal/...
```

必须在 Linux 上通过。这条门禁反向约束了本文的所有接口：**任何让核心包无法在无 macOS
环境编译或测试的接口设计都是错的**。

## 5.11 本文有意未决的问题

明确列出，避免把"接口已定稿"误当成"设计已完成"：

| 待决 | 谁决定 | 何时 |
|------|--------|------|
| 平台适配边界的最终形态（§5.8） | recording 工程，delivery 协作 | 大规模原生实现前，G-host / G-native |
| 分段容器与编解码格式（[03 §3.4](03-data-model.md#34-帧与分段)） | recording 工程 | 真实分段实现前 |
| `WeeklyDashboardDTO` 的应用关系与流向图子模型 | weekly 产品 + 设计 | 应用级桑基图 / 交互图进入范围前；按日明细与洞察已随 2026-09-15 周报改版落盘 |
| 时钟串解析失败的提示与处置体验（禁止静默丢弃） | timeline 产品 | 失败交互实现前；SkippedCards 必须被消费 |
| 统一重试策略后的用户可观察行为 | timeline 产品，providers 协作 | 重试策略与入口接入前 |
| `apiRevision` 是否在生产中真正校验 | preferences 工程 | 前后端版本不一致处理接入前 |
| Chat 消息留存与审计来源标记（§5.12 待定表） | chat 产品 + 工程 | 相应能力实现前 |

---

## 5.12 Chat：应用内对话式 Agent

Chat 让用户在应用内用自然语言查询时间线 / 日报 / 周报 / 分类 / 搜索，并在沙箱授权内
完成增删改查。它**不属于 B6 对外接口**：不经 CLI、`agent.sock` 或 MCP，是宿主内功能
（B1 绑定 + `internal/chat` 服务直接调用与绑定层同源的服务路径）。但工具面与 B6 **同源**：
读面等于 §5.9.1 的读命令语义，写面不超出 §5.9.2 的十一个操作——三条通道共享一套查询与
写入语义，不出现第四套。执行册见 [modules/chat](modules/chat.md)。

**实现状态**见 [09 §9.1](09-roadmap.md#91-模块总表) chat 行与
[modules/chat](modules/chat.md)；表内标注「已实现 / 缓后」仅区分当前约束与目标约束。

已定约束：

| 约束 | 值 | 理由 |
|------|-----|------|
| 形态 | 宿主内 chat 服务（`internal/chat`）+ B1 绑定 | 用户在应用内发起，无需外部进程或第二条协议 |
| 工具读面 | timeline / card / daily / weekly / categories / plan（**已实现**）；search 缓后，语义随 §5.9.1 一并定案 | 与 CLI / MCP 一套查询语义 |
| 工具写面 | 恰为 §5.9.2 的十一个操作：`category_add` `category_update` `category_remove` `card_update` `card_delete` `card_merge` `goal_set` `plan_add` `plan_update` `plan_complete` `plan_delete`（**已实现**；计划四项随 plan 模块加入） | 不为 chat 引入绑定层没有的写能力 |
| 写入路径 | 与绑定层同一条服务路径：同校验、同事件；实例不持写入锁时写工具一律拒绝 | 同源；只读实例不因 chat 破坏 |
| 沙箱门禁 | 设置 `chat.editMode`：`readonly`（默认）/ `edits`；**服务端独立校验**，UI 不承担门禁 | 与 `system.agentEditsEnabled` 分离——那是 `agent.sock` 外部通道的开关，两者独立生效 |
| 工具调用机制 | 协议无关 JSON 模式：模型经结构化输出返回信封 `{"kind":"answer\|tool","answer","tool","arguments"}`（`Strict:false`，语义校验在 Go 侧）；不依赖各家原生 function-calling API | 三协议统一，复用 `internal/ai` 现有能力 |
| 提示词语言 | 系统提示词骨架与工具目录为单一语言（英文），与分析侧一致；回复语言跟随界面语言 `appearance.language` 注入（适配层解析"跟随系统"哨兵，落到具体 BCP 47 tag） | 模型可见指令不做多语言模板；语言是输出参数，不是骨架参数 |
| 预算 | 每条用户消息最多 **8** 次工具调用；单次落库工具结果最多 **64 KiB**，本轮模型提示每个工具结果最多 **8 KiB**，提示正文合计最多 **128 KiB**（保留当前问题和本轮工具结果、按剩余字节纳入最近历史）；回合总时限 **120 s**；可取消（取消与总时限共用一个 context） | 防循环与内存放大 |
| 校验 | 工具参数按固定 JSON Schema 服务端校验；未知工具或非法参数返回封闭错误给模型，回合不中断；畸形信封回复以纠正指令重试并计入预算 | LLM 输出是数据（[07 §7.5](07-privacy-security.md#75-本地攻击面)） |
| 隐私 | 工具输出与错误 `message` 不含原始帧、分段路径、文件路径、密钥、LLM payload | 07 的边界对 chat 生效 |
| 审计 | 真实 HTTP attempt 计入 `llm_calls`（purpose=`chat`，**已实现**）；chat 触发的写入追加 `agent-writes.log` 并带来源标记（**缓后**，#23） | 与 §5.9.2 同一条审计日志 |
| 核心可测 | `internal/chat` 在 `CGO_ENABLED=0` 下可构建，Linux 可测（脚本化 fake provider） | §5.10.3 的 CI 门禁反向约束接口设计 |

绑定与事件（已实现，签名与 §5.2.1 chat 行、§5.5.3 `chat:updated` 行一致；工具循环完全
在 `SendChatMessage` 现有签名内，无新增绑定）：

| 方法 | 类型 | 事件 | 主要错误码 |
|------|------|------|-----------|
| `SendChatMessage(conversationID string, content string) error` | 写·非幂等（发起一个回合；user 消息落库即返回） | `chat:updated`（回合内每条消息落库后各发一次：user、tool_call、tool_result、assistant，前端重拉获得渐进进度） | `provider_not_configured`（结果消息）`invalid_argument` |
| `CancelChatTurn(conversationID string) error` | 写·幂等（空闲会话为 no-op） | `chat:updated` | `invalid_argument` |
| `GetChatMessages(conversationID string, beforeID int64, limit int) ([]ChatMessageDTO, error)` | 读（oldest-first，beforeID 向前翻页） | — | `invalid_argument` |
| `ListChatConversations() ([]ChatConversationDTO, error)` | 读 | — | `database_error` |
| `CreateChatConversation() (ChatConversationDTO, error)` | 写 | — | `database_error` |
| `DeleteChatConversation(id string) error` | 写·幂等 | `chat:updated` | `not_found` |
| `RenameChatConversation(id string, title string) error` | 写（标题去除首尾空白后不能为空） | `chat:updated` | `invalid_argument` `not_found` |
| `SetChatConversationProvider(id string, providerID string) error` | 写（providerID 空串 = 清除选择；再次发送前必须重新选择；换 pin 会重置会话的模型覆盖） | `chat:updated` | `invalid_argument`（未知 provider）`not_found` |
| `SetChatConversationModel(id string, model string) error` | 写（model 空串 = 跟随 provider 配置的模型；非空即覆盖，上限 256 字节） | `chat:updated` | `invalid_argument`（无 provider、超长）`not_found` |

消息模型：**原子消息**，角色为 `user` / `assistant` / `tool_call` / `tool_result`。
回合的失败与取消落为 `assistant` 消息的 `status`（`ok` / `failed` / `canceled`）；
`errorCode` 为其封闭的失败原因码，前端渲染 `chat.failure.<errorCode>`，空串表示成功行或旧行，
此时回退到 `content`（技术性英文兜底，不作为用户文案）。
`tool_call` 行的 `toolName` / `toolArguments` 携带工具名与参数 JSON（content 为空）；相邻的
`tool_result` 行以 `toolName` 配对，content 为结果信封
`{"ok":true,"data":…}` 或 `{"ok":false,"error":{"code","message"}}`。既往回合的 tool_result
渲染进历史 prompt 时截 2048 字符（当前回合完整保留）。前端将相邻对折叠为一行摘要
（工具名 + 关键参数 + 结果状态），展开显示参数与结果 JSON。`chat:updated` 是失效通知
（payload `{conversationId}`），前端靠 `GetChatMessages` 重拉，符合 §5.5.3 "事件不是数据源"。
DTO：

```go
type ChatConversationDTO struct {
    ID         string `json:"id"`
    Title      string `json:"title"`
    ProviderID string `json:"providerId"` // "" = 尚未选择；发送前必须指定
    UpdatedAt  int64  `json:"updatedAt"`
}
type ChatMessageDTO struct {
    ID            int64  `json:"id"`
    Role          string `json:"role"`    // user | assistant | tool_call | tool_result
    Content       string `json:"content"` // tool_call 为空；tool_result 为结果信封 JSON
    Status        string `json:"status"`  // assistant: ok | failed | canceled
    ErrorCode     string `json:"errorCode"` // 终结 assistant 行的失败原因码，见下
    ToolName      string `json:"toolName"`
    ToolArguments string `json:"toolArguments"` // 紧凑参数 JSON，仅 tool_call 行
    CreatedAt     int64  `json:"createdAt"`
}
```

`errorCode` 的封闭取值（`internal/chat`，v22 起；每个码须在九语言
`chat.failure.<code>` 有文案，`frontend/tests/chatFailure.test.ts` 双向校验）：
`no_provider`、`no_provider_selected`、`canceled`、`authentication`、`rate_limited`、`timeout`、
`dns`、`connection`、`tls`、`network`、`invalid_request`、`unsupported_feature`、
`invalid_output`、`tool_budget`、`internal`。
其中 `dns` / `connection` / `tls` / `network` 细分 `ai.ErrorUnavailable`——该 kind 覆盖一切
**没有拿到 HTTP 响应**的失败；能拿到响应的失败（401/429/4xx/5xx）走各自独立的 kind 码。

待定候选（[09 §9.8](09-roadmap.md#98-待定设计清单) #23；前三项已落定，见
[decisions/chat-session-model.md](decisions/chat-session-model.md)）：

| 决策点 | 结论 / 候选 | 含义与代价 |
|--------|------|-----------|
| 会话模型 | **已定：多会话**（标题、列表、切换） | `chat_conversations` + `chat_messages` 已落盘（迁移 v4） |
| 流式输出 | **已定：保持原子消息** | 回答完整落库后一次 `chat:updated`；等待感由"发送中可取消"缓解 |
| provider 路由 | **已定：会话级选择（必选）** | `chat_conversations.provider_id` 存用户显式选择；新会话默认路由链首位；不回退到链 |
| 消息留存 | 无限期 vs 按天数 / 条数上限（仍待定） | 上限策略与 [07 §7.6](07-privacy-security.md#76-数据留存与删除) 的留存原则一并定 |
| 审计来源标记 | `agent-writes.log` 中区分 UI / agent.sock / MCP / chat 来源（仍待定） | 与 §5.9.3 的候选共通，一并定 |
