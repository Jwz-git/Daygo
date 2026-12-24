# Daygo 设计文档

> 本目录定义 Daygo 的目标规格、跨界契约、模块执行册与架构决策记录（ADR）。
> **规格不等于已实现**：当前实现进度、验收证据与已知缺口以 [09 功能模块路线](09-roadmap.md) 为准（[§9.1 模块总表](09-roadmap.md#91-模块总表) · [§9.1.1 验收记录与证据边界](09-roadmap.md#911-本轮验收记录与证据边界) · [§9.1.2 当前不足与改进清单](09-roadmap.md#912-当前不足与改进清单) · [§9.8 待定设计清单](09-roadmap.md#98-待定设计清单)）。
> 文档与代码冲突时，**以当前代码和可复现实验为准，并在同一 commit 内同步修正文档**。涉及应用身份、目录、凭据或 IPC 时核对 [AGENTS.md §8 冻结身份标识](../AGENTS.md#8-冻结身份标识)。

---

## 文档索引

| # | 文档 | 覆盖内容 |
|---|---|---|
| 01 | [产品需求](01-product-requirements.md) | 目标用户、核心问题、能力范围与非目标 |
| 02 | [架构设计](02-architecture.md) | 分层架构、依赖方向与目录边界 |
| 03 | [数据模型](03-data-model.md) | SQLite 表结构、4 点逻辑日、分段存储与设置项 |
| 04 | [数据流](04-data-flow.md) | 捕获 → 存储 → 分析 → 呈现的端到端流程与常量 |
| 05 | [接口契约](05-interface-contract.md) | Wails 绑定、DTO、事件、错误码与平台端口 |
| 06 | [原生集成](06-native-integration.md) | 平台能力需求、Go 端口契约与各平台实现状态 |
| 07 | [隐私与安全](07-privacy-security.md) | 数据出境边界、凭据存储、遥测与 IPC 安全模型 |
| 08 | [测试策略](08-testing-strategy.md) | 各层验证方式、匿名夹具与提交门禁 |
| 09 | [功能模块路线](09-roadmap.md) | 模块现状、能力依赖、验收门禁、证据边界与待定项 |
| 10 | [风险登记](10-risks.md) | 已识别风险、触发条件与缓解措施 |

---

## 功能模块执行册

开始任务前，先在 [模块总表](09-roadmap.md#91-模块总表) 确认目标能力与门禁，再阅读对应执行册和公共规格。新增执行册沿用 [执行册模板](modules/_template.md)。

| 模块 | 职责与用户结果 | 状态 |
|---|---|---|
| [recording](modules/recording.md) | 常驻录制、授权、暂停、系统事件、隐私屏蔽与分段恢复 | 部分实现 |
| [providers](modules/providers.md) | AI 服务配置（API Key / ChatGPT 订阅）、密钥、回退链与模型试用 | 部分实现 |
| [timeline](modules/timeline.md) | 自动时间线、分类、原始帧回放、编辑、重处理与卡片合并 | 部分实现 |
| [daily](modules/daily.md) | 每日工作流、站会摘要、日记、目标与日记提醒通知 | 部分实现 |
| [weekly](modules/weekly.md) | 周工作流、热力图、分类占比、时间流向与 Token 图表 | 部分实现 |
| [data](modules/data.md) | 数据库基础、实例锁、备份恢复、磁盘上限清理与诊断 | 部分实现 |
| [preferences](modules/preferences.md) | 外观、九语言 i18n、通用设置容器与前端基础接入 | 部分实现 |
| [delivery](modules/delivery.md) | 签名身份、首次引导、安装包与 Sparkle / WinSparkle 自动更新 | 部分实现 |
| [plan](modules/plan.md) | 今日计划时间块、完成标记与开始 / 分心系统通知 | 部分实现 |
| [agent](modules/agent.md) | CLI 查询、`agent.sock` 受控写入、共享 HTTP 与 stdio MCP | 部分实现 |
| [chat](modules/chat.md) | 应用内自然语言问答与沙箱内受控编辑 | 部分实现 |
| [play](modules/play.md) | 由当日 / 当周卡片生成的拼岛休闲小游戏 | 仅策划案，未开始 |

---

## 决策记录（ADR）

`docs/decisions/<module>-<topic>.md` 记录候选方案、实验证据、已定边界与回退路径；无验证证据不标「已决定」。

本索引只标注决策状态与是否落地；用户确认范围、签名材料与证据边界统一见
[09 §9.1.1](09-roadmap.md#911-本轮验收记录与证据边界)，历史的失败 / 跳过 / 未运行结果不倒填为通过。

### 宿主、捕获与存储

| 决策 | 状态 | 摘要 |
|---|---|---|
| [Wails v3 GA 宿主迁移](decisions/wails-v3-migration.md) | 已实现 | Wails v3.1.0 + Go 1.26.10 的迁移边界、验证与回退 |
| [生命周期退出模型](decisions/lifecycle-quit-model.md) | 已实现 | 关窗留后台、退出结束进程、独立意图与失败条件 |
| [屏幕截屏：契约、ABI 与 macOS 实现](decisions/recording-screen-capture.md) | 已实现 | 单次调用契约、隐私失败关闭、错误分类与 C ABI |
| [屏幕截屏（Windows）](decisions/recording-screen-capture-windows.md) | 已实现 | DXGI / WGC / GDI 回退、与 macOS 的差异、构建约束 |
| [屏幕截屏（Linux）](decisions/recording-screen-capture-linux.md) | GNOME 46 试点已实现，其它路径待定 | 配套扩展桥、托盘入口与 X11 / Wayland 候选 |
| [帧存储：HEVC 分段](decisions/recording-frame-segments-hevc.md) | 已实现 | 像素不进 SQLite、直接追加分段、整段清理与发送边界 |
| [Windows 分段编码](decisions/recording-windows-segment-codec.md) | 已实现 | HEVC → H.264 → 单帧 JPEG 探测与首帧降级 |
| [Linux 分段编码](decisions/recording-linux-segment-codec.md) | 已实现，真实 VAAPI 未验证 | FFmpeg VAAPI / libx264 分段、JPEG 回退与量化口径 |
| [录制清理回落空间](decisions/data-recording-cleanup-headroom.md) | 已实现 | 超限后清到上限以下的余量与分批让锁 |
| [屏幕录制授权](decisions/recording-screen-recording-permission.md) | 已实现 | 启用时请求、跳设置与授权重启 |
| [应用身份解析与 ABI](decisions/recording-application-picker.md) | 已实现 | 选择、枚举与回查的平台 ID，Windows 枚举去重 |
| [空闲采样](decisions/recording-idle-sampling.md) | macOS 已实现，Windows / Linux 待定 | HID 空闲时长 + 显示器唤醒标志，拿不准时记未知 |
| [开机自启](decisions/recording-launch-at-login.md) | macOS / Windows 已实现 | `SMAppService`、Run 键与配置意图边界 |
| [Windows 录制目录迁移](decisions/recording-directory-windows.md) | 已实现 | 迁移 `recordings/`，DB / 锁 / 密钥留在应用数据目录 |

### AI 服务与凭据

| 决策 | 状态 | 摘要 |
|---|---|---|
| [回退链](decisions/providers-fallback-chain.md) | 已实现 | 有序路由、失败计数切换与重试语义 |
| [单供应商多模型](decisions/providers-multi-model.md) | 已实现 | `models` JSON 列、「供应商 + 模型」路由对 |
| [ChatGPT 订阅](decisions/providers-chatgpt-subscription.md) | 已实现 | 官方 OAuth、套餐调用与系统凭据 |
| [Gemini 原生协议与视频分段](decisions/providers-gemini-video.md) | 已实现 | 合格的已收尾 MP4 直传，不满足时回退截图 |
| [密钥：Keychain / Credential Manager](decisions/providers-secrets-keychain.md) | 已实现 | 系统凭据访问、service 命名与只写不读 |
| [密钥：Linux Secret Service](decisions/providers-secrets-linux.md) | 已实现，真机矩阵无记录 | `secret-tool` 的取舍与降级边界 |

### 时间线、复盘与通知

| 决策 | 状态 | 摘要 |
|---|---|---|
| [人工输入保留](decisions/timeline-human-card-preservation.md) | 已实现 | 自动改写保留人工原 ID / 区间 |
| [短卡融合](decisions/timeline-short-single-card-merge.md) | 已实现 | 三道确定性闸门与多数时间归属 |
| [输出预算与 token 截断](decisions/timeline-output-budget.md) | 已实现 | 协议默认输出额度，明确截断不原样重试 |
| [时间线搜索](decisions/timeline-search.md) | 已实现 | 查询方式、索引取舍与性能边界 |
| [网站图标获取](decisions/timeline-favicon-fetch.md) | 已实现 | 本地缓存、受限网络请求与载荷预算 |
| [周边界：周一起始](decisions/weekly-boundary-monday.md) | 已实现 | 周一 4 点对齐的统计语义 |
| [日记提醒](decisions/notifications-journal-reminder.md) | macOS / Windows 已实现 | Go 拥有重复，一次性原生投递 |
| [Windows 通知](decisions/notifications-windows-toast.md) | 已实现 | C++/WinRT、当前用户 AUMID / COM 注册 |

### 数据、分发与扩展交互

| 决策 | 状态 | 摘要 |
|---|---|---|
| [实例锁](decisions/data-locking.md) | 已实现 | 写入锁与捕获所有者锁：`flock` / `LockFileEx` |
| [备份保留 7 份](decisions/data-backup-retention.md) | 已实现 | `VACUUM INTO` 轮换策略 |
| [损坏恢复](decisions/data-corruption-recovery.md) | 已实现 | 仅在损坏时自动还原最新备份并保留原库 |
| [macOS 签名身份](decisions/delivery-macos-signing-identity.md) | 已实现（自签名） | TCC 绑定 DR、固定证书与三条签名路径 |
| [macOS 自动更新](decisions/delivery-auto-update.md) | 已实现 | Sparkle、Ed25519 appcast 与安装前收尾 |
| [Windows 自动更新](decisions/delivery-auto-update-windows.md) | 已实现 | WinSparkle、NSIS 与共用 appcast |
| [Linux 安装包](decisions/delivery-linux-packaging.md) | `.deb` 已实现，其它形态待定 | Ubuntu 24.04 `.deb` 与候选保留 |
| [chat 会话模型](decisions/chat-session-model.md) | 已实现，消息留存与审计来源标记待定 | 多会话、原子消息与会话级 provider 选择 |
| [agent MCP 传输与进程模型](decisions/agent-mcp-transport.md) | 已实现 | 共享 HTTP 与 stdio、只读库 / socket 写入与来源审计 |
| [play 玩法选型：方块拼岛](decisions/play-game-style.md) | **提议，待用户确认** | 六类候选对比、软上限与无 streak 约束 |

> 链接、小节锚点与孤立文档由 [`scripts/check-docs.py`](../scripts/check-docs.py)（随 `scripts/gate.sh`）机械校验；文档与代码一致性由提交者在同一次 commit 内保证。工程规范见根目录 [AGENTS.md](../AGENTS.md)。
