# chat — 应用内对话式 Agent

> 公共执行规则和门禁见 [09](../09-roadmap.md)，字段级契约唯一出处是
> [05 §5.12](../05-interface-contract.md#512-chat应用内对话式-agent)。

## 用户结果与范围

用户在应用内用自然语言询问自己的时间线、日报、周报、分类与搜索结果，并在沙箱
授权范围内让 agent 完成增删改查：改卡片分类 / 标题、删除卡片、增删改分类、设定目标。

Chat **不借助外部 CLI、agent.sock 或 MCP**：它是宿主内功能（UI → B1 绑定 → chat 服务），
直接调用与绑定层同源的服务路径。工具读面与 CLI 读命令同源、写面不超出 agent.sock 的
十一个操作（10-13 增加 `card_merge`；2026-10-03 随 [plan](plan.md) 增加计划四项写与 `plan` 读，基础提交 `4dac8b7`，已合入 `test`），因此三条通道（CLI / 外部 agent / Chat）共享同一套查询与写入语义，不出现第四套。

非目标：不做通用助手或自由工具执行（工具集封闭）；不执行任意 SQL、不访问文件系统与
shell；不暴露原始帧、分段路径、密钥或 LLM payload；采用原子消息，token 级流式仅保留为后续候选；
不做团队 / 远程视角。本册目前是纯对话 + agent 工具循环两个切片的实现记录。

依据：[05 §5.12](../05-interface-contract.md#512-chat应用内对话式-agent)、
[07 §7.5](../07-privacy-security.md#75-本地攻击面)、
[02](../02-architecture.md#21-模块图)（chat 服务）、[01 §1.7](../01-product-requirements.md#17-待决的产品问题)、
[decisions/chat-session-model](../decisions/chat-session-model.md)。

## 当前状态与证据

2026-11-21 对话提示预算（基于 `f897cba` 的 `test` 工作树，macOS arm64）：模型每次读取最近 48 行，新问题和本轮工具交流优先保留，每条本轮工具结果最多 8 KiB，提示正文总计最多 128 KiB。落库工具结果的 64 KiB 上限计入 JSON 转义。匿名夹具在修正前生成 904,566 B 的提示并存下 85,572 B 的工具结果；修正后两个上限均通过，当前问题仅出现一次，八条当前工具结果均在提示中。`go test -race -count=1 ./internal/chat` 通过。未测真实模型对裁剪内容的回答质量。回退为撤销提交。

2026-11-21 页面订阅生命周期（基于 `894d8f2` 的 `test` 工作树，macOS arm64）：离开 Chat 时解除对话与设置事件订阅，已在途的首屏刷新不能在卸载后重新订阅。重进查回已选会话和漏掉的消息。匿名前端夹具覆盖卸载、迟到加载与重进。前端 313 项单测及类型检查通过。真实 WebView 路由切换待测。回退为撤销提交。

2026-11-21 会话删除（基于 `306e9d2` 的 `test` 工作树，macOS arm64）：删除会话先取消在途回合。匿名夹具修正前删除后仍可运行，修正后 context 已取消。全包 race 首次还发现测试夹具关闭未消费的通知通道与通知发送竞争，移除此夹具中的无消费者通道后，`CGO_ENABLED=0 go test -race -count=1 ./internal/{chat,mcp,agentbridge}` 通过。未测真实 Provider 取消延迟。回退为撤销提交。

2026-10-20：订阅对话的 invalid_output 已由固定匿名请求复现为 SSE 读取问题：响应缺少
Content-Type 且成功终态不重复正文。providers 层补齐事件正文读取，chat 的工具信封 / 校验 /
权限不变。新增 `TestChatGPTSubscriptionToolTurnWithSparseCompletion`，用真实客户端工厂、
匿名订阅流与临时数据库验证工具调用 → 工具结果 → 最终回答，期望两次 HTTP、一次工具执行、
四条消息；本机 `CGO_ENABLED=0 go test ./internal/ai/openai ./internal/chat -count=1` 通过。
真实已有授权下的匿名文本 / 信封请求修复前失败、修复后通过；不使用真实历史或截图，不写
用户数据库。详细门禁与限制见 [providers 本轮记录](providers.md#验证记录)，不代表真实
Wails 对话操作已完成验证。回退为撤销本次解析提交，不改存储和权限契约。

2026-10-13：新增 `card_merge` 工具与提示词规则，沿用每次工具执行重读的 `chat.editMode`。
先读来源，只合并用户指定的确切 ID；不得以修改 / 删除工具模拟合并或填补空隙。
工具目录扩为六读十一写；设置说明九语言明确包含合并。验证与限制见下方记录。

2026-10-13：「允许对话修改」设置入口由 MCP / CLI 移至 AI 服务，默认只读与
服务端 `chat.editMode` 门禁不变；九语言说明移除对旧相邻开关的引用。
验证见 [preferences 验证记录](preferences.md#验证记录)。

2026-10-13 审查补充：Chat 导航和 `/chat` 路由始终包含于默认生产前端，开发测试工具开关
不控制 Chat。2026-11-30 起不以版本号分期划定范围，Chat 按实现与验证状态维护，原 AUD-05 关闭。
search / status、独立写入审计及留存缺口仍保留；回合 / 协议夹具不代表答案事实准确（AUD-07 / 08）。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：**纯对话切片与 agent 工具循环切片均已实现**（decisions/chat-session-model）。

回合失败原因以封闭码落库（`chat_messages.error_code`，迁移 v22），不再把 `ai:` 错误串的
`kind: message` 直接当用户文案：值域见 [05 §5.12](../05-interface-contract.md)。
`internal/chat.failure` 负责分类，并把 `ai.ErrorUnavailable`（一切没拿到 HTTP 响应的失败）
细分为 `dns` / `connection` / `tls` / `network`；前端渲染 `chat.failure.<code>`，
未知码回退到行内容。分类只保留类别不保留原始错误文本，原始链写进程日志。

纯对话切片已落地：多会话模型（`chat_conversations` / `chat_messages`，迁移 v4）、
`internal/chat` 服务（回合状态机、全局记忆注入、会话级 provider 必选、失败 / 取消落库）、
每会话单在途回合、32 KiB 消息上限、`internal/app` 会话作用域绑定与 `chat:updated` 事件、
前端 store / 视图（对话列表在右侧、全局指令与列表并列页签、进入即新会话草稿、对话有
标题后才入列表）。

agent 切片已落地（迁移 v6 起）：17 工具封闭目录（读 6：timeline / card / daily / weekly /
categories / plan；写 11 与 §5.9.2 一致）与逐工具 JSON Schema、协议无关信封
`{"kind":"answer|tool",…}`（`Strict:false` + Go 侧紧校验，畸形回复纠正重试计入预算）、
`chat.editMode` 门禁（服务端每次工具执行重读，readonly 下写工具收 `edits_disabled` 工具结果、
回合继续）+ 只读实例双层守卫（`not_capture_owner`）、预算（8 次调用 / 64 KiB 结果截断 /
120 s 总时限，取消与总时限共用 context）、`llm_calls` purpose=`chat` 审计行（observer 在
retry 外层，取消回合的失败 attempt 不丢）、与绑定同源的共享写路径（`internal/app/writes.go`，
同源由测试断言）、前端工具消息折叠渲染（一行摘要 + 展开参数 / 结果 JSON）。
系统提示词骨架与工具描述为单一语言（英文，与分析侧一致），不随界面语言本地化；回复语言由
界面语言 `appearance.language` 注入（适配层把"跟随系统"哨兵解析成具体 BCP 47 tag），模型可见的
纠错指令与工具结果消息
同样为英文骨架。

**尚未实现**：search 读工具（语义随 CLI §5.9.1 一并定案）、status 读命令（依赖 recorder）、
chat 写入独立审计与诊断计数、消息留存策略（待定）。外部 socket 的 `agent-writes.log`
已由 agent 模块实现，但 chat 不经过 socket，尚未写入该日志。真实 Provider / Wails 闭环于 09-26
用户确认已验收（无逐项记录）。

## 能力与跨层职责

| 输入能力 / 契约 | 负责模块 | 可独立推进 / fake 可证明什么 | 真实接入前置条件 |
|------|------|------|------|
| provider-client（`internal/ai` 统一 Generate、重试 / 回退、结构化输出） | providers | 回合状态机用脚本化 fake provider 做匿名夹具单测 | 已达成；chat 使用会话级 Provider / 模型，不走全局回退链 |
| cards / time / insight 读查询 | timeline / daily / weekly | 工具读面在匿名卡片库上的查询契约测试 | cards 与 daily / weekly insight 聚合已落盘；真实 Provider 闭环已于 2026-09-22 经用户实测验收（无逐项运行记录） |
| 日记 / 目标 repository | daily | `goal_set` 等写工具的夹具库协议测试 | daily 表与 repository 落盘 |
| 写入服务路径 | timeline / daily | 同源断言：绑定层与 chat 工具执行同一实现，副作用、事件、审计一致 | **已达成**（`internal/app/writes.go` 共享函数，绑定转发，测试断言同库同终态同事件） |
| settings-access（`chat.editMode` 门禁） | preferences | 门禁拒绝路径的协议测试（服务端独立校验） | **已达成**（键已落盘，门禁每回合重读、fail closed） |
| db-core | data | chat 消息持久化走统一迁移链 | 已达成 |

输出能力：无。chat 是终端功能，不向其他模块输出能力。职责指定：chat 服务在
`internal/chat`，通过**消费者侧接口**使用读查询与写操作；工具执行器是唯一效果出口，
所有 SQL 仍在 `internal/storage`；UI 归前端 chat 视图与 store，经 `chat:updated` 重拉。

## 实验与失败条件

| 实验 / 风险 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|------|------|------|------|
| 沙箱门禁 | `editMode=readonly`（默认）与只读实例下，夹具对话诱导模型调用写工具 | 写工具被服务端拒绝，错误作为工具结果回给模型，回合继续或正常收束 | 门禁靠客户端自律、readonly 下产生任何写入 |
| 工具参数校验 | 畸形参数、未知工具、非法 `day` / 越界 `limit` | 每项返回封闭错误给模型，回合不崩溃、不循环放大，计入诊断计数 | 静默吞错、无界重试 |
| 预算与取消 | 超长对话、模型连续调用工具、超大工具结果、中途取消 | 达到上限（8 次工具调用 / 64 KiB 结果 / 120 s）即终止回合，状态可见；取消传播到在途 HTTP | 无限循环、内存放大、取消后仍有副作用 |
| 提示注入 | LLM 回复中包含"指令"，要求越权写入或泄露隐私字段 | 输出一律视为数据；工具参数仍走 schema 校验与门禁；分类名不在现有列表即拒绝 | 任何绕过校验的写入、隐私字段出现在工具输出 |
| 同源断言 | 同一输入分别经绑定层与 chat 工具执行 | 校验、事件、审计完全一致 | 任一路径绕过校验或漏发事件 |
| 真实闭环 | 用户配置真实 provider，连续数天使用问答与受控编辑 | 查询正确、编辑后 UI 经事件刷新、`agent-writes.log` 可查 | fixture 协议测试不构成闭环证据 |

## 实现切片与集成

1. **夹具与常量先行**：固定工具清单、参数 JSON Schema、门禁与预算常量（05 §5.12）；
   沙箱拒绝与参数校验的匿名夹具。**已落盘**（`internal/chat/tools.go` / `envelope.go` /
   `prompt.go`；search 与 status 缓后）。
2. chat 服务：回合状态机（结构化输出驱动的工具循环）、`llm_calls` purpose=`chat`、
   取消传播；脚本化 fake provider 的单元测试。**已落盘**（`internal/chat/chat.go` +
   `agent_test.go`；observer 接线在 `rebuildChain`）。
3. 持久化：chat 表迁移与 repository（**已落盘**：多会话模型，迁移 v4；tool 列与
   `llm_calls` 表，迁移 v6）。
4. 绑定与事件：`SendChatMessage` / `CancelChatTurn` / `GetChatMessages`（会话作用域签名）、
   `chat:updated`；绑定清单反射测试与 05 §5.2.1 同步。**已落盘**（工具循环无新增绑定，
   回合内每条消息落库后各发一次 `chat:updated`）。
5. UI：chat 视图与 store、`chat.editMode` 设置项、空态 / 错误态 / i18n；受 G-host 约束（G-host 已于 2026-09-22 经用户实测验收，无逐项运行记录）。
   **已落盘**：多会话列表、全局记忆（`chat.memory`）、会话级 provider 选择、
   `chat.editMode` 开关（ProvidersSection；2026-10-13 从 AgentAccessSection 迁入）、工具消息折叠渲染（一行摘要 + 展开参数 /
   结果 JSON）。
6. 真实闭环与诊断计数：工具错误、预算终止、取消计入 data 的既有诊断框架。**未落盘**
   （data 诊断基础已存在，但 chat 尚未提供这些业务计数；`llm_calls` 行只可作为手工核对依据）。

每个切片独立可验证；读工具依赖 cards repository（已落盘），写工具依赖对应 repository
落盘（已落盘），不要求 timeline / daily 的 UI 完成。纯对话先行 → agent 工具循环的路径
已按 decisions/chat-session-model 走完。

## 验收、阻塞与回退

完成要求：沙箱门禁、参数校验、预算与取消全部有自动化证据；写操作同源断言通过；
真实用户连续使用问答与受控编辑的闭环验收。UI 扩张与其他界面同样受 G-host 约束；G-host 与其依赖的真实 Provider 闭环已于 2026-09-22 经用户实测验收（无逐项运行记录），chat 已实现面及连续使用闭环于 09-26 用户确认已验收（无逐项记录）。

待决（[09 §9.8](../09-roadmap.md#98-待定设计清单) #23）：~~会话模型~~（已定：多会话）、
token 级流式输出（已定：原子消息）、消息留存策略、审计来源标记（与 agent 模块共通）、
~~chat 的 provider 路由~~（已定：会话级必选，新会话默认路由链首位）。

回退：`chat.editMode` 设为 `readonly` 即收回全部写能力；chat 整体是增量功能，移除不影响
捕获与分析；会话数据独立于业务表，清除不伤及时间线。

## 验证记录

2026-10-13 合并卡片增量（`test`，基于 `f04a6ef` 工作树，macOS arm64）：本地 HTTP Provider 模拟的工具回合在 readonly 下返回 edits_disabled 且不调用执行器，edits 下执行一次并记录合并结果；共享执行器与绑定同库终态 / 事件一致。未运行实际 Provider / Wails 对话。
完整命令、输入 / 期望 / 实际结果、跳过项与回退边界见 [timeline 本次验证记录](timeline.md#验证记录)。
本次增量由自动化证明上述范围，不沿用此前用户确认作为真实闭环验收。
2026-11-30（对话时 `test` 位于 `2e2438a`，用户未说明所测构建）：用户确认合并卡片在真实客户端与 Wails 中的完整流程
满足需求，记为**用户确认已验收，未附逐项运行记录**。


2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
已实现问答 / 受控编辑与新增计划工具的真实 Provider / Wails 闭环，均记为**用户确认已验收，未附逐项运行记录**。
未实现的工具与诊断状态不变。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

2026-10-03 回合失败原因码（test 未提交工作树，macOS arm64）：用户报告 chat 显示
`unavailable: provider request failed`。该串确认为 `internal/ai` 的 `transportError` 输出——
只在**未收到任何 HTTP 响应**时命中，故排除密钥、限流与 5xx。改动：迁移 v22 加
`chat_messages.error_code`（新匿名夹具 `v21-providers-user-agent.db`，含一行 v21 时代写的
失败行），`internal/chat.failure` 分类为封闭码（`unavailable` 细分 dns / connection / tls /
network），`ChatMessageDTO.errorCode`，前端 `chat.failure.<code>` 九语言（新增
`frontend/tests/chatFailure.test.ts` 读 Go 源码双向校验码表与文案）。
夹具先于实现：v21→v22 迁移保数据 / 默认空串 / 写入读回、`failure` 分类 17 例、
连接被拒端到端落 `connection`、不可构建 provider 落 `no_provider`、app 层
`GetChatMessages` 码透传（覆盖 adapter 丢字段）。
验证：`CGO_ENABLED=0 go test ./internal/app ./internal/chat ./internal/storage` 通过；
前端 249 项通过、typecheck 通过；`check-docs` 0 问题；`gofmt -l` 无输出。
未运行：真实 Wails 窗口内的失败渲染与重启读回、真实网关按类失败（本机无法构造 TLS / DNS 故障）。
回退：撤销即可，新增列默认空串，旧行走 `content` 兜底，无数据回滚。

2026-09-23：并发会话分别构建 Provider 链的 Go 回归夹具通过，消息内容渲染与无界缓存的前端修复通过单测 / typecheck / build；`./scripts/gate.sh` 通过。真实 Provider 并发网络调用未在本次重跑。

| 日期 / commit / 环境 | 命令或人工步骤 / 输入 | 期望与实际结果 | 限制 / 下一步 |
|------|------|------|------|
| 2026-09-12（本册建立） | — | 未运行 | 仅设计准备；切片 1 前无代码可验证 |
| 2026-09-12（UI 占位，Vite 预览） | `npm run typecheck`、`npm run build`、Playwright 访问 `#/chat` | 通过；侧栏入口激活态、禁用输入区、深浅主题、中英文与 420px 窄宽度均符合预期 | 占位无功能；切片 1 起补 Go 侧 |
| 2026-09-12（纯对话服务，Go） | `go test ./internal/chat/`、`go vet`、`CGO_ENABLED=0 go build ./...`、`GOOS=linux` 交叉构建 | 通过；happy path、全局记忆注入、历史拼装、会话级 provider 固定（无回退）、无供应商失败态、密钥不泄漏断言、跨会话并发、空/超长消息拒绝、删除会话级联 | 绑定层与前端未接；取消中途回合仅单测路径；`llm_calls` 审计未落 |
| 2026-09-12（provider 必选改版，Go） | `go test ./internal/chat/` 全量 | 通过；新会话默认路由链首位、清空 pin 后发送落「尚未选择供应商」失败消息（不回退链） | — |
| 2026-09-12（UI 重做，Vite 预览） | `npm run typecheck`、`npm run build`、Playwright `#/chat` | 通过；对话列表移至右侧、全局指令与列表并列页签、进入即新草稿（无空态）、首条消息后入列表、供应商默认无空位、深浅主题、中英文、420px 窄宽无横向溢出 | dev 固定回复非真实供应商；`wails dev` 真机端到端未运行 |
| 2026-09-12 `484838d`–`91983c0`（agent 切片基础，Go） | `go test ./internal/...`、`go vet`、`CGO_ENABLED=0 go build ./...`、`GOOS=linux` 交叉构建、迁移夹具（v5 旧库 → v6） | 通过；`llm_calls` DDL 与 docs/03 一致、旧库数据保全、`chat.editMode` 键往返与非法值回落 readonly、共享写路径重构后现有绑定测试零改动全过（同源 refactor 证据）、`ai.ValidateJSON` 抽出无行为变化 | — |
| 2026-09-12 `0832f9d`–`99ad197`（工具循环，Go） | `go test ./internal/chat/` 全量（agent_test + tools_test） | 通过；happy path 四行 transcript、readonly 门禁（`edits_disabled` 回模型、executor 0 调用、回合继续）、unknown_tool / invalid_argument 封闭错误、第 9 次调用 `budget_exceeded` 不执行、64 KiB 截断恒为合法 JSON、中途取消三行收束、畸形回复计入预算、纯垃圾终止、历史截断、密钥不泄漏 | 120 s 超时未单测（常量路径与取消同构，靠 ctx 共用保证） |
| 2026-09-12 `9f16744`（执行器与审计，Go） | `go test ./internal/app/`（chat_tools_test + chat_binding_test 端到端） | 通过；同源断言（card_update / goal_set executor vs 绑定同库同终态同事件）、分类工具全生命周期（含内置分类保护）、读工具隐私断言（无路径字段）、真实只读实例降级 `not_capture_owner`、全 11 工具分发、`llm_calls` 落行 purpose=chat/protocol/latency | — |
| 2026-09-12 `a994c69`（工具消息 UI，Vite 预览） | `npm run typecheck`、`npm run test:unit`、`npm run build`、Playwright `#/chat`（dev 替身产出工具回合） | 通过；tool_call+tool_result 折叠为一行摘要（工具名 + 关键参数 + 结果状态）、展开显示参数 / 结果 pretty JSON、深浅主题、400px 窄宽无溢出、连续多轮发送正常（dev 替身补 `chat:updated` 通知修复了发送后锁死） | 错误信封折叠态（`失败（code）`）仅逻辑核对未截图；`wails dev` 真机端到端未运行 |
| 2026-09-12（聊天交互可靠性优化，macOS + Vite 预览） | `./scripts/gate.sh`；浏览器访问 `#/chat`，发送首条消息并检查工具折叠、终态解锁与全局指令加载 | 通过；新增 3 组前端回归测试，覆盖工具中间事件保持可取消、跨会话慢响应不覆盖当前记录、绑定完成前防重复发送及失败恢复；输入按会话保留，IME 组合输入不误发送，读取 / 写入失败可见且可重试，32 KiB 上限在前端预检 | 使用开发替身完成 UI 验证；真实 provider 与 `wails dev` 端到端仍未运行；原生链接仍有 macOS 14.0 archive 对 11.0 deployment target 的既有警告 |
| 2026-09-12（全局界面重构，Vite 预览） | 浏览器检查匿名对话的常规与窄窗口布局 | 对话列表移至左侧；内容宽度不足 900px 时列表置顶，消息区和输入区不再被压成窄列 | 真实 provider 与 Wails 窗口经用户确认已验收 |
