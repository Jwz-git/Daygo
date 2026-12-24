# timeline — 自动时间线

## 用户结果与范围

用户看到由捕获自动产生的按逻辑日活动卡片，可展开帧条、改标题 / 分类、软删除、合并卡片，
重试失败批次、批量删除所选日期的失败记录、重新生成单张卡片，对卡片记录专注 / 中性 / 分心判断，
并对其摘要投拇指评分。失败可见，空闲批次不调用 LLM（仅 macOS 有空闲信号，见 AUD-01）。
负责 U1/2/3、F-A1–6、F-V1–3、F-S7；包括分类管理、媒体资源及既有 timelapse 需求。
不包含每日 / 每周页面、Chat；卡片审阅判断属于 timeline，其他尚无交互与绑定的目标数据只跟踪设计，
不自动扩展范围。

依据：[03 §3.5](../03-data-model.md#35-时钟串派生)、
[04 §4.3](../04-data-flow.md#43-分析流水线)、
[05 时间线绑定](../05-interface-contract.md#时间线)、[08 行为测试](../08-testing-strategy.md#83-行为测试)、
[人工输入保留决策](../decisions/timeline-human-card-preservation.md)、
[输出预算决策](../decisions/timeline-output-budget.md)、
[短单卡折叠决策](../decisions/timeline-short-single-card-merge.md)、
[时间线搜索决策](../decisions/timeline-search.md)、
[Gemini 原始视频决策](../decisions/providers-gemini-video.md)。

## 当前状态与证据

实现进度：**部分实现**。用户确认范围见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)，未附逐项运行记录。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| 存储与时间 | cards / categories / batches / observations repository；`ReplaceCardsInRange` 单事务改写、时钟串三日锚点派生、软删除；退化时钟串（如 `4:30 PM`–`4:29 PM`）计入 `SkippedCards` 并提示模型校正；跨 4 点卡片在两侧逻辑日都可查到，`GetTimelineDay` 按日裁剪时长，周明细按 4 点分段 | 五时区 / DST / 半小时与 45 分钟时区夹具；用户确认 |
| 卡片搜索（AUD-07） | 只读存储与 `SearchCards` 绑定支持多词字面子串、归属逻辑日及分类筛选，按持久化时间和卡片 ID 翻页，返回首词命中字段与截取片段；时间线搜索面板（`stores/search.ts`：防抖、版本丢弃、游标加载更多）支持高亮、跳转定位与 `⌘F` / `Ctrl+F` / `/` 快捷键 | 匿名存储、只读实例与前端夹具；20 万卡夹具单页查询中位数 ≤150 ms，复现见[搜索决策](../decisions/timeline-search.md#验证与回退)；用户确认 |
| 调度 | 先分批再发请求，连续处理时在批次之间发现新帧；当前逻辑日与历史队列交替、各自正序，会被吸收的前卡所在批次先行；限流冷却仍分批，活跃段推迟且不计尝试；失败自动重排上限 5 次；卡片“读 → 生成 → 改写”按预留范围串行（含上下文与相邻折叠范围），结果越过预留边界则拒写，等待可取消 | 匿名存储与 race 夹具；用户确认。相近空档可能落在同一保守预留范围 |
| 转录 | 当前路由为 Gemini 时可发送本批完整覆盖的已收尾原始 MP4（单段 ≤8 MiB，[候选与回退规则](../decisions/providers-gemini-video.md)），帧索引映射回真实采集时间；其余每个纯图片区间等距抽至多 15 帧，按回退链最小非零图片上限与 20 MiB 字节预算分组并保留首尾；图片与视频转录输出上限固定 3072；HTTP 413 或明确的图数超限时缩组；已完成组存入有界进程内缓存供自动续跑；截图与视频分别使用转录提示词；解码帧与原始 MP4 直接移交给请求（`ai.AdoptImagePart` / `AdoptVideoPart`），读取方不得复用底层缓冲，移交后跨 Provider 回退只读 | 匿名夹具；用户确认。真实网关对 15 图请求的接收、截断率与费用未测 |
| 卡片生成 | 首批单卡必须覆盖完整窗口，三次仍不完整则批次失败；持续窗口按活动证据重分，卡片 15–60 分钟（仅窗口末卡可更短，短片段跨分类并入邻卡并取多数分类）；模型提出的普通跨分类融合被夹回批次窗口，确定性短卡折叠除外；融合卡继承前卡 `appSites`；输出预算用协议默认（OpenAI 两协议省略，Anthropic 必填 8192），token 终止不原样重试；篇幅指导：摘要通常一两句，详细摘要只补充未出现的信息、无则为空 | 用户确认（提示词 / 预算 / token 终止）。不能据此推断真实识别准确率（AUD-08） |
| 自动重试与重处理 | 自动重试 / 续跑可复用已有转录，显式批次重处理重新读取保留帧。`ReprocessCard` 复用卡片窗口的 observations（含重叠批次的端点单帧观测），[短卡折叠](../decisions/timeline-short-single-card-merge.md)可跨分类替换前驱 | 匿名夹具覆盖短输出和跨分类短前驱。显式重写连带替换已编辑或有反馈前驱的情形待专门验证 |
| 人工输入保留 | 人工编辑 / 删除带标记；自动改写保留编辑、审阅、评分与删除区间，只为剩余区间生成；显式单卡重新生成仍可替换 | 用户确认。旧 schema 的历史软删除不猜测保护标记；回退须恢复升级前备份，不能直接降 schema |
| 卡片合并 | `MergeCards`（绑定、chat、CLI / MCP 共用）把 2–32 张连续或重叠卡片合并为人工编辑新行，源卡软删除并保留证据；拒绝空隙、超过 4 小时、内置分类和未选中的重叠卡；按持久化时间处理跨 4 点与 DST；与分析串行，已替换来源不能重新生成覆盖新卡 | 用户确认（真实客户端与 Wails 流程） |
| 失败处理 | 失败详情按 `kind` 本地化：超时、HTTP 5xx、连接故障分开，`invalid_output` 建议重试或换模型，`no_provider` 为本机配置缺失；不同原因的相邻批次分开呈现，不显示诊断 `message`；单卡重生成失败原卡保留；日视图可一键软删除所选逻辑日的失败批次（保留原卡与截图）；真退出取消本进程未完成的手动分析并恢复原终态 | 用户确认 |
| 时间线界面 | `GetTimelineDay` 一次带回卡片 / 分类 / 合计 / 失败分组；当前日 15 秒跟随与 4 点自动重拉，窗口隐藏时合并失效并暂停定时器；日 / 周视图、日历选择、卡片审阅流（`card_reviews`）与摘要评分（`card_ratings`）；暂停胶囊；切换日期保留旧内容直到新数据原子提交 | 前端夹具和用户确认。隐藏期事件合并与样式恢复仅在匿名夹具 / Chromium 验证，安装版 WebView 未验证 |
| 帧回放 | `GetCardMedia` + `/media/frame`（完整帧）+ `/media/thumbnail`（256 px 帧条）；小窗封面与预加载用最长边 720 px 预览；只接受数字 ID，读缓存前按数据库校验帧存活；原生解码最多 4 路、同帧合并，缩略图缓存 128 条 / 8 MiB，主窗口回收后清空；macOS 缩略图与预览由解码器直接输出目标尺寸 | 匿名 HTTP / 播放夹具（24 帧 1080p 播放峰值 296.4 → 177.6 MiB）与 macOS 合成分段的尺寸、颜色标记核对，隔离进程对比见[录制验证记录](recording.md#验证记录)；用户确认。真实多帧播放时延与 Windows 未测，超时无法中断已在运行的原生解码 |
| 分类 | 按 ID 保存（保留目标 / 计划引用，名称互换事务化），真删除遵循外键策略；`archetype` 元类型；首次引导专用 `ApplyCategoryPreset`（七个职业预设，引导完成后返回 `conflict`）；分类向导三段布局与取色画布；删除后旧卡显示原分类名与灰色 | 用户确认 |
| 网站 / 应用图标 | `internal/favicon` 按来源权威性与解码尺寸打分（站点、Google S2、icon.horse，均失败时回退首页 HTML 图标），过滤通用占位图；磁盘缓存 14 天 TTL、按数量与字节淘汰，负缓存有时限；内存 memo 预算 Go 8 MiB、前端 favicon 4 MiB / 应用身份 8 MiB；前端优先显示本机应用图标。见[决策](../decisions/timeline-favicon-fetch.md) | Go race 夹具与前端单测；图标质量调整未在真实桌面 WebView 与 Windows 验证；多实例共享目录可能暂时超出预算 |

**未实现 / 未定**：CLI / MCP / Chat 搜索入口（AUD-07），Windows / Linux 的空闲短路（AUD-01），
`Media.EncodeVideo` 与 timelapse。

**已知边界**：auth 类失败批次在 UI 上标为“不会自动重试”，但 `RequeueFailed` 仍按状态 / 冷却 / 尝试次数
重排、未按 `failure_kind` 排除（语义待决策）；Retry-After 无抖动；回退链只返回最后一次错误，UI 分类
可能掩盖主模型的其他失败，需按 attempt 元数据分析。开发时 Vite 在缺绑定时提供匿名只读样例
（`frontend/dev-fixtures/`），production bundle 不含其 payload。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| recording: capture / media-read | 匿名帧索引、分段与解码 fake | G-data、真实持久帧与分段可读 |
| providers: provider-client | 固定 LLM 响应测试分批、空闲、解析与重处理 | 用户配置服务真实可用、取消和重试契约一致 |
| data: db-core / diagnostics | 固定卡片库设计事务、查询和诊断计数 | 迁移 / 所有权 / 事务通过，失败计数可查询 |
| preferences: settings-access / ui-bridge | DTO、事件与 store fixture | 真实绑定和生成 DTO |

输出 time 与 cards，可分别供 daily / weekly 验收，不等时间线页面全部完善。
`internal/analysis` 拥有调度、媒体准备、批次路由粘性与范围串行化；`internal/ai` 拥有统一文本 /
图片 / JSON Schema 调用、协议、重试、提示词与解析，且不读取分段路径；`internal/insight` 只读
聚合；卡片、批次、observations、分类、llm_calls 和审阅 / 评分的 schema / repository
统一落 `internal/storage`。llm_calls 只记录 attempt 元数据，不保存模型正文。本模块完善 `internal/timeutil`。
`internal/app` 负责绑定与数字 ID 资源入口，平台 Media 读像素；媒体缓存有界。
分类设置归本模块；通知 / Provider / 录制设置继续归各自功能。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 时间 / DB-5 | 五时区、03:30–04:30、DST、三日锚点、跨午夜、解析失败 | 最近窗口解析、4 点 day、合法跨度、SkippedCards 被消费计数 | 静默跳过、日期错位、System 卡片误删失败 |
| 分批 / 空闲 | 边界尾批、缺帧、整批空闲和混合活动 fixture | 批次不重不漏，纯空闲零 LLM 调用 | 停滞、重复、真实活动错为空闲失败 |
| 事务 / 并发 | 两任务范围重叠、主备失败切换、重处理、分类重命名 | 范围串行化、回退粘性、succeeded 唯一成功终态、事务一致 | 重复卡片、越界覆盖、分类失联失败 |
| LLM 输出 | 匿名畸形 JSON、错误类型、额外指令、未知分类 | 仅解析数据、按规范修复 / 报错，未知分类不创建 | 执行模型指令或创建未知分类失败 |
| 资源 / UI | 数字 ID、路径越界、缺段 / 解码失败、200 张卡片和懒加载 | 白名单参数、正确错误与缓存、帧按需读取 | 路径泄漏、UI 主线程阻塞或无界缓存失败 |
| 用户闭环 | 真实捕获和 Provider 连续 7 天，实际操作编辑与重试 | 卡片来自真实输入、无未解释缺口、失败可见可恢复 | fixture 卡片不构成 G-loop 证据 |

## 实现切片与集成

1. 搜索：待 CLI / MCP / Chat 入口接线。
2. 识别质量基线：建匿名人工标注集，比较分类错误、时间偏差与遗漏（AUD-08）。
3. `Media.EncodeVideo` / 有界缓存：与 recording 协调公共端口和编码决策。
4. auth 失败批次是否自动重排：先补决策，再改 `RequeueFailed` 与 UI 文案。

## 验收、阻塞与回退

完成要求：时间线真实用户闭环、行为 / 事务 / 资源 / 双侧契约通过，G-loop 通过；
长时间稳定性另列状态，7 天不代替 14 天和 DST。
fake 能证明确定性逻辑，不能证明 LLM 文本一致、真实截图或网络质量。

待决：解析失败的用户提示（禁止静默丢弃）、统一重试体验归 timeline 产品；
视频编码协同 recording，性能标准按现有风险 M-2 验证；新交互先补 01 / 05。
回退：停止新增分析并取消所属任务，保留捕获、批次和原有卡片；
事务改写失败不提交，不以删除卡片重建的方式回退。schema 回退遵循 data 的备份恢复策略。

## 验证记录

- **核心夹具**：`CGO_ENABLED=0 go test ./internal/storage ./internal/analysis ./internal/app ./internal/insight ./internal/timeutil`
  覆盖时钟串派生与 `SkippedCards`、跨 4 点投影、调度公平性、首批覆盖、人工输入保留、卡片合并、
  失败分类、转录分组与输出上限；并发边界用
  `go test -race ./internal/analysis ./internal/app -run 'Test(Scheduler|CardMutation.*|RegenerateCard.*|CardMerge.*|Pipeline.*)'`。
- **媒体资源**：`CGO_ENABLED=1 go test -race -count=1 ./internal/app -run '^TestMedia'` 覆盖数字 ID、403 / 404、
  同帧合并、并发上限与软删后拒绝。
- **未测量**：转录提示词调整的真实模型输出对照与费用。
