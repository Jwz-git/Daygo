# agent — 对外程序化接口（CLI / agent.sock / MCP）

> 公共执行规则和门禁见 [09](../09-roadmap.md)，字段级契约唯一出处是
> [05 §5.9](../05-interface-contract.md#59-b6对外接口)。

## 用户结果与范围

用户与外部 agent 通过程序化接口使用 Daygo：`daygo` CLI 查询状态、时间线 / 日报 / 周报 /
分类与计划；受控写入通道（`agent.sock`）修改卡片、分类、目标与计划；MCP 客户端
（Claude Desktop、Claude Code 等）把 Daygo 当作工具源完成同样的读与授权内写入。

负责 [01](../01-product-requirements.md) 的 agent 相关用户故事与 05 §5.9 全部契约；
包含所需的 Go 服务、`internal/storage` 查询复用、CLI 可执行、socket 服务与 MCP 实现，不改变技术分层。

非目标：不提供自有后端或远程访问；不暴露原始帧、分段路径或 LLM payload；不引入绑定层与
§5.9.2 操作集之外的写能力；不做团队 / 多人视角。

依据：[05 §5.9](../05-interface-contract.md#59-b6对外接口)、
[03 §3.1](../03-data-model.md#31-磁盘布局)（agent.sock 布局与权限）、
[07](../07-privacy-security.md)、[02 B6 边界](../02-architecture.md)、
[MCP 传输决策](../decisions/agent-mcp-transport.md)。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 09-26 / 10-13 / 11-30 的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| CLI | `internal/agentcli`，经 `cmd/daygo` 子命令路由：读命令 status / timeline / card / daily / weekly / categories / plan 走只读库；`write <operation> '<json>'` 经 `agent.sock`，不直连数据库；错误码映射退出码，用法错误不拨号，宿主未运行时退出 1 | 夹具；用户确认 |
| agentbridge | 0600 socket、一行请求一行响应、1 MiB 帧上限、最多 16 路并发、每连接 10 秒预算、封闭错误码、服务端独立校验 `agentEditsEnabled`（默认关）、`source` 来源标记（`agent.sock` / `cli` / `mcp`）与 `agent-writes.log`（只记时间 / 来源 / 操作，不记参数） | 双端协议夹具；用户确认。11-21 并发 / deadline 上限只有匿名夹具 |
| 宿主接线 | `app.Run` 仅在读写实例上监听 `<支持目录>/agent.sock`；handler 先用 chat 工具的严格 schema 校验参数，再交给与 chat 同源的共享执行器，因此同校验、同事件（UI 自动刷新） | 同源断言；用户确认 |
| 共享 MCP | 设置 `system.mcpHttpEnabled` 默认关。仅主实例在本机提供无状态 Streamable HTTP，六读十一写，进程内共用只读连接池，写仍经 socket。每次启动轮换内存凭据，Claude Code 连接时用 `mcp-headers` 短命令获取授权头 | 匿名宿主夹具覆盖开关、读写门禁、事件与审计、并发、取消、端口占用和凭据轮换。macOS 上分别以 Claude Code 2.1.334 和 Claude Desktop 所带 2.1.345 / 2.1.347 运行四路隔离 `claude mcp list`，均连接同一端点。未验证真实桌面多日运行 |
| 兼容 MCP | `daygo mcp` stdio 服务，六读十一写（含 `card_merge` 与计划四项写、`plan` 读），读走只读库、写走 socket；单行上限 1 MiB，超限行分块丢弃后可继续读下一条，处理串行 | schema / stdio 转发夹具；真实客户端往返与合并卡片流程用户确认 |
| 设置页「Agent 访问」 | `GetAgentConnection` 返回可执行文件绝对路径、socket 状态与实际监听的本机 URL。页面提供共享服务开关、Claude Code HTTP 配置、兼容 stdio 配置与 CLI 示例，不假定 `daygo` 在 PATH；路径位于 App Translocation 或 `/Volumes/` 时提示先移入「应用程序」；外部修改开关无分组标题 | 前端夹具（MCP 配置 / shell 引号 / DTO 解析）。用户确认只覆盖原 stdio 界面 |
| Windows | Wails 生产构建默认 `-H windowsgui`，终端得不到输出，因此设置页只提供 MCP 配置、不展示 CLI；管道 MCP 与 AF_UNIX `agent.sock` 已实现 | 09-26 用户确认，未附逐项真机记录 |

**未实现**：search（语义随 timeline 搜索一并定）、Windows 终端 CLI（§9.8 #25）、对外接口的诊断计数（AUD-07）。

## 能力与跨层职责

| 输入能力 / 契约 | 负责模块 | 可独立推进 / fake 可证明什么 | 真实接入状态 |
|---|---|---|---|
| cards / time（查询、`day` 边界） | timeline | 匿名卡片库上的 CLI 读命令与 JSON 输出契约测试 | 已达成 |
| 日记 / 目标 / 计划 repository | daily / plan | 写操作在夹具库上的双端协议测试 | 已达成 |
| settings-access（`agentEditsEnabled`） | preferences | 门禁拒绝路径的协议测试 | 已达成 |
| db-core（只读连接） | data | CLI 直连只读模式（`query_only` 回读） | 已达成 |
| 写入服务路径 | timeline / daily / plan | 绑定层与 agent 复用同一服务层的同源断言 | 已达成 |

输出能力：`agent-writes.log` 审计与对外 JSON 的 `schema_version` 信封。所有 SQL 在 internal/storage；
CLI 与 MCP 不打开第二个写连接，写一律经 `agent.sock` → 绑定层同路径。密钥、屏幕内容不进入任何对外输出。
`internal/agentbridge` 拥有 socket 帧协议、私有头握手与写门禁。CLI、stdio 与动态头助手由 `cmd/daygo` 分派，
共享 HTTP 由 `internal/app` 装配并控制生命周期。两种传输均使用 `internal/mcp` 的工具分派。

## 实验与失败条件

| 实验 / 风险 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| CLI JSON 契约 | 匿名夹具库 + `--json` 全命令 + `diff` 门禁 | `schema_version` 恒为 1、键序与空值规则稳定、错误走 stderr | 快照漂移、合计含 System、时间格式不一致失败 |
| socket 协议 | 双端测试：全部写操作、错误码封闭集、1 MiB 上限、畸形帧、`edits_disabled` | 服务端独立拒绝越权与超限；崩溃后 socket 可重建 | 客户端侧检查充当门禁、权限非 0600 失败 |
| 同源断言 | 绑定层与 agent 写路径对同一输入的副作用与事件对比 | 校验、事件、审计完全一致 | 任一路径绕过校验或漏发事件失败 |
| 真实 MCP 客户端闭环 | 外部 MCP 客户端配置 Daygo 为工具源，连续使用数天 | 读查询正确、写入后 UI 刷新、无越权操作 | fixture 协议测试不构成闭环证据 |

共享服务验收要求多会话连接同一个端点，不保留每会话子进程。连接探针不证明长期内存节省量或完整客户端写入。

## 实现切片与集成

1. search：与 timeline 搜索（AUD-07）一并定语义后再接 CLI / MCP / chat。
2. Windows 终端 CLI：先落 §9.8 #25 决策（是否附带 `daygo-cli.exe`）。
3. 诊断：对外接口的慢查询、错误分类计入 data 的诊断框架。

## 验收、阻塞与回退

完成要求：CLI / agent.sock / MCP 三面各自的契约测试通过，真实 MCP 客户端闭环验收，
写入同源断言通过。fake 协议测试不能证明真实客户端兼容性或 socket 长期稳定性。

已决（[决策记录](../decisions/agent-mcp-transport.md)）包括共享 HTTP、兼容 stdio、`daygo` 主二进制子命令、
逐命令工具粒度、`source` 审计来源标记。

回退时关闭共享服务并恢复原 stdio 配置。停用 `agentEditsEnabled` 可关闭全部外部写入。MCP / CLI 为纯增量面，移除不影响
捕获与分析；socket 删除重建无数据损失。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **协议与宿主**：`go test -race ./internal/app ./internal/agentcli ./internal/agentbridge ./internal/mcp`
  覆盖默认 `edits_disabled` → 开启后 `invalid_argument` → 写入落库、发事件、审计带 `source` → 关闭后再拒绝；
  CLI 经真实 socket 转发与退出码映射；`card_merge` 默认拒绝 / 开启合并 / 重放拒绝与脱敏审计；超限行拒绝后继续读下一条与处理器 deadline。
- **用户确认**：09-26 确认 CLI / socket / MCP 已实现面、真实客户端闭环与长期观察（未附客户端版本与逐日记录）；
  10-13 确认计划读写的真实客户端往返；11-30 确认合并卡片在真实客户端与 Wails 中的完整流程。
- **未验证**：共享 HTTP 在正式 Wails 窗口、Claude Desktop 长期会话和 Windows / Linux 客户端的行为，Windows 管道 MCP 与 AF_UNIX socket 的逐项真机记录；11-21 并发 / 行上限改动下的真实外部客户端。
