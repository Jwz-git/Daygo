# agent — 对外程序化接口（CLI / agent.sock / MCP）

> 公共执行规则和门禁见 [09](../09-roadmap.md)，字段级契约唯一出处是
> [05 §5.9](../05-interface-contract.md#59-b6对外接口)。

## 用户结果与范围

用户与外部 agent 通过程序化接口使用 Daygo：`daygo` CLI 查询时间线 / 日报 / 周报 /
分类与搜索；受控写入通道（`agent.sock`）修改卡片、分类与目标；MCP 客户端
（Claude Desktop、Claude Code 等）把 Daygo 当作工具源完成同样的读与授权内写入。

负责 [01](../01-product-requirements.md) 的 agent 相关用户故事与 05 §5.9 全部契约；
包含所需的 Go 服务、`internal/storage` 查询复用、CLI 可执行、socket 服务与 MCP 实现，
不改变技术分层。

非目标：不提供自有后端或远程访问（屏幕数据不离设备的原则不变）；不暴露原始帧、
分段路径或 LLM payload；不引入绑定层与 §5.9.2 操作集之外的写能力；不做团队 /
多人视角。基础实现已落，已实现面与真实客户端闭环于 09-26 用户确认已验收（无逐项记录）。

依据：[05 §5.9](../05-interface-contract.md#59-b6对外接口)、
[03 §3.1](../03-data-model.md#31-磁盘布局)（agent.sock 布局与权限）、
[07](../07-privacy-security.md)、[02 B6 边界](../02-architecture.md)。

## 当前状态与证据

2026-11-21 资源边界（基于 `306e9d2` 的 `test` 工作树，macOS arm64）：socket 最多接受 16 路并发，处理器沿用 10 秒连接预算。MCP 单行上限 1 MiB，超限行分块丢弃后可继续读下一条；stdio 处理仍串行。匿名夹具验证超限拒绝和下一条请求、处理器 deadline，`CGO_ENABLED=0 go test -race -count=1 ./internal/{chat,mcp,agentbridge}` 通过。真实外部客户端未运行。回退为撤销提交。

2026-10-13：新增 `card_merge` 写操作，CLI `daygo write card_merge` 与 MCP 写工具均经
现有 socket / 宿主执行器；沿用默认关闭的外部修改权限，不新增开关。读面六项、写面十一项，
合并约束与输出见 [05 §5.9.2](../05-interface-contract.md#592-agent-bridge写入通道)。
本次增量不由历史验收覆盖，自动化与限制见下方记录。

2026-10-13：MCP / CLI 设置页移除「访问权限」分组标题与说明；外部工具修改开关、
默认关闭和服务端权限校验保持原行为。验证见 [preferences 验证记录](preferences.md#验证记录)。

2026-10-13 审查补充：主程序直接分派 CLI / MCP，宿主已有 socket 与配置入口。
2026-11-30 起不以版本号分期划定范围，这些入口按实现与验证状态维护，原 AUD-05 关闭。
搜索及 Windows 终端 CLI 仍未实现，不因本次审查变成已交付能力（AUD-07）。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度：部分实现。

- CLI（`internal/agentcli`，经 `cmd/daygo` 子命令路由）：读命令 status / timeline / card /
  daily / weekly / categories 走只读库；`write <operation> '<json>'` 经 `agent.sock`，不直连数据库。
- agentbridge：0600 socket、一行请求一行响应、1 MB 上限、封闭错误码、服务端独立校验
  `agentEditsEnabled`、`source` 来源标记与 `agent-writes.log`（只记时间 / 来源 / 操作，不记参数）。
- 宿主接线：`app.Run` 仅在读写实例上监听 `<支持目录>/agent.sock`；handler 先用 chat 工具的
  严格 schema 校验参数，再交给与 chat 同源的共享执行器，因此同校验、同事件（UI 自动刷新）。
- MCP：`daygo mcp` stdio 服务，六读十一写（10-13 新增 `card_merge`）；计划工具（2026-10-03 随 [plan](plan.md) 增加 `plan` 读与 `plan_add` `plan_update` `plan_complete` `plan_delete`，基础提交 `4dac8b7`，已合入 `test`），读走只读库、写走 socket（[决策](../decisions/agent-mcp-transport.md)）。
- 设置页「Agent 访问」：`GetAgentConnection` 返回当前可执行文件绝对路径与 socket 是否在监听，
  页面据此给出可复制的 MCP 客户端配置和 CLI 读 / 写示例，不假定 `daygo` 在 PATH 上；
  路径位于 App Translocation 或磁盘映像（`/Volumes/`）时提示先移入「应用程序」，因为该路径重启即失效。
- 平台限制：Wails 在 Windows 生产构建中默认加 `-H windowsgui`，终端里运行得不到输出，
  因此 Windows 设置页只提供 MCP 配置、不展示 CLI；Windows 上经管道的 MCP 与 AF_UNIX `agent.sock`
  已实现面于 09-26 用户确认已验收，未附管道 / AF_UNIX 的逐项真机记录。

未完成：search、Windows 终端 CLI、对外接口的诊断计数。真实 MCP 客户端闭环与长期观察
于 09-26 用户确认已验收，未附客户端版本与逐日记录。

## 能力与跨层职责

| 输入能力 / 契约 | 负责模块 | 可独立推进 / fake 可证明什么 | 真实接入前置条件 |
|---|---|---|---|
| cards / time（查询、`day` 边界） | timeline | 匿名卡片库上的 CLI 读命令与 JSON 输出契约测试 | cards repository 与查询契约通过（★ 已达成存储层） |
| 日记 / 目标 repository | daily | `goal_set` 等写操作在夹具库上的双端协议测试 | daily 表与 repository 落盘 |
| settings-access（`agentEditsEnabled` 门禁） | preferences | 门禁拒绝路径的协议测试 | 设置变更事件已接 |
| db-core（只读连接） | data | CLI 直连只读模式（`query_only` 回读） | 已达成 |
| 写入服务路径 | timeline / daily | 同一服务层被绑定层与 agent 复用的同源断言 | 绑定层写方法实现后 |

输出能力：`agent-writes.log` 审计（`source` 来源标记：`agent.sock` / `cli` / `mcp`）；对外 JSON 的
`schema_version` 信封。所有 SQL 在 internal/storage；CLI 与 MCP 不打开第二个写连接，
写一律经 `agent.sock` → 绑定层同路径。密钥、屏幕内容不进入任何对外输出。

internal/agentbridge 拥有 socket 帧协议与门禁；CLI 与 MCP 都是 `cmd/daygo` 主二进制的子命令
（`internal/agentcli`、`internal/mcp`）；宿主侧 handler 与 `GetAgentConnection` 在 `internal/app`。

## 实验与失败条件

| 实验 / 风险 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| MCP 传输决策实验 | stdio 子进程（读只读 DB + 写走 socket）与宿主内 HTTP 两个最小探针：拉起、握手、一读一写 | 两候选的握手延迟、鉴权面、崩溃隔离可量化对比 | stdio 已按架构 / 隐私判据决定；HTTP 探针未实现，不声称有双候选量化对比；缺候选或回退即失败 |
| CLI JSON 契约 | 匿名夹具库 + `--json` 全命令 + `diff` 门禁 | `schema_version` 恒为 1、键序与空值规则稳定、错误走 stderr | 快照漂移、合计含 System、时间格式不一致失败 |
| socket 协议 | 双端测试：六个操作、错误码封闭集、1 MB 上限、畸形帧、`edits_disabled` | 服务端独立拒绝越权与超限；崩溃后 socket 可重建 | 客户端侧检查充当门禁、权限非 0600 失败 |
| 同源断言 | 绑定层与 agent 写路径对同一输入的副作用与事件对比 | 校验、事件、审计完全一致 | 任一路径绕过校验或漏发事件失败 |
| 真实 MCP 客户端闭环 | Claude Desktop / Claude Code 配置 Daygo 为工具源，连续使用数天 | 读查询正确、写入后 UI 刷新、无越权操作 | fixture 协议测试不构成闭环证据 |

## 实现切片与集成

1. **决策先行**：MCP 传输与进程模型落 `docs/decisions/agent-mcp-transport.md`（候选、
   探针数据、边界与回退），收敛 05 §5.9.3 的待定表。
2. CLI 只读命令：查询复用 cards / insight 聚合，`--json` 契约与快照测试先行；
   退出码与错误输出形状按 05 §5.9.1。
3. agentbridge：帧协议、错误码、大小上限、0600 权限、`edits_disabled` 服务端校验、
   `agent-writes.log`；双端协议测试（05 §5.10.3 已列）。
4. MCP 服务器：按决策实现工具面，读命令与 CLI 同源、写操作与 bridge 同集；
   真实 MCP 客户端接入验证。
5. 诊断与观测：对外接口的慢查询、错误分类计入 data 的诊断框架。

每个切片独立可验证；不要求 daily / weekly 的 UI 完成，但写操作依赖对应 repository 落盘。

## 验收、阻塞与回退

完成要求：CLI / agent.sock / MCP 三面各自的契约测试通过，真实 MCP 客户端闭环验收，
写入同源断言通过。fake 协议测试不能证明真实客户端兼容性或 socket 长期稳定性。

已决（[决策记录](../decisions/agent-mcp-transport.md)）：stdio 传输、`daygo` 主二进制子命令、
逐命令工具粒度、`source` 审计来源标记。待决：search 语义（随 timeline 搜索一并定）；
Windows 终端 CLI 入口（是否附带 `daygo-cli.exe`，[09 §9.8 #25](../09-roadmap.md#98-待定设计清单)）。

回退：停用 `agentEditsEnabled` 即关闭全部外部写入；MCP / CLI 为纯增量面，移除不影响
捕获与分析；socket 删除重建无数据损失。决策记录保留候选与回退路径。

## 验证记录

2026-10-13 合并卡片增量（`test`，基于 `f04a6ef` 工作树，macOS arm64）：CLI socket 转发、MCP schema / stdio 转发、匿名真实 socket 默认权限拒绝 / 开启合并 / 重放拒绝及脱敏审计均通过；未运行实际外部 MCP 客户端。
完整命令、输入 / 期望 / 实际结果、跳过项与回退边界见 [timeline 本次验证记录](timeline.md#验证记录)。
本次增量由自动化证明上述范围，不沿用此前用户确认作为真实闭环验收。
2026-11-30（对话时 `test` 位于 `2e2438a`，用户未说明所测构建）：用户确认合并卡片在真实客户端与 Wails 中的完整流程
满足需求，记为**用户确认已验收，未附逐项运行记录**。


2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
已实现 CLI / socket / MCP 面及新增计划读写的真实客户端往返，均记为**用户确认已验收，未附逐项运行记录**。
search 与 Windows 终端 CLI 仍未实现。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

| 日期 / commit / 环境 | 命令或人工步骤 / 输入 | 期望与实际结果 | 限制 / 下一步 |
|---|---|---|---|
| 2026-09-12（本册建立） | — | 未运行 | 仅契约与执行册；切片 1 前无代码可验证 |
| 2026-09-25 / 工作区 / macOS | `go test ./internal/app/ ./internal/agentcli/ ./internal/agentbridge/ ./internal/mcp/`；`npm --prefix frontend run test:unit` | 宿主夹具：默认 `edits_disabled` → 开启后非法参数 `invalid_argument` → `goal_set` 落库、发 `goal:updated`、审计带 `"source":"mcp"` → 关闭后再拒绝；CLI `write` 经真实 socket 转发、错误码映射退出码、用法错误不拨号、宿主未运行时退出 1；前端 MCP 配置 / shell 引号 / DTO 解析通过 | fake handler 与临时库，不代表真实 MCP 客户端兼容性；真实客户端闭环待做 |
