# providers — AI 接入

## 用户结果与范围

用户可为一个 Provider 配置名称、协议、地址、**多个模型**与密钥，编排有序回退链
（条目为「供应商 + 模型」对，主 + 多备用），获取模型列表，逐模型测试与试用，重启后仍能
判断密钥是否已配置。负责 U7、F-S1–4。协议为封闭集合（[`protocol.go`](../../internal/ai/protocol.go)）：
`openai`（Chat Completions）、`openai_responses`、`anthropic`、`gemini` 四种 API Key 协议，
以及 `chatgpt` 订阅 OAuth Responses 变体。
本模块交付可供 timeline / daily / chat 消费的客户端，不拥有分批、卡片、摘要内容或批次状态。

公共依据：[05 Provider 绑定](../05-interface-contract.md#provider)、
[05 服务契约](../05-interface-contract.md#564-ai--analysis)、
[07 密钥](../07-privacy-security.md#73-密钥)、[04 重试](../04-data-flow.md#433-重试与回退)、
[decisions/providers-fallback-chain](../decisions/providers-fallback-chain.md)、
[decisions/providers-multi-model](../decisions/providers-multi-model.md)、
[decisions/providers-secrets-keychain](../decisions/providers-secrets-keychain.md)、
[decisions/providers-chatgpt-subscription](../decisions/providers-chatgpt-subscription.md)、
[decisions/providers-gemini-video](../decisions/providers-gemini-video.md)、
[decisions/timeline-output-budget](../decisions/timeline-output-budget.md)。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 10-13 及之前或 11-30 的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| Chat Completions | 图片按块编码，输出上限发 `max_completion_tokens`，0 时省略；完整请求地址、末尾斜杠与网关前缀经发送前规范化，旧记录不改写；不自动补 `/v1` | 既有协议有匿名 TLS 夹具与用户确认。分块编码仅有匿名测试，第三方兼容端是否接受新参数未核验（拒绝时返回 `invalid_request`，不重发） |
| Responses | `input_text` / `input_image`、`max_output_tokens`、`text.format`；与 Chat 共用地址规范化与图片分块编码 | 既有协议有匿名 TLS 夹具与用户确认，分块编码仅有匿名测试 |
| Anthropic | Messages 与模型列表共用地址规范化；图片按块编码进 `source.data`，经 SDK 中间件替换请求体，SDK 负责结构化输出参数编码、超时、响应与错误解析；wire Schema 把不支持的数值 / 长度 / 数组约束移入 description，本地仍按原始 Schema 校验；关闭 SDK 环境 / profile 默认凭据；结构化参数被拒按 `unsupported_feature` | 既有协议有匿名 TLS 夹具与用户确认；分块编码仅有匿名测试（与原 SDK 编码逐字节比对） |
| Gemini | Developer API `generateContent`，密钥放请求头；模型列表只保留支持 `generateContent` 的模型；时间线对符合覆盖与大小条件的分段默认发送原始 MP4，否则回退截图；媒体请求体按块编码（匿名 8 MiB 视频单次累计分配 34.1 → 8.0 MiB） | 匿名 HTTP 夹具与原生分段读取测试；**真实 Gemini 账户、真实模型解码与 Wails 闭环未验证** |
| ChatGPT 订阅 | 官方 OSS 动态注册、PKCE / state / nonce / JWKS 校验、系统凭据 bundle、串行 refresh rotation、撤销与重授权；固定官方地址，不能经 API Key CRUD 创建或改写；图片复用 Responses 分块编码，SSE 兼容缺 Content-Type 的有效事件流；不发送不支持的输出预算字段；额度耗尽后持久暂停，用户显式恢复 | 11-30 用户确认真实账号授权与使用闭环，未覆盖图片分块编码；**长期调用与额度消耗未验收**，Windows 真机凭据未单独验证 |
| 响应状态与用量 | 截断、拒绝、工具 / 暂停回合、失败 / 未完成状态与空白正文返回 `invalid_output`，不回显正文；token 终止带 `ai.ErrTokenLimit`，同一 Provider 不原样重试，回退链继续；用量未知为 nil、显式 0 保留；失败 attempt 只保留已知用量与请求模型 | 匿名协议矩阵（78 个子用例）；用户确认。缺失完成字段只兼容，不证明生成完整 |
| 重试与回退链 | `ai.Chain` 按 `providerID + "\x1f" + model` 复合键独立计数，循环降级；时间线重建客户端时复用链游标与失败计数（只含标识与计数，凭据按批次读取）；结构化输出复用编译后的 Schema（32 项有界缓存） | 匿名回环夹具与 race 测试；11-21 后改动的真实 Provider 恢复时长与配额未测 |
| 配置与路由 | `providers` 表（v4）；多模型 JSON 数组上限 20（v17）；每 Provider 图片上限（v11）；User-Agent 覆盖（v21，trim、≤512、可打印 ASCII，空串用默认）；`providers.routing` 为有序对链，兼容旧的裸 id 数组与 `{primary,secondary}` 形状 | 迁移夹具；用户确认 |
| 密钥 | macOS `security` CLI（列表只查条目是否存在并短时缓存，调用时读取）、Windows Credential Manager、Linux Secret Service / `secret-tool`（适配器只在启动时查找该命令，缺失即 `SecretUnsupported`，保存时统一报 `storing the api key failed`；安装后须完全退出重启，见 [运行时依赖](../../scripts/README.md#linux-secret-storage-runtime-dependencies)）；绑定只返回 `hasSecret` | 用户确认；macOS 有可选的真实钥匙串往返测试（见下方验证记录） |
| 设置界面 | 新增服务只显示「ChatGPT 订阅 / 配置API Key」二选一，设置与首次引导共用；模型候选为可搜索下拉多选，已选为可移除标签，无候选时可手填，来源（协议 / 地址 / 密钥 / UA）变化清空候选并丢弃迟到结果；地址或协议未改时可用已存密钥获取模型；「允许对话修改」（`chat.editMode`）放在本页；`llm.showTokenUsage` 默认关，只决定日报 / 周报 Token 卡片是否渲染 | 下拉多选 11-30 用户确认；其余用户确认 |
| 模型测试与试用 | 统一入口经 `TryProvider` 单次调用（无回退、无历史、非流式）；纯文字或单张 PNG/JPEG，上限 5 MiB / 2000 万像素 / 16000 字符 / 2048 输出 tokens / 30 秒；默认预填内置图标与本地化提示词；内容只在内存，只落 `llm_calls` 元数据，因此需要写入实例 | 用户确认。收到回复不等于图片理解或结构化能力认证 |

**图片与请求规模**：仅接受 JPEG / PNG / WebP，每请求最多 15 张（`ai.MaxImages`）、单张 5 MiB、
原始总量 20 MiB。每 Provider 上限允许 `0–15`，`0` 表示默认 15；分析按回退链中最小的非零上限分组。
转录在 HTTP 413 或明确的图数超限时缩小图片组，普通 400 走原有失败处理。
调用记录只存 attempt 元数据，不存 endpoint、正文、图片、密钥或费用。

**已移除**：旧连接探针 `TestProvider` / `TestProviderConnection` 与 `SetProviderSecret`（10-02）；
识别增强 `llm.recognitionEnhancementEnabled`（10-02，从未生效）；`llm.outputLanguage`（10-03，
模型输出语言跟随 `appearance.language`）。

**经验**：模型试用成功不等于分析可用。2026-09 本地 Qwen3-VL 经 LiteLLM 时，thinking 变体在
默认输出预算下只返回推理内容、正文为空；改用 instruct 变体并给足上下文后两阶段才通过。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| data: db-core；preferences: settings-access | 匿名配置、路由和 repository fixture | Provider 表与路由落库，迁移 / 事务测试 |
| Secrets 端口；delivery 身份证据 | 内存 fake 验证写入 / 删除 / 缺失 / 失败 | 原生钥匙串及同签名重启 / 升级验证 |
| ui-bridge 与用户配置的服务 | DTO、HTTP 测试服务器、错误 / 重试夹具 | 生成绑定；实际网络调用前用户明确配置目的地 |

输出 provider-client：文本 / 内存图片 / 视频输入、JSON Schema 结构化输出、各协议适配
（经 `internal/ai/factory` 统一构造）、路由、取消、重试与回退装饰器。
协议客户端归 `internal/ai`；上层任务通过消费者接口调用，不导入另一服务的内部实现。
providers repository 在 `internal/storage`；`Secrets.Get` 只供 Go 客户端取密钥，任何绑定均不返回密钥。
settings-access 由 preferences 维护，本模块拥有 `providers.routing` 的字段规则和设置交互；
回退链跨回合行为由消费方（chat / 分析流水线）集成验证。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 配置往返 | 匿名配置、链重复 / 不存在、空密钥与显式删除 | 规范化后落库，空密钥保持不变，删除只能显式触发 | 重启丢配置、错误路由、误清密钥失败 |
| 密钥边界 | 测试专用临时密钥写入 / 删除，重启并检查 hasSecret | 值只在钥匙串 / Go 客户端；UI 仅布尔值 | DTO、日志、错误、localStorage 出现密钥立即阻塞 |
| 协议 / 重试 | 匿名 HTTP 服务器返回成功、限流、超时、错误体；取消任务 | 请求符合各协议，错误脱敏，重试有界并传播取消 | 重试失控、请求目的地错误、后台任务无法结束失败 |
| 真实连接 | 用户指定 Provider 与模型，在模型测试与试用页显式运行 TryProvider | 一次实际测试调用，结果及耗时可见，不回显 payload | fake 成功不可替代此项；网络失败不谎报可用 |
| 身份 | 与 delivery 运行重启 / 同签名升级矩阵 | 密钥归属与读取稳定，授权行为符合记录 | 仅编译成功不解除 G-native |

## 实现切片与集成

1. 调用量与识别质量：在 AUD-01 空闲采样接入后，用固定匿名场景比较调用次数、已知 token 用量与
   遗漏 / 分类错误（AUD-08）；不从未知用量补算费用，不保存真实请求 / 响应作评测数据。
2. 真实 Gemini 视频与订阅长期调用：在匿名真实 Provider 场景下核对识别质量、延迟、用量与额度暂停。

## 验收、阻塞与回退

完成要求：配置 / 路由 / 密钥全链路真实可用、各协议夹具通过、真实配置服务连接通过、
无密钥泄漏；未配置时不发请求，连接测试经绑定真实发起且结果如实展示（建议性，不阻塞保存）。
fake 不证明外部服务或系统钥匙串可用。Secrets / 身份阻塞只限制真实密钥功能；HTTP fixture 与消费者开发可继续。

待决：重试用户体验由 timeline 产品负责、providers 协作，在策略 / UI 接入前统一，见 09 §9.8。
回退：禁用未验证调用路径、恢复原 store 接入，保留旧无密钥记录与新库；
不把密钥退回 localStorage，不在回退时删除用户已有钥匙串条目。
订阅回退时先断开并删除订阅服务；Gemini 回退时先从路由和设置中移除 Gemini 服务。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **协议矩阵**：`CGO_ENABLED=0 go test ./internal/ai/...` 覆盖各协议请求形状、地址规范化、
  完成 / 拒绝 / 截断状态、用量语义、token 终止不原样重试、错误脱敏与取消；订阅相关并发刷新用
  `CGO_ENABLED=1 go test -race ./internal/ai/chatgpt ./internal/ai/openai ./internal/app -run 'TestAuthorization|TestRefresh|TestSubscription|TestIDToken|TestChatGPT|TestDisconnect'`。
- **OpenAI 与订阅图片编码**：`CGO_ENABLED=0 go test ./internal/ai/openai -run '^TestUpload' -bench '^BenchmarkSubscriptionUpload$' -benchtime=12x -count=3 -benchmem`
  覆盖混排、特殊字符、三种 MIME、分块尾部填充、请求长度、逐字节重读、中途取消和编码错误。
  macOS arm64 上把 15 个 400 KiB 合成图片载荷读到本地丢弃器，三轮每次请求的 Go 累计分配中位数
  从 48.7 MiB 降至 84.9 KiB。另用独立进程编码、哈希同尺寸订阅请求，三轮进程峰值中位数
  从 52.2 降至 13.6 MiB，新旧请求字节数与 SHA-256 相同。以上均未联网，不代表整机或全应用降幅。
- **Anthropic 图片编码**：`CGO_ENABLED=0 go test ./internal/ai/anthropic -run 'Upload|Stream' -bench '^BenchmarkUpload$' -benchtime=12x -count=3 -benchmem`
  对照 SDK `MessageNewParams` 字节，覆盖混排、转义、三种 MIME、分块边界、保留的 `minItems: 1`
  和数值枚举，另测请求长度、`GetBody` 重读、中途取消与错误分类。macOS arm64 本地丢弃器对同一个
  400 KiB 合成载荷重复引用 15 次，简单对象 Schema 下每请求累计分配中位数约 76.4 MiB → 92.2 KiB
  （三轮，旧版用父提交的整包编码）。不含 15 个独立原始缓冲，不代表应用常驻内存降幅。
- **真实钥匙串往返（可选，macOS）**：
  `DAYGO_KEYCHAIN_TEST=1 CGO_ENABLED=0 go test ./internal/platform/secrets -run '^TestBundleKeychainRoundTrip$' -count=1`
  在系统钥匙串写入、轮换、读回、删除随机测试条目。只证明 CLI 凭据存储，不证明已签名应用或 Windows。
- **Gemini 原始分段**：`go test -a ./internal/platform/darwin -run '^TestNativeReadAnalysisSegmentKeepsOriginalHEVC$' -count=1`
  验证拒绝未收尾或多余样本的读取，收尾后读回原始 HEVC 字节。
- **用户确认**：11-30 确认 ChatGPT 订阅真实授权与使用、模型候选下拉多选；10-13 确认此前的模型
  测试与试用、combobox、User-Agent、Token 开关与三协议修复的真实 Provider / Wails 闭环。
- **未验证**：订阅长期调用；11-07 Gemini 原生协议与原始视频、11-21 请求编码与跨批次回退、
  Gemini 流式上传、OpenAI / ChatGPT / Anthropic 图片分块编码的真实 Provider 闭环；第三方服务对 `max_completion_tokens` 的接受情况。
