# weekly — 每周复盘

## 用户结果与范围

用户看到本周跟踪时长、专注时长和分类占比。负责 U5、F-V5；
合计排除 System，专注排除 isIdle 与内置 Distraction 分类，空周占比为 0。页面只呈现下文的六张周报图与
可选 Token 用量卡片。本模块不依赖 daily 完成，不重新生成时间线，也不新增 AI 调用。

依据：[05 周 DTO](../05-interface-contract.md#552-dto-目录)、
[03 日期](../03-data-model.md#32-凌晨-4-点逻辑日)、
[08 属性测试](../08-testing-strategy.md#831-基于属性的测试)、
[周边界决策](../decisions/weekly-boundary-monday.md)。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 10-13 及之前的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| 周边界与聚合 | `timeutil.WeekStart` / `WeekWindow`（周一 4 点对齐）；`storage.CardSpansInRange` 用 03 §3.5 窗口交集谓词并 join 分类取 `is_idle`；按秒合计后转分钟，复用 `internal/insight.AggregateWeekly`（tracked 排 System、focus 排 isIdle 与 Distraction、分母 0 时 share=0、minutes DESC）；`DayContextDTO.weekStart` 让前端初始周不自算；整周合计与按日明细来自同一次卡片查询 | 属性测试与匿名夹具覆盖空周、跨周一 03:30–04:30、跨午夜、DST / 半小时 / 45 分钟时区；跨周观察与真实卡片周用户确认。真实库读取耗时未测 |
| 绑定与 store | `GetWeeklyDashboard`（非周一拒绝），返回分段、按日明细 `WeeklyDayDTO` 与洞察 `WeeklyInsightsDTO`（后两者前端不再展示，CLI / MCP / chat 仍消费）；weekly store + 薄 API wrapper，`timeline:updated` 只触发重拉；按变动日期分别刷新本周与对比周，隐藏期间合并，对比周结果只重算依赖它的树图 | 匿名 Wails 夹具；用户确认。11-21 分周刷新的真实 WebView 耗时未测 |
| 六张周报图 | 分布环形图（只消费 `weeklyDistribution` 的分类总量）、上下文切换与分心对比、工作流、专注 / 分心热力图、各分类常用应用矩形树图（周环比读上一周，失败时只隐藏变化值）、分类与应用桑基图（几何在 `lib/sankeyLayout.ts`，应用颜色为品牌关键字优先、否则 djb2 哈希取色板）；汇总算法在 `stores/weeklyCharts.ts`，分心只依据 Distraction 分类与卡片分心区间；后端 `WeeklySegmentDTO` 带 `appSites` 与 `distractions` | 前端夹具（含桑基手算值与取色黄金值）；用户确认。深色、窄窗口与九语言长文案未逐项检查 |
| 图表交互与尺寸 | 六张图均有悬停提示；工作流 / 热力图用 ResizeObserver 让 SVG viewport 与 viewBox 1:1，行高 / 字号固定，只横向伸缩时间格（窄容器保留 560px 画布并横向滚动）；热力图指针几何合并到动画帧；环形图阴影用 SVG `<filter>`（WebKit 不绘制 CSS `drop-shadow`） | Vue SFC 匿名 host 夹具验证几何与合成指针；真实 WebView 帧耗时与 Windows 上的环形图阴影未复验 |
| Token 用量卡片 | 只读 `GetTokenUsage`，与日报共用：周按七个逻辑日分桶，折线 / 柱状 / 扇形（`DgSelect` 切换），悬停显示整桶明细；仅在 `llm.showTokenUsage` 开启时渲染（默认关）；后端时区经 `timeutil.ZoneName`，前端拒绝 `Local` / 畸形时区并回退本机时区 | Go 与前端夹具；用户确认 |
| 开发预览 | Vite 开发服务器专用匿名聚合夹具；组件不直接调用 Wails | — |

**未验证的事实质量**：聚合夹具只证明已存卡片分钟与周边界计算正确，不证明真实活动 / 专注时长准确。
上游未采集空闲时长、模型分类质量缺量化指标（AUD-01 / 08）；后续匿名标注场景应分别记录输入卡片的
识别误差与本模块的聚合误差，不以六张图正常显示代替事实质量验证。

## 能力与跨层职责

| 输入 | 可独立推进 | 真实接入条件 |
|---|---|---|
| timeline: time / cards | 固定卡片、分类与周窗口的聚合 fixture | 周边界和卡片 / 分类查询独立验收 |
| data: db-core | repository fake 验证只读查询 | 真实库读取正确；无需维护界面完成 |
| preferences: ui-bridge | DTO / store / 错误与空态 fixture | 生成绑定与事件重拉 |

internal/insight 负责只读周聚合；数据库查询只在 internal/storage，周边界只在 timeutil。
app 提供 GetWeeklyDashboard，store 查询并响应时间线 / 分类失效事件；组件只呈现。
需要的查询由本模块在 storage 中交付，不复制 cards repository 或写第二套分类体系，
也不将 daily 日记的存在作为聚合前提。新增图表或 DTO 字段先更新 05 和双侧契约再实现。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| 合计 / 占比 | 空周、只有 System、混合 Idle / Distraction 与工作分类 | tracked 排除 System、focus 排除 Idle 与 Distraction，分母 0 时 share=0 | 除零、System 或分心计入专注、分类合计不一致失败 |
| 周边界 | 跨周一、午夜到 4 点、DST 与半小时 / 45 分钟时区 | 周窗口无重叠 / 间隙，使用后端 day 语义 | 前端推算日界、跨周重复或遗漏失败 |
| 分类变化 | 改名、改类、软删卡片，重拉周结果 | 与 cards 当前事实一致，既有排序语义保持 | stale 聚合或重名双计失败 |
| 真实读取 | 已有真实卡片的一周，对照只读聚合与 UI | DTO、时长和占比一致 | fixture 展示不能记为真实集成通过 |

## 实现切片与集成

1. 事实质量：与 timeline 共用匿名标注场景，区分识别误差与聚合误差（AUD-01 / 08）。
2. 视觉复核：深色、窄窗口、九语言长文案与 Windows 阴影在真实 Wails 中逐项检查。

## 验收、阻塞与回退

完成要求：周聚合、日期与契约测试通过，真实卡片可查询且 UI 正确。
cards 未就绪可使用 fake，但不能标为真实集成通过。

回退：禁用不可用的周入口，保留原始卡片与分类；只读聚合失败不触发任何数据改写。
时区规则回归先撤销该能力变更，不能用改 fixture 期望掩盖问题。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **Go 聚合**：`CGO_ENABLED=0 go test ./internal/insight ./internal/storage ./internal/app` 覆盖周边界属性测试、
  System / Idle / Distraction 排除（2026-09-20 修正 Distraction 误计为专注）、非周一拒绝、跨周一与跨午夜分配、
  Token 用量左右边界 / 缓存语义 / 未知调用，以及 `timeZone=Local` 回归（修复前复现 `invalid time zone: Local`）。
- **前端**：`npm --prefix frontend run test:unit` 覆盖 `weeklyCharts`、`weeklyDistribution`、`chartLayout`、
  `sankeyLayout` 与取色黄金值（由原版 Swift 运行得出）、工作流 / 热力图尺寸与悬停、分周刷新与 Token 选点。
  树图单位串在九语言中保持英文，是显式加入 i18n 共享词白名单的决定。
- **用户确认**：09-22 确认真实卡片周与跨周观察；10-13 确认六张图、Token 图与显示开关、真实 Wails 展示及长期观察。
- **未验证**：真实数据周报的读取与首屏耗时；深色 / 窄窗口 / 长文案逐项视觉；Windows 环形图阴影；11-21 后图表渲染与分周刷新的真实 WebView 收益。
