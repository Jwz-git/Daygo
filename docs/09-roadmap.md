# 09 功能模块开发路线

> 用户功能模块是设计、开发和验收单位。各模块可同时推进，接入顺序由**具体能力**决定，
> 不要求先完成某个完整模块。公共规范仍以 01–08 为准，字段级契约以 05 为准。
> 历史 M0–M5 编号不再用于排期、能力可用性或决策截止点。
> 2026-11-30 起项目按渐进式开发：不以版本号分期划定交付范围，各能力只按实现与验证状态描述。

## 9.1 模块总表

2026-10-20 recording 增量：macOS 分段 writer 创建 / 滚动 / 收尾补全 autoreleasepool
边界；匿名真实编码器回归在 16 段收尾后残留 writer 从 16 降至 0，三独立进程通过。
已安装版未替换，真实 Wails / 长期回归未运行，不改变历史验收范围；详见
[recording 本轮证据](modules/recording.md#2026-10-20-分段收尾内存回归)。

**截至 2026-10-13，项目仍待验收的项目均已由用户确认验收完成**（基于 `test` 的
`bf49b34` 工作树，未附逐项运行记录）。本次确认覆盖 09-26 之后的已实现增量、真实客户端与
原生闭环、安装升级、长期观察及此前待验收的门禁；具体范围与证据边界见 [§9.1.1](#911-本轮验收记录与证据边界)。
下文旧日期的测试限制保留为当时的观察；当前验收状态以本节模块表与最新确认记录为准。

2026-09-29：LiteLLM 中既有 Qwen3-VL 别名已改用 `ollama_chat/qwen3-vl:8b-instruct`、8192 上下文；匿名生产转录 / 卡片两阶段经实际 Provider 验证通过。真实截图、历史批次重试和 Wails 闭环未在本次复测；详见 [providers 验证记录](modules/providers.md#验证记录)，不提升模块或长期观察验收。

2026-09-28：本地 Qwen3-VL 经 LiteLLM 的转录 / 卡片排查发现上游适配路径、上下文及推理输出预算问题；配置实验与证据边界见 [providers 验证记录](modules/providers.md#验证记录)。不修改 Daygo 输出校验契约，不提升模块或 G-loop 验收状态。

2026-09-27：模型测试与试用统一入口，旧固定探针不再由设置页触发。九语言文案、显式成功状态与输入变化清除旧结果已实现；验证与真实闭环边界见 [providers 执行册](modules/providers.md)。

2026-09-26 历史验收之后的增量：providers 新增模型试用独立页面与 `TryProvider` 图文请求绑定，
preferences 新增设置入口和九语言交互。实现范围为单张 PNG/JPEG 预览、可编辑文字、实际回复显示，
自动化 / 浏览器证据见 [providers 执行册](modules/providers.md#验证记录)；真实 Provider 与 Wails
新增闭环于 10-13 用户确认已验收，不倒填为 09-26 的历史验收。模块继续为部分实现。

Windows 录制目录迁移已落盘：可选择空目录并复制历史录制，状态与有效目录持久化，重启可继续未完成复制或旧目录清理。Go / 前端自动化验证通过；真实 Windows 跨盘、拔盘和长时录制迁移于 10-13 用户确认已验收，未附逐项记录。macOS 目录行为未变。见[决策](decisions/recording-directory-windows.md)。

模块标识用于开发协作，不是发布版本，也不是新的运行时 feature flag。表格顺序不代表开工顺序。
“部分实现”只表示有代码；页面骨架、编译探针和 fake 均不等于用户闭环可用。

> **历史验收确认（2026-09-26，基于 `ff573bf` 工作树）**：用户明确确认“所有已实现功能，含长期
> 观察和真实安装升级；未实现功能与正式证书缺失仍保留”。因此已实现能力（含近期宿主 / Dock /
> 菜单、隐藏媒体、内存改动、CLI / socket / MCP 与已实现平台能力）的功能验收统一记录为
> **用户确认已验收，未附逐项运行记录**。确认包含长期观察与现有身份下的真实安装升级，
> 不补写具体时长、系统 / 客户端版本、命令、测量值或逐项矩阵结果。
> 未实现功能、待定设计、Developer ID / 公证 / Authenticode 正式证书缺失保持原状态；
> 用户确认不等于正式 Gatekeeper / 签名身份认证。2026-09-22 和此前记录保留为历史证据。

| 模块 / 执行册 | 用户结果与职责 | 当前实现进度 | 当前验证状态 |
|---|---|---|---|
| [recording 常驻录制](modules/recording.md) | 授权、状态栏、录制暂停、系统事件、隐私屏蔽、分段保存与恢复 | 部分实现：macOS 离散截图 / HEVC、Windows DXGI/WGC / 分段降级、Go recorder 与 pending 对账、自启、隐私选择、状态栏、11-08 macOS 关窗留后台与 Dock 真退出、Dock 偏好、菜单 / 反馈及关机意图、10-20 macOS 分段 writer 释放边界；空闲采样、独立缺帧看门狗、跨重启停止意图与 Linux Capture / System 未实现（§9.1.2） | Go / fake、原生 smoke 与前端夹具有历史记录；已实现捕获 / 隐私 / 分段恢复、宿主与 Windows 目录迁移等增量、G-host、MC / WC 与长期观察于 10-13 用户确认已验收（无逐项记录）；正式身份与材料核验边界见 §9.1.1；10-20 匿名原生内存 / 分段 / 暂停收尾回归通过；11-08 宿主增量验证与限制见执行册 |
| [providers AI 接入](modules/providers.md) | Provider、密钥、回退链路由、协议客户端、连接测试与模型列表 | 部分实现：10-20 ChatGPT 订阅 OAuth / SSE、凭据刷新 / 撤销 / 用量暂停与设置 / 引导共用入口（点击即授权，移除继续 / 管理用量入口）（真实账号闭环于 11-30 用户确认已验收）；四种 API Key 协议客户端（含 Gemini 原生协议与合格原始 MP4 的时间线输入）、重试 / 回退、Provider 落库、有序路由链、macOS Keychain、CRUD / 密钥 / 模型列表 / 连接测试绑定与前端 store、10-03 报告 Token 用量显示开关（`llm.showTokenUsage`，默认关）；10-03 Anthropic 地址 / Schema 适配与 SDK 凭据隔离；11-07 模型候选可搜索 / 下拉多选、可移除标签、手填与来源失效保护；10-09 Chat Completions 输出上限与 OpenAI 请求地址规范化、三协议响应完成状态与用量未知语义、明确 token 终止不原样重试与卡片协议默认额度；旧 localStorage 仅用于一次性迁移 | 10-20 OAuth / JWT / SSE / 生产 Schema / 刷新与撤销夹具、race、匿名 macOS 钥匙串与浏览器通过；追加缺头 / 稀疏终态解析修正，已有授权的真实匿名文本推理及订阅工具回合夹具通过；OAuth / Wails 闭环于 11-30 用户确认已验收（无逐项记录，长期调用未验收）。11-07 下拉多选由匿名前端夹具验证，真实桌面操作于 11-30 用户确认已验收（无逐项记录）。Go / Secrets fake / 匿名 TLS / 钥匙串与前端门禁有历史记录；模型试用、combobox、User-Agent、地址 / Schema / 响应完成状态 / 用量及预算增量的真实 Provider / Wails 闭环于 10-13 用户确认已验收（无逐项记录）；历史自动化结果保留 |
| [timeline 自动时间线](modules/timeline.md) | 分批分析、卡片、分类、搜索、帧条、编辑和重处理 | 部分实现：11-07 截图 / 原始视频独立转录提示词与卡片证据约束；时间 / 周边界、卡片与分类 repository、两阶段分析流水线、失败批次重试、11-08 日视图一键删除失败批次、真退出取消本次未完成手动分析（已完成卡片保留）、卡片编辑 / 删除、分类保存、日视图与失败 / 处理中状态；跨 4 点卡片按日投影、裁剪时长与周明细；帧回放（`GetCardMedia` + `/media/frame` 资源）、周视图、持久化卡片审阅、按卡片来源批次重处理与日历选择已提交；10-09 卡片使用协议默认输出预算、明确 token 终止不原样重试、内容生成失败建议与字段篇幅指导；10-13 增量：`card_merge` 受控卡片合并 | Go 时间 / 事务 / 流水线与前端夹具有历史记录；卡片 / 编辑 / 重处理 / 媒体、提示词 / 默认预算 / token 终止、失败批次恢复、人工输入保护与退出取消增量、真实 Provider / Wails、G-loop 及长期观察于 10-13 用户确认已验收（无逐项记录）；搜索未实现；11-08 批量删除与原卡保留的自动化记录见执行册，真实操作于 11-30 用户确认已验收（无逐项记录）；10-13 合并增量的真实客户端 / Wails 闭环于 11-30 用户确认已验收（无逐项记录）；11-07 提示词夹具的自动化记录见执行册，真实客户端 / Wails 闭环未运行 |
| [daily 每日复盘](modules/daily.md) | 每日摘要、日记、目标和提醒 | 部分实现：日记 / 目标持久化、日报读写与手动生成、启动 / 每小时后台补生成、当天 4 小时刷新、工作流与指标、日记提醒的 Go 调度 / 设置 UI / 文案通路（决策 notifications-journal-reminder）；v19 移除日记 AI summary；10-02 新增报告后 Token 用量图（折线 / 柱状 / 扇形），10-03 起该卡片按 `llm.showTokenUsage` 决定是否渲染（默认关）；macOS 原生投递已实现（真实授权 / 投递于 10-13 用户确认已验收），10-07 提醒 UI 按投递能力门禁；10-09 Windows C++/WinRT toast 身份 / 排程 / 取消已落盘；录制后即时生成未实现 | Go / 前端 / 原生编译 / 安装器夹具有历史记录；生成调度、Token 图 / 开关、真实 Provider / Wails 和 macOS / Windows 通知授权 / 投递 / 重启 / 升级于 10-13 用户确认已验收（无逐项记录）；历史 CI 提权排程跳过保留；点击唤回未实现 |
| [weekly 每周复盘](modules/weekly.md) | 周时长、专注时长和分类占比 | 部分实现：真实只读聚合与 `GetWeeklyDashboard` 绑定（周边界周一 4 点对齐已定，含按日明细与洞察 DTO）、Dayflow 原版六张周报图（10-02 起替代原有概览 / 分类 / 节奏 / 洞察面板；10-07 清理无消费者的旧前端计算）、开发专用匿名样例、10-02 新增末尾 Token 用量图（10-03 起按 `llm.showTokenUsage` 决定是否渲染，默认关） | Go 周边界 / 聚合与前端夹具有历史记录；真实卡片周、六张周报图、Token 图 / 开关与后续图表增量、九语言 Wails 和日期 / 跨周长期观察于 10-13 用户确认已验收（无逐项记录） |
| [data 数据管理与诊断](modules/data.md) | 数据库基础、锁、维护、磁盘限制、诊断和遥测开关 | 部分实现：db-core、settings-store、diagnostics、checkpoint、备份 / 损坏恢复、磁盘上限消费与分段文件清理；存储设置页已接入；10-07 存储 observer 与维护信号接通本进程诊断计数 | macOS DB-1–8 / IT-13 及匿名维护夹具有历史记录；维护 / 整段清理、Windows DB-8 / 目录迁移、诊断增量、真实宿主与长期观察于 10-13 用户确认已验收（无逐项记录）；遥测消费者未实现 |
| [preferences 应用偏好](modules/preferences.md) | 外观、语言、设置容器、通用设置与前端接入 | 部分实现：外壳、路由、九语言 i18n、后端偏好接入、UI 可见性与隐藏媒体暂停；10-13 移除 Dock 开关入口，保留后台偏好策略；10-13 增量：两处修改权限说明包含合并，九语言同步；12-01 设置搜索 | Go / 前端 / 原生夹具有历史记录；九语言、偏好重启、Dock / 隐藏媒体、模型试用与目录迁移入口、DTO 接入和后续界面增量于 10-13 用户确认已验收（无逐项记录）；统一错误模型与遥测消费者未完成；合并增量自动化记录见对应执行册，真实客户端 / Wails 闭环于 11-30 用户确认已验收（无逐项记录）；设置搜索通过核心门禁、九语言 key 核对与浏览器模拟接口验证，真实 Wails 定位待验证 |
| [delivery 安装与更新](modules/delivery.md) | 身份和分发实验、首次引导、安装、升级、安全重启 | 部分实现：10-20 首次引导与 AI 服务共用 ChatGPT 订阅 / API Key 入口；GitHub Actions 安装器 / 签名 appcast、Sparkle / WinSparkle、安装前收尾、固定自签名身份与九语言 NSIS / 安装防护；完整核心 CI 与能力接口构建版本接线未完成（§9.1.2） | Go / 前端 / appcast / NSIS 夹具有历史记录；已实现安装升级、两平台更新增量、CI / feed / 网页部署与原待验收 G-native 身份于 10-13 用户确认已验收（无逐项记录）；证书 / 公证 / CI 配置本轮未独立核验，见 §9.1.1 |
| [plan 计划与提醒](modules/plan.md) | 计划时间块、完成标记、开始 / 分心系统通知、CLI / MCP / chat 读写 | 部分实现（基础提交 `4dac8b7`，已合入 `test`）：v20 `plan_blocks`、日内 `HH:mm` 换算、派生分钟、四个绑定与 `plan:updated`、四个外部写操作与 `plan` 读、提醒对账循环、macOS `UNUserNotificationCenter` 投递、10-09 Windows 同端口投递、检查器面板与时间栏标记；10-07 派生分钟随时间线 / 目标刷新、隔离迟到周请求 | Go / fake / 前端夹具有历史记录；真实 Wails 计划写入 / 日周展示 / 派生分钟、两平台通知授权与投递、CLI / MCP / socket / chat 往返于 10-13 用户确认已验收（无逐项记录）；点击唤回仍在范围外 |
| [agent 对外程序化接口](modules/agent.md) | CLI 查询、agent.sock 受控写入、MCP 工具面 | 部分实现：CLI 读 / write 子命令、stdio MCP 六读十一写（计划读写随 plan 加入，10-13 新增合并）、宿主 socket 与共享执行器、来源审计、MCP 配置 / CLI 示例；search 与 Windows 终端 CLI 未实现；10-13 增量：`card_merge` 受控卡片合并 | Go 协议 / socket / 宿主与前端夹具有历史记录；已实现 CLI / socket / MCP 及新增计划读写的真实客户端闭环于 10-13 用户确认已验收（无逐项记录）；未实现入口不在范围；合并增量自动化记录见对应执行册，真实客户端 / Wails 闭环于 11-30 用户确认已验收（无逐项记录） |
| [chat 应用内对话](modules/chat.md) | 自然语言问答与沙箱内受控增删改查 | 部分实现：多会话纯对话、会话级 Provider / 模型、16 个封闭工具（含计划五项）的 agent 循环、只读 / 只读实例双门禁、调用预算 / 取消、`llm_calls` 审计元数据和工具消息 UI；10-13 增量：`card_merge` 受控卡片合并 | Go 回合 / 参数 / 门禁 / 预算 / 取消与前端夹具有历史记录；已实现问答 / 编辑及新增计划工具的真实 Provider / Wails 闭环于 10-13 用户确认已验收（无逐项记录）；search / status / 独立写入审计 / 诊断计数未实现；合并增量自动化记录见对应执行册，真实客户端 / Wails 闭环于 11-30 用户确认已验收（无逐项记录） |
| [play 拼岛小游戏](modules/play.md) | 由当日 / 当周卡片生成方块的益智休闲小游戏：每日任务、每周一岛与图册 | 未开始：仅策划案（2026-10-13），玩法选型为提议、待用户确认；是否随应用提供待决 | 未运行 |

### 9.1.1 本轮验收记录与证据边界

| 日期 / 代码范围 / 来源 | 确认内容 | 状态与限制 |
|---|---|---|
| 2026-11-30 / 对话时 `test` 位于 `2e2438a`，用户未说明所测构建 / 本次用户明确回复“这些我都做过了，都满足需求” | ChatGPT 订阅 OAuth 真实账号授权与使用闭环（10-20）；模型候选下拉多选的真实桌面操作（11-07）；`card_merge` 卡片合并在真实客户端与 Wails 中的完整流程（10-13 增量）；日视图一键删除失败批次（11-08）；真退出取消未完成手动分析（10-02 实现，10-13 已确认，本次再次确认） | 用户确认已验收；未附逐项步骤、账号类型、系统 / 客户端版本或测量值。只覆盖所列能力，不外推到同期其他增量（如 11-07 转录提示词、11-08 宿主关窗 / Dock 退出、11-21 请求编码及近期窗口回收与性能改动）；订阅长期调用未验收 |
| 2026-10-13 / `test`、`bf49b34` 工作树及此前已实现能力 / 本次用户明确回复“项目里面仍然待验收的都验收完了，更新文档” | 项目此前仍待验收的项目全部完成，含 09-26 后的功能增量、真实 Wails / Provider / 外部客户端闭环、两平台通知、Windows 目录迁移、安装升级、发布链路、长期观察与原列待验收门禁 | 用户确认已验收；未附逐项人工步骤、系统 / 客户端版本、时长、测量值、CI 运行或签名核验记录。未实现能力与待定设计保持原状态；历史失败 / 跳过 / 未运行结果保留 |
| 2026-09-26 / `ff573bf` 及此前已实现能力 / 本次用户明确回复 | 所有已实现功能，含长期观察和真实安装升级 | 用户确认已验收；未附逐项步骤、环境、时长或测量值。未实现功能、待定设计与正式证书缺失保持原状态；自动化失败 / 跳过 / 未运行记录不改写为通过 |

本次确认覆盖的原待验收项按以下范围归档，不将“模块部分实现”改为“实现齐备”：

| 模块 / 门禁 | 本次确认覆盖的验收范围 |
|---|---|
| recording / data / preferences | Windows 录制目录迁移的跨盘、拔盘、重启恢复、长时录制与真实 Wails 设置交互；既有捕获 / 隐私 / 分段恢复与生命周期、诊断和偏好增量 |
| providers / timeline | 模型测试与试用、模型候选与手填、User-Agent、三协议地址 / Schema / 完成状态 / 用量处理、卡片提示词 / 默认预算 / token 终止、失败批次恢复、人工输入保护与退出取消的已实现闭环 |
| daily / weekly | 日报 / 周报图表、Token 用量与持久化开关、后续界面增量及真实 Wails / Provider 闭环 |
| plan / agent / chat | 计划新增 / 编辑 / 完成 / 跳过 / 删除、派生分钟、日 / 周时间线、CLI / socket / MCP / chat 已实现计划读写与真实客户端往返 |
| daily / plan 原生通知 | macOS 授权与投递；Windows 桌面身份、排程 / 替换 / 取消、系统禁用 / 恢复、关窗 / 退出 / 重启 / 升级及既有卸载清理行为；不补齐尚未实现的点击唤回 |
| delivery | 现有身份下安装 / 升级、macOS 延后收尾、Windows 安装交接与取消 / 失败恢复、九语言安装器、CI / feed / 配套网页部署与下载链路 |
| G-host / G-native / G-data / G-loop / G-stability | 此前仍待验收的已实现能力及增量均按用户确认已验收；G-core 仍是每次变更必须维持的持续门禁 |

“全部待验收”也覆盖文档此前列为未验收的 G-native 正式发布身份，状态记为**用户确认已验收**。
本轮未独立核验或补录 Developer ID / 公证 / Authenticode 证书、票据、CI Secrets 或产物签名，
不据此推断材料已配置、存放位置或具体认证输出；09-26 的证书缺失描述保留为历史证据。
签名路径与 feed 发布条件仍以现有脚本 / 决策为准，验收确认不授权生成或发布 release 产物。

本轮是文档同步，不重新执行真实捕获、网络 Provider、MCP 客户端、安装升级或长期观察。
确认之后的新实现仍需独立记录增量证据，不把本次确认变成未来改动的自动验收。
各模块的历史运行记录保留原日期；用户确认是新增证据，不能倒填到原记录。
“已验收”限于已实现能力，不把部分实现的模块改成“实现齐备”。

2026-10-13 文档同步验证 / `test`、基于 `bf49b34` 的工作树 / macOS arm64：输入为本次用户
验收确认与仓库当前状态；预期为模块表、执行册、门禁与决策的当前验收状态一致，同时保留
未实现项和历史运行结果。`python3 scripts/check-docs.py` 检查 69 篇 Markdown，0 处问题；
`git diff --check` 通过。核对现有计划绑定、两平台通知端口与 macOS 签名脚本，未修改代码、
设置、数据库、CI 配置或 release 产物；未重跑 `gate.sh` 或真实集成。
回退：对本次 `docs:` 文档提交执行 `git revert <commit>`，不影响功能实现或用户数据。

2026-09-26 文档同步验证 / macOS arm64：`python3 scripts/check-docs.py` 检查 54 篇 Markdown，
0 处问题；`git diff --check` 无错误；`CGO_ENABLED=0 go test ./internal/storage ./internal/settings
./internal/timeutil ./internal/agentcli ./internal/agentbridge ./internal/mcp ./internal/chat` 通过
（复用 Go 缓存）；`npm --prefix frontend run test:unit` 169 项通过、0 失败 / 跳过。
这是本次文档核对证据，不代替原生 / 长期 / 安装升级实测；未重跑完整 `gate.sh`。

### 9.1.2 当前不足与改进清单

2026-10-13 / `test`、`1b54e24` / macOS arm64：本次代码与文档审查区分已确认的实现缺口、
未复现的失效风险和产品能力缺口。下列建议是后续工作项，**本次只同步文档，不表示已经修复、
完成设计决策或扩大范围**。§9.1.1 的用户确认验收保持有效；不把证据粒度不足改写为未验收。

| ID / 优先级 | 模块 / 能力 | 当前观察与边界 | 下一步与完成标准 |
|---|---|---|---|
| AUD-01 / 高 | recording / 空闲采样；timeline / 空闲短路；providers / 调用量 | recorder 的分段与 legacy 路径均给 `CaptureStore.Begin` 传 nil；`DetectIdle` 因样本不可用返回 false，生产空闲短路不生效。调用量及统计误差未量化 | 先落定采样端口与平台决策；用离席、静态阅读、视频观看及采样不可用输入验证，记录真实样本可用率、判定与 LLM 调用次数；不可用仍保持 NULL |
| AUD-02 / 高 | recording / 捕获健康；data / 诊断 | 已返回的错误经 LastError / 状态事件可见且持续重试；缺独立的长时间无新帧监控，`recording:warning` 无生产发送方。适配调用卡住且不返回错误的风险本轮未复现 | 先用阻塞 Capture 夹具固定告警 / 恢复 / 取消预期，再实现独立看门狗；沿 C-2 的 `interval × 5` 目标验证，无需等调用返回即可暴露缺帧；目标平台原生故障回归另记 |
| AUD-03 / 已关闭 | delivery / 工程门禁 | 原观察：工作流只有安装器、通知、更新器、发布与网站专项，无常规 push / PR 核心门禁；`gate.sh` 的 `gofmt -l .` 后无条件打印 clean。2026-12-01 已改：`scripts/check-gofmt.sh` 对跟踪及未忽略的新增 Go 文件未格式化即失败、忽略目录不计入（`GofmtCheck` 夹具先失败后通过）；缺 `python3` 时末行列出跳过项；加 `git diff --check HEAD`；新增 [`core-checks.yml`](../.github/workflows/core-checks.yml)，在 Ubuntu 24.04 干净检出运行 `gate.sh`（`test` / `main` push、PR、手动）。本机 macOS 门禁通过；2026-12-01 首次 CI（[run 46607221703](https://github.com/Jwz-git/Daygo/actions/runs/46607221703)，`51ee642`，`ubuntu-24.04`、go1.26.10 linux/amd64、Node 22）`gate.sh` 通过：Go 26 个有测试的包 ok、0 失败，`gofmt: clean (423 files)`，三平台无 cgo 核心构建，前端 320 项 / typecheck / build，`git diff --check`，文档 74 篇 0 问题，入口夹具 5 项与构建参数夹具 4 项通过；安装器 16 项中 12 项因 runner 无 `makensis` / 非 Windows 跳过，不记为通过 | 无剩余代码项。发布打包是否依赖该检查属于发布流程变更，需用户另行决定；NSIS 编译与 Windows 执行仍由 Windows 专项工作流 / 主机覆盖，交叉构建与目标平台运行分别记录 |
| AUD-04 / 已关闭 | recording / 启动与停止意图；preferences / 设置 | `maybeAutoStartRecording` 仅检查所有权、授权和路由 Provider；手动停止不跨重启保存，条件满足会重新启动。2026-11-30 用户决定保持该行为，不新增停止持久化 | 无代码改动。以后若改变停止语义须重新决策，先补契约 / 迁移夹具并验证停止→真退出→重启；系统事件仍不得把 `idle` 变为 `capturing` |
| AUD-05 / 已关闭 | delivery / 范围；preferences / 导航；agent / chat / 入口 | 原差异：文档按版本分期不交付 agent / chat，而生产代码无对应门禁（Chat 导航 / 路由始终包含，主程序直接分派 CLI / MCP）。2026-11-30 用户决定按渐进式开发、不以版本号分期划定范围，文档改为与代码一致，差异不再成立 | 无代码改动；agent / chat 按各自实现与验证状态维护，外部写入仍受服务端 `agentEditsEnabled`（默认关闭）门禁 |
| AUD-06 / 中（待发布包核对） | delivery / 构建版本；preferences / 能力接口 | 原观察：`GetCapabilities.appVersion` 是固定常量 `0.0.0`，v0.6.2 及更早安装包都报告该值。2026-12-01 已改：`appVersion` 改为变量，`build-desktop.sh`（`DAYGO_VERSION`）与 `Build-DaygoWindowsDesktop -Version` 用写包元数据的同一版本经 `-ldflags -X` 注入，非法字符拒绝构建；开发构建仍为 `0.0.0`。Go 夹具在真实 `-X` 下先失败后通过，shell 夹具 3 项通过，macOS cgo 桌面宿主链接后含注入值；Windows 脚本与 `test-build-flags.ps1` 未在 Windows 主机运行。诊断接口不报告版本，不在此范围 | 下一个发布包上核对 `Info.plist` / Windows 版本资源与 `GetCapabilities.appVersion` 一致，并在 Windows 主机运行 `test-build-flags.ps1`，通过即关闭；不改变 `apiRevision` 的独立含义 |
| AUD-07 / 中 | timeline / 搜索；daily / 触发；daily / plan / 点击唤回；recording / Linux；agent / Windows CLI | 搜索、录制后即时日报、通知点击唤回及 Windows 终端 CLI 未实现；Linux Capture 返回 unsupported、System 为 nil，不能形成录制闭环。通知投递已实现并验收，不属于该缺口 | 2026-11-30 用户决定：搜索为下一项优先推进的产品能力，先在 `docs/decisions/` 落定匹配字段与语义，再补查询 / 分页 / 匿名数据夹具与真实绑定；录制后即时日报、通知点击唤回与 Windows 终端 CLI 暂缓；Linux 原生能力按各自决策与门禁推进，不顺手扩大 plan 非目标 |
| AUD-08 / 中 | timeline / 识别质量；daily / 摘要；weekly / 派生统计；providers / 用量；data / 证据 | 自动化主要证明协议、结构、时间和存储正确；用户确认未附逐项环境 / 测量值，缺可引用的识别准确率、摘要事实错误率、统计偏差和单位时间调用量。不能据测试通过推断这些指标 | 设计小规模匿名人工标注集与固定场景，对模型 / 提示词变更比较分类错误、时间偏差、遗漏及调用量 / 已知 token 用量；先固定指标和期望，不要求 LLM 文本完全相同，不采集真实用户 payload |

源码复核入口：[`recorder`](../internal/recorder/recorder.go)、[`DetectIdle`](../internal/analysis/idle.go)、
[`auto_start`](../internal/app/auto_start.go)、[`GetCapabilities`](../internal/app/backend.go)、
[`gate.sh`](../scripts/gate.sh)、[工作流目录](../.github/workflows/)、
[Chat 导航](../frontend/src/layout/SideRail.vue)、[路由](../frontend/src/router/index.ts)、
[命令入口](../cmd/daygo/main.go)、[Linux Capture 桩](../internal/platform/factory/capture_unavailable.go)、
[Linux System 桩](../internal/platform/factory/system_unavailable.go)。

建议顺序：格式门禁与核心 CI 已补并经首次 CI 通过（AUD-03 关闭），版本来源待发布包核对（AUD-06），接着推进空闲采样和捕获看门狗；
产品增量中搜索优先（AUD-07），其余暂缓项不排期。先落盘相关未决设计，不把建议当作已决定方案。

审查基线验证：同一 `1b54e24` 工作树上 `CGO_ENABLED=0 go test -count=1 ./internal/...`、
`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go vet ./...` 通过；前端 `test:unit`
267 项通过、0 失败 / 跳过，`typecheck` 通过；`python3 scripts/check-docs.py` 检查 69 篇、
0 问题，`gofmt -l internal cmd frontend` 与 `git diff --check` 无输出。未重跑完整 `gate.sh`、
前端 build、Linux 主机测试、原生捕获 / Provider / 安装升级或长期观察；这些检查不提升真实门禁状态。
本次文档更新的验证记录见下方「当前代码证据」。回退为 revert 本次 `docs:` 提交，无数据迁移。

### 9.1.3 2026-11-21 性能审查进度

基线为 Gemini 审查的 `8035d6f`。以下按原报告编号记录截至 `15484b2` 的代码增量和待验收边界。

| 条目 | 已提交增量 | 剩余工作与完成条件 |
|---|---|---|
| P0-1 清理和表增长 | 先汇总受保护段再选清理候选，扫盘移出长临界区，删除前复查。匿名 259,200 帧夹具两版均返回 1,438 个候选。 [data](modules/data.md) | 已提交意图和软删截图的物理留存要先定保留期、稳定 ID 与重放规则，再用匿名旧库验证外键、重复提交和库大小。 |
| P0-2 Windows 媒体 | 单帧命中后停止解码，录制目录缓存，无旋转或缩放时复用 BGRA。 [recording](modules/recording.md) | 关键帧 seek、轻量容器探查、去除临时 JPEG 往返、DXGI 管线复用及超时、窗口身份重复查询和编码质量模式仍需 Windows 采集机。验收对照旋转、静屏、锁屏切换、屏蔽占位和编码回退。 |
| P0-3 默认转录 | 可用原始视频时按视频资格选择，截图回退仍遵守每请求最多五张。匿名 60 帧段的两条路径分别是一次视频或三组截图。 [timeline](modules/timeline.md) | 真实 Gemini 上传、识别质量、延迟和用量需要匿名真实 Provider 场景。 |
| P0-4 时间线与图表 | 移除外壳无效指针更新；目标使用轻量读取；热力图复用静态格与格式化器，指针更新按动画帧合并。 [timeline](modules/timeline.md) [weekly](modules/weekly.md) | 测已安装 WebView 的转场、代表性长周热力图与真实渲染帧耗时。 |
| P0-5 后台常驻 | 健康帧不唤醒隐藏窗口；状态栏合并相同状态；时间线、日报、计划、目标和周报合并隐藏期间失效；定时器及生成动画随可见性暂停。 [recording](modules/recording.md) [preferences](modules/preferences.md) | 测真实宿主隐藏十分钟的捕获连续性、WebView 唤醒和 CPU。 |
| P1-6 冷启动 | 捕获服务按双锁启动，系统代理惰性且有超时，v28 部分索引加速启动卡片修复。 [data](modules/data.md) [recording](modules/recording.md) | 历史 MP4 对账、Windows 迁移尾部校验仍同步。调整启动依赖前需证明恢复早于捕获与分析。后台任务首轮争用以真实首屏剖析定位。 |
| P1-7 回放与配额 | 回放并发上限、同帧合并、缩略图缓存；macOS AVAsset 载入移出缓存锁；按收尾文件实际尺寸入账。 [timeline](modules/timeline.md) [recording](modules/recording.md) | macOS 单帧仍单独创建 reader；应先在不同机器和真实高熵匿名画面核对连续拖动、长段和内存曲线。 |
| P1-8 分析锁、重试和降级 | 相交窗口串行且等待可取消，自动重试复用已存转录，跨批次回退状态复用，减少 Provider 编码与 Schema 验证的重复工作。 [timeline](modules/timeline.md) [providers](modules/providers.md) | 用户主动重处理保留重做语义。Gemini 等仍有图像复制，剩余瓶颈需要真实负载分配曲线；相邻区间可能仍落在同一保守预留范围。 |
| P1-9 数据库与设置 | 卡片查询加安全下界，Token 用量加索引，周报共用一次卡片读取，写入实例复用设置快照，补齐空闲连接上限，备份去重、恢复流式。 [data](modules/data.md) [preferences](modules/preferences.md) [weekly](modules/weekly.md) | observations 缺等价最大跨度保证；需要索引基准决定优化。PRAGMA 和读写排队调整需先测吞吐、内存与争用，避免基于猜测调参。 |
| P1-10 图标和钥匙串 | 合并应用身份在途请求，修复 macOS C 分配释放，Windows 图标缓存有上限，macOS Provider 列表只查并短期缓存条目存在状态。Favicon 有跨主机并发、磁盘淘汰、负缓存时限与取消保护。 [preferences](modules/preferences.md) [recording](modules/recording.md) [providers](modules/providers.md) | Windows 枚举仍会抽取图标；macOS 首次未缓存图标仍需原生解析。验收需量出真实枚举与首次渲染时间。 |
| P1-11 包体积与刷新 | 缩小标题栏和大图标，模型试用样图移出 JS，首次引导懒加载；周报按变动日期刷新，日报合并后台失效。 [preferences](modules/preferences.md) [weekly](modules/weekly.md) [daily](modules/daily.md) | 当前日报时间线变更仍会补读整页。需先用已安装 WebView 测可感知影响。 |
| P2 后台 / HTTP | 日报补生成跳过空白日，计划复盘复用已解析分心区间，结构化输出复用编译后的 Schema。 [daily](modules/daily.md) [plan](modules/plan.md) [providers](modules/providers.md) | HTTP 错误体 / SSE 提前返回的连接复用、原生隐私查询和低频计时需要目标平台及真实网络追踪。 |
| P2 Agent / MCP / Chat | Agent 连接和处理时间上限，MCP 单行上限，删对话取消在途回合，Chat 提示预算和页面订阅释放。 [agent](modules/agent.md) [chat](modules/chat.md) | MCP 同步标准输入的进程退出边界待验证。 |
| P2 前端细节 | 周图复用日期格式化和标尺，Chat 高亮语言一次注册，折射滤镜随生命周期清理，大 DTO 浅响应，隐私应用按页呈现和加载图标。 [preferences](modules/preferences.md) [weekly](modules/weekly.md) | 玻璃模糊在各宿主 GPU 上的耗时和新分页布局需实测。 |

### 当前代码证据

**2026-10-14 配套网页原生滚动与悬停优化（delivery，`test`、基于 `fe01446` 工作树）**：
按用户 Edge 交互 CPU 20%+ 的反馈补充 renderer / GPU 进程 CPU 采样；移除 Lenis，
页面演示限频并取消第二层时间线缓动，滚动时暂停循环装饰；周报提示框复用内容、合并
位置更新，高亮改为透明度。正式夹具与本地浏览器证据见
[delivery 验证记录](modules/delivery.md#验证记录)。进程 CPU 证据不等于用户机器已低于
某个占用阈值；临时脚本仅留本地，未部署网页或扩大原生验收。

**2026-10-14 配套网页滚动开销优化（delivery，`test`、基于 `595aae1` 工作树，Windows）**：
滚动采样定位到天空变量在根节点引发的继承样式重算；改为双渐变层复用与背景叶节点
transform / opacity 更新。固定色阶与日月可见性夹具，保留滚动演示；量化对照、
真实浏览器检查与局限见 [delivery 验证记录](modules/delivery.md#验证记录)。
临时诊断脚本与输出仅在本地忽略目录，不提交；本轮不部署网页或扩大原生验收范围。

**2026-10-14 配套网页资源优化（delivery，`test`、基于 `9e83949` 工作树，Windows）**：
静止页面改为按需帧调度，销毁语言 / 布局重建的旧时间线任务；星空只在尺寸变化时重绘，
离屏 / 后台动画与演示生成暂停，状态灯改为透明度动画。网页专项测试、构建与浏览器证据
见 [delivery 验证记录](modules/delivery.md#验证记录)。本次不改变桌面模块、原生门禁或
历史用户验收状态；未部署 Pages，macOS / Safari 与真实后台切换未复验。

**2026-10-13 审查不足文档同步（`test`，基于 `1b54e24` 工作树，macOS arm64 / Go 1.25.6）**：
输入为同一基线上的代码抽查、八项审查结论与上一轮实际测试输出；预期为 §9.1.2、11 个模块
执行册、相关公共规范及风险登记互相一致，保留用户确认验收和未实现 / 未复现边界。
同步 AUD-01–08 的观察、责任、优先级和完成标准；修正原生能力表的旧通知 / 查询状态，以及
时间线执行册仍把人工卡片保护列为未修的描述。未修改产品代码、设置、数据库、CI 或发布产物。
`python3 scripts/check-docs.py` 检查 69 篇、0 问题，`git diff --check` 通过；核对 recorder 两条
nil 样本写入、启动闸门、版本常量、生产导航 / CLI / MCP / socket、原生通知 / 查询与现有工作流。
本轮未重跑 Go / 前端门禁及真实集成，审查基线的实际自动化结果单列于 §9.1.2，不重复认定
新验收或量化收益。回退：`git revert <本次 docs 提交>`，无数据迁移。

**2026-10-13 `test` / `main` 指向统一（macOS arm64）**：输入为 `test` 的 `ebc81b7` 与抓取后的
`origin/main` 的 `4957729`；两者从 `bf49b34` 分叉。在 `test` 工作树合并远端 `main`，无冲突，
保留验收文档 / 临时脚本清理记录及网站同步 / 手动部署入口；先统一本地分支指向，验证后创建
合并提交，再使两分支指向同一合并节点并原子推送，远端以 `git ls-remote origin
refs/heads/test refs/heads/main` 复核。合并工作树 `./scripts/gate.sh` 通过：Go 内部测试 / vet /
无 cgo 构建与三平台核心交叉构建，前端 267 项测试 / 0 失败 / 0 跳过、typecheck / build，
文档 69 篇 / 0 问题；Windows 安装器 16 项中 6 项通过、10 项需 Windows 主机而跳过。
`npm --prefix web ci`、网站 7 项单测与 build 通过；`gofmt -l .` 无输出，工作树 / 暂存差异
检查通过。Wails 引导构建保留既有 deployment target / UserNotifications 告警；未执行真实
宿主 / Provider / Pages 部署 / 安装升级或长期观察，不扩大历史验收范围。
回退：对合并提交执行 `git revert -m 1 <merge_commit>` 可恢复合并前 `test` 内容；若需恢复
合并前远端 `main` 内容则用 `-m 2`，保留历史并让两分支指向同一回退提交。

**2026-10-13 临时脚本清理（`test`，基于 `ff181c3` 工作树，macOS arm64）**：输入为脚本清单、
当前磁盘与 CI / Wails / npm / 文档引用；删除未跟踪的 README 一次性生成器、两个文档同步脚本
和 Swift / HTML 进度条探针，共 5 个本地临时文件。21 个仍有维护用途的脚本入口保留，
未删除任何 Git 跟踪的脚本；清理后项目检出中未跟踪 / 被忽略的脚本源码为 0（排除依赖、
生成 bundle 与 `legacy/` 归档）。11 个 Bash、4 个 Python、1 个 Node 入口的语法检查通过；
文档检查 69 篇 / 0 处问题，`git diff --check` 通过。未运行 PowerShell、完整 `gate.sh` 或
原生 / Provider / 安装升级回归；本轮无产品代码、数据或 release 变更，不改写验收状态。
范围与后续临时脚本约定见 [脚本说明](../scripts/README.md#retired-diagnostics)。
回退：文档可 revert 本次提交；已删除的本地临时脚本不在 Git 中，复现实验时按保留的记录重建。

**2026-10-09 `test` / `main` 分支整合复核（macOS arm64）**：输入为 `test` 的
`cba3b90` 与 `main` 的 `565ffa0`；在 `test` 工作树合并 `main`，无冲突，保留两侧提交。
预期为 README / 匿名截图更新与 providers、timeline、daily / plan 的现有增量共同通过
提交门禁；合并工作树实际执行 `./scripts/gate.sh` 通过：Go 内部测试（多数复用缓存）、
vet、无 cgo 构建与 Linux / Darwin / Windows 核心交叉构建，前端 266 项单测 / 0 失败 /
0 跳过、typecheck / build，文档 62 篇 / 0 问题。Windows 安装器 16 项中 6 项通过、
10 项因需 Windows 主机而跳过；独立 `gofmt -l .` 无输出，`git diff --check` 与
`git diff --cached --check` 通过。Wails 引导编译成功，已有 macOS deployment target /
UserNotifications 可用性告警仍存在。
本轮只整合分支，不新增功能或变更模块验收状态；未执行 Linux 主机测试、真实 Wails /
Provider、通知送达、安装升级或长期观察，不提升 G-host / G-loop / G-native。
回退使用普通 revert 保留历史：本次合并的第二父提交是原 `main`，第一父提交是原 `test`，
分别选择对应 mainline 恢复该分支合并前的文件内容。

**2026-10-07 过时测试脚本清理**：退役固定 Windows 路径 / Qwen 别名的一次性模型探针，
删除仍直接读取 staging、无法处理多帧分段的旧分析脚本及其无其它消费者的 Go 辅助入口。
正常分析回归、原生 smoke、前端运行器、安装器和更新器检查保留；历史 Provider 观察保留，
旧命令明确标为不可再运行。清理前后分析模块 95 项顶层测试全部通过且名单一致，
完整门禁通过（前端 265 项；Windows 主机执行项 10 项跳过）；真实 Provider / Wails 未复验。
范围与验证证据见 [providers](modules/providers.md#验证记录)、
[timeline](modules/timeline.md#验证记录) 与 [脚本入口说明](../scripts/README.md#retired-diagnostics)。

**2026-10-07 设计接入修复与清理**：计划派生分钟随计划 / 时间线 / 目标事件重新拉取，
迟到的周查询不能覆盖新周或较新事件；删除已撤下周报面板的前端计算；默认 storage observer
与维护信号接到本机诊断计数；日记 / 计划提醒按当前环境的原生投递能力门禁；主要 DTO 与
动态桥方法由生成绑定派生，wrapper 校验封闭枚举 / null；未实现的 macOS System 查询明确
返回不可用。各阶段完整门禁通过，最后一轮前端 265 项通过；Windows 主机执行项仍为跳过。
证据、回退和真实 Wails / 原生验收限制分别见 [plan](modules/plan.md)、
[weekly](modules/weekly.md)、[data](modules/data.md)、[daily](modules/daily.md)、
[preferences](modules/preferences.md)、[recording](modules/recording.md) 的验证记录。

本轮保留明确规划或待定设计：空闲采样端口、Windows toast、Linux Capture / System、
搜索、录制后即时日报、视频合成与遥测消费者，均不能视为已打通。首次引导已有前端实现
（2026-10-17 `test`，见 [delivery 验证记录](modules/delivery.md#验证记录)），真机授权 / 重启与升级路径未实测，不能视为已验收。
`batch:progress` / `recording:warning` 保留为尚无发送方的契约；`appVersion` 自 2026-12-01 起
由构建脚本注入（开发构建为 `0.0.0`，AUD-06），版本字段与 `apiRevision` 未有前端消费者。已实现的 agent / chat
保留；正式签名与真实通知投递仍受既有门禁约束。

**2026-10-07 配套网页替换**：`web/` 导入 AwayC/daygo-website 的固定源码、匿名交互演示与
本地素材；按用户要求不扩展多语种。2026-11-07 Pages 改为仅手动部署。
下载按钮通过公开 GitHub 接口跟随最新正式版安装包，缺资产或接口失败时回退到 Release 页面。
网页构建、Pages 项目子路径的桌面 / 手机浏览器检查与完整门禁通过，真实线上部署未运行，
不改变桌面功能或 G-native 验收范围，详见 [delivery 验证记录](modules/delivery.md#验证记录)。

**2026-10-05 周报网格尺寸**：工作流 / 热力图固定行高、文字与 SVG 像素映射，仅时间格横向
适配；短活动窗口不再整体放大，窄窗口保持水平滚动并减少小时刻度。匿名真实 SFC 几何 / 合成
悬停夹具与完整门禁通过（前端 257 项，Windows 执行项 10 项跳过）；真实 Wails 视觉未复测，
详见 [weekly 验证记录](modules/weekly.md#验证记录)。

**2026-10-05 macOS 更新收尾时机**：发现新版、下载与等待用户决定继续录制，真正安装重启前
才重新检查所有权并收尾，失败拒绝重启。生产 delegate 的匿名原生回调夹具先失败后通过，
带 Sparkle 构建的 Go 测试与完整门禁通过；框架调用顺序按固定版本源码核对，真实下载 /
安装重启和持续捕获增量未复测，详见 [delivery 验证记录](modules/delivery.md#验证记录)。

**2026-10-05 Windows 更新交接**：启动安装器传入当前目录，更新模式在写入前等待旧文件释放；
UAC 取消 / 启动失败恢复录制，终态回调复位检查。匿名 Go / race、三平台核心构建、NSIS
两种范围编译、九语言和 appcast 夹具与完整门禁通过；Windows CI 实际运行 15 项安装器
夹具全部通过（0 失败 / 跳过），更新 Go 契约、真实系统回调跳板和 Windows vet 通过。
真实 WinSparkle / UAC / WD 增量未复测，详见 [delivery 验证记录](modules/delivery.md#验证记录)。

**2026-10-05 配置模型 combobox**：获取模型仅填充候选，由用户逐项选择或手填；模型编辑保留
候选，服务来源变化清空并丢弃旧请求结果。聚焦 / 立即保存与键盘选择修复，九语言同步。
匿名前端夹具、浏览器选择 / 保存与完整门禁通过；真实 Wails / 外部 Provider 增量未复测，
详见 [providers 验证记录](modules/providers.md#验证记录)。

**2026-10-05 人工卡片保留**：自动 / 批次重处理在事务内保留人工编辑、审阅、评分及删除区间，
新增分钟单独生成；v23 保守保护旧存活卡片，显式单卡重新生成仍可替换。匿名连续批次、旧库、
在途编辑、空闲短路、时间裁剪夹具与定向 race 通过；最终完整门禁通过（前端 249 项，
Windows 执行项 5 项跳过），覆盖同日五项修复；真实 Provider / Wails 与 G-loop 未复测，
详见 [timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-05 系统暂停收尾**：睡眠 / 锁屏 / 屏保与在途追加串行关闭、记账，失败保留保护并可重试。
recorder / app 测试、定向 race 与 macOS 合成像素的真实编码器收尾 / 回放通过；实际系统事件、
真实录制与 Windows DLL 未复测，详见 [recording 验证记录](modules/recording.md#验证记录)。

**2026-10-05 活跃分段清理保护**：Store 独立保护未收尾 MP4，逐帧提交不释放；清理事务重查租用，
批次创建拒绝已删帧。匿名清理 / 核心测试及定向 race 通过，真实 IT-12 / 长期观察增量未复测，
详见 [data 验证记录](modules/data.md#验证记录)。

**2026-10-05 首次批次覆盖校验**：fresh 单卡也必须覆盖完整窗口，模型不能推迟改写起点；
匿名复现与分析测试通过，真实 Provider / Wails 未复测，详见
[timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-05 分类身份保留**：全量保存按 ID 更新，保留目标 / 计划引用，名称互换保持事务性；
真正删除仍遵循既有外键策略。匿名回归夹具与 storage / app / insight 测试通过，真实 Wails
编辑未复测，详见 [timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-04 服务失败归因增量**：时间线将 HTTP 5xx、请求超时、连接故障分开显示，九语言同步；
历史 `network` 保留兼容说明。目标失败元数据证明主模型输出失败后备用 502 覆盖最终分类，
匿名主模型请求先 Schema 失败后成功，不能据此认定真实批次恢复。未改重试 / 回退或用户配置，
分类 / 九语言夹具及完整门禁通过（前端 249 项；Windows 执行项 5 项跳过），真实 Wails 提示
与 G-loop 增量待验证，详见 [timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-04 时间线提示词契约对齐**：历史卡上下文的字段名 / 数组形状与模型输出一致，
转录 / 卡片结构示例按生产 Schema 检查；fresh / ongoing 范围与多卡边界冲突已修正，
批次 / 单卡无状态纠错保留输出语言。匿名夹具先复现旧契约冲突后验证修正，分析测试与完整门禁通过，
Windows 执行项 5 项跳过。未测量真实 Provider 失败率改善，未替换安装应用，G-loop 增量待验证，详见
[timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-03 时间线积压调度增量**：先分批再发 Provider 请求，连续处理队列时在批次之间发现新帧；当前逻辑日与历史批次交替，组内保持正序，限流冷却仍分批。匿名夹具先复现旧队列阻塞与冷却不分批，再验证修正；分析测试 / 定向 race、完整门禁通过（前端 249 项；Windows 执行项 5 项跳过）。真实复杂输入、已安装应用与 G-loop 增量仍待验证。历史生成失败另有只读元数据与匿名 Provider 探针，不能将匿名小输入成功提升为真实稳定性验收，详见 [timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-02 真退出取消手动分析**：取消本次进程的手动重试 / 整日重分析 / 单卡重生成，
等待写入任务结束后恢复未完成批次原终态并停止其自动重试；原卡片与已成功结果保留。
关闭窗口 / 软退出仍继续，强杀 / 崩溃仍启动恢复；无 schema 变更。
匿名真实存储与退出等待夹具、完整门禁通过；Windows 安装器执行项 5 项跳过。
本增量未在真实 Wails / Provider 下验收，不沿用历史 G-loop / G-host 确认，详见
[timeline 验证记录](modules/timeline.md#验证记录)。

**2026-10-01 重开后激活增量**：Dock 策略恢复失败不再保留软退出恢复标记，防止窗口已显示后
普通激活反复 Show；显式重开仍重试失败策略。匿名失败夹具先复现、后通过，app 包测试通过。
用户随后反馈调度台闪现未修复成功，原始问题仍未解决；根因与真实 Wails 操作序列待确认，
G-host 增量回归待补，不沿用历史验收，细节见 [recording](modules/recording.md)。

**2026-09-26 Dock 报错增量修复**：原生激活策略根据实际读回值判断成功，重复设置不再误报；
modeless 提示在显示前布局，正文换行且仅保留配置按钮。Go 匿名设置往返、带可见窗口的独立
原生 / 匿名 `.app` smoke、universal 重建、强制重新链接与完整门禁通过。
本修复尚未进行真实 Wails 开关 / 重启与持续捕获回归，未替换已安装应用；不由此前用户确认
自动覆盖新修复。复现与证据详见 [recording](modules/recording.md)。

**2026-09-26 长期内存切片**：原生单帧资源释放、8 / 4 / 8 MiB 图标 memo 预算、
256 像素缩略图及隐藏媒体释放均已实现；不卸载页面，不调整捕获 / Provider 配置。
`./scripts/gate.sh` 通过（前端 168 项单测；包含真实 SFC 的匿名 host renderer，非真实 WebKit），
macOS 原生 universal 构建及强制重新链接的分段 / 事件映射 smoke 通过。
原生三独立进程 600 次解码内存门禁通过，详细数值见 [recording 执行册](modules/recording.md)。
本轮已实现功能及长期观察于 09-26 用户确认已验收；未附本轮十分钟、24 小时 A/B 或 14 天 RSS
逐项记录与数值，不据此编造测量收益。复核流程见 [内存对照](08-testing-strategy.md#长期内存对照流程2026-09-26)。


**此前记录的完整无头门禁：2026-09-23，审查问题修复后的未提交工作树，macOS / arm64。**
`./scripts/gate.sh` 全绿（`CGO_ENABLED=0 go build ./...`、`CGO_ENABLED=0 go test ./internal/...`、
`go vet ./...`、`gofmt -l .` 无输出、前端 `typecheck` 与 `build`）；
`GOOS=linux CGO_ENABLED=0 go build ./internal/...` 与 `GOOS=windows CGO_ENABLED=0 go build ./internal/...`
通过；前端 78 项单测通过。Windows Updater 测试源码交叉编译通过，但未在 Windows 真机运行。
**这只是本机无头基线**，不是 Linux 实机 CI、原生集成或长时间证据。

Linux Wails 桌面壳（v2 + GTK3 + WebKit2GTK）已具备初级适配：mac / Linux 窗口选项拆到
`options_<goos>.go`（`options_darwin.go` / `options_linux.go` 及对应 `_other.go`），
Go Core 在 Linux 下与 macOS 等价可用；`scripts/dev-linux.sh` 与 `scripts/build-linux.sh`
按 `pkg-config` 自动选择 `webkit2_41` / `webkit2_40` build tag。Linux Secrets 已按
[Secret Service 决策](decisions/providers-secrets-linux.md) 通过 `secret-tool` 接入；真实桌面钥环由用户确认验收（无逐项运行记录）；
Capture / System 仍返回 `unsupported`；原生形态与发布包已排期，按 §9.8 逐项落决策记录推进。

已落盘并有自动化覆盖：

- [storage](../internal/storage/)：连接与 PRAGMA 回读、迁移链（当前 v19，从 `app_settings`
  逐版增加 cards、recording、providers / chat、daily、analysis、分类种子、日报表、审查流、pending frame_index、分段均摊、多模型与摘要评分；v19 移除日记 summary）、
  POSIX `flock` / Windows `LockFileEx` 实例锁与只读降级、可观测读写封装、`app_settings` repository、
  cards / categories repository（`ReplaceCardsInRange` 单事务改写与时钟串派生）、
  `Checkpoint` / `Backup`（`VACUUM INTO`，保留 7 份）/ `RestoreFromBackup` / `IntegrityCheck`、
  `Stats`。匿名夹具在 [`testdata/`](../internal/storage/testdata/)。
- [settings](../internal/settings/settings.go)：类型化设置访问、默认值、规范化与夹取、
  `Patch` 的 nil 语义。
- [ai](../internal/ai/)：三种协议客户端（`openai` / `openai_responses` / `anthropic`）、
  统一 `Generate`、重试与粘性回退、脱敏 attempt 观测、JSON 提取与 schema 校验、
  内嵌匿名 PNG 的连接探针；全部用匿名 TLS fixture 验证。
  内部正式绑定方法、临时截图联调绑定（清单见 [05 §5.2.1](05-interface-contract.md#521-按功能能力的可用性)）、
  `apperr` 封闭码表、事件常量与可注入的事件发布、storage → apperr 的单点映射。
- [platform](../internal/platform/)：端口与值类型、Capture fake、
  [四套契约套件](../internal/platform/platformtest/suite.go)（基础 / 授权 / 隐私 / 无显示器）。
- [timeutil](../internal/timeutil/timeutil.go)：凌晨 4 点逻辑日、日历日与逻辑日窗口。

**原生实现与证据摘要**：macOS Capture / HEVC / Media 与 Windows DXGI/WGC / Media Foundation /
WIC 已接入共享 recorder、pending 对账与 `platform.Media`。已保留 macOS 真实像素、应用身份、
Windows 非黑 JPEG、窗口排除、实例锁和录制落库 smoke；详细设备、命令与限制分别见
[recording 执行册](modules/recording.md)及 [Windows 决策](decisions/recording-screen-capture-windows.md)。
两平台已实现能力、后续增量和长期功能的最新状态为 10-13 用户确认已验收，未附完整逐项矩阵记录。
Windows `ShowsCursor` 为尽力而为的 no-op，不将确认写成新增鼠标指针合成能力；Linux 已实现
Secrets 经用户确认，Capture / System 仍未实现；正式发行身份验收与签名材料核验的区别见 §9.1.1。

仍未实现：timeline / agent / chat 搜索、chat status 工具与独立写入审计、真实空闲采样、通知点击唤回
（macOS / Windows 原生排程与真实送达于 10-13 用户确认已验收）、录制后即时日报生成、`Media.EncodeVideo`、
遥测 / 崩溃上报消费者、Linux Capture / System 及 Windows 终端 CLI。CLI / socket / MCP、后台日报生成、
G-host、真实 Provider、长期观察和现有身份下安装升级
及其后续已实现增量均在 10-13 用户确认已验收范围；签名材料本轮未核验，待定设计不因确认自动变为已决定。
HEVC 分段、`platform.Media`、帧资源处理器和按段清理已经落盘，其真机长期验证亦经用户于 2026-09-22 实测验收（无逐项运行记录）。
前端已有单元测试运行器和大部分生成绑定消费，但
[`api/dto.ts`](../frontend/src/api/dto.ts) 仍保留手写子集，尚未完成单一类型来源收口。
更早期的编译 / 链接探针（[验证门禁](decisions/recording-screen-capture.md#8-验证门禁)）
只证明当时能编译链接，临时源码未入库，不记为真实集成通过。

## 9.2 执行与状态规则

2026-09-26 宿主控制增量：macOS 菜单栏不可用时保留 Dock 恢复入口、激活策略确认 / 重试、
退出前分段收尾失败处理与关机 / 注销意图已接入；Go 夹具与独立原生合成事件 smoke 通过。
真实 G-host 回归与已实现关机 / 注销路径于 09-26 用户确认已验收（无逐项记录），证据见 [recording](modules/recording.md)。

同日菜单与偏好增量：Dock 保存值驱动策略且重开尊重偏好，状态栏区分只读 / 不可用 / 系统
暂停 / 截图重试与恢复时刻；原生反馈非阻塞，退出收尾失败默认保留应用。20 项主菜单标题与
新文案覆盖九种语言，既有快捷键保留，相同状态快照不重建菜单。共享状态栏 ABI 3 要求静态库 /
DLL 匹配重建；macOS 原生匿名 smoke 通过，Windows 已实现能力经用户确认验收，DLL 重建与通知区的逐项命令结果未补录。

每个模块使用 [执行册模板](modules/_template.md)，保持实现进度与验证状态分开：
实现进度为“未开始 / 部分实现 / 实现齐备”；验证记录分别列单元、fake 契约、真实集成、
长期观察的通过 / 失败 / 未运行及证据。**“完成”要求实现齐备且该模块的真实用户闭环验收通过。**

每个实现切片先写可观察结果和失败条件，有风险的行为先固定输入与期望，再做最小实现、
契约测试、真实接入。纯前端偏好等无需原生能力的功能可用实际持久化交互验收；
涉及 OS 的行为必须在真实 macOS 上验收。不得用 mock 截图或心跳代替捕获证明。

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
| ui-bridge | preferences | 05 §5.5.5；生成 DTO、薄 wrapper、事件订阅与错误解析、前端测试运行器；各功能接入自己的绑定 | 所有界面；G-host 已于 2026-09-22 实测验收，正式扩张已解锁 |
| time | timeline | 03 §3.2/3.5；4 点逻辑日、日历日、时钟串、周边界、五时区夹具与属性测试按子能力验收 | recording 日期消费者、daily / weekly 及查询 |
| host | recording | 06 §6.6；窗口、状态栏、激活策略；G-host 实机证据已于 2026-09-22 实测验收 | 各模块的大规模 UI 扩张；不要求 timeline 已完成 |
| capture | recording | 05 §5.7；单次 Capture fake / 真实契约、隐私双保护、原子 JPEG、pending 对账；真实落库需 db-core | timeline 的帧输入、data 的后续媒体生命周期 |
| media-read | recording | 03 §3.4、05 §5.7；分段格式决策、探测、单帧与批量解码；IT-2/3/4 与崩溃夹具 | timeline 帧条及资源处理器、data 恢复与清理 |
| provider-client | providers | 05 §5.6.4；文本 / 图片 / JSON Schema、三种原生协议（openai / openai_responses / anthropic）、路由、取消、错误与重试、Secrets、纯元数据审计；匿名 TLS HTTP 夹具后再做用户配置服务的真实测试 | timeline 分析、daily 文本生成 |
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

| 门禁 | 限制的工作 | 仍可推进 | 解锁证据 |
|---|---|---|---|
| G-host 宿主 | 大规模 UI 扩张、宣称常驻录制可用 | 限时一周的宿主探针、核心逻辑、契约与必要验证界面 | 真实 macOS：关窗后至少 10 分钟进程存活且**持续离散捕获**，状态栏重开、激活策略切换；IT-14；心跳仅是前置探针。09-22 / 09-26 历史验收保留，后续已实现增量于 10-13 用户确认已验收（无逐项运行记录），大规模 UI 扩张解锁 |
| G-native 原生与身份 | 未决能力的大规模原生实现、对应正式身份声明 | 候选实验、fake、与实现形态无关的消费者 | 原生已实现能力及后续通知 / 更新增量、授权 / 密钥、真实安装升级与原列待验收正式身份于 10-13 用户确认已验收；未附逐项运行或签名核验记录，证书 / 公证 / CI 材料本轮未独立核验，见 §9.1.1 |
| G-data 真实数据接入 | 将未验证链路用于真实记录或宣称数据安全 | 匿名夹具、受控集成实验、其他独立能力 | 隐私双保护、唯一 writer / capture owner、连接层只读、pending 对账、幂等提交与媒体恢复；对应 DB / IT / MC 测试。**已于 2026-09-22 经用户实测验收（无逐项运行记录）** |
| G-core 可移植核心 | 合入破坏纯 Go 或 Linux 核心门禁的变更 | 隔离实验、定位失败及重新决策 | 08 §8.8 的构建、测试、契约门禁；SQLite 实验失败不得自动切换为 cgo 驱动（持续性不变式，非一次性验收） |
| G-loop 用户闭环 | 标记录制到自动时间线闭环验收完成 | 单模块验收、故障修复、其他模块开发 | 真实配置 provider，连续 7 天自用，无未解释捕获缺口，失败可见且可操作。**已于 2026-09-22 经用户实测验收（无逐项运行记录）** |
| G-stability 长期稳定性 | 宣称长时间 / 边界稳定性完成 | 模块交付、累计观察和修复 | 长期观察及后续已实现增量于 10-13 用户确认已验收，无逐项时长 / 测量值；08 §8.6.5 的 14 天、DST、跨周与 A/B 仍作为复核要求，不据确认虚构各窗口数据 |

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
| 持久化设置 | db-core + settings-store + settings-access + 一个功能分区 | 保存 → 事件 → 重拉 → 重启读回；无双写、密钥泄漏。Go 侧四段已就绪并通过单元验证；前端功能分区接入与真实重启交互已于 2026-09-22 经用户实测验收（无逐项运行记录） |
| 安全录制 | host + capture + media-read + db-core | IT-1–14 相关路径、MC 矩阵；真实帧可读、可恢复、可清理 |
| 自动时间线 | capture + provider-client + time + cards | 帧 → 分批 → 分析 → 卡片 → UI；G-loop，解析错误计数、重试不重复 |
| 洞察消费 | cards + time，daily 另需文本生成 / 通知 | 每日 / 每周可分别验收；日期、分类和空态正确 |
| 安装与升级 | 已完成的发布范围模块 + update | 干净机器安装授权到首条时间线、真实升级保留数据与身份、停止路径收尾 |

每条证据写日期、commit、环境、命令 / 人工步骤、输入夹具、期望、实际结果及限制；
敏感画面和密钥不入库。模块执行册保存自身证据，公共表链接它，避免多处维护通过状态。
发布只收集已完成模块及验证记录，不决定开工顺序；未经明确要求不生成或发布 release 产物。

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
05 §5.5.1 给出每个绑定的负责模块与接入条件；05 §5.10.3 的公共契约由能力负责人维护、
消费者执行。UI shell 的遗留测试和 wrapper 归 preferences，不再作为独立阶段。
卡片审阅判定（`card_reviews`）与摘要拇指评分（`card_ratings`）已由 timeline 的卡片审阅流与
详情页接入；其他未有完整用户交互 / 绑定的
目标数据仍归各模块设计跟踪，必须补齐范围与契约后才实现，不能仅因 03 列了表就暴露新功能。

## 9.8 待定设计清单

本清单是尚未定或需追认的设计决策；标 **已决定** 的给出结论与依据。截止点是首次需要该决策的
实现 / 接入动作，不是日历版本。**多平台适配相关项（#1 / #18 / #21 / #24）已提上日程**，
须尽快落各自决策记录并按 G-host / G-native 门禁推进，不再无限期搁置。

| # | 待定项 | 负责模块 / 决定者 | 必须决定的时机与规范 |
|---|---|---|---|
| 1 | 平台适配形态及宿主 | recording / 工程，delivery 协作 | 大规模原生实现前；06 §6.6、G-host/G-native |
| 2 | 屏幕捕获方式 | recording / 工程 | **已决定**：macOS 用 ScreenCaptureKit 离散单帧截图（`CaptureOnce`，无持续流），Windows 用 DXGI/WGC，见 [v2 实现与调用](decisions/recording-screen-capture-v2.md) 与 [跨平台规格](decisions/recording-screen-capture.md)；适配形态本身仍是 #1 |
| 3 | 系统事件订阅方式 | recording / 工程 | 恢复状态机真实接入前；06 §6.2 |
| 4 | 钥匙串访问方式与身份 | providers / 工程，delivery 协作 | **访问方式已决定**：macOS 用 `security` CLI，Windows 用 Credential Manager，Linux 用 Secret Service / `secret-tool`，见 [macOS 决策](decisions/providers-secrets-keychain.md) 与 [Linux 决策](decisions/providers-secrets-linux.md)；签名、升级与真实桌面身份行为仍属 G-native |
| 5 | 状态栏与激活策略 | recording / 工程 | G-host 已于 2026-09-22 实测验收；正式形态仍待定，需尽快落决策记录 |
| 6 | 适配协议（若进程外） | recording / 工程 | 两侧实现前；05 §5.8 |
| 7 | 分段容器与编码格式 | recording / 工程 | **已决定**：Dayflow 式 HEVC 帧段（捕获时直接追加，免 JPEG staging），见 [decisions/recording-frame-segments-hevc.md](decisions/recording-frame-segments-hevc.md)；按其 §5 切片实现，G-host 已于 2026-09-22 实测验收 |
| 8 | 帧解码与视频合成 | recording / 工程协调，timeline 消费 | 分别在 media-read / EncodeVideo 实现前；06 §6.2 |
| 9 | 自动更新链路 | delivery / 工程 | **GitHub Actions 发布自动化已实现**：Release 发布后补齐两端安装器；正式版在资产齐备并签名后上传 appcast。客户端仍采用 macOS Sparkle 2 / Windows WinSparkle + NSIS，见 [macOS 决策](decisions/delivery-auto-update.md)与 [Windows 决策](decisions/delivery-auto-update-windows.md)；真实升级状态单列于 delivery |
| 10 | 数据库备份保留份数 | data / 工程 | **已决定：7 份**，见 [decisions/data-backup-retention.md](decisions/data-backup-retention.md) |
| 11 | 解析失败的提示与处置体验 | timeline / 产品 | 时间线失败交互实现前；禁止静默丢弃已是硬约束 |
| 12 | 统一重试后的用户可观察行为 | timeline / 产品，providers 协作 | 重试入口与策略接入前 |
| 13 | 每周丰富图表与 DTO 子模型 | weekly / 产品 + 设计 | 热力图、应用关系或流向图进入范围前；现有聚合首屏不扩 DTO，见 05 §5.11 |
| 14 | 导出与批量删除入口 | data / 产品 | 新入口实现前；不据此自动扩大范围 |
| 15 | llm_calls 与卡片留存上限 | data / 产品 | 相关留存策略实现前；07 §7.6 |
| 16 | 已实现的 Chat 是否单独分期交付 | delivery / 范围 | **已决定（2026-11-30）**：不以版本号分期划定交付范围，Chat 与其他模块一样按实现与验证状态描述，见 [modules/chat](modules/chat.md) |
| 17 | apiRevision 的生产检查 | preferences / 工程 | 前后端版本不一致处理接入前；05 §5.10 |
| 18 | Windows 发布范围 | delivery / 范围，recording 提供证据 | 已实现 DXGI/WGC、通知区 / 系统事件、锁、NSIS、通知、目录迁移与安装升级及原待验收身份于 10-13 用户确认已验收（无逐项记录）；Authenticode 材料本轮未独立核验，发布授权仍须用户明确给出。[WC](08-testing-strategy.md#863-wc真实-windows-捕获矩阵)、[WD](08-testing-strategy.md#864-wd真实-windows-分发矩阵)与 DB-8 保留为可复核矩阵，不倒填命令结果 |
| 19 | 每日摘要 / 日记 summary 的生成触发、刷新与失败交互 | daily / 产品 + 工程 | 生成切片实现前；若新增绑定先补 05 与双侧契约，不假定现有查询方法就是生成入口 |
| 20 | 多显示器是否恢复"跟随光标的活跃显示器" | recording / 产品 + 工程 | 多显示器支持进入范围前；当前冻结为系统主显示器（[04 §4.1.2](04-data-flow.md#412-只截一块显示器系统主显示器)），改动会给端口加字段和跨调用状态 |
| 21 | Windows 截图是否合成鼠标指针 | recording / 工程 | **已决定**：ABI 将 `ShowsCursor` 定为平台尽力而为；Windows 当前不合成指针（Desktop Duplication 不含指针），置位记为 no-op 且文档化，指针合成留作后续可选增强。见 [Windows 决策记录 §3](decisions/recording-screen-capture-windows.md#3-与-macos-的差异四条不能忽略) |
| 22 | MCP 传输与进程模型（stdio 子进程 vs 宿主内 HTTP；工具粒度与审计来源标记随之一并定） | agent / 工程，delivery 协作 | **已决定并实现**：stdio `daygo mcp`，五读六写，读走只读 DB、写走 socket；来源封闭为 `agent.sock` / `cli` / `mcp`，只为审计标签。见 [决策](decisions/agent-mcp-transport.md)与 [05 §5.9.3](05-interface-contract.md#593-mcp-服务器)。已实现面与真实客户端闭环于 09-26 用户确认已验收（无客户端版本 / 逐项记录）；search 与 Windows 终端 CLI 未实现 |
| 23 | Chat 会话模型、流式输出、消息留存与 provider 路由 | chat / 产品 + 工程 | **会话模型、流式、provider 路由已决定**：多会话、原子消息、会话级 provider 选择（必选，新会话默认路由链首位，不回退），见 [decisions/chat-session-model.md](decisions/chat-session-model.md)；消息留存与审计来源标记仍待定，与 #15 / #22 一并定 |
| 24 | Linux 适配器形态 | recording / 工程，delivery 协作 | **已排期**。Linux 桌面壳与构建入口已有初级适配；Secrets 已决定使用 Secret Service / `secret-tool`，见 [Secret Service 决策](decisions/providers-secrets-linux.md)。Capture / System / 状态栏与发布包形态见 [Linux 截图决策](decisions/recording-screen-capture-linux.md)（X11 vs Wayland、Portal 接口及 deb / rpm / AppImage 取舍，逐项决策中）|
| 25 | Windows 终端 CLI 入口（发布构建为 `-H windowsgui` GUI 子系统，终端无输出；候选：随安装包附带控制台子系统的 `daygo-cli.exe`，或维持仅 MCP） | agent / 工程，delivery 协作 | **待定设计**（2026-09-25 用户确认暂缓）。当前 Windows 设置页只提供 MCP 配置、不展示 CLI；决策前不改安装包内容。见 [agent 执行册](modules/agent.md) |
| 26 | play 小游戏范围：玩法选型、是否随应用提供、`play.enabled` 默认值与可选扩展「今日拼图」 | delivery / 范围，play 协作 | **提议，待用户确认**。候选与调研见 [决策记录](decisions/play-game-style.md)，策划案见 [play 执行册](modules/play.md)；确认前不实现代码、迁移或绑定 |

决定写入 `docs/decisions/<module>-<topic>.md`，记录候选、实验、结果、边界与回退，
同步相应公共规范。无证据不标为已决定。捕获旧文档路径仅保留历史跳转。

## 9.9 开始与结束一次工作

1. 选择功能模块及具体能力，读执行册与引用的公共规范，检查代码事实及阻塞条件。
2. 写出本次输入、可观察结果、失败条件和最小切片；有风险先补匿名夹具。
3. 按契约实现并验证；共享边界的小提交依次合入，其他模块按已确认契约继续推进。
4. 更新模块证据、能力接入状态与待决项；保持“fake 通过”和“真实集成通过”分开。
5. 完成一个内部一致、可独立验证的成果后提交；报告模块 / 能力、命令及结果、限制与回退。

不为贴合功能执行册而迁移现有代码目录；功能模块是协作单位，02 的技术分层仍然适用。
