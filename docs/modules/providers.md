# providers — AI 接入

## 用户结果与范围

用户可为一个 Provider 配置名称、协议、地址、**多个模型**与密钥，编排有序回退链
（条目为「供应商 + 模型」对，主 + 多备用），获取模型列表，逐模型测试连接，重启后仍能
判断密钥是否已配置。负责 U7、F-S1–4；支持 openai（Chat Completions）、openai_responses、
anthropic 三种 API Key 协议，另有 `chatgpt` 订阅 OAuth Responses 变体。
本模块交付可供 timeline / daily / chat 消费的客户端，不拥有分批、卡片、摘要内容或批次状态。

公共依据：[05 Provider 绑定](../05-interface-contract.md#provider)、
[05 服务契约](../05-interface-contract.md#564-ai--analysis)、
[07 密钥](../07-privacy-security.md#73-密钥)、[04 重试](../04-data-flow.md#433-重试与回退)、
[decisions/providers-fallback-chain](../decisions/providers-fallback-chain.md)、
[decisions/providers-multi-model](../decisions/providers-multi-model.md)、
[decisions/providers-secrets-keychain](../decisions/providers-secrets-keychain.md)。

## 当前状态与证据

2026-12-01 Linux 密钥存储依赖排查：本机 Ubuntu 24.04 的 Secret Service 可访问，默认
`login` 集合存在且未锁定，但缺少 `secret-tool`。当前适配器在启动时查找该命令，缺失时
返回 `SecretUnsupported`，Provider 绑定统一显示密钥保存失败。已补充
[运行时依赖与排查说明](../../scripts/README.md#linux-secret-storage-runtime-dependencies)，
包含 `libsecret-tools` 安装命令和安装后完全重启要求。安装尝试因 sudo 需要本机密码未完成，
真实密钥写入 / 读取 / 删除尚未验证；本次仅更新文档，不改变适配器行为。

2026-11-23 Gemini 媒体请求按块编码，保留固定 Content-Length、独立请求体重放和原有重定向限制。匿名 8 MiB 视频在 macOS arm64 上各启动三个独立基准进程，每进程运行 20 次，请求体全部读入丢弃传输层。每次累计分配的三轮中位数由 34.1 降至 8.0 MiB（约 76%），基准进程的物理内存峰值中位数由 117.3 降至 40.3 MiB。结果限于请求构造与发送夹具。混合文本和图片、JSON 转义、Base64 补位、逐字节读取、中途重放及现有协议与取消测试可由 `go test -race ./internal/ai/...` 复核。线上 Provider 未发送请求。回退可独立撤销此改动。

2026-11-21 密钥状态读取（基于 `eb6b913` 的 `test` 工作树，macOS arm64）：Provider 列表在 macOS 只查询钥匙串条目是否存在。内存短时保留布尔状态，添加或删除后重新读；实际调用继续读取系统钥匙串。匿名命令夹具验证列表所用查询不带取密钥参数、重复读取复用状态以及修改后失效。`go test -race -count=1 ./internal/platform/secrets ./internal/app -run 'Test(KeychainPresence|Provider)'` 通过。真实登录钥匙串和授权对话框本轮未操作。回退为撤销提交。

2026-11-21 跨批次回退（基于 `e101882` 的 `test` 工作树，macOS arm64）：时间线分析重建客户端时复用当前有序链的游标和失败计数。配置列表变更时保留仍存在的复合 ID，旧请求继续使用原列表。共享状态仅含标识与计数，凭据按批次读取。匿名回环服务的两批请求修正前共探测故障主服务两次，修正后仅一次，备用服务仍成功两次。`go test -race -count=1 ./internal/ai ./internal/app -run 'Test(Chain|AnalysisChain|ProviderRouting)'` 通过。真实 Provider 恢复时长和配额未测。回退为撤销提交。

2026-10-20 订阅直达授权（基于 `93de0f3` 的 `test` 工作树）：新增服务点击
「ChatGPT 订阅」即发起授权，不再展示授权前的“继续”按钮；删除“管理用量”链接及九语言
对应闲置文案。失败保留显式重新授权，返回仍取消本次授权；编辑已有订阅只读取状态，不
自动重新授权。设置与首次引导共用，套餐首次使用确认、模型选择和保存不变。

2026-10-20 订阅对话解析修正（基于 `a1f894d` 的 `test` 工作树）：真实匿名请求复现
HTTP 200、Content-Type 缺失、正文在流事件中而 completed.response.output 为空；旧版因此
返回 invalid_output。现兼容缺头的有效事件流，收集有索引的正文并在成功终态补齐缺省
output；仍保留 Schema、拒绝、截断、额度与完成状态校验。已有授权的匿名文本请求已通过，
不据此提升 OAuth / 真实 Wails / 图像分析 / 长期调用验收。

2026-10-20 两选项首屏修正（基于 `fa3bd82` 的 `test` 工作树）：新增服务不再默认展开
订阅表单，初始选择区只显示「ChatGPT 订阅」「配置API Key」。选定后进入对应表单，返回
恢复二选一并卸载当前表单；编辑已有服务直接进入其原有配置。设置和首次引导共用此行为。


2026-10-20 ChatGPT 订阅增量（基于 `4e71575` 的 `test` 工作树）：
新增官方 OSS 动态注册、PKCE / state / nonce / JWKS 身份验证、系统凭据 bundle 与串行
refresh rotation、撤销 / 重授权；订阅固定官方地址，不能通过 API Key CRUD 创建或改写。
图文 / Schema 映射复用 Responses，单独接入 SSE 完成终态、模型目录形状与订阅错误；
此路径省略不支持的输出预算字段，额度耗尽后持久暂停并由用户显式恢复。
AI 服务和首次引导共用「ChatGPT 订阅 / 配置API Key」选择，首次套餐说明只确认一次，
提供套餐用量说明与远端撤销未确认提示；九语言同步（独立管理用量链接已于本日后续移除）。
[设计与边界](../decisions/providers-chatgpt-subscription.md)、[公共契约](../05-interface-contract.md#provider)。
验证记录见下方；真实账号授权与使用闭环于 2026-11-30 用户确认已验收（无逐项记录），
长期调用尚未验收，不扩张 10-13 历史确认范围。


2026-10-13：AI 服务设置页接入从 MCP / CLI 迁来的「允许对话修改」开关；
仍由 chat 的 `chat.editMode` 控制，独立于外部工具权限，不改变 Provider 调用与密钥行为。
设置入口迁移的验证见 [preferences 验证记录](preferences.md#验证记录)。

2026-10-13 审查补充：协议、重试和用量元数据已实现，但生产录制缺空闲样本，
不能用 `DetectIdle` 单测证明真实调用量下降（AUD-01）。模型测试成功不等于时间线识别质量或
账单受控；后续固定匿名场景比较调用次数、已知 token 用量与遗漏 / 分类错误（AUD-08），
不从未知用量补算费用，不保存真实请求 / 响应作为评测数据。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

2026-10-09 token 终止处理：Responses 的 `incomplete_details.reason=max_output_tokens`、
Chat 的 `finish_reason=length`、Anthropic 的 `max_tokens` / `model_context_window_exceeded`
带类型化 `ai.ErrTokenLimit` 原因，外部分类仍为 `invalid_output`，固定说明不包含正文。
同一 Provider 不原样重试，既有回退链继续适用；其它错误保持原有策略。
卡片 0 额度在 OpenAI 两协议省略，Anthropic 保留必填 8192，其它 0 额度仍为 4096。
依据、验收与边界见 [输出预算决策](../decisions/timeline-output-budget.md) 和下方记录。

2026-10-09 Responses / Anthropic 协议检查（基于 `e28953e` 的 test 工作树，macOS arm64）：
请求映射核对官方文档与锁定 SDK：Responses 使用 `input_text` / `input_image`、
`max_output_tokens`、`text.format`；Anthropic 使用 base64 图片块、`max_tokens`、
`output_config.format`，现有地址规范化、原始 Schema 校验和环境凭据隔离保持适用。
未发现需改写的请求字段。新增匿名 TLS 夹具先于实现复现两类缺陷：显式截断 / 未完成状态
仍被非空文字（含符合 Schema 的 JSON）判为成功；Anthropic 未报告 token 用量被记为 0。
响应解析修复，并同步 Chat Completions 的同类缺口：检查完成 / 拒绝状态，空白正文与
无效生成返回 `invalid_output`；错误旁只保留已知用量，正文、JSON 与响应模型为空，
请求模型另有审计字段，避免扩张无效响应中的任意字符串落库范围。
兼容省略状态字段的服务，但不据此证明生成完整；用量未知为 nil，显式 0 继续保留。
这是一次显式行为决定：试用的成功条件由“非空文字”收紧为“通过协议状态检查的非空文字”；
错误仍走有界重试 / 回退（后续明确 token 终止不原样重试），客户端内部不续写、不重发，
`TryProvider` 仍为单次调用。
依据（2026-10-09 核验）：[OpenAI Responses 结构化输出与未完成响应](https://developers.openai.com/api/docs/guides/structured-outputs?api-mode=responses)、
[Anthropic stop reasons](https://platform.claude.com/docs/en/build-with-claude/handling-stop-reasons)、
[Anthropic Schema 限制](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)。
Chat Completions 完成 / 拒绝字段依据同日核验的[官方 API](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)。
验证见下方记录；真实 Provider / Wails 闭环未运行。回退：撤销本次提交，无数据迁移。

2026-10-09 Chat Completions 协议修复（基于 `9e1114e` 的 test 工作树，macOS arm64）：
匿名 HTTP / TLS 夹具先于实现复现：正数输出上限发送旧 `max_tokens` 被拒绝为 400；
完整请求地址带末尾斜杠保存后漏去路径，生成 / 获取模型重复追加路径并返回 404。
Chat Completions 改为 `max_completion_tokens`，0 时省略；该上限包含推理 tokens，
模型别名也使用相同字段。OpenAI 两协议与模型列表共用发送前地址规范化，保留版本、
网关前缀与路径转义，兼容旧记录而不改数据库；保存前先去末尾斜杠再去请求路径。
依据：[官方 Chat Completions 参数](https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create)
（2026-10-09 核验）：`max_tokens` 已弃用且不兼容 o 系列。
边界：不自动补 `/v1`（官方服务填 `https://api.openai.com/v1`，兼容端按其文档）；
兼容端若拒绝 `max_completion_tokens`，返回 `invalid_request`，不额外重发或取消上限；
第三方服务对新参数的接受 / 执行情况未核验。
试用不带 Schema，自动分析仍要求原生 `json_schema`，不降级为无约束文本；图文输入映射
符合官方请求形状，但具体模型的视觉 / Schema 能力与真实失败原因须另行验证。
本次用户尚未提供服务商、模型或错误码，夹具不能证明已解决其真实服务故障。
验证与限制见下方记录；回退：撤销本次提交，无数据迁移。

2026-10-05 配置模型 combobox 修复（基于 `a9dc930` 的 test 工作树，macOS arm64）：
单个服务的模型栏可手填或下拉选择；「获取模型」只更新候选，不自动将所有返回模型写入草稿。
修复原先全表单监听导致获取后候选立即清空，以及聚焦清空显示值、延迟 blur 导致立即保存旧值的问题。
模型选择 / 增删、服务名称与图片数编辑保留候选；协议 / 地址 / 密钥 / User-Agent 变化清空候选，
丢弃旧请求及卸载后的迟到结果。支持输入筛选、方向键 / Enter 选择、Escape 收起；九语言提示同步。
沿用 `ListProviderModels` 的草稿 / 已存密钥分支，地址或协议修改后不能把已存密钥发往新目的地。
夹具先于实现复现自动添加、空候选、聚焦清空与保存旧值；另覆盖空 / 失败列表可手填、来源失效、
重复请求闸门及迟到失败不覆盖新列表。真实 SFC 使用匿名 Vue host renderer / Wails 绑定夹具。
验证结果与限制在下方本次验证记录中单列；不变更后端 DTO、数据库、钥匙串或历史门禁验收。
回退：撤销本次提交即可，无数据迁移。

2026-10-03 Anthropic 请求修复（基于 `a53934f` 的 test 未提交工作树，macOS arm64）：
匿名 HTTP / TLS 夹具先于实现复现：`/v1` 与粘贴的 Messages 地址被重复追加版本路径；
转录使用的 `minimum: 0` 原样发出后被夹具拒绝；SDK 附带环境中的无关 Authorization；
结构化参数拒绝被误分类为 `invalid_request`。
Messages 和模型列表共用地址规范化，兼容无版本 / `/v1` / 完整请求地址，保留网关前缀，
不改已有 Provider 记录。Anthropic 的 wire Schema 只将不支持的数值 / 长度 / 数组约束移到
description，本地仍校验原始 Schema，负帧索引继续拒绝；关闭 SDK 环境 / profile 默认配置。
结构化参数拒绝按 `unsupported_feature` 返回，不泄漏错误正文、不改用无约束请求。
依据：[Anthropic 结构化输出与 Schema 限制](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
（2026-10-03 核验）及锁定的 `anthropic-sdk-go v1.71.0` 源码。
验证：定向 `CGO_ENABLED=0 go test ./internal/ai/... ./internal/app -run 'TestGenerateAccepts|TestGenerateIgnores|TestGenerateAdapts|TestGenerateClassifiesStructured|TestListModelsAnthropicAccepts|TestAnthropicSavedPasted|TestOutputSchemaPreserves' -count=1`
通过，覆盖地址、原始 Schema 校验、密钥隔离、错误脱敏与单次请求。
`./scripts/gate.sh` 通过：Go 内部测试（含实际 `transcribeOutput` 生产 Schema 夹具与既有
图文契约）/ vet / `CGO_ENABLED=0` 构建、三平台核心交叉构建、前端 249 项单测 / typecheck /
build、文档 58 篇 0 问题；Windows 安装器 9 项中 4 项通过、5 项因需 Windows 主机跳过，
不记为通过。`gofmt -l .` 无输出，`git diff --check` 通过。Wails 引导构建有既有
macOS deployment target / UserNotifications 可用性告警，构建成功，不等同原生回归通过。
限制：匿名服务器不证明真实 Anthropic / 中转服务可用，真实 Wails 与真实 Provider 回归未运行，
不提升历史 G-loop / G-native 验收范围。回退：撤销本次提交，无迁移、无用户数据变更。

2026-10-03 每 Provider User-Agent 覆盖（test 未提交工作树，macOS arm64）：每个 AI 服务可配
`User-Agent`，留空保持现状（openai 用 Go 默认，anthropic 用 SDK 默认）。`providers.user_agent`
（迁移 v21）与三个 DTO 的 `userAgent`；`internal/app` 校验（trim、≤512、仅可打印 ASCII、拒绝
CR/LF）；`internal/ai/factory` 以自定义 RoundTripper 覆盖三协议生成路径——Anthropic SDK 自带默认
UA，只能从更外层覆盖；`ai.ListModels` 同步携带。前端表单加「User-Agent」行（文本框 + 预设下拉：
Claude Code / Google Chrome），九语言同步。
夹具先于实现：v20→v21 迁移（新匿名夹具 `v20-plan-blocks.db`）、UA 往返与五类非法值、三协议
请求头 UA（含覆盖 SDK 默认）、`ListModels` UA、前端 store 往返与预设合法性。
验证：`./scripts/gate.sh` 通过（前端 227 项、`check-docs` 58 篇 0 问题；Windows 安装器夹具 5 项
因需 Windows 主机跳过）；`gofmt -l .` 无输出。浏览器实测预设填入、非法值拦截、保存成功，
浅 / 深色正常。未运行：真实网关按 UA 放行的端到端、Wails 窗口内交互与重启读回。
回退：撤销即可，新增列默认空串，无数据回滚。

2026-10-03 报告 Token 用量显示开关（test 分支未提交工作树，macOS arm64）：设置「AI 服务」分区新增
`llm.showTokenUsage`（默认关），决定日报 / 周报末尾的 Token 用量卡片是否渲染。默认值与规范化由
`internal/settings` 承担，DTO 走 `LLMSettingsDTO.showTokenUsage`；前端新增
`stores/tokenUsageVisibility.ts`（读 `GetSettings`、订阅 `settings:changed`、写经 `UpdateSettings`），
日报 / 周报只按它 `v-if`——关闭只影响渲染，卡片自身的读取、失败态与 `GetTokenUsage` 不变。
夹具先于实现：Go 键默认关 / 写入读回 / 空 patch 不改写、`SettingsDTO` JSON 含 `llm.showTokenUsage`；
前端 store 五项——默认关、读回 true、读失败保持隐藏、写回采用规范化值、写失败不翻转。
验证：`./scripts/gate.sh` 通过（Go 内部测试 / `go vet` / `CGO_ENABLED=0` 构建、三平台核心交叉构建、
前端 `test:unit` 223 项通过、typecheck、build、`check-docs` 58 篇 0 问题；Windows 安装器夹具 9 项
中 5 项因需 Windows 主机跳过，未记为通过），`gofmt -l` 无输出。匿名浏览器预览（vite 夹具 + Chrome
headless 1280×900）：夹具为开时日报卡片 1 个、设置行与说明文案正确；开关切到关后日报卡片 0 个，
返回设置仍为关，再切到开后周报卡片 1 个，pageerror 为 0。未运行：真实 Wails 窗口内的切换与重启读回。
键为新增项，旧库缺该行按默认关读取。回退：撤销本次提交即可，无数据迁移。

2026-09-27 默认输入增量（基于 `c1a054f` 工作树，Windows amd64）：进入模型测试与试用页时，预填随包内置的 Daygo 软件图标 PNG 和当前界面的本地化描述提示词（简体中文为「请描述这张图片的内容」）。图标以打包内联 data URL 同时用于预览和请求字节，无需联网加载；用户可移除或替换图片、编辑文字。仅点击发送才调用模型，重新进入页面恢复默认值；切换语言不覆盖正在编辑的文字。
验证：`npm --prefix frontend run test:unit` 186/186；`npm --prefix frontend run build`（含 vue-tsc）通过；检查构建产物内联图片与源 PNG 字节完全一致。新增匿名夹具先于实现覆盖 PNG 格式 / 大小 / 像素及九语言默认提示词。真实桌面发送未运行；回退仅需恢复页面默认值，不涉及数据迁移。


2026-09-27 测试与试用合并（`6c080c0` + `54b3044` 待提交合并工作树，Windows amd64）：
根据用户反馈，旧探针要求固定图像识别与严格 JSON，而试用只要求非空文字，两者判定不同。
产品设置入口统一为「模型测试与试用」，逐模型跳转携带 providerId / model，所有发送走 `TryProvider`。
移除表单草稿探针；先保存配置再从模型列表测试，不自动保存或自动发请求。
实际回复即本次测试结果，明确成功状态；输入或模型变化清空旧结果。九语言同步。
旧 Go 探针绑定保留兼容，没有产品页面入口；不把收到回复提升为图片理解 / 结构化能力认证。
09-27 用户确认现有试用能正常返回，未提供模型、协议或逐项记录；合并后桌面闭环于 10-13 用户确认已验收，同样未附逐项记录。
验收夹具先于实现添加：设置页面不得调用旧探针，模型入口保留选择参数。
`npm --prefix frontend run test:unit`：185/185；`npm --prefix frontend run typecheck`：通过。
`npm --prefix frontend run build`：通过；本次路径 `git diff --check`：通过。
文档检查在匿名工作树快照运行（仅将不可读的 CLAUDE.md 链接物化为 AGENTS.md），55 个 Markdown、0 问题；原文件未改。
本次仅前端与文档变更，Go 行为未改。回退可单独恢复本次入口、文案和结果清除逻辑，不涉及数据迁移。


2026-09-26 新增「模型试用」页面（在当日历史用户验收之后；真实闭环于 10-13 用户确认已验收）：
设置页及各模型行可进入独立页面，选择已保存模型，上传 / 拖入 / 粘贴一张 PNG/JPEG 并预览，
编辑文字后显式发送；支持纯文字或单张图片。`TryProvider` 复用三协议客户端与系统密钥，
单次、无回退、无历史、非流式返回实际文本；展示模型 / 耗时和本地化失败，支持复制回复。
上限为 5 MiB / 2000 万像素 / 16000 字符 / 2048 输出 tokens / 30 秒。
内容只在内存中保留，卸载清空并忽略迟到结果；仅 `llm_calls` attempt 元数据落库，因此要求持锁读写实例。
回复以转义纯文本呈现；后续统一测试入口的行为以上述 09-27 记录为准。
契约和 DTO 见 [05 Provider](../05-interface-contract.md#provider)。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：部分实现。Go 侧已落地：三协议客户端、重试 / 回退链（`ai.Chain`，循环降级）、
迁移 v4 的 `providers` 表与 `ProviderRepo`、Secrets 端口（macOS 经
`security` CLI、Windows 经 Credential Manager、Linux 经 Secret Service / `secret-tool`，以及 fake）、
Provider CRUD / 路由链 / 密钥绑定（主要在 `internal/app/providers.go`），以及
`providers_models.go` 的模型列表与 `provider_playground.go` 的模型测试与试用（`TryProvider`）。
旧连接探针 `TestProvider` / `TestProviderConnection`（含 `ai.TestConnection`）与无调用方的
`SetProviderSecret` 于 2026-10-02 移除。单供应商多模型已落地（v17：`providers.model` → `models` JSON 数组，
上限 20）：路由链条目改为「供应商 + 模型」对，`ai.Chain` 按 `providerID + "\x1f" + model`
复合键独立计数，钥匙串与 `llm_calls.provider_id` 仍用裸供应商 ID
（decisions/providers-multi-model）。设置层 `providers.routing` 为有序对链，兼容旧的裸 id
数组与 `{primary,secondary}` 形状（读取时折叠）。
前端 store 已以 Go 绑定为权威来源，写后重拉；表单支持多模型增删与逐模型测试，回退链编辑器
以单一有序列表编排「供应商 + 模型」对；旧 localStorage 记录只在后端列表为空时做一次性
无密钥迁移（单模型折为一元列表），成功后删除。`hasSecret` 仅由后端检查钥匙串后返回。
模型列表查询与每 Provider 图片上限（v11，per-provider、与模型无关）也已接入。获取模型后
展开一个可搜索的下拉列表，可连续勾选或取消勾选，候选仅在来源变化时失效。已选模型在
下拉框上方显示为标签，点击小叉移除并同步取消勾选。未获取到候选时可手填并添加标签；有候选时收起空手填区和提示。最多 20 个，保存时才写入。设置与首次引导共用该表单。每 Provider 的
User-Agent 覆盖已落地（v21 `providers.user_agent`，空串 = Go/SDK 默认；`internal/ai/factory`
经 RoundTripper 对三协议统一注入，`ai.ListModels` 同步携带）。真实网络集成、完整 Wails 重启
闭环与升级身份验证经用户确认已验收。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| data: db-core；preferences: settings-access | 匿名配置、路由和 repository fixture | Provider 表与路由落库，迁移 / 事务测试 |
| Secrets 端口；delivery 身份证据 | 内存 fake 验证写入 / 删除 / 缺失 / 失败 | 原生钥匙串及同签名重启 / 升级验证 |
| ui-bridge 与用户配置的服务 | DTO、HTTP 测试服务器、错误 / 重试夹具 | G-host、生成绑定；实际网络调用前用户明确配置目的地 |

输出 provider-client，包含文本 / 内存图片输入、JSON Schema 结构化输出、三种原生协议适配
（openai / openai_responses / anthropic，经 `internal/ai` factory 统一构造）、路由、取消、
重试与回退装饰器。图片仅接受
JPEG / PNG / WebP，最多 5 张、单张 5 MiB、原始总量 20 MiB；调用记录只存 attempt 元数据，
不存 endpoint、正文、图片、密钥或费用。
协议客户端归 internal/ai；上层任务通过消费者接口调用，不导入另一服务的内部实现。
providers repository 在 internal/storage；Secrets.Get 只供 Go 客户端取密钥，
任何绑定均不返回密钥。settings-access 由 preferences 维护，本模块拥有 providers.routing
的字段规则和设置交互；回退链跨回合
行为由消费方（chat / 分析流水线）集成验证。模型输出语言已无独立设置：卡片 / 摘要与
chat 回复跟随 `appearance.language`（`llm.outputLanguage` 于 2026-10-03 移除）。

分析分组按回退链中最小图片上限限制请求规模。识别增强（`ai.GenerateRecognition` 与
`llm.recognitionEnhancementEnabled`）于 2026-10-02 移除：设置页开关可保存，但转录阶段从未调用
该函数，开关无实际效果（此前本节「已接入」的描述与代码不符）。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 配置往返 | 匿名配置、链重复 / 不存在、空密钥与显式删除 | 规范化后落库，空密钥保持不变，删除只能显式触发 | 重启丢配置、错误路由、误清密钥失败 |
| 密钥边界 | 测试专用临时密钥写入 / 删除，重启并检查 hasSecret | 值只在钥匙串 / Go 客户端；UI 仅布尔值 | DTO、日志、错误、localStorage 出现密钥立即阻塞 |
| 协议 / 重试 | 匿名 HTTP 服务器返回成功、限流、超时、错误体；取消任务 | 请求符合各协议，错误脱敏，重试有界并传播取消 | 重试失控、请求目的地错误、后台任务无法结束失败 |
| 真实连接 | 用户指定 Provider 与模型，在模型测试与试用页显式运行 TryProvider | 一次实际测试调用，结果及耗时可见，不回显 payload | fake 成功不可替代此项；网络失败不谎报可用 |
| 身份 | 与 delivery 运行重启 / 同签名升级矩阵 | 密钥归属与读取稳定，授权行为符合记录 | 仅编译成功不解除 G-native |

## 实现切片与集成

1. 以固定配置、文本 / 匿名图片、schema、响应和错误夹具定义协议 / 路由 / 密钥行为；
   补 Secrets fake 契约。
2. 实现三种协议客户端、结构化输出、本地校验、装饰器、连接探针与取消，TLS HTTP fixture
   证明请求及错误路径；输出解析所需样本使用人工匿名夹具交给 timeline，避免两套重试规则。
3. 接入 Provider repository、settings-access 和真实 Secrets，完成同签名身份实验；
   提供 provider-client 给 timeline / daily，不等这两个模块完成。
4. 接完整 Provider 绑定、事件与 store；按功能迁移无密钥旧配置，确认持久化再切换数据源。
   旧内存密钥不批量写盘，用户通过显式保存完成钥匙串接入。
5. 验证真实连接与设置重启闭环，补空态、失败态、加载态和九种语言。

## 验收、阻塞与回退

完成要求：配置 / 路由 / 密钥全链路真实可用、三种协议夹具通过、真实配置服务连接通过、
无密钥泄漏；未配置时不发请求，连接测试经绑定真实发起且结果如实展示（建议性，不阻塞
保存）。fake 不证明外部服务或
系统钥匙串可用。
Secrets / 身份阻塞只限制真实密钥功能；HTTP fixture 与消费者开发可继续。

待决：钥匙串方式由 providers 工程在原生实现前决定；重试用户体验由 timeline 产品负责、
providers 协作，在策略 / UI 接入前统一，见 09 §9.8。
回退：禁用未验证调用路径、恢复原 store 接入，保留旧无密钥记录与新库；
不把密钥退回 localStorage，不在回退时删除用户已有钥匙串条目。

Gemini 原生接口使用 API Key，支持获取生成模型以及文本、图片和结构化请求。时间线对 Gemini
条目默认发送符合覆盖与大小条件的原始 MP4，其他条目仍使用截图。详情见
[Gemini 原始视频分段决策](../decisions/providers-gemini-video.md)。配置沿用模型多选，试用页面仍可发文本和图片。

## 验证记录

- **2026-11-30（用户确认验收；对话时 `test` 位于 `2e2438a`，用户未说明所测构建）**：
  用户确认 ChatGPT 订阅 OAuth 真实账号授权与使用闭环（10-20）、模型候选下拉多选的真实桌面操作（11-07）
  满足需求，记为**用户确认已验收，未附逐项运行记录**。未附账号类型、系统版本或长期调用观察；
  下方各条自动化记录及其限制保持原样。

- **2026-11-21（请求编码与响应验证，基于 `41e14ca` 的 `test` 工作树，macOS arm64）**：
  OpenAI 订阅请求一次序列化便带上流式与不存储标记；OpenAI / Anthropic 对内部不可变媒体直接做 Base64 编码。
  已校验的 JSON 供分析直接解码，纯文本 Provider 仍走校验；32 项有界缓存按 Schema 内容复用编译结果。
  匿名夹具覆盖相同 Schema 复用、同名异构 Schema 的隔离、文本回退与原请求标记，
  `CGO_ENABLED=0 go test -race -count=1 ./internal/ai/... ./internal/analysis` 通过。
  未测真实 Provider 或堆峰值。回退为撤销提交。

- **2026-11-21（默认图片上限下的原始视频路由，基于 `4fe8e38` 的 `test` 工作树，macOS arm64）**：
  `CGO_ENABLED=0 go test ./internal/analysis ./internal/ai/... ./internal/platform/mediafile` 通过。
  匿名 60 帧夹具修正前不读取视频，只发三组截图。修正后完整视频成功时只发一次视频请求；
  分段覆盖不符或 Gemini 拒绝视频时，回退覆盖首尾的 15 张截图、分三组发送。
  未向真实 Provider 发送请求。回退为撤销本次提交，无录制或数据库迁移。

- **2026-11-07（Gemini 原生协议与原始视频分段，基于 `c9102c7` 的 `test` 工作树，macOS arm64）**：
  匿名 HTTP 夹具确认模型列表只保留 `generateContent` 候选，生成请求通过头部携带匿名密钥，
  发送内联 `video/mp4` 和 JSON Schema。转录夹具确认视频与图片回退分别使用对应帧索引，
  映射到真实采集时间。文件夹具覆盖样本数不符、超限、碎片化和越界路径。
  `go test -a ./internal/platform/darwin -run '^TestNativeReadAnalysisSegmentKeepsOriginalHEVC$' -count=1`
  通过：原生录制两帧，拒绝未收尾和有额外样本的读取，收尾后读回与原始 HEVC 字节一致。
  `./scripts/gate.sh` 退出 0，Go / vet / 三平台核心交叉构建、前端 299 项单测 / 类型检查 / 构建、
  文档检查通过；Windows 安装器 6 项通过、10 项因缺 Windows 主机跳过。gofmt 仅列出
  12 个既有本地临时 Go 文件，跟踪文件格式检查无输出。
  未使用真实用户画面、Gemini 账户或 Windows 主机，真实模型解码与 Wails 闭环待验证。
  回退先从路由和设置中移除 Gemini 服务，再撤销提交，无需迁移录制。

- **2026-11-07（已选模型标签；基于 `2de00f7` 的 `test` 工作树，macOS arm64）**：
  匿名 Vue host renderer 夹具使用一个已保存模型和两个候选。预期标签出现在下拉框之前，
  点小叉后标签消失、对应选项取消勾选，提交只包含余下模型。手填可通过「添加模型」生成
  标签，也可随表单保存。有候选时隐藏空手填区和提示，空或失败列表仍可手填；保留 20 个模型上限和空列表校验。旧实现运行修改后的夹具失败，
  新实现 `npm --prefix frontend run test:unit` 299/299 通过。
  `./scripts/gate.sh` 退出 0，Go、三平台核心交叉构建、前端与文档检查通过；Windows 安装器夹具
  通过 6 项，缺 Windows 主机跳过 10 项。gofmt 只列出 12 个既有忽略目录下的临时文件。
  本次未在真实桌面窗口操作。回退可撤销本次提交，无需数据迁移。

- **2026-11-07（模型下拉多选；基于 `8f96626` 的 `test` 工作树，macOS arm64）**：
  匿名 Vue host renderer 与 Wails 绑定夹具使用已有自定义模型的服务和匿名候选。
  将逐行单选预期调整为同一列表连续勾选两项、取消一项，保存时保留自定义模型和仍勾选的项。
  另覆盖搜索保留选中项、20 个模型上限、获取失败时手填、候选来源变化与迟到结果。
  旧实现运行新夹具失败，修改后 `npm --prefix frontend run test:unit` 299/299 通过。
  `./scripts/gate.sh` 退出 0，Go 测试 / vet / 三平台核心交叉构建、前端类型检查与构建、
  文档检查通过；Windows 安装器夹具通过 6 项、因缺 Windows 主机跳过 10 项。
  gofmt 只列出 12 个既有忽略目录下的临时 Go 文件，跟踪的 Go 文件格式检查无输出。
  本次未操作真实桌面窗口或请求真实 Provider。回退可撤销本次提交，无需数据迁移。

- **2026-10-20（订阅直达授权；基于 `93de0f3` 的 `test` 工作树，macOS arm64）**：
  输入 / 期望：新服务首屏仍只有两个选择，点击订阅一次调用 BeginChatGPTLogin，授权前
  无“继续”和“管理用量”入口；返回取消在途 / 迟到授权、不启动迟到轮询；失败可显式重试；
  编辑已有订阅只加载状态。先更新真实 SFC 夹具，旧实现四项失败，再改挂载行为与入口。
  对原分支切换夹具的“存在继续按钮”预期作显式产品调整，改为授权恰好开始一次；保留
  API Key 分支与首屏二选一断言。九语言同时删除 continue / manage 两个闲置 key。
  `npm --prefix frontend run test:unit` 296/296 通过。完整 `./scripts/gate.sh` 退出 0：
  Go / vet / 三平台核心交叉构建、前端 296 项单测 / typecheck / build、文档 75 篇 0 问题
  通过；Windows 安装器 16 项中 6 项通过、10 项需 Windows 主机而跳过。gofmt 仍列出既有
  7 个忽略目录的临时 Go 文件，本轮无 Go 变更；`git diff --check` 通过。
  匿名 Wails 状态夹具在浏览器核对设置和首次引导：点击订阅后直接显示模拟已连接，
  无二次授权按钮 / 用量链接，返回恢复二选一。截图已查看；不等同真实 Wails / 浏览器
  OAuth 弹出或真实账号验收。回退为撤销本次 UI 提交，无存储 / 凭据 / 绑定变化。

- **2026-10-20（订阅对话解析修正；基于 `a1f894d` 的 `test` 工作树，macOS arm64）**：
  输入为固定匿名问候、生产对话信封 Schema、已配置订阅的首模型 `gpt-6-luna`；只读配置与
  系统凭据，不刷新 token、不读历史消息、不写用户数据库、不发送截图。只记录事件类型、
  长度及状态，不保留 token 或回复正文。修复前返回 invalid_output；元数据显示 HTTP 200、
  Content-Type 缺失、completed output 0 项、text.done 正文 34 字节。修复后相同请求的
  正文与 JSON 校验通过。该证据仅证明已有授权下的一次匿名文本推理，不证明 OAuth 全流程。
  先固定三个失败夹具（缺头 text.done、item.done、仅 delta + 稀疏成功终态），再实现；
  增加索引排序、重复消除、失败后不返回局部文本、拒绝、错误 MIME、信封不合规与凭据回显
  防护。既有成功流夹具补全协议要求的 output_index / content_index，成功预期不变。
  新增 chat 服务经真实工厂 / 订阅客户端、匿名流传输与临时数据库的工具调用 → 结果 →
  最终回答夹具，断言两次请求、一次工具执行与四条消息；不触及真实用户数据。
  `CGO_ENABLED=0 go test ./internal/ai/openai ./internal/chat -count=1` 通过。
  `CGO_ENABLED=1 go test -race ./internal/ai/openai ./internal/chat -run 'TestSubscription|TestChatGPTSubscription' -count=1`
  通过。`./scripts/gate.sh` 退出 0：Go 内部测试 / vet / build、三平台核心交叉构建、
  前端 293 项单测 / typecheck / build、文档 75 篇 0 问题通过；Windows 安装器 16 项中
  6 项通过、10 项需 Windows 主机而跳过。交叉构建不表示目标平台执行。门禁格式检查列出
  8 个忽略目录中的 Go 文件：本轮临时诊断脚本随后已格式化，其余 7 个既有文件未改动；
  独立 `git ls-files -z '*.go' | xargs -0 gofmt -l` 无输出，本次新增 Go 文件亦已格式化。
  `git diff --check` 通过；真实 Wails 页面发送 / 应用重启与 Windows 真机未运行。
  回退为撤销本次解析提交，无迁移和凭据格式变更；回退后旧解析失败会重新出现。

- **2026-10-20（两选项首屏修正；基于 `fa3bd82` 的 `test` 工作树，macOS arm64）**：
  用户要求选择层只有「ChatGPT 订阅」「配置API Key」。先加真实 SFC 夹具，复现旧版
  首屏除两项外还挂载了订阅继续 / 管理 / 保存等操作；期望固定为恰好两个选择按钮、无
  表单或管理用量链接，再将初始模式改为未选择。夹具还覆盖两分支互斥、返回恢复选择、
  编辑已有 API Key 服务直接打开表单；不修改已有夹具期望。
  前端 `test:unit` 293/293、`typecheck`、`build` 通过。完整 `./scripts/gate.sh` 退出 0：
  Go / vet / 三平台核心交叉构建通过，文档 75 篇 0 问题；Windows 安装器 16 项中 6 项通过、
  10 项需 Windows 主机而跳过。仍列出前次记录的 7 个忽略 `.tmp` Go 格式文件，未改动它们；
  本轮无 Go 源码变更。
  Chrome 匿名 Wails 状态夹具在设置与首次引导中分别核对选择区按钮文字和数量、进入
  API Key / 订阅表单并返回；两入口均恰好两个选择，Runtime exception 0、无横向溢出，
  截图已查看。九语言复用已有翻译，未新增文案、绑定、凭据行为或数据库迁移。
  真实 Wails 交互未运行，不提升 OAuth 真实账号或长期门禁。回退为撤销本次 UI 提交。


- **2026-10-20（ChatGPT 订阅；基于 `4e71575` 的 `test` 工作树，macOS arm64）**：
  - 输入 / 期望：匿名 OAuth 回调、RSA 签名 ID token、替换 refresh token、系统凭据夹具与
    SSE 响应；预期只有 state / PKCE / nonce / issuer / audience / 签名 / 有效期 / 授权范围
    均通过后可用，未完成流不输出内容，额度耗尽不原样重试，令牌不跨绑定或落库。
    新增夹具先于相应实现；没有修改已有夹具的期望来放行失败。
  - 实际：`CGO_ENABLED=0 go test ./internal/ai/... ./internal/app ./internal/chat ./internal/platform/secrets`
    通过；`CGO_ENABLED=0 go test ./internal/analysis -run TestSubscriptionProductionSchemas -count=1`
    通过，真实生产转录 / 卡片 Schema 经订阅客户端与匿名传输夹具往返，图片为内存生成的
    单像素 PNG；字段顺序按 JSON 语义核对。新绑定覆盖首次说明确认、模型目录约束、首服务
    路由、API Key 越界拒绝与断开后删除；不使用真实账号 / 数据库 / 截图。
  - `CGO_ENABLED=1 go test -race ./internal/ai/chatgpt ./internal/ai/openai ./internal/app -run 'TestAuthorization|TestRefresh|TestSubscription|TestIDToken|TestChatGPT|TestDisconnect' -count=1`
    通过；8 个并发取 token 请求仅刷新一次，Manager 重建可读回并刷新，暂停跨 Manager
    重建保留；远端撤销超时后使用独立有界上下文清除本地 token。无实际 HTTP 响应的本地
    暂停不伪造 HTTP 429。app race 链接有 macOS `LC_DYSYMTAB` 告警，测试通过。
  - `DAYGO_KEYCHAIN_TEST=1 CGO_ENABLED=0 go test ./internal/platform/secrets -run '^TestBundleKeychainRoundTrip$' -count=1`
    通过（约 1.5 秒）：在当前 macOS 系统钥匙串写入、轮换、读回和删除随机测试 ID 下的大于
    Windows 单条上限的匿名值；清理测试条目。证明 macOS CLI 凭据存储读写，不证明已签名
    Wails 应用、Windows Credential Manager 或真实 OAuth token 的实际授权。
  - `./scripts/gate.sh` 退出 0：Go 内部测试 / vet / `CGO_ENABLED=0` build、linux / darwin /
    windows 核心交叉构建，前端 290 项单测 / typecheck / build，文档 75 篇 0 问题通过；
    Windows 安装器 16 项中 6 项通过、10 项要求 Windows 主机而跳过，不记为通过。
    Wails 引导成功，既有 deployment target / UserNotifications 可用性告警保留。
    `gofmt -l .` 列出 7 个本轮未改动的忽略目录 `.tmp/` 诊断文件，不能将脚本的 `gofmt: clean`
    文案当作全目录格式通过；`git ls-files -z '*.go' | xargs -0 gofmt -l` 对本次已暂存的全部
    版本管理 Go 源码无输出。`git diff --check` 与文档检查通过。
  - 匿名 Chrome 无头浏览器运行真实 SFC（模拟 Wails 状态绑定）：设置页和首次引导均显示
    「ChatGPT 订阅 / 配置API Key」，完成首次说明前保存禁用、确认、选模型、保存与配置
    读回；设置页另切换到 API Key 表单。两入口均无横向溢出，Runtime exception 0。浅 / 深色截图已人工查看；这不是
    真实 Wails OAuth 闭环或外观持久化重启验收。一次性脚本、输出与截图留在 `.tmp/`，不提交。
  - 限制 / 门禁：真实 Plus / Pro 账号、实际地区 / 工作区准入、真实 Provider 的图文结构化
    转录 → 卡片、真实应用重启后的刷新 / 撤销、Windows 真机凭据与长期额度消耗未运行；
    Docker daemon 不可用，未额外运行 Linux 主机测试，交叉构建只证明编译。
    不提升 G-native / G-loop 历史验收，也不替换已安装应用或生成 release。
  - 回退：先断开并删除订阅服务，再撤销本次提交；无 schema 迁移，已有 API Key 服务保持可用。


2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
模型测试与试用、combobox 候选 / 手填、User-Agent、Token 用量开关与三协议地址 / Schema / 响应状态修复的真实 Provider / Wails 闭环，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

- **2026-10-09 token 终止不原样重试（基于 `f39089b` 的 test 工作树，macOS arm64）**：
  匿名 TLS 协议矩阵接入真实重试装饰器，先复现明确 token 原因仍请求三次；Responses
  增加缺状态 / 矛盾 completed / 未知原因 / error 优先夹具，另覆盖 Chat `length`、
  Anthropic 输出 / 上下文限制、固定错误与已知用量保留。显式改矩阵预期：裸客户端的
  一次请求改为装饰器下 token 终止一次、其它无效输出最多三次。`ai.ErrTokenLimit`
  保留外部 `invalid_output`，回退链夹具证明主服务只调用一次后备用成功，无退避。
  卡片 0 额度协议映射夹具先复现 Anthropic 降回 4096，再修复为必填 8192；OpenAI
  两协议省略可选参数，既有显式正数 / 其它 purpose、地址与 Schema 测试继续通过。
  `CGO_ENABLED=0 go test ./internal/analysis ./internal/ai/... -count=1` 和
  `./scripts/gate.sh` 通过：Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、
  前端 266 项单测 / typecheck / build、文档 62 篇 0 问题；Windows 安装器 16 项中
  6 项通过、10 项需目标主机跳过。`gofmt -l .` 无输出、`git diff --check` 通过。
  真实服务匿名小输入 / 预算省略对比与 WAL 检查点限制见
  [timeline 本轮记录](timeline.md#验证记录)；它没有复现真实 token 截断，不能证明
  原批次恢复或真实回退。未运行 Wails / 目标平台回归，不扩大 G-loop / G-native。
  回退：撤销本次提交，无数据迁移。

- **2026-10-09 三协议响应状态 / 用量（基于 `e28953e` 的 test 工作树与独立 `provider-protocol-review` 工作树，macOS arm64）**：
  providers / provider-client 的协议契约增量。先写匿名 TLS 夹具：带有效文字 / 有效 JSON
  的截断、拒绝、工具 / 暂停回合、失败 / 排队 / 进行中 / 未知状态，以及空白正文；
  期望均返回 `invalid_output`、仅一次请求，错误正文不回显、用量可供失败 attempt 审计。
  另验证正常 / 省略完成字段、多文本块、reasoning 块忽略、用量省略 / null / 显式 0 /
  单字段报告。初版夹具在原实现下 52 个子用例失败；最终矩阵 78 个子用例通过。
  收尾显式将失败 `ActualModel` 的夹具期望从保留响应值改为空：失败不扩大任意字符串的
  审计范围，请求模型独立保留；正文 / JSON 为空、已报告用量保留的期望未改。
  初始命令：`CGO_ENABLED=0 go test ./internal/ai/factory -run 'TestProtocolClients' -count=1`。
  修复后 `CGO_ENABLED=0 go test ./internal/ai/... ./internal/app ./internal/analysis ./internal/chat ./internal/insight -count=1`
  通过；最终代码在独立工作树执行 `./scripts/gate.sh` 通过：Go 内部测试 / vet /
  `CGO_ENABLED=0` 构建、三平台核心交叉构建、前端 265 项单测 / typecheck / build、
  文档 60 篇 0 问题；Windows 安装器 15 项中 5 项通过、10 项需 Windows 主机跳过。
  `gofmt -l .` 无输出，`git diff --check` 通过。Wails 引导成功，既有 deployment target /
  UserNotifications 可用性告警保留。原共享工作树的最后一轮 gate 在 Go / 前端 / 交叉构建
  后因另一项进行中的 Windows 通知决策文档未被引用而失败（61 篇，1 处问题），不能记为
  通过；独立工作树仅复制本次九个改动文件，未包含该组并发改动。
  限制：没有读取用户配置 / 密钥 / 屏幕数据，真实 Provider / Wails、Linux 主机测试与
  目标平台原生回归未运行；不提高 G-loop / G-native 验收范围。缺失完成字段仅兼容，
  不证明生成完整。回退：撤销本次提交，无数据迁移。

- **2026-10-09 Chat Completions 参数 / 地址（基于 `9e1114e` 的 test 工作树，macOS arm64）**：
  providers / provider-client 的协议契约增量。匿名输入：模型别名、0 / 2048 token 上限、
  带斜杠与查询片段的完整请求地址、转义网关前缀，以及此前漏去请求路径的已存记录。
  期望：正数只发送 `max_completion_tokens`、0 时省略、生成 / 列表只追加一次请求路径、
  保留前缀 / 转义、旧记录读后不改写、试用仅一次 POST；拒绝新参数保留 `invalid_request`，
  错误正文不外泄且不重发。原实现夹具分别得到 HTTP 400、重复路径 404 和错误持久化地址；
  没有修改这些失败夹具的期望，修复后均通过。
  定向命令：`CGO_ENABLED=0 go test ./internal/ai/... ./internal/app -run 'TestGenerateUsesMaxCompletionTokens|TestGenerateAcceptsPastedEndpoints|TestResponsesGenerateAcceptsPastedEndpoints|TestListModelsOpenAIAcceptsPastedEndpoints|TestNormalizeTestEndpointStripsRequestPathSuffix|TestOpenAISavedPastedEndpointWorksForTrialAndModels' -count=1`。
  `./scripts/gate.sh` 通过：Go 内部测试（含图文 / Schema、参数拒绝 / 错误脱敏与单次请求夹具）、
  vet、`CGO_ENABLED=0` 构建、linux / darwin / windows 核心交叉构建；前端 265 项单测、
  typecheck / build；文档 60 篇 0 问题；Windows 安装器 15 项中 5 项通过、10 项需 Windows
  主机跳过。Wails 引导编译成功，既有 deployment target / UserNotifications 可用性告警保留。
  `gofmt -l .` 无输出、`git diff --check` 通过。
  限制：未使用用户密钥、配置或屏幕数据，未运行真实 Provider / Wails 闭环、Linux 主机测试
  或目标平台原生回归；交叉构建不等于执行测试，不提升 G-loop / G-native 历史验收范围。
  第三方参数兼容性和用户实际失败原因未核验。回退：撤销本次提交，无数据迁移。

- **2026-10-07 退役一次性模型探针（基于 `f0688d4` 的 test 工作树，macOS arm64）**：
  删除 `internal/analysis/local_probe_test.go`。它固定使用 Windows `APPDATA` 路径、
  `qwen3-vl-8b` 别名及本地 Ollama 地址，不属于可移植匿名回归测试；正常门禁只会跳过。
  下方 09-27—29 的实际观察与原命令作为历史证据保留，**旧命令已退役，当前检出不再可运行**。
  三协议匿名 HTTP / Schema、Provider 绑定与生产分析流水线夹具继续保留；不改其期望值。
  本次不读取用户配置、系统密钥或真实数据，不向 Provider 发请求。
  清理前显式设 `DAYGO_ANONYMOUS_PROBE=0` 的分析测试为 95 项通过、该探针 1 项跳过；
  清理后 95 项名称及 PASS 状态逐项相同。完整 `./scripts/gate.sh` 通过（前端 265 项，
  Windows 主机执行项 10 项跳过），格式与文档检查通过；未复验真实 Provider / Wails。
  具体命令、分段脚本清理与回退见 [timeline 验证记录](timeline.md#验证记录)。

- **2026-10-05 配置模型 combobox（`a9dc930` 的 test 工作树，macOS arm64）**：匿名输入为已存服务
  `https://example.invalid/v1`、自定义模型和返回的两项模型；期望获取仅更新候选、选择 / 手填保存
  精确对应用户输入、其他模型行继续可选、旧来源响应不覆盖当前列表。原代码的五组夹具失败，
  未改变行为期望；测试宿主补全 DOM / Teleport 操作，鼠标夹具跟随最终 click 事件选择。
  完整 `./scripts/gate.sh` 通过（Go 内部测试 / vet / `CGO_ENABLED=0` 构建、三平台核心交叉构建、
  前端 254 项单测 / typecheck / build、59 篇文档 0 问题；Windows 安装器 9 项中 4 项通过、
  5 项需 Windows 主机跳过）。最终 click 收尾与追加来源竞态夹具后，
  `npm --prefix frontend run test:unit` 255 项全通过，`npm --prefix frontend run build`
  （含 vue-tsc）通过；`python3 scripts/check-docs.py` 59 篇 0 问题，`git diff --check` 通过，
  `gofmt -l .` 无输出。Wails 引导有既有 macOS deployment target / UserNotifications 告警，
  构建成功，未作为原生回归证据。
  内置浏览器匿名开发夹具实测：获取保留两条既有模型；鼠标选 `dev-standard`，第二行输入
  `large` 后 ArrowDown / Enter 选 `dev-large`；第一行手填 `manual-fixture-model` 后立即保存，
  模型标签精确为 `manual-fixture-model` / `dev-large`。重新编辑可用已存密钥获取下拉候选；
  切换为 Anthropic 后候选为空且「获取模型」停用，不复用旧协议的已存密钥。
  前一轮预览与绑定生成引起的热更新重叠，内存夹具被重置，该轮不作为最终保存证据；构建后
  重载再完整复测。未运行真实 Wails / 外部 Provider；浏览器结果不提升真实闭环或 G-native。

- **2026-10-02 AI 服务设置页整理（`frontend-lab` 分支）**：版式改为与其它设置页一致的平铺行与细分隔线——标题行右侧放
  「模型测试与试用」「添加服务」；每个服务一行（名称、主 / 备标记、接口类型、地址、密钥状态、最多图片数），模型为可点的
  小标签直达该服务与模型的测试页（取代每个模型下的按钮）；编辑在该行原位展开、添加在列表顶部展开；表单顺序改为
  名称 → 接口类型 → 地址 → 密钥 → 模型 → 图片数；使用顺序与钥匙串说明改为同样的行式。功能补齐：编辑已保存且钥匙串
  有密钥的服务时，地址与接口类型未改、未输入新密钥即可「获取模型」，按既有 `ListProviderModels` 的 providerId 形式
  由 Go 读取已存密钥；地址或类型一旦改动即不再使用已存密钥，避免把密钥发往新地址。未改后端与契约。验证：typecheck、
  unit（208 项，含设置页仅暴露测试页入口的源码检查）、build 通过；内置浏览器匿名夹具下检查浅 / 深色版式，并操作编辑、
  删除确认、添加并保存；在内存中把夹具服务标为已存密钥，确认无需重填即可获取模型、改地址后按钮停用。限制：未在真实
  Wails 窗口与真实钥匙串下获取模型。

- **2026-09-29 Qwen3-VL 配置修复复测（`939a75b` 工作树，Windows amd64 + WSL Ubuntu）**：
  官方 `qwen3-vl:8b-instruct` 已下载，模型元数据确认 renderer / parser 为 `qwen3-vl-instruct`，
  能力不含 thinking。保留原 Thinking 模型；LiteLLM 外部别名仍为 `qwen3-vl-8b`，
  仅将其上游改为 `ollama_chat/qwen3-vl:8b-instruct`，保留 `num_ctx: 8192`。
  已验证其余 YAML 字段不变，修改前在配置所在目录生成权限 `0600` 的备份，重启服务生效。
  `CGO_ENABLED=0 DAYGO_ANONYMOUS_PROBE=1 DAYGO_PROBE_INSTRUCT_DIRECT=1 go test ./internal/analysis -run '^TestLocalAnonymousProbe$' -v -count=1`
  直连通过：转录 12.011 秒、卡片 4.727 秒。移除 `DAYGO_PROBE_INSTRUCT_DIRECT` 后同一测试经
  已保存 Provider / LiteLLM 别名再次通过：转录 9.018 秒、卡片 3.528 秒，各返回一项；
  两阶段均 `finish_reason=stop`、推理字段为空，严格 Schema、非空标题 / 摘要、既有分类和
  匿名 10:00–10:15 时间窗检查通过。Ollama `/api/ps` 确认实际上下文为 8192。
  输入为仓库匿名 PNG，转录结果映射到固定匿名窗口；真实截图、既有失败批次重试、Wails
  展示及长期稳定性未在本次复测，不将此匿名真实 Provider 验证提升为完整 G-loop 验收。
  Daygo 生产代码、输出预算和校验规则未改。回退：恢复修改前 YAML 并重启 LiteLLM；原模型保留，
  不回滚或删除用户数据库。文档在隔离快照中运行 `scripts/check-docs.py`（仅将不可读的
  CLAUDE.md 链接物化为 AGENTS.md 文本）：56 篇 Markdown、0 问题。限定文档路径的
  `git -c core.whitespace=cr-at-eol diff --check` 通过（保留 providers.md 已入库的 CRLF）。

- **2026-09-27—28 本地 Qwen3-VL / LiteLLM 排查（`058ea03` 工作树，Windows amd64 + WSL Ubuntu，Ollama 0.32.11）**：
  模型试用成功不等于分析可用。只读调用元数据显示转录失败为 `invalid_output`；匿名图标配合
  生产转录提示词 / Schema 复现 HTTP 200、空正文。上游 `ollama/qwen3-vl:8b` 改为
  `ollama_chat/qwen3-vl:8b` 后转录可以通过，但匿名卡片请求在 4096 上下文下出现
  2797 输入 + 1299 输出、`finish_reason=length`、正文为空。设 `num_ctx: 8192` 后实际加载值
  已核验；随后卡片仍耗尽 4096 输出预算，只有推理内容。模型元数据显示 renderer / parser 为
  `qwen3-vl-thinking`；`reasoning_effort: none` 实测仍返回空正文和推理字段，已撤回该尝试。
  因而不能把适配路径修改或扩大上下文单独记录为修复完成，也不能将推理字段当成最终卡片。
  后续验证目标为官方 `qwen3-vl:8b-instruct`，保留原模型和外部模型别名；结果见上方 09-29 记录。
  显式启用的 `TestLocalAnonymousProbe` 使用仓库内匿名 PNG、生产提示词和严格 Schema，
  只读配置与系统密钥，密钥仅在内存中用于已配置服务，不发送真实截图、不写用户数据库。
  此记录不提升 G-loop / 长期观察验收；Daygo 代码、输出预算和校验契约未修改。

- **2026-09-26—27 模型试用（基于 `ab8624b` 的 test 工作树，Windows amd64）**：新增匿名 HTTP 夹具覆盖三协议实际图文
  请求 / 原始文本返回、无 schema / 单次调用、非法模型零请求、MIME 不一致 / 非图片 / 超限输入拒绝、
  错误不回显正文。前端夹具覆盖重复发送闸门、清理后的迟到结果丢弃、上传大小 / 类型及回复 HTML 转义。
  本次实现使用 PNG/JPEG 子集；WebP、流式、持久化历史、在途取消和批量对比未实现。
  `CGO_ENABLED=0 go test ./internal/...`、`go vet ./...`、`CGO_ENABLED=0 go build ./...` 和
  `GOOS=linux/darwin/windows CGO_ENABLED=0 go build ./internal/...` 通过；交叉构建不代表目标平台运行。
  最终补充取消 / 像素上限 / 密钥回显夹具后，`CGO_ENABLED=0 go test ./internal/app ./internal/ai/...`
  再次通过。`npm --prefix frontend run test:unit` 174 项通过；typecheck / build 通过；
  `gofmt -l` 本次 Go 文件无输出；限定本次路径的 `git diff --check` 通过。
  浏览器预览以仓库内匿名 PNG 为输入，图片预览及文字编辑符合预期；无 Wails 时发送按钮禁用，
  没有用模拟成功替代真实回复。新增真实 Provider / Wails 真机闭环未运行，不继承历史验收。
  完整 `scripts/gate.sh` 的 Go / 前端 / 三平台构建段通过，末尾 Python 入口未完成，因此不记录为
  整体通过。初次五项 Agent 夹具因硬编码 `/tmp` 不存在失败，准备临时 `E:\tmp` 后原样全量通过，
  无修改这五项预期。直接 `python scripts/check-docs.py` 因现有 CLAUDE.md 链接不可读失败；
  `git archive HEAD` 的临时快照覆盖本次 docs，并仅在快照内将 CLAUDE.md 按 HEAD 目标 AGENTS.md
  展开为文本后，原检查器检查 54 个 Markdown、0 问题。用户工作区链接保持不变。
  `python scripts/windows-installer/test_installer.py`：2 项源契约通过，7 项因缺 makensis 跳过。
  本轮夹具设计修正：Anthropic 根端点预期路径从 `/messages` 改为 `/v1/messages`，依据现有 SDK
  适配和 `TestGenerateMapsMultimodalStructuredRequest`；取消夹具先读完 HTTP 请求体再观察断连，
  保持“宿主取消必须终止在途请求”的预期不变。
  **09-27 合并复核**：模型试用提交 `6c080c0` 与远端 `54b3044` 合并，两个文档插入冲突保留双方段落。
  合并工作树上原门禁的全部 Go 测试、vet、本机构建、三平台核心交叉构建、前端 184 项单测、
  typecheck / build 通过；Python 阶段仍未完成。文档临时快照改用 `git archive origin/test` 加本次
  docs 覆盖，55 个 Markdown、0 问题；完整脚本不标通过。浏览器 600px 视口验证单列，
  document scrollWidth 等于 viewport 600px。临时快照清理后，合并检出的 Go 文件仅因 CRLF 被 gofmt
  列出；恢复标准换行后 `gofmt -l .` 无输出，Git 中没有额外 Go 内容差异。
  回退：撤回本次页面、入口和 TryProvider 绑定；无 schema 迁移，不删除既有配置 / 密钥。

- **2026-09-23 回归修复**：默认 Anthropic 端点及草稿模型列表的端点规范化由 Go 夹具验证；`./scripts/gate.sh` 通过。真实 Provider 网络调用未在本次重跑。

- **Go 与存储（2026-09-10—20）**：`go test ./internal/ai/... ./internal/app/...`、`go vet`、`CGO_ENABLED=0 go build ./...` 及匿名 TLS 夹具覆盖三协议、连接探针、重试 / 回退、错误脱敏、路由与多模型迁移。macOS 钥匙串有一次真实 smoke；Windows 与 Linux 适配器已落盘。
- **前端**：typecheck、构建和匿名配置交互覆盖 Provider 表单、模型列表、逐模型连接测试与有序回退链。
- **真实闭环**：真实 Provider 网络、Wails 重启与升级身份由用户于 2026-09-22 确认验收，未附逐项运行记录。密钥不进入绑定、日志或 localStorage 的约束仍适用。
- **2026-10-12（`test`）单次最多图片数修正**：上限在 ecee187 已降为 5（`ai.MaxImages`），但输入框
  `max="20"` 与九语言报错「0 到 20」未同步，输入 10 时提示自相矛盾。现以 `stores/providers.ts` 的 `MAX_PROVIDER_IMAGES`
  （= 5）为前端唯一来源，校验 `maxImagesError`、输入框上限与报错 `{max}` 占位共用；夹具 `frontend/tests/providerMaxImages.test.ts`
  覆盖 0 / 1 / 5 通过、6 / 10 / 20 / 负数 / 小数 / NaN 拒绝。前端 typecheck、unit、build 通过；真实 Wails 表单未单独复验。
