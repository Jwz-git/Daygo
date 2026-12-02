# chat — 应用内对话式 Agent

> 公共执行规则和门禁见 [09](../09-roadmap.md)，字段级契约唯一出处是
> [05 §5.12](../05-interface-contract.md#512-chat应用内对话式-agent)。

## 用户结果与范围

用户在应用内用自然语言询问自己的时间线、日报、周报、分类与计划，并在沙箱
授权范围内让 agent 完成受控编辑：改卡片分类 / 标题、删除与合并卡片、增删改分类、设定目标、管理计划。

Chat **不借助外部 CLI、agent.sock 或 MCP**：它是宿主内功能（UI → 绑定 → chat 服务），
直接调用与绑定层同源的服务路径。工具读面与 CLI 读命令同源、写面不超出 agent.sock 的
十一个操作，因此三条通道（CLI / 外部 agent / Chat）共享同一套查询与写入语义。

非目标：不做通用助手或自由工具执行（工具集封闭）；不执行任意 SQL、不访问文件系统与
shell；不暴露原始帧、分段路径、密钥或 LLM payload；采用原子消息，token 级流式仅为后续候选；
不做团队 / 远程视角。

依据：[05 §5.12](../05-interface-contract.md#512-chat应用内对话式-agent)、
[07 §7.5](../07-privacy-security.md#75-本地攻击面)、
[02](../02-architecture.md#21-模块图)（chat 服务）、[01 §1.7](../01-product-requirements.md#17-待决的产品问题)、
[decisions/chat-session-model](../decisions/chat-session-model.md)。

## 当前状态与证据

实现进度：**部分实现**（纯对话与 agent 工具循环两个切片已实现）。“用户确认”指 09-26 / 10-13 / 11-30 的用户确认验收
（无逐项记录，见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。Chat 导航与 `/chat` 路由始终包含在默认生产前端。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| 会话模型 | 多会话（`chat_conversations` / `chat_messages`，迁移 v4）；`internal/chat` 回合状态机、全局记忆 `chat.memory` 注入、会话级 Provider 必选（新会话默认路由链首位，不走全局回退链）；每会话单在途回合；消息上限 32 KiB；删除会话先取消在途回合 | Go 夹具；用户确认。真实 Provider 取消延迟未测 |
| 工具循环 | 17 工具封闭目录（读 6：timeline / card / daily / weekly / categories / plan；写 11 与 05 §5.9.2 一致，含 `card_merge`）与逐工具 JSON Schema；协议无关信封 `{"kind":"answer|tool",…}`（`Strict:false` + Go 侧紧校验，畸形回复纠正重试计入预算）；预算：每回合 8 次工具调用、单条结果 64 KiB 截断（计入 JSON 转义）、120 s 总时限，取消与时限共用 context | 脚本化 fake provider 夹具（含第 9 次调用 `budget_exceeded`、截断恒为合法 JSON、中途取消收束）；用户确认 |
| 提示预算 | 每次读取最近 48 行，新问题与本轮工具交流优先保留；本轮单条工具结果 8 KiB、历史工具结果 2 KiB、提示正文合计 128 KiB | 匿名夹具（修正前 904,566 B 提示）；真实模型对裁剪内容的回答质量未测 |
| 写入门禁 | `chat.editMode` 默认 readonly，服务端每次工具执行重读、fail closed；readonly 下写工具收 `edits_disabled` 工具结果、回合继续；只读实例另有 `not_capture_owner` 守卫；写操作走与绑定同源的 `internal/app/writes.go`（测试断言同库同终态同事件）；`card_merge` 只合并用户指定的确切 ID，不得以修改 / 删除模拟合并 | 自动化；设置入口在 AI 服务分区。合并卡片真实流程 11-30 用户确认 |
| 失败原因 | 回合失败以封闭码落库（`chat_messages.error_code`，迁移 v22）；`internal/chat.failure` 分类，并把未拿到 HTTP 响应的失败细分为 `dns` / `connection` / `tls` / `network`；前端渲染 `chat.failure.<code>`，未知码回退行内容；只保留类别，原始错误链只写进程日志 | Go 分类夹具与 `frontend/tests/chatFailure.test.ts`（读 Go 源码双向校验码表与九语言）；TLS / DNS 真实故障无法在本机构造 |
| 审计与语言 | `llm_calls` purpose=`chat`（observer 在 retry 外层，取消回合的失败 attempt 不丢）；系统提示与工具描述为英文骨架，回复语言由界面语言注入（“跟随系统”解析为具体 BCP 47 tag） | 自动化 |
| 订阅协议 | ChatGPT 订阅的稀疏 SSE（缺 Content-Type、终态不重复正文）由 providers 层读取，chat 信封 / 校验 / 权限不变 | `TestChatGPTSubscriptionToolTurnWithSparseCompletion`（期望两次 HTTP、一次工具执行、四条消息） |
| 前端 | store / 视图：对话列表与全局指令页签、进入即新会话草稿、有标题后入列表、工具消息折叠为一行摘要（展开参数 / 结果 JSON）、输入按会话保留、IME 组合不误发、32 KiB 前端预检；离开页面解除对话与设置事件订阅，迟到加载不重新订阅，重进查回漏掉的消息 | 前端夹具；用户确认。11-21 订阅生命周期的真实 WebView 路由切换未测 |

**尚未实现**：search 读工具（语义随 CLI §5.9.1 定案）、status 读命令（依赖 recorder）、
chat 写入独立审计与诊断计数（chat 不经 socket，不写 `agent-writes.log`）、消息留存策略（待定）。
回合 / 协议夹具不代表答案事实准确（AUD-07 / 08）。

## 能力与跨层职责

| 输入能力 / 契约 | 负责模块 | 可独立推进 / fake 可证明什么 | 真实接入状态 |
|------|------|------|------|
| provider-client（`internal/ai` 统一 Generate、重试、结构化输出） | providers | 回合状态机用脚本化 fake provider 做匿名夹具单测 | 已达成；会话级 Provider / 模型 |
| cards / time / insight / plan 读查询 | timeline / daily / weekly / plan | 工具读面在匿名卡片库上的查询契约测试 | 已达成 |
| 写入服务路径 | timeline / daily / plan | 同源断言：绑定层与 chat 工具执行同一实现 | 已达成（`internal/app/writes.go`） |
| settings-access（`chat.editMode`） | preferences | 门禁拒绝路径的协议测试 | 已达成 |
| db-core | data | chat 消息持久化走统一迁移链 | 已达成 |

chat 是终端功能，不向其他模块输出能力。chat 服务在 `internal/chat`，通过**消费者侧接口**使用读查询与写操作；
工具执行器是唯一效果出口，所有 SQL 仍在 `internal/storage`；UI 归前端 chat 视图与 store，经 `chat:updated` 重拉。

## 实验与失败条件

| 实验 / 风险 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|------|------|------|------|
| 沙箱门禁 | readonly（默认）与只读实例下，夹具对话诱导模型调用写工具 | 写工具被服务端拒绝，错误作为工具结果回给模型，回合继续或正常收束 | 门禁靠客户端自律、readonly 下产生任何写入 |
| 工具参数校验 | 畸形参数、未知工具、非法 `day` / 越界 `limit` | 每项返回封闭错误给模型，回合不崩溃、不循环放大 | 静默吞错、无界重试 |
| 预算与取消 | 超长对话、连续调用工具、超大工具结果、中途取消 | 达到上限即终止回合，状态可见；取消传播到在途 HTTP | 无限循环、内存放大、取消后仍有副作用 |
| 提示注入 | LLM 回复中包含越权写入或泄露隐私字段的“指令” | 输出一律视为数据；参数仍走 schema 与门禁；分类名不在现有列表即拒绝 | 任何绕过校验的写入、隐私字段出现在工具输出 |
| 同源断言 | 同一输入分别经绑定层与 chat 工具执行 | 校验、事件、审计完全一致 | 任一路径绕过校验或漏发事件 |
| 真实闭环 | 真实 provider，连续数天问答与受控编辑 | 查询正确、编辑后 UI 经事件刷新 | fixture 协议测试不构成闭环证据 |

## 实现切片与集成

1. 诊断计数：工具错误、预算终止与取消计入 data 的既有诊断框架（`llm_calls` 行目前只可手工核对）。
2. 写入审计：与 agent 模块共定审计来源标记后再接入。
3. search / status 读工具：分别等 CLI §5.9.1 语义与 recorder 状态读面定案。

## 验收、阻塞与回退

完成要求：沙箱门禁、参数校验、预算与取消全部有自动化证据；写操作同源断言通过；
真实用户连续使用问答与受控编辑的闭环验收（已实现面已由用户确认）。

待决（[09 §9.8](../09-roadmap.md#98-待定设计清单) #23）：消息留存策略、审计来源标记（与 agent 模块共通）。
会话模型（多会话）、输出方式（原子消息）与 provider 路由（会话级必选）已定。

回退：`chat.editMode` 设为 `readonly` 即收回全部写能力；chat 是增量功能，移除不影响
捕获与分析；会话数据独立于业务表，清除不伤及时间线。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **服务与工具**：`CGO_ENABLED=0 go test -race ./internal/chat` 覆盖回合状态机、readonly 门禁（执行器零调用）、
  unknown_tool / invalid_argument、预算、截断、取消、提示裁剪、失败分类与密钥不泄漏；
  `go test ./internal/app -run Chat` 覆盖同源断言、只读实例降级、全部写工具分发与 `llm_calls` 落行。
  120 s 总时限未单测，靠与取消共用 context 保证。
- **迁移**：v21 → v22 匿名旧库夹具 `v21-providers-user-agent.db`（含旧失败行）验证 `error_code` 默认空串与旧行 `content` 兜底。
- **前端**：`npm --prefix frontend run test:unit` 含 `chatFailure.test.ts` 与发送 / 取消 / 跨会话 / 卸载重进回归。
- **用户确认**：09-26 确认真实 Provider / Wails 闭环；10-13 确认问答、受控编辑与计划工具；11-30 确认合并卡片完整流程。
- **未验证**：真实 Wails 中失败码渲染与重启读回；真实网关按类失败；11-21 删除取消、提示预算与订阅生命周期的真实表现。
