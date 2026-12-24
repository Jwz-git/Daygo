# 02 架构设计

> 本文定义分层边界、依赖方向和目录结构。接口语义见 [05 接口契约](05-interface-contract.md)；
> 协作与验收按 [功能模块](09-roadmap.md#91-模块总表) 组织，不为匹配执行册移动现有目录。

## 2.1 模块图

```mermaid
flowchart TD
    subgraph FE["前端 — Vue 3 + TypeScript"]
        direction TB
        VIEWS["视图：Timeline / Daily / Weekly / Chat / Settings"]
        STORES["Pinia：取数、轮询、聚合、事件响应"]
        API["api/：生成的 Wails 绑定 + 薄 wrapper"]
    end

    WAILS["Wails v3 — 绑定、事件、资源服务器"]

    subgraph CORE["Go Core"]
        direction TB
        APPM["app — 生命周期、监管、绑定 API"]
        subgraph SVC["services"]
            direction TB
            RECORDER["recorder — 常驻录制：状态机、定时捕获、分段记账"]
            ANALYSIS["analysis — 分批、流水线、空闲判定"]
            AIM["ai — provider 注册表、路由、重试"]
            INSIGHT["insight — 时间线、每日、每周"]
            CHAT["chat — 应用内对话：问答与沙箱内受控编辑"]
            AGENT["agent* / mcp — CLI、受控写入 socket、共享 HTTP 与 stdio MCP"]
        end
        subgraph FOUND["foundation"]
            direction TB
            STORAGE["storage — 仓库、schema、维护"]
            SETTINGS["settings — 类型化设置"]
            DOMAIN["domain — 共享类型，无行为"]
            TIMEUTIL["timeutil — 凌晨 4 点边界、时钟解析"]
            MISC["favicon — 网站图标；perf — 性能诊断"]
        end
    end

    PLATFORM["platform — 端口：Capture / Media / System / Secrets / Updater / Notifications"]
    ADAPTER["平台适配层 — darwin / windows / linux / fake"]
    OS["宿主系统能力"]

    VIEWS --> STORES --> API --> WAILS --> APPM
    APPM --> SVC
    SVC --> FOUND
    ANALYSIS --> AIM
    SVC --> PLATFORM
    APPM --> PLATFORM
    PLATFORM --> ADAPTER --> OS
```

## 2.2 依赖规则

六条规则由实现与评审遵守，尚无自动导入检查：

1. **`foundation` 不依赖其上层**（service、app、Wails 与适配层实现）。
2. **`services` 依赖 `foundation` 和 `platform`，不依赖彼此的内部实现。** 跨服务需求
   通过**消费者侧声明的接口**满足。
3. **只有 `internal/app` 可以导入 Wails。** 服务层返回普通 Go 值，因此整个核心无需 GUI
   和 WebView 即可测试。
4. **只有 `internal/platform` 接触平台适配实现。** 任何服务都不构造 IPC 消息、不拼接
   socket 路径、不直接调用系统 API。服务需要像素时调用 `platform.Media`；适配层是
   进程内桥接还是独立进程，对它不可见。
   本条约束的是**系统级路径与 IPC**；recorder 在应用自有录制目录内生成分段相对路径不在此列，
   因为路径根由 Go 侧配置下发。
5. **`internal/storage` 是 Go 侧唯一包含 SQL、唯一打开业务数据库连接的包。** 其它包看不到
   `*sql.DB`。
6. **前端只通过生成的绑定和薄 wrapper 访问 Go。** 不直接访问数据库、文件系统或适配层。

规则 3 的收益最大：它让 `CGO_ENABLED=0 go test ./internal/...` 能在 Linux CI 上无头运行，
[08 测试策略](08-testing-strategy.md)的整套夹具方案才成立。

## 2.3 各层职责

| 层 | 拥有什么 | 明确不拥有什么 |
|----|----------|----------------|
| `frontend/` | 呈现、交互、本地 UI 偏好 | 业务聚合、轮询策略、时间边界推算 |
| `internal/app` | 绑定方法、DTO、事件、资源处理器、启动对账与服务生命周期编排 | SQL、原生适配实现 |
| `analysis` | 分批、转录与卡片提示词、媒体选择、空闲判定、重处理 | provider 协议细节、SQL |
| `recorder` | 录制状态机、定时捕获、缺帧看门狗、分段记账和在途帧提交 | 分析、insight、SQL |
| `ai` | provider 协议、路由、重试与回退、结构化输出校验 | 批次状态、读取录制文件 |
| `insight` | 由卡片派生的只读视图（时间线段、每日、每周、计划复盘） | 写入 |
| `storage` | schema、仓库、事务边界、捕获对账、维护任务 | 业务判断 |
| `settings` | 类型化设置读写、规范化与夹取 | 设置的**语义**（谁在什么时候能改，由 `app` 判断） |
| `timeutil` | 凌晨 4 点逻辑日、时钟串解析与格式化、周边界（[周一起始、4 点对齐](decisions/weekly-boundary-monday.md)） | 其它一切 |
| `platform` | 端口接口定义 | 任何实现细节 |

## 2.4 目录结构

下面只列已存在的包，按包粒度组织；实现与验证状态以 [09 §9.1](09-roadmap.md#91-模块总表) 为准。
不要为了匹配这张图搬动已验证的代码。

```text
Daygo/
├── cmd/daygo/                 Wails 入口 + CLI / mcp 子命令
├── internal/
│   ├── app/                   生命周期、绑定与 DTO、事件、资源处理器；唯一知道 Wails 的层
│   │   └── apperr/            跨界错误类型与封闭码表
│   ├── analysis/              两阶段流水线：分批、提示词、schema、空闲判定、重处理
│   ├── ai/                    provider 抽象、重试、回退链、结构化输出、连接探针
│   │   ├── openai/ anthropic/ gemini/ chatgpt/   协议客户端（chatgpt 含订阅 OAuth）
│   │   └── factory/           按协议构造客户端
│   ├── insight/               卡片派生的只读视图：weekly / standup / plan
│   ├── chat/                  对话回合状态机、工具沙箱与预算（契约见 05 §5.12）
│   ├── recorder/              四状态机、定时捕获、看门狗、分段记账与在途帧提交
│   ├── recordinglocation/     Windows 录制目录迁移；不自行打开业务库
│   ├── agentread/             CLI 与 MCP 共用的只读组装
│   ├── agentcli/              主二进制 CLI 子命令（读库只读，写经 socket）
│   ├── agentbridge/           0600 socket、服务端写门禁与来源审计
│   ├── mcp/                   共享 Streamable HTTP 与 stdio 工具面（05 §5.9.3）
│   ├── storage/               唯一 SQLite 写入方：锁、迁移、repository、维护、备份与清理
│   │   └── testdata/          匿名旧库夹具与生成器
│   ├── settings/              app_settings 之上的类型化访问与规范化
│   ├── domain/                共享类型，无行为
│   ├── timeutil/              4 点逻辑日、时钟串派生、周边界
│   ├── favicon/               网站图标获取与本地缓存（主机名按不可信输入处理）
│   ├── perf/                  显式开启（`DAYGO_PERF_OUTPUT`）的无内容性能诊断
│   └── platform/              端口：只有接口与值类型
│       ├── darwin/ windows/ linux/   各平台适配（Linux 无 System）
│       ├── fake/ platformtest/       确定性实现与共用契约套件
│       ├── secrets/           Keychain / Credential Manager / Secret Service
│       ├── mediafile/ pixels/ 可移植的媒体读取与像素变换
│       ├── updateconfig/      appcast 地址与 Ed25519 公钥
│       └── factory/           按平台组装适配器
├── native/
│   ├── include/               C ABI 的唯一事实来源
│   ├── darwin/ windows/       Swift + ScreenCaptureKit；C++ + DXGI / WGC
│   └── linux/gnome-extension/ GNOME 46 配套截图扩展（不走 C ABI）
├── scripts/                   构建、打包与门禁脚本（清单见 scripts/README.md）
├── frontend/                  Vue 3 + TypeScript（内部结构见 05 §5.5.5）
├── web/                       官网
├── build/                     Wails 构建资源；bin/ 与 native/ 产物不入库
└── docs/                      本目录
```

`internal/platform/fake/` 让分析流水线、AI 层和 insight 能在没有 Mac、没有授权弹窗、
没有真实帧的环境里测试；各模块随所用平台能力交付 fake 与真实契约。

匿名夹具放在使用它的包旁边的 `testdata/`，与生成器一起入库，因为“由上一版本写出的数据库”
无法用本版本的 DDL 重建。

`native/` 下 macOS / Windows 两个平台实现同一个 `dg_capture_once`，共用 `native/include/daygo_capture.h`；
Linux 不链接该 ABI，由 GNOME 扩展提供截图、Go 侧 `internal/platform/linux` 负责编码与落盘。
**ABI 只有一份**：任何一侧新增字段都要同时满足头文件里的 `static_assert` 布局断言。

## 2.5 前端约定

目录划分、生成绑定与 DTO 的使用、事件订阅、写后重拉和 localStorage 的规则统一见
[05 §5.5.5](05-interface-contract.md#555-前端侧规则)。本节只规定 i18n 与主题。

### 2.5.1 i18n 规格

- 库与模式：`vue-i18n`，Composition 模式（`legacy: false` + `globalInjection: true`）。
- 语言包：`src/locales/<locale>/<domain>.ts`，按功能域分文件，域列表以 `zh-CN/index.ts` 为准。
  `native` 装的是原生表面文案，见 [05 §5.5.1](05-interface-contract.md#551-绑定方法目录)。
  key 命名 `<domain>.<区块>.<语义>`，camelCase，禁止用英文原文当 key。
  已发布语言包：`zh-CN`（默认）、`zh-Hant`、`en`（回退）、`ja`、`ko`、`de`、`fr`、`es`、`pt-BR`。
- 类型：语言包映射为 `Record<AppLocale, LocaleSchema>`，某个语言包缺 key 时 `vue-tsc`
  直接失败，而不是运行时静默回退。
- 加载：**只有默认语言 `zh-CN` 进初始 chunk**，其余语言包是惰性 chunk。加载器映射也是
  `Record<AppLocale, …>`，漏写加载器会编译失败。切语言是异步的，`setLocale` 先完成加载再改
  `<html>` 标记，`bootstrap()` 在首次挂载前 await 它；加载失败时保持当前语言不变。
- 语言解析：已保存设置 → 跟随系统（`navigator.languages`）→ `zh-CN`。BCP 47 先经规范化：
  `zh` / `zh-Hans*` / `zh-CN` / `zh-SG` → `zh-CN`；`zh-Hant*` / `zh-TW` / `zh-HK` / `zh-MO`
  → `zh-Hant`（**书写系统优先于地区**：`zh-Hant-CN` 按繁体处理）；`en*` → `en`；`ja*` → `ja`；
  `ko*` → `ko`；`de*` → `de`；`fr*` → `fr`；`es*` → `es`；`pt*` → `pt-BR`；其余 → 未识别，
  由调用方回退到默认语言。空串是"跟随系统"的哨兵值，且只有空串是——未识别与"跟随系统"必须可区分。
  这张折叠表在 Go 侧有一份镜像（`settings.normalizeLanguage`），两侧必须逐项一致，
  否则会出现"界面显示一种语言、设置里存的是另一种"。
- `<html>` 标记：切语言时同步更新 `lang` 与 `data-dg-lang-script`（`hans` / `hant` / `jpan` /
  `kore` / `latn`），后者驱动字体分栈与展示字距。
- 日期：逻辑日 `day` 与日历日 `standupDay` 只能来自后端；卡片时钟串 `start`/`end` 原样
  渲染，不解析不重排（[05 §5.3.2](05-interface-contract.md#532-时间与日期)）。

### 2.5.2 主题

三态偏好（`system` / `light` / `dark`）在写入 DOM 前**解析为两态**，写作
`<html data-dg-appearance="light|dark">`。这样样式表只需要一个属性选择器块，不需要
`prefers-color-scheme` 的重复定义，并且"系统是深色但用户显式选了浅色"能被正确尊重。
`color-scheme` 在 CSS 里声明而不是从 JS 写入。

## 2.6 生命周期

### 2.6.1 启动顺序

1. [宿主](../internal/app/app.go)装配平台端口，打开数据库并申请写入锁与捕获锁。只读实例不迁移。
   打开失败时仍可显示界面，`GetDiagnostics` 报告数据库不可用。
2. 持有两把锁时，[启动捕获所有者服务](../internal/app/startup_capture.go)。录制目录可用时先尝试对账，
   再启动分析调度。日报补全、日记和计划提醒也由捕获所有者启动。
3. 可写实例启动数据库维护并尝试监听 `agent.sock`。共享 HTTP MCP 依赖监听成功且用户已开启。
4. 明确存储所有权后接入更新器，创建 Wails 宿主并注册绑定与资源处理器。
5. 宿主就绪、状态栏动作安装后，`maybeAutoStartRecording` 检查捕获所有权、授权和路由首项的 provider。
   三项满足时尝试开始录制，手动停止不跨重启保存。

### 2.6.2 关闭

macOS 关窗留后台，主动退出、更新重启和系统关机走各自的收尾流程。
决策与 Wails 承载机制见 [生命周期退出模型](decisions/lifecycle-quit-model.md)。

| 事件 | 窗口 | Dock 图标 | 捕获 | 进程 |
|------|------|-----------|------|------|
| 主窗口红叉 | 隐藏 | accessory；菜单栏不可用时保留 | **继续** | 存活 |
| Dock「退出」/ Cmd+Q / 状态栏「停止录制并退出 Daygo」 | 关闭 | — | 收尾当前分段后停止 | 退出；收尾失败默认保留应用，可明确选择仍然退出 |
| 授权重启 | 关闭 | — | 收尾当前分段后停止 | 退出并由 Daygo 拉起 |
| 更新重启 | 关闭 | — | 收尾当前分段后停止 | 退出并由更新器拉起 |
| 系统关机 | — | — | 尽力收尾 | 被系统终止 |

### 2.6.3 后台 Agent 语义

关闭最后一个窗口后进程继续捕获。macOS 主窗口红叉隐藏应用并切换 accessory，
菜单栏「打开 Daygo」恢复窗口并按已保存的 `showDockIcon` 应用激活策略。
菜单栏不可用时保留 regular，Dock 仍可重开窗口。Cmd+H 只隐藏应用，保留当前 Dock 策略。
应用激活通知经 `platform.System` 上送；只有后台恢复标记存在时才由 `internal/app` 主动恢复窗口，
其余激活交给 AppKit，避免与系统切换窗口的过程争抢前台。
Wails 能否承载这套语义是 G-host 硬门禁（[风险 C-1](10-risks.md#c-1宿主无法承载后台-agent)），
已经用户实测确认，涉及生命周期的改动仍需独立回归。

### 2.6.4 适配层监管

macOS / Windows 通过进程内原生桥接。Linux 由 Go 经 D-Bus 调用 GNOME Shell 扩展，并按需启动 FFmpeg 子进程。
若引入独立常驻适配进程（待定设计），需要健康检查与退避重启。
无论何种形态，**崩溃、断连或宿主重启都必须可恢复**：Go 重新下发每次调用参数，并以 pending
记录对账已发布文件。
