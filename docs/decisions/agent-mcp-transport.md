# agent MCP 传输与进程模型

## 1. 决策

支持 [Streamable HTTP](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports) 的 Claude Code 会话推荐共享宿主服务。仅持有写锁且已启动 `agent.sock` 的 Daygo 可按 `system.mcpHttpEnabled`（默认关闭）监听 `http://127.0.0.1:47831/mcp`。启动失败不改端口、不阻塞录制；设置页区分已启用和实际可用。关窗保持服务，关开关或退出宿主释放监听与只读连接。

## 2. 候选与取舍

- 本地观察到同一个 Claude Desktop 下有四个独立 Claude Code 会话，各自保持一个 `daygo mcp` 进程。该观察不代表其他客户端或任何固定内存开销。
- 共享 HTTP 消除每会话常驻子进程，代价是宿主必须在线、增加本地监听面、失去独立进程的故障隔离。使用无状态 JSON 响应，每条请求独立鉴权，不留会话表，不提供 SSE 推送。
- 保留 stdio 子命令与原配置，兼容只支持 stdio 的客户端及宿主离线时的只读查询。仅更换二进制不会把旧客户端配置自动改成 HTTP。
- 不提供公网、局域网或浏览器访问。拒绝带 Origin 的请求、非预期 Host、未认证与超限请求。不把长期凭据放进配置、URL、绑定、日志或前端。

## 3. 凭据与接入

每次启动监听重新随机生成仅驻内存的 Bearer 凭据。Claude Code 的 [headersHelper](https://code.claude.com/docs/en/mcp#use-dynamic-headers-for-custom-authentication) 在连接时短暂调用同一可执行文件的 `mcp-headers` 子命令，通过本用户的 0600 `agent.sock` 取当前请求头后退出。只为匹配本机地址的客户端输出。该握手独立于写操作，不进工具清单、写审计或 Wails 绑定。信任边界仍是当前系统用户，不能隔离同用户运行的程序。旧令牌在服务重启后失效。

## 4. 数据与权限

两种传输复用同一份六读十一写、`schema_version`、凌晨 4 点逻辑日和错误处理。HTTP 共享宿主数据库的独立只读连接，stdio 与 CLI 仍支持 `DAYGO_DB`。写入全部走 `agent.sock`，按请求校验 `agentEditsEnabled`、封闭操作与参数，再调用共享执行器。关闭写入并不关闭读面。工具不提供截图、文件路径、密钥或 LLM 原始载荷。

## 5. 审计与验证

两种传输的成功写入均记为 `source=mcp`，只记时间、来源与操作。来源标签不能用作授权。自动化与实机验证范围见 [agent 执行册](../modules/agent.md)，stdio 与共享 HTTP 的确认范围按 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界) 分别记录，多日桌面运行未验证。

## 6. 迁移与回退

在设置 → MCP / CLI 开启共享服务，替换 Claude Code 配置中已有的 `mcpServers.daygo` 项，保留其他服务并重新连接。保留旧命令条目仍会产生子进程。回退时关闭共享服务，恢复 `command` 与 `args: ["mcp"]` 的 stdio 配置。
