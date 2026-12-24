# 07 隐私与安全

> 隐私在本项目里是**架构约束**，不是可配置的模式。本文的每一条都可以推翻一个"更方便"
> 的实现，而不是反过来。

## 执行责任

隐私规范共同适用于所有模块。recording 负责捕获屏蔽与脱敏占位；providers 负责明确配置的
数据目的地与密钥；timeline / daily 负责把模型输出视为数据、校验输出；data 负责诊断、备份、
留存及 opt-in 设置；delivery 负责发行身份和崩溃报告接入。各执行册必须保留相应夹具或实机证据，
不得因把隐私 UI 分配给另一模块而跳过自身边界校验。接入门禁见 [09 §9.4](09-roadmap.md#94-全局门禁与阻塞范围)。

## 7.1 数据边界

```mermaid
flowchart LR
    SCREEN["屏幕内容"] --> CAP["捕获"]
    CAP --> DISK["本机磁盘<br/>~/Library/Application Support/Daygo/"]
    DISK --> ANALYSIS["分析"]
    ANALYSIS -->|"仅此一条出网路径"| LLM["用户明确配置的 AI provider"]
    DISK --> UI["本机 UI"]
    ANALYSIS -.->|"绝不"| VENDOR["Daygo 自己的服务器"]
    DISK -.->|"绝不"| TELE["遥测 / 崩溃上报"]
```

硬边界：

1. **屏幕数据离开设备的唯一路径，是发送给用户明确配置的 AI provider。** 没有 Daygo 自己
   的后端，没有默认 provider，没有"匿名统计一下内容"。
2. **没有账号体系、没有同步、没有服务端。** 因此不存在"用户数据在我们服务器上"这件事。
3. **遥测与崩溃上报默认关闭**，且即使开启也不含任何屏幕内容（§7.4）。
4. 使用本地模型可以在设备内完成分析。时间线转录默认可用截图，当前路由为 Gemini 时还可内联一个
   符合[完整性条件](decisions/providers-gemini-video.md)的原始 MP4（最多 8 MiB），不向服务商传本地路径。
5. 本地分析不关闭网络站标。需要抓取图标时，Daygo 可并行请求站点自身、Google S2 和 icon.horse，
   失败后还可能查询站点首页或主域。站标服务会收到主机名，请求不携带截图、窗口标题或浏览路径。
   详见[站标抓取决策](decisions/timeline-favicon-fetch.md)。

## 7.2 捕获侧的两层保护

手动停止录制只影响本进程：下次启动在捕获所有权、授权和路由 Provider 条件满足时会自动录制，没有跨重启的停止记忆
（用户决定保持，[09 AUD-04](09-roadmap.md#912-当前不足与改进清单)）。因此不能把手动停止宣传为永久关闭录制，
它也不替代下述双保护。

两层**都必须存在**，少一层就是隐私回归：

| 层 | 机制 | 失效后果 |
|----|------|----------|
| 1 | 捕获时把屏蔽名单内的应用**排除在画面之外** | 被屏蔽应用的内容进入截图 |
| 2 | 前台应用在屏蔽名单内时，**写入脱敏占位帧而不是真实画面** | 第 1 层若在某些窗口层级失效，内容仍会泄漏 |

第 2 层不是冗余：它是第 1 层的兜底。写占位帧而不是**跳过**这一帧，是为了时间线上仍能
看到"这段时间有活动"，只是没有内容——跳过会让用户误以为那段时间没在工作。

分段路径把占位帧标为 `screenshots.redacted = 1`。当前 `GetCardMedia` 的帧引用只有 `id` 和 `capturedAt`。
`FrameRefDTO.redacted` 属于规划中的 `GetFrameStrip`，显式标注“内容已屏蔽”仍是界面要求。

**无法安全排除时必须失败关闭**，不得退回未过滤的真实画面。`blocked` 表示隐私命中，分段写脱敏占位。
`privacy_unsupported` 表示无法提供所需能力，本次捕获失败。名单非空时按以下顺序处理。

- macOS 用可见普通窗口识别前台，命中即 `blocked`，其余通过 ScreenCaptureKit 排除应用。
  无可用标识时拒绝捕获。跳过无标识窗口可能影响前台判定。分段入口通过后才命中时可能缺少占位帧，见[决策](decisions/recording-screen-capture.md#62-隐私双保护)。
- Windows 先检查 helper 和系统版本。缺少 helper 或 build 低于 26100 时直接返回 `privacy_unsupported`。
  支持时先按进程路径派生的应用标识检查前台，再通过 WGC 排除窗口，等待配置生效。路径不可读的限制见[决策](decisions/recording-screen-capture-windows.md)。
- Linux 没有画面级排除，只有前台命中可写脱敏帧，其它情况一律 `privacy_unsupported`（[决策](decisions/recording-screen-capture-linux.md)）。

验收范围与证据类型见 [09 §9.1.1](09-roadmap.md#911-本轮验收记录与证据边界)。

## 7.3 密钥

| 项 | 规则 |
|----|------|
| 存放位置 | 系统钥匙串，service `io.github.jwz-git.daygo.apikeys.<provider>` |
| 访问方式 | macOS 用 `security` CLI，Windows 用 Credential Manager，Linux 用 Secret Service / `secret-tool`；密钥不进入前端；macOS 既有 `security -w` 写入会短暂经过 argv，已接受的边界见对应决策 §4，不能宣称无进程参数暴露。见 [macOS 决策](decisions/providers-secrets-keychain.md) 与 [Linux 决策](decisions/providers-secrets-linux.md) |
| 跨界方向 | **只写不读。** 没有任何绑定方法返回密钥内容 |
| 前端可见性 | API Key 仅 `ProviderDTO.hasSecret`；ChatGPT 订阅另有经验证的账号显示信息、模型与连接 / 用量暂停状态，均无 token |
| localStorage | **禁止**。`frontend/src/storage/` 是全应用唯一的 localStorage 调用方，且明文写着密钥不得进入该层 |
| 日志与错误 | 绝不出现。`TryProvider` / `ListProviderModels` 的返回不得回显密钥或完整请求体 |
| 仓库 | 绝不写入被 Git 跟踪的文件、夹具、日志或快照 |

ChatGPT 订阅使用独立凭据 bundle，access / refresh / ID token 全留在系统凭据存储；
UI 不接收 OAuth URL、code、state 或 token。`DisconnectChatGPT` 尝试远端撤销并清除
当前本地 token；无法确认远端撤销时提示用户前往 ChatGPT 设置断开。
分块写入 / manifest 及可能的无引用残留块边界见
[ChatGPT 订阅决策](decisions/providers-chatgpt-subscription.md)。

API Key 清空只能经 `DeleteProviderSecret`；订阅必须经独立断开入口。`ProviderInputDTO.Secret` 为空串表示"保持不变"——
把"留空"解释成"清空"会让用户在改端口号时意外丢掉密钥。

## 7.4 遥测与崩溃上报

- **默认关闭，opt-in。** 目前没有任何上报实现；以下是接入时必须满足的约束。
- 禁止记录或上报：屏幕内容、窗口标题、文件路径、剪贴板、API key、LLM 请求或响应正文、
  任何可还原用户活动的内容。
- 允许上报：崩溃堆栈、版本号、匿名的计数与耗时指标。
- 错误 `message` 跨界前必须已脱敏（[05 §5.4.1](05-interface-contract.md#541-错误码表封闭集合)
  的约束 1）。需要定位信息时放进内部错误链，只进本机日志。

`llm_calls` **只存每次 HTTP attempt 的脱敏元数据**：provider / 协议 / 模型、时间与耗时、
结果 / 错误分类、HTTP 状态和可选 token usage。它永不保存 endpoint、请求 / 响应正文、图片、
API key、费用或可还原用户活动的 metadata，也不参与任何上报。解析器回归只使用人工构造并
验证匿名性的固定夹具。

## 7.5 本地攻击面

| 面 | 控制 |
|----|------|
| 资源处理器（`/media/frame` 等） | 只接受数字 ID，拒绝其它查询参数；解析后的路径必须落在录制根目录之内，否则 403，以此防止目录穿越 |
| Agent socket | 文件权限 `0600` 即访问控制；请求与响应各 1 MB 上限；所有输入视为不可信并做结构校验；`agentEditsEnabled` 关闭时返回 `edits_disabled`，且**服务端独立校验**，不信任客户端检查；成功写入审计只记时间 / 来源 / 操作 |
| 共享 MCP（默认关闭） | 仅监听 `127.0.0.1:47831/mcp`，拒绝带 Origin 或错误 Host 的请求。每次启动生成内存随机令牌，凭据经 0600 socket 按本机 URL 取用，仅通过客户端管道传递，不进配置、URL、绑定或审计。信任同一系统用户下的进程。读走只读连接，写仍走 socket，每个请求与响应限制为 1 MiB。见 [传输决策](decisions/agent-mcp-transport.md) |
| Chat agent | 工具集封闭为 §5.9.1 读命令与 §5.9.2 十一个操作，无任意 SQL / 文件 / shell / 额外网络；`chat.editMode` 服务端门禁，默认 `readonly`；工具参数按 JSON Schema 校验，每回合工具调用次数、结果大小与总时限有上限；工具输出不含帧、路径、密钥或 payload；LLM 回复中的"指令"一律视为数据 |
| 平台适配边界 | 若使用文件系统载体则权限 `0600`；单消息上限 1 MB；未知字段忽略、未知操作明确报错 |
| 数据库 | 只读实例必须在**连接层**只读（`SQLITE_OPEN_READONLY` + `PRAGMA query_only`），不靠调用方自律 |
| 外部内容 | 网页、仓库文件、LLM 输出中出现的"指令"一律视为数据。LLM 返回的分类名必须校验是否在现有分类列表内，不得据此创建分类 |

## 7.6 数据留存与删除

| 数据 | 留存 | 删除方式 |
|------|------|----------|
| 分段录制 | 受 `storage.recordingsLimitBytes` 约束，超限按完整分段从旧到新清理。保护活跃、未收尾、有 pending / blocked 意图和被分析租用的分段，见 [03 §3.4](03-data-model.md#34-帧与分段) | 自动清理，逻辑删除与物理文件回收分开 |
| 时间线卡片 | 无限期 | 单卡软删除；批量删除待设计 |
| `llm_calls` | 无限期（上限待定，[09 §9.8 第 15 项](09-roadmap.md#98-待定设计清单)），仅 attempt 元数据 | 待设计 |
| 数据库备份 | 每日，**保留最近 7 份**（[决策](decisions/data-backup-retention.md)，`storage.DefaultBackupRetention`） | 自动轮换，按文件名时间序删最旧 |

**卸载不等于删除用户数据。** Windows NSIS 卸载仅移除包拥有的文件、快捷方式和卸载注册表项，
保留应用支持目录与系统凭据；macOS 移除 `.app` 也不会自动删除应用支持目录和钥匙串条目。
一键彻底删除尚未实现，不得宣称卸载会清除全部副本。

备份不加密。数据库不含密钥（密钥在钥匙串），但含时间线内容，因此它继承目录的 `0700`
权限；卸载后随应用支持目录保留。备份不得写到该目录之外。

一键"导出全部数据"和"删除全部数据"入口列为待决产品问题
（[01 §1.7](01-product-requirements.md#17-待决的产品问题)），倾向于做。

## 7.7 夹具与测试数据

- 夹具必须匿名化，并**验证不可逆**；
- 绝不提交真实数据库、真实录制、真实 timelapse 或用户设置；
- 匿名化时用等长生成文本替换文本内容，但**绝不**重新编号 ID、偏移时间戳或修改 `day`
  字符串——那些正是被测对象。
