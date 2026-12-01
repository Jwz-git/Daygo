# timeline — 自动时间线

## 用户结果与范围

用户看到由捕获自动产生的按逻辑日活动卡片，可展开帧条、搜索、改标题 / 分类、软删除，
重试失败批次、批量删除所选日期的失败记录、重新生成单张卡片，对卡片记录专注 / 中性 / 分心判断，并对其摘要投拇指评分。
失败可见，空闲批次不调用 LLM。
负责 U1/2/3、F-A1–6、F-V1–3、F-S7；包括分类管理、媒体资源及既有 timelapse 需求。
不包含每日 / 每周页面、Chat；卡片审阅判断属于 timeline，其他尚无交互与绑定的目标数据只跟踪设计，
不自动扩展范围。

依据：[03 §3.5](../03-data-model.md#35-时钟串派生)、
[04 §4.3](../04-data-flow.md#43-分析流水线)、
[05 时间线绑定](../05-interface-contract.md#时间线)、[08 行为测试](../08-testing-strategy.md#83-行为测试)。

## 当前状态与证据

2026-12-01 截图转录回归修复（基于 `926e92e` 的 `test` 工作树，macOS arm64）：匿名 HTTP 网关
将约 15 MiB 的请求拒为 `413` 后，转录缩组并保留首尾；另覆盖兼容接口明确报图数超限及普通 400。
15 个单图请求最后一个失败的夹具，自动续跑由累计 30 次降为 16 次，手动重跑仍为 30 次。
限流重排和缩组途中失败使用同一续跑规则。已完成组存入有界进程内缓存，启动新进程后重新分析未完成批次。
另验证两段 MP4 批次使用图片主模型时，加入未调用的 Gemini 备用也只发送一次 15 图请求。
定向 Go 测试、分析和路由竞态测试与 `./scripts/gate.sh` 通过，Windows 安装器 10 项需真机跳过。
真实网关费用待实测。回退为撤销对应提交。

2026-12-01 单卡重生成端点证据：纳入恰好落在卡片起止时刻的单帧观测。有时长的观测仍须与
卡片窗重叠。匿名存储与分析夹具先复现仅有端点观测时返回 `ErrNoCardEvidence`，修正后两端
观测均进入生成提示，只与卡片边界相接的相邻区间不进入。定向测试、分析竞态测试和
`./scripts/gate.sh` 通过；Windows 安装器 10 项需真机跳过。回退为撤销对应提交。

2026-12-01 转录输出上限复查（基于 `721c9f5` 的 `test` 工作树，macOS arm64）：默认合并
15 张图的匿名夹具先测得 `9216`，超过合并前单次请求使用的 `3072`。恢复图片和视频转录的
固定 `3072`，使转录上限与原来的 1–5 条观测提示一致。保留显式小图片上限下的全部采样。
匿名夹具验证默认 15 图、显式分组和按字节拆分时均请求 `3072`，也覆盖视频失败后按 JPEG
字节数拆出 `10+5` 张，保留首尾。Go 绑定夹具覆盖新增填 `6`、更新填 `15`、拒绝 `16` 后读回。
定向测试、分析竞态测试和 `./scripts/gate.sh` 通过；Windows 安装器 10 项需真机跳过。
真实 DeepSeek 的转录截断率和费用待实测。回退为撤销对应提交。

2026-12-01 截图转录请求合并（基于 `d51034b` 的 `test` 工作树，macOS arm64）：参考 Dayflow
兼容接口，每个纯图片区间等距抽至多 15 帧，再按回退链配置和字节预算分组。默认允许一请求
发送 15 张，原始 JPEG 合计上限仍为 20 MiB。此提交曾将图片请求的输出上限按每五张
3072 Token 累加，后续复查已恢复单次固定上限。匿名 91 帧夹具先复现默认三组、显式小上限丢样本，
修正后默认 `15`、填写 `5` 为 `5+5+5`、填写 `1` 为 15 个单图请求，内容超字节预算时保留首尾并继续分组。
`CGO_ENABLED=0 go test ./internal/analysis ./internal/ai/... ./internal/app -count=1` 与 `./scripts/gate.sh`
通过（含三平台无 cgo 核心交叉构建、前端 320 项单测和构建；Windows 安装器 10 项需真机跳过）。
真实 Provider 对 15 张图的接收与价格待实测，装机后也可用显式图片上限适配更严格的网关。
回退为撤销提交，无需数据库迁移。若已保存大于 5 的显式上限，可在切回旧版前设为 `0–5`。

2026-12-01 测试专用 `ClearHistoryData` 在正式构建（`production` 且无 `daygo_test_tools`）中先于任何
操作返回 `permission_denied`，开发与 QA 构建行为不变；证据与边界见
[recording 本轮记录](recording.md#2026-12-01-测试专用绑定在正式构建中拒绝)。

2026-11-23 网站与应用图标质量与展示（基于 `4dcff67` 的 `test` 工作树，macOS arm64）：Go `internal/favicon` 取消站点直连 150ms 延迟劣势，按来源权威性与解码尺寸打分并留 350ms 收敛窗口；Google S2 切为 `domain_url=https://<host>` 并过滤默认 16×16 地球图与跨产品 `accounts.google.com` 图标，icon.horse 过滤 `X-Icon-Fallback: true`、`X-Icon-Confidence: 0` 与通用登录页重定向；三主源均失败时回退到首页 64 KiB HTML `<link rel="icon" / "apple-touch-icon">` 与非多租户父域；磁盘缓存加 `v2:` 前缀与 14 天 TTL，扩充 `hostAliases`。前端停止对未知单词盲猜 `.com` 改为精选知名站点表，收紧 `brandRules` 为精确名/域名边界匹配，本地已安装应用改为同时索引当前 UI 语言与英文并支持 bundle ID / 别名匹配；`AppSiteIcon.vue` 优先展示本机真实应用图标（去边框 `.is-raw`），网络 favicon 改为 `object-fit: contain` 并在暗色模式下自动检测透明纯黑单色图标反色。`CGO_ENABLED=0 go test -count=1 ./internal/favicon/... ./internal/app/...`、`go test -race ./internal/favicon/...`、`go vet ./...`、`CGO_ENABLED=0 go build ./...` 及前端 319 项单测 / `typecheck` / `build` 全部通过；真实桌面 WebView 与 Windows 端实机展示待验证。回退为撤销对应改动。

2026-11-21 网站图标资源预算（基于 `cb56fa7` 的 `test` 工作树，macOS arm64）：跨主机 HTTP 请求上限 12，磁盘缓存按文件计数和字节预算淘汰，仅处理命名符合规则的图标。匿名传输夹具发起 24 个不同主机的查询，峰值 12 个 HTTP 请求，取消后收尾；匿名磁盘夹具覆盖淘汰、保留无关文件和内存淘汰后的磁盘命中。`go test -race -count=1 ./internal/favicon` 通过。多实例共享目录按各自盘点，可能暂时超限。回退为撤销提交。

2026-11-21 卡片范围协调（基于 `21ff6d2` 的 `test` 工作树，macOS arm64）：批次和单卡重写先预留上下文及相邻折叠所需范围，解析后越过预留边界的结果拒绝写入。人工合并用已存时间取范围，等待后由事务重新核对来源。匿名夹具持有分析预留范围时，另一日期的修改可完成，相交修改取消后未执行；另覆盖时钟解析后的边界及来源已被替换。`CGO_ENABLED=0 go test -count=1 ./internal/analysis ./internal/storage ./internal/app` 和分析、绑定的相关 `-race` 测试通过。相近的空档仍可能落在同一保守预留范围。回退为撤销提交。

2026-11-21 隐藏窗口更新（基于 `95cb746` 的 `test` 工作树，macOS arm64）：隐藏时合并时间线和目标失效，暂停 4 点定时器。恢复后隐式当天重新取后端日期，历史日只在失效时补读。匿名 Wails 事件夹具先复现隐藏时仍有读取，修正后隐藏零读取、恢复各补读一次。前端 311 项单测及类型检查通过。已安装 WebView 待验证。回退为撤销提交。

2026-11-21 回放资源（基于 `bf46672` 的 `test` 工作树，macOS arm64）：同帧同尺寸请求合并，原生回放解码最多四路；缩略图缓存最多 128 条、合计 8 MiB，完整帧只合并在途解码。资源处理器仍在读取缓存前按数据库校验帧存活。匿名 HTTP 夹具修正前解同一缩略图两次，修正后只解一次，软删后返回 404；六请求并发夹具最多四路进入解码。`CGO_ENABLED=0 go test -race -count=1 ./internal/app -run '^TestMedia'` 通过。真实多帧播放时延待测，超时仍无法中断已在运行的原生解码。回退为撤销提交。

2026-11-21 分析自动重试（基于 `15364f3` 的 `test` 工作树，macOS arm64）：v27 在保存完整转录的同一事务标记为可复用；自动重试 / 中断续跑在对应帧仍保留时复用。用户明确重试或重处理清除标记，仍以当前帧重做。匿名卡片失败夹具修正前自动重试新增三次视觉请求，修正后为零且卡片写入成功，显式重处理仍有新的视觉请求。匿名 v26 升级夹具保留旧转录但不标记为可复用。`CGO_ENABLED=0 go test -count=1 ./internal/analysis ./internal/storage ./internal/app` 通过。真实费用未测。回退应用代码时保留兼容 v27 的迁移，旧程序不直接打开已升级的库。

2026-11-21 卡片写入取消（基于 `532f067` 的 `test` 工作树，macOS arm64）：批次、卡片重生成与合并仍在同一串行边界内。等待边界时可响应调用者取消。匿名并发夹具要求持锁方尚未释放时，等待者已返回取消且未执行写回调，修正前超时，修正后通过。`CGO_ENABLED=0 go test -race -count=1 ./internal/analysis ./internal/app -run 'Test(CardMutation.*|RegenerateCard.*|CardMerge.*|Pipeline.*)$'` 通过。真实 Provider 等待时长未测。回退为撤销提交。

2026-11-21 目标刷新（基于 `7211f08` 的 `test` 工作树，macOS arm64）：时间线目标区只读当天目标并订阅目标更新，日期切换隔离在途读取，保存后按事件或补读确认。日报 store 停止加载未展示的目标。匿名前端夹具验证单一目标读取、忽略其他日期、接收全量目标失效及保存读回。 `npm --prefix frontend run test:unit` 306 项与 `npm --prefix frontend run typecheck` 均通过。真实 WebView IPC 耗时未测。回退为撤销提交。

2026-11-21 网站图标（基于 `f434774` 的 `test` 工作树，macOS arm64）：两条匿名夹具先复现负缓存命中续期和取消污染，修正后 `go test -race -count=1 ./internal/favicon` 通过。macOS 系统代理首次需要时才查询，超时 1 秒；未测实际代理服务器或真实首屏时延。回退为撤销提交。

2026-10-13：新增共享 `MergeCards` 绑定与原子存储路径，连续 / 重叠的 2–32 张卡片
合并为人工编辑新行，保留来源软删除记录与证据；拒绝空隙、超过四小时、内置分类和未选中
重叠卡片。使用持久化时间并处理跨凌晨 4 点，与分析 / 单卡重新生成串行化，已替换来源
不能重新生成覆盖新卡。字段见 [05 §5.9.2](../05-interface-contract.md#592-agent-bridge写入通道)，验证见下方记录。

2026-10-13 审查补充：搜索仍未实现（AUD-07）；空闲纯函数已有夹具，生产帧空闲字段
为 NULL，快速路径不生效（AUD-01）。结构 / 时间覆盖通过不能证明活动分类、时间分配或摘要
事实准确；后续补匿名标注集与分类错误、时间偏差、遗漏对照（AUD-08），不要求文本完全一致。
搜索以查询 / 分页 / 绑定及真实历史定位闭环作为独立完成标准。
2026-11-30 用户决定搜索为下一项优先推进的产品能力；实现前先在 `docs/decisions/` 落定匹配字段与语义。

审查范围、优先级、完成标准和已运行命令统一见
[09 §9.1.2](../09-roadmap.md#912-当前不足与改进清单)；本条不表示修复或新一轮真实验收。

2026-11-07：截图和原始视频分别使用转录提示词。截图只比较离散帧的可见状态；视频提示词列出
播放秒、帧索引与真实采集时间，沿播放顺序提取可见变化。两者都用同一输出契约，分别约束应用
归属、讨论与执行、错误与修复。卡片生成和纠错要求详细摘要补充有依据的步骤、变更或结果，
没有新增信息时留空；单卡重新生成继续使用已存转录。

2026-10-09 进一步精简输出：移除每条 observation 必须生成活动点和鼓励长标题的要求；
新增点合并连续重复动作，摘要通常一两句，详细摘要只补充未在摘要 / 活动点出现的上下文，
无补充则为空。生成与无状态纠错共用指导，JSON 不加字符串外的格式空白。
不新增硬字数 / 条目限制；有意义的变化、融合的历史点、时间与 Schema 契约继续保留。

2026-10-09：用户后续重试仍三次耗尽 8192，说明单纯翻倍未解决该批次。卡片生成与纠错改为
服务端默认额度（Chat Completions / Responses 省略参数）；Anthropic 必填额度保留 8192。
三协议明确 token 终止保留 `invalid_output`，同一 Provider 不原样重试，仍可按既有链回退。
不根据用量等于额度猜终止原因；服务端默认仍可能不足或增加用量。见
[输出预算决策](../decisions/timeline-output-budget.md)。本次增量验证见下方记录。

2026-10-09：卡片提示词新增三条轻量篇幅指导，正常生成与无状态纠错共用；减少重复描述、
合并重复操作、活动点用短句，同时保留有助于回忆的具体信息。详细摘要由逐次动作回放调整为
有意义的动作与变化；不新增字数 / 条目上限，现有输出语言、JSON、时间覆盖与分卡规则继续适用。

2026-10-09 初次调整（统一上限已被上述默认额度决策取代）：卡片额度由 4096 提高到 8192，覆盖首批、持续窗口和
单卡重新生成。`invalid_output` 独立显示内容生成失败及重试 / 更换模型建议，九语言同步，
不再引导检查密钥。完成状态、Schema、时间与所有权校验继续生效。
依据与验证范围见下方本次记录；提高上限可能增加用量，不能保证任意输入足够。

2026-10-04：失败详情区分请求超时（`timeout`）、服务 / 网关 HTTP 5xx
（`service_unavailable`）和连接 / 响应读取故障（`network`）；九语言同步。
旧 `network` 记录保留宽泛说明，不做历史数据迁移。回退链仍返回最后一次错误，
因此 UI 分类可能掩盖主模型的其它失败；脱敏调用元数据须按 attempt 分析。
本次匿名真实 Provider 请求既有 Schema 拒绝，也有相同输入成功，不能宣称真实批次已恢复。

2026-10-04：默认转录 / 卡片提示词与生产 Schema 对齐：历史卡统一用合法 JSON 数组、
`detailed_summary` 与数组形状的 `appSites`，明确必填字段 / 空值 / 嵌套对象 / 帧索引 / 时钟格式。
fresh 历史上下文与 ongoing 改写范围分开描述，多卡边界不再要求每张卡覆盖整窗；
批次和单卡无状态纠错补回输出语言。匿名契约夹具、分析测试与完整门禁通过。
真实 Provider / 已安装应用闭环于 10-13 用户确认已验收；未附成功率测量值，此改动不解决 HTTP 400 / 502 或超时。

2026-11-23 小窗封面、当前帧与接下来三帧预加载使用最长边 720 像素的预览，放大取原图，帧条取 256 像素。
在 macOS 26.0.1 arm64，以同一段 24 帧的匿名 1080p HEVC、真实分段解码和 Wails 播放器各冷启动三次，
每次连播两遍。宿主及其三个 WebKit 进程同时采样的播放峰值中位数由 296.4 降至 177.6 MiB。
已播放帧的逐次拖动至解码就绪 P95 的三轮中位数由 12 降至 1 ms。此记录限于该夹具，整机和 Windows 实测另计。

2026-09-26：帧条新增 `/media/thumbnail?id=`，使用现有 Media 下采样端口输出最长边
256 像素 JPEG；主画面与放大查看维持完整单帧。资源仅接受一个数字 ID，数据库路径越界
返回 403；缺失资源返回 404。预加载器明确持有最多三个图片对象，切卡 / 卸载解除源与回调。
匿名资源夹具与预加载所有权夹具覆盖尺寸、请求参数、非法 ID、缺失资源、淘汰与清理；
`CGO_ENABLED=0 go test ./internal/app -run '^TestMedia'` 与 `./scripts/gate.sh` 通过。
已实现媒体改动及长期观察于 09-26 用户确认已验收；未附 WebContent / GPU 的固定场景测量值，缩略图不消除 HEVC 解码内部的全尺寸像素。

2026-09-26：图标 memo 在原条目上限之外增加载荷预算：Go favicon 8 MiB（图片字节），
前端 favicon 4 MiB、应用身份 8 MiB（字符串长度 × 2，应用身份含 ID / 名称 / 图标）。
覆盖 / 删除更新账目，超大条目仍返回给调用者但不 memo；淘汰不删除磁盘图标。
匿名夹具覆盖容量、字节淘汰、空值、覆盖、删除、超大结果、淘汰后磁盘重读与并发去重。
`go test -race ./internal/favicon`、前端单测及 `./scripts/gate.sh` 通过。
预算是缓存持有载荷的上界，不是进程 RSS 上限；长期观察于 09-26 用户确认已验收；未附 WebKit / GPU 降幅数值。

> **验收状态（2026-10-13）**：本模块此前仍待验收的已实现能力及后续增量均由用户确认已验收，未附逐项运行记录。未实现能力与待定设计保持原状态；历史失败、跳过或未运行结果保留，后续新改动需独立验收。正式身份与签名材料的证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

实现进度与验证状态以 [09 §9.1](../09-roadmap.md#91-模块总表) timeline 行为准。当前能力快照：

- 存储：cards / categories / batches / observations repository（`ReplaceCardsInRange`
  单事务改写、时钟串三日锚点派生、尝试上限、软删除）；迁移链含各版旧库夹具。
- 分析：两阶段流水线（帧分组转录 → 卡片生成 / 融合，首批单卡、持续窗口按活动证据重分 +
  `activityPoints`；每张卡 15–60 分钟，只有承载体改写窗口末端的那张卡可以更短，不足下限的
  片段并入邻卡且**跨分类也并**，合并卡取占多数时间的活动分类）、分批器、空闲判定、
  失败分类与自动重排（5 次上限）、
  请求级超时、时区统一为 store `Location()`、融合分类闸门
  （跨分类的模型融合被夹紧回批次窗口，前卡保留；横跨批次起点的前卡无条件拥有；
  该闸门不受 15 分钟下限放松）、
  融合卡片继承被吸收前卡的 `appSites`（模型未点名应用时回填，避免图标消失）。
- 绑定与前端：`GetTimelineDay`（卡片 / 分类 / 合计 / 失败分组一次带回）、卡片写操作
  （改分类 / 标题 / 摘要 / 软删除）、`RetryBatches` / `StopRetries` / `DeleteBatches` / `DeleteDayFailures` / `ReprocessDay` /
  `ReprocessCard`（后者同步重写该卡片**自己的时间窗**，复用窗内已存 observations、
  不重新转录取图，两侧相邻卡不动，详见 [04 §4.3.5](../04-data-flow.md#435-单卡重写)）、分类整体覆盖
  （重命名同事务改写卡片）、分类管理向导（未改动的默认分类按界面语言显示，编辑并保存即
  改写为本地文案；职业预设与分类元类型 `archetype` 见下方 2026-10-17 记录）、失败 / 处理中状态、当前日 15 秒实时跟随与 4 点边界自动
  重拉、帧回放（`GetCardMedia` + `/media/frame`）、周视图（hover 展开、日历选择）、
  卡片审查流；审阅判断已持久化（`card_reviews`），支持在详情页读取 / 修改并刷新当日统计；
  摘要拇指评分已持久化（`card_ratings`），详情页可投上 / 下并再次点击撤销，两者都不改写卡片，
  因此都不发 `timeline:updated`。Windows 时区回退
  （`ZoneName` 注册表回退）已补齐，只影响新读取的页面。
- 失败提示：日视图分类栏有失败记录且实例可写时显示「删除当天失败卡片」。一次点击软删除
  所选逻辑日的失败批次，保留同一时段的原活动卡片和截图。跨凌晨 4 点的同一失败批次从两侧
  日视图移除。写入后通过 `timeline:updated` 重新拉取。
  时间轨道和详情页按批次 `kind` 显示本地化原因；Provider 请求相关错误引导用户
  检查设置与连接，输出不完整 / 不合法单独建议重试或更换模型；`no_provider` 显示为本机配置缺失，存储 / 分析错误显示为 Daygo 问题。
  超时与 HTTP 5xx 分别显示，旧 `network` 不再仅提示连不上服务。
  不同原因或自动重试状态的相邻批次分开呈现，不直接把诊断 `message` 当成界面文案。
  单卡重生成失败时原卡保留，详情操作区按绑定错误码显示本地化原因与下一步；
  `provider_failed` 在现有契约下包含请求失败和输出校验失败，前端不展示原始诊断文本。
- 开发便利：Vite 开发服务在绑定缺失时提供匿名只读样例（`frontend/dev-fixtures/`），
  页面明确标记"仅开发"；production bundle 不含其 payload。
- 页头保留录制暂停 / 恢复按钮与本地化时区，不显示“已跟踪 N 分钟”及其分隔圆点。

**当前边界**：分析帧读取经 app 的 `mediaFrameSource` 转发 `platform.Media`；资源处理器也经同一端口读取，
不再直接读取 staging 文件。卡片阶段互斥仍是全局而非按重叠范围。

**当前边界（2026-10-13 复核）**：auth 批次 UI 标志说"不会自动重试"但 `RequeueFailed`
仍按状态 / 冷却 / 尝试次数重排，未按 `failure_kind` 排除（语义需决策）；Retry-After 无抖动
（多组同限流时刻齐重试）。转录图片上限已按 Provider `maxImages` 接入。
Gemini 转录优先使用当前批完整覆盖的已收尾原始 MP4 分段，模型输出的帧索引映射回真实采集时间。
其他情况使用截图，详见 [视频分段决策](../decisions/providers-gemini-video.md)。
人工编辑被相邻批次回滚的旧缺陷已于 10-05 修复，不再列为未修；自动改写保护人工编辑 /
审阅 / 评分 / 删除，显式单卡重新生成仍可替换，见[人工输入保留决策](../decisions/timeline-human-card-preservation.md)。

验证摘要见下方[验证记录](#验证记录)。

## 能力与跨层职责

| 输入 | 可先推进 | 真实接入条件 |
|---|---|---|
| recording: capture / media-read | 匿名帧索引、分段与解码 fake | G-data、真实持久帧与分段可读 |
| providers: provider-client | 固定 LLM 响应测试分批、空闲、解析与重处理 | 用户配置服务真实可用、取消和重试契约一致 |
| data: db-core / diagnostics | 固定卡片库设计事务、查询和诊断计数 | 迁移 / 所有权 / 事务通过，失败计数可查询 |
| preferences: settings-access / ui-bridge | DTO、事件与 store fixture | G-host、真实绑定和生成 DTO |

输出 time 与 cards，可分别供 daily / weekly 验收，不等时间线页面全部完善。
internal/analysis 拥有调度、媒体准备、批次路由粘性与范围串行化；internal/ai 拥有统一文本 /
图片 / JSON Schema 调用、协议、重试、提示词与解析，且不读取分段路径；internal/insight 只读
聚合；卡片、批次、observations、分类、llm_calls 和审阅 / 评分（`card_reviews`、
`card_ratings`）的 schema / repository
统一落 internal/storage。llm_calls 只记录 attempt 元数据，不保存模型正文。本模块完善
internal/timeutil。
internal/app 负责绑定与数字 ID 资源入口，平台 Media 读像素；媒体缓存有界。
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

1. 固定时间、分批、空闲、解析、事务夹具；补完整 time 能力并先提供给 daily / weekly。
2. 在 internal/storage 交付卡片与分类、批次等 repository，独立验收 cards；
   ReplaceCardsInRange 单事务保持 03 §3.5 四项规则，SkippedCards 必须计入诊断。
3. 用 Capture / Provider / Media fake 打通“解码匿名帧 → 结构化 observations → 结构化 cards”
   两段分析流水线、取消、重试、批次内 fallback 粘性与范围串行化；整批空闲时保持零 LLM 调用；
   接真实能力后逐段验证，所有 goroutine 有所有者与退出路径。
4. 接时间线 / 分类 / 媒体绑定、资源处理器、store、事件及 UI；写后等事件重拉。
   单独交付 Media.EncodeVideo / 有界缓存并与 recording 协调公共端口和编码决策。
5. 与 recording / providers 跑 G-loop；与 daily / weekly 以 cards 查询做独立集成；
   14 天和真实日期边界按 G-stability 另记。

## 验收、阻塞与回退

完成要求：时间线真实用户闭环、行为 / 事务 / 资源 / 双侧契约通过，G-loop 通过；
长时间稳定性另列状态，7 天不代替 14 天和 DST。
fake 能证明确定性逻辑，不能证明 LLM 文本一致、真实截图或网络质量。
上游未就绪时可做 time、cards、解析及聚合；大规模 UI 受 G-host 限制，该门禁已于 2026-09-22 经用户实测验收（无逐项运行记录），大规模 UI 扩张解锁。

待决：解析失败的用户提示（禁止静默丢弃）、统一重试体验归 timeline 产品；
视频编码协同 recording，性能标准按现有风险 M-2 验证；新交互先补 01 / 05。
回退：停止新增分析并取消所属任务，保留捕获、批次和原有卡片；
事务改写失败不提交，不以删除卡片重建的方式回退。schema 回退遵循 data 的备份恢复策略。

## 验证记录

- **2026-11-30（用户确认验收；对话时 `test` 位于 `2e2438a`，用户未说明所测构建）**：
  用户确认日视图一键删除失败批次（11-08）、真退出取消未完成手动分析（10-02 实现，10-13 已确认）
  及 `card_merge` 卡片合并在真实客户端与 Wails 中的完整流程满足需求，记为**用户确认已验收，
  未附逐项运行记录**。11-07 转录提示词等同期其他增量不在本次确认范围。

- **2026-11-23（时间线卡片样式；基于 `2761766` 的 `test` 工作树，macOS arm64）**：
  以 `v0.5.1` 为基准恢复日视图的分类色条、标题和时间布局、周视图的分类色边框以及生成、
  暂停与失败卡片的外观。暂停文案沿用当前对比度较高的颜色。Chromium 匿名夹具的 19 项检查通过，
  覆盖浅色 / 深色、窄窗口、短卡与长标题、空闲、重生成、选中、周卡展开 / 收起、点击暂停卡触发
  继续录制事件，以及正常路由打开卡片详情。`./scripts/gate.sh` 与 `git diff --check` 通过，
  前端 319 项单测通过，Windows 安装器夹具 6 项通过、10 项因缺 Windows 主机跳过。
  受跟踪 Go 文件的格式检查无输出，门禁中的 `gofmt -l .` 列出既有忽略目录中的临时 Go 文件。
  已安装桌面 WebView 待验证。回退为撤销本次提交。

- **2026-11-08（批量删除所选日失败记录；基于 `99c3360` 的 `test` 工作树，macOS arm64）**：
  先写匿名夹具，新绑定与前端操作缺失时失败。Go 夹具确认原卡片与同批次、同时间窗的
  重处理失败记录同时可见。写入后原卡 DTO 逐字段相同，只有选定日窗口内的失败批次被软删除，
  跨 4 点两侧收到刷新事件，边界外和进行中批次保留。重复调用成功，只读实例拒绝写入。
  前端夹具验证写失败可重试、重复点击合并为一次调用、按事件回读，以及删除刷新与切日并发。
  Chromium 使用临时 HTTP 绑定桥连接真实 Go 后端和匿名 SQLite，点击后两条失败记录消失，
  重叠原卡及次日失败记录保留，周视图隐藏入口。桥接事件由夹具模拟，未运行已安装 Wails 或真实 Provider。
  `./scripts/gate.sh`、`git diff --check` 与 Go 定向 race 检查通过。前端 300 项通过；
  Windows 安装器 6 项通过、10 项因缺 Windows 主机跳过。受跟踪 Go 文件格式检查无输出，
  门禁中的 `gofmt -l .` 仅列出已有忽略目录的临时文件。可回退本次代码，无 schema 迁移；
  已软删除的失败批次保持软删除状态。

- **2026-11-07（按媒体拆分转录提示词；基于 `fb300c7` 的 `test` 工作树，macOS arm64）**：
  匿名夹具使用播放秒与实际采集时间不同的帧，校验图片、视频、视频转截图回退各自发送
  对应提示词，保持既有索引、语言和 JSON Schema。单卡生成与纠错夹具检查应用关系、
  讨论与执行区分、详情禁止复述。先加夹具，旧实现缺独立视频入口，随后
  `CGO_ENABLED=0 go test ./internal/analysis` 通过。`./scripts/gate.sh` 退出 0，Go / 三平台
  核心交叉构建、前端 299 项测试 / 类型检查 / 构建、文档检查通过，Windows 安装器 6 项通过、
  10 项因缺主机跳过。gofmt 仅列出既有忽略目录中的临时文件。未运行真实模型输出对照或
  Wails 真机。回退可撤销提交，无需迁移数据。

2026-10-13 卡片合并增量（`test`，基于 `f04a6ef` 工作树，macOS arm64）：

- 输入 / 期望：匿名相邻、重叠与跨凌晨 4 点卡片 → 一个受保护的新行，源卡软删除且原文、
  视频与反馈行保留；新行不继承旧评分 / 审阅。重复或同时使用旧 ID → 仅一次提交，其余 `not_found`。
  重复 ID、缺失来源、空隙、超过四小时、内置分类、未知目标、无效 metadata、未选中重叠行、
  注入插入失败 → 整笔不改原卡。纽约 DST 回拨同名时钟端点 → 保持一小时的真实 Unix 区间；
  加德满都跨 4 点 → 两日投影均可见。自动分析不能覆盖新行，陈旧来源不能重新生成覆盖新卡。
- 先写存储 / 工具目录 / 绑定 / 串行化夹具，再实现；无实现时编译或目录断言失败。
  工具目录预期由 16 项显式改为 17 项（六读十一写），额外一项是 `card_merge`；未更改已有
  单卡重新生成夹具的期望。DTO 黄金 JSON、同源绑定 / 执行器终态与事件、只读实例拒绝、
  对话只读 / edits、真实匿名 socket 默认拒绝 / 开启成功 / 重放拒绝与无参数审计、MCP 严格
  schema / stdio 转发和 CLI socket 转发均通过。本次对话 Provider 为本地 HTTP 模拟服务器。
- `CGO_ENABLED=0 go test ./internal/storage ./internal/analysis ./internal/chat ./internal/app ./internal/mcp ./internal/agentcli ./internal/agentbridge` 通过。
  `CGO_ENABLED=0 go test ./internal/storage -run TestMergeCards -count=1` 通过（含反馈保留、并发重放、DST）。
  `CGO_ENABLED=0 go test ./internal/app -run 'CardMergeDTOGolden|CardMergeToolMatchesBinding|CardMergeBinding' -count=1` 通过。
- `go test -race ./internal/storage ./internal/analysis ./internal/chat ./internal/app ./internal/mcp -run 'MergeCards|CardMerge|CardMutation|RegenerateCardRejectsSourceMerged' -count=1` 通过。
- `./scripts/gate.sh` 通过：核心 build / 全 `internal` 测试 / vet、前端 269 项单测 / typecheck / build、
  三平台无 cgo 核心交叉构建、69 份文档链接检查。`gofmt -l .` 无输出，`git diff --check` 通过。
  Windows 安装器 16 项中 6 通过、10 因缺 Windows 主机跳过，跳过不计通过。
  原生通知部署目标警告与 race 链接器 LC_DYSYMTAB 警告仍出现，未涉及该部分源码。
- 限制：真实 Wails 对话、实际 Provider、外部 MCP 客户端与 Windows / Linux 主机测试未运行；
  交叉构建只证明编译。本次增量未沿用此前用户确认作为验收证据。
  回退可关闭各通道既有修改权限或回退本次代码；无 schema 迁移，既有合并行仍可读取，
  回退代码不会自动拆回已合并卡片。源卡记录未物理删除。


2026-10-13（`test`，基于 `bf49b34` 工作树；来源：本次用户明确确认全部待验收项已完成）：
提示词 / 默认预算 / token 终止与失败批次恢复、退出取消、人工输入保护、媒体和后续界面增量的真实 Provider / Wails 闭环，均记为**用户确认已验收，未附逐项运行记录**。
本条新增用户确认证据；下文旧日期的失败 / 跳过 / 未运行结果不改写。
本轮仅同步文档，未重新执行真实集成或长期观察；统一证据边界见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)。

- **2026-10-09 卡片输出精简与 token 终止恢复边界（基于 `f39089b` 的 test 工作树，macOS arm64）**：
  用户后续重试 #436 的只读元数据在 11:23–11:25 显示：转录成功，三个卡片 attempt 均
  `invalid_output`、输入 6353 / 输出 8192，最后固定说明为响应未完成；翻倍没有解决该批次。
  没有原始响应，仍不能确认当时具体的 incomplete_details 或推理占比。
  先写夹具再实现：六个生成 / 纠错入口的预算预期显式由 8192 改为协议默认 0，匿名
  Provider 模拟需要超过旧额度的完整生成；三协议明确 token 原因只请求一次，其它无效
  响应仍有界重试，错误优先级 / 脱敏用量 / 回退成功另有夹具。原协议矩阵由裸客户端
  改为包重试装饰器，调用数预期明确改为 token 终止 1 次、其它无效输出最多 3 次。
  Anthropic 卡片 0 额度保留必填 8192，显式正数和其它 0 请求不变。
  篇幅夹具显式加入字段分工、合并连续重复 observation、保留历史点和紧凑 JSON，六个
  入口先失败后通过；移除长标题和逐项动作展开，摘要通常一两句，详细摘要无补充则空。
  不新增硬字数 / 条目上限，不改变 Schema、时间覆盖、分类、存储或批次级重试。
  临时匿名生产提示词 / Schema 对比：固定 15 分钟、30 条合成 observation、三个文件
  对应编辑 / 测试 / 文档阶段；旧 / 新提示均省略输出预算，不启用续写、重试或回退。
  常规只读 WAL 查询失败后，配置从 `mode=ro&immutable=1` 主库检查点读取并设
  `query_only=ON`，不保证捕获最新 WAL 配置；密钥只在内存取自钥匙串。没有读取或发送
  真实活动正文，没有修改用户库；临时源码已清除。
  第一组旧 / 新均 HTTP 200、Schema / 全窗覆盖通过、1 张卡 / 3 个活动点、3 个文件名
  保留。解析后的 JSON 为 1060 / 935 字节（约减少 12%），详细摘要 203 / 157 字；
  总输出 token 为 279 / 561，报告推理 token 为 0 / 310。第二组旧提示返回
  `invalid_output`（输出 442，推理 0，未保存正文，具体原因未确认）；新提示通过同样
  检查，JSON 985 字节、详细摘要 170 字、输出 712 / 推理 449。
  这两组只证明匿名输入的新输出可用，不能证明普遍减少总 token；推理用量仍有波动。
  `CGO_ENABLED=0 go test ./internal/analysis ./internal/ai/... -count=1` 与
  `./scripts/gate.sh` 通过：Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、
  前端 266 项单测 / typecheck / build、文档 62 篇 0 问题；Windows 安装器 16 项中
  6 项通过、10 项需目标主机而跳过。`gofmt -l .` 无输出、`git diff --check` 通过。
  Wails 引导成功，既有 deployment target / 原生可用性告警保留。
  #436 实际恢复、已安装应用 / Wails 回归与目标平台测试未运行，不提升 G-loop / G-native。
  回退：撤销本次提交，恢复统一 8192 与原重试 / 篇幅指导；无数据迁移。

- **2026-10-09 轻量提示词篇幅指导（基于 `73d6be0` 的 test 工作树，macOS arm64）**：
  新匿名契约夹具先在 fresh / ongoing / scoped 的生成与纠错六个入口复现缺少指导，
  再将三个短句段落接入共用输出契约，并移除详细摘要中逐次展开每个动作的要求。
  夹具明确要求保留有用的具体信息，不把补充细节仅限于活动变化；不新增数字型内容上限，
  也不改变现有 Schema、输出预算、覆盖、语言或存储截断行为。
  `CGO_ENABLED=0 go test ./internal/analysis -count=1` 与 `./scripts/gate.sh` 通过：Go 内部
  测试 / vet / 无 cgo 构建、三平台核心交叉构建、前端 266 项单测 / typecheck / build，
  文档 61 篇 0 问题；Windows 安装器 16 项中 6 项通过、10 项需目标主机而跳过。
  `gofmt -l .` 无输出，`git diff --check` 通过；Wails 引导有既有原生可用性 / deployment target 告警。
  契约夹具只能证明指导进入提示词，不能证明模型遵守或降低截断率；
  本次真实 Provider / Wails 与 #436 重试未运行，不提升 G-loop / G-native。
  回退：撤销本次提交即可，无数据迁移；此前 8192 输出预算仍保留。

- **2026-10-09 卡片输出预算与失败建议（基于 `e28953e` 的 test 工作树，macOS arm64）**：
  连接层只读查看用户报告批次的脱敏元数据，10-09 最新一轮转录成功（输出 2718 tokens），
  三次卡片调用均 `invalid_output`、输出 4096 tokens，最终固定错误说明为响应未完成。
  这强烈指向原 4096 上限不足，但原始响应未保存，不能确认当时的 `incomplete_details`、
  推理占比或具体正文；未读取截图 / observation / 卡片内容，未修改用户库或配置。
  临时匿名请求使用已保存服务 / 模型、生产卡片提示词 / Schema、固定 15 分钟与四条合成
  observation，仅比较预算：4096 与 8192 均 HTTP 200 / completed，一张卡通过 Schema 与
  时间覆盖校验，输出分别 312 / 327，报告推理 tokens 均为 0。它没有复现原批次截断，
  不能证明原批次恢复；临时程序已移除，不保存密钥、地址或响应正文。
  [DeepSeek 官方 Responses 文档](https://api-docs.deepseek.com/api/create-response/)
  （10-09 核验）说明输出上限包含可见输出与推理 tokens；不据此推断用户网关的默认推理行为。
  显式决定将卡片上限翻倍为有限 8192；匿名预算夹具先复现三个模式的首轮 / 纠错共六项失败，
  前端新标题 / 建议夹具先失败两项，再实现。既有非输出错误的标题与建议不改。
  `CGO_ENABLED=0 go test ./internal/analysis -count=1` 通过。共享工作树的门禁脚本返回成功，
  但 `gofmt -l .` 列出并发修改中的 `internal/app/journal_reminder_test.go`，退出码不证明格式通过。
  最终在 `abba367` 加本次修改的独立临时快照执行 `./scripts/gate.sh`，完整通过：
  Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、前端 266 项单测 / typecheck / build，
  文档 60 篇 0 问题；Windows 安装器 15 项中 5 项通过、10 项需 Windows 主机而跳过。
  独立快照 `gofmt -l .` 无输出；本次路径的 `git diff --check` 通过。
  并发提交 `075ae73` 完成后，共享工作树再跑完整门禁通过：前端 266 项、文档 61 篇 0 问题，
  Windows 安装器 16 项中 6 项通过、10 项跳过；再次确认 `gofmt -l .` 无输出。
  Wails 引导有既有 macOS deployment target / UserNotifications 可用性告警，编译成功。
  真实 #436 重试 / Wails 回归未运行，交叉构建仅证明编译，不提升 G-loop / G-native。
  回退：独立撤销本次提交即可，无 schema 迁移；旧版本会恢复 4096 上限与原建议。

- **2026-10-07 清理旧分析探针（基于 `f0688d4` 的 test 工作树，macOS arm64）**：
  删除 `scripts/probe/analysis.go` 及唯一为它提供入口的 `internal/analysis/probe.go`。
  旧脚本直接读取 staging 文件并拒绝非零帧索引，未接当前 `platform.Media` 分段解码；
  同时使用 `storage.Open` 而非连接层只读打开，旧“只读探针”说明与代码不符。
  全仓引用检查确认 `Service.Probe` / `ProbeResult` / `ProbeError` 没有其它消费者；
  正式流水线、重处理、媒体端口与匿名回归夹具保持原行为和期望值。
  本次不运行旧脚本，不打开用户库，不发送录制数据；回退可独立 revert 本次清理提交。
  清理前运行 `CGO_ENABLED=0 DAYGO_ANONYMOUS_PROBE=0 go test ./internal/analysis -v -count=1`，
  清理后运行 `CGO_ENABLED=0 go test ./internal/analysis -v -count=1`；两份结果按测试名比对，
  95 项顶层回归均为 PASS，仅删除原本 SKIP 的 `TestLocalAnonymousProbe`，未改夹具期望。
  `./scripts/gate.sh` 通过：Go core / vet、三平台无 cgo 核心交叉构建、前端 265 项测试 /
  typecheck / build、60 篇文档 0 问题；Windows 安装器 15 项中 5 项通过、10 项需目标主机跳过。
  `gofmt -l .` 无输出，`git diff --check` 通过。交叉构建仅证明编译；未运行真实 Provider、
  Wails、原生捕获或安装升级，不提升原生 / 真实闭环验收状态。

- **2026-10-05 人工卡片保留（基于 `6491f28` 的 `test` 工作树，macOS arm64）**：
  匿名连续两批先复现标题 / 摘要 / 详情 / 审阅 / 评分丢失与人工删除被重新生成；区间扣除与
  撤销反馈夹具也先失败。按 [决策](../decisions/timeline-human-card-preservation.md) 分开自动与
  显式单卡替换：v23 标记编辑 / 删除，旧存活卡片保守保留，事务内保护反馈与生成期间的编辑；
  模型输出只写剩余区间，时间点 / 分心区间同步裁剪，不复用整段视频。
  `CGO_ENABLED=0 go test ./internal/storage ./internal/analysis ./internal/app ./internal/insight -count=1`
  通过；定向夹具覆盖独立编辑、单独审阅 / 评分、删除、撤销、多个保护区间、4 点逻辑日、
  在途人工编辑、空闲短路、匿名 v22→v23 数据保留与重启读回。
  `go test -race ./internal/storage ./internal/analysis -run '^(TestGeneratedRewrite|TestMigrateV22|TestNextAutomaticBatch|TestHumanEditWhile|TestIdleBatchKeeps)' -count=1`
  通过。最终 `./scripts/gate.sh` 通过：Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、
  前端 249 项单测 / typecheck / build、59 篇文档 0 问题；Windows 安装器 9 项中 4 项通过、
  5 项需 Windows 主机而跳过。`gofmt -l .` 无输出，`git diff --check` 通过。
  此门禁覆盖同日分类身份、覆盖校验、活跃分段清理、系统暂停收尾和人工输入五项修复，
  另有 storage / analysis / recorder 定向 race 与 macOS 合成像素原生收尾 / 回放证据。
  Wails 引导有既有原生编译告警但成功；没有修改既有测试预期，真实 Provider / Wails、
  实际睡眠 / 锁屏 / 屏保、Windows 原生增量与 G-loop 未复测。
  旧 schema 无法区分历史人工删除与自动淘汰，因此不为旧软删除行猜测保护标记；
  显式单卡重新生成仍可替换人工输入，原卡反馈按既有契约退出统计。
  回退旧版本前须停止宿主、保留 v23 副本并恢复升级前备份，不能直接降 schema。

- **2026-10-05 首次批次覆盖校验（基于 `56a9b1a` 的 `test` 工作树，macOS arm64）**：
  匿名 31 帧 / 15 分钟批次仅返回中间 1 分钟，旧实现误记 succeeded；单元夹具也复现
  fresh 提前返回和模型起点推迟改写起点。修正后首尾各报缺口，三次请求仍不完整时批次失败、
  不写卡片；完整短批次仍合法。`CGO_ENABLED=0 go test ./internal/analysis -count=1` 通过，
  没有修改既有夹具预期。未运行真实 Provider / Wails，不提升 G-loop 验收。回退还原本次提交，
  无 schema / 用户数据迁移，但旧版会再次接受覆盖缺口。

- **2026-10-05 分类身份保留（基于 `4fb8fb7` 的 `test` 工作树，macOS arm64）**：
  匿名夹具先复现未改动保存使计划引用置空、目标外键失败，以及重复 ID 被接受；
  改为按 ID 更新、仅删除缺失分类，名称互换先释放唯一名称再统一更新。
  夹具覆盖未改动 / 改名 / 互换的引用保留、真正删除的外键策略、重复 / 内置 ID 拒绝与事务回滚。
  `CGO_ENABLED=0 go test ./internal/storage ./internal/app ./internal/insight -count=1` 通过。
  无 schema 变更；未验证真实 Wails 分类编辑，不提升 G-loop 验收。回退可还原本次代码提交，
  但会重新引入引用丢失 / 保存失败；无需数据库降级。

- **2026-10-04 服务失败归因（基于 `25e4070` 的 `test` 工作树，macOS arm64）**：
  只读目标批次与 attempt 元数据：最近一轮主模型转录成功、卡片请求三次 `invalid_output`，
  随后备用模型三次 HTTP 502，最终 `failure_kind=network`；这只证明失败阶段 / 分类，
  未保留原始响应，不能反推具体 Schema 字段。运行中的开发二进制包含当天最新提示词标记，
  不把本次问题简单归因于旧提示词未生效。只读已保存配置与钥匙串、一次一请求的临时匿名探针
  使用固定 15 分钟窗口、四条合成文本 observation、生产卡片提示词 / Schema 和 4096 输出上限：
  当前 GPT 路径返回 HTTP 502；已保存的 DeepSeek Responses 路径首次 HTTP 200、completed、
  无 token 上限终止，但顶层 `additionalProperties` 校验失败；同一匿名输入另一次通过 Schema，
  返回一张卡片。未输出密钥、endpoint、正文，未读真实截图 / observation / 卡片，未改用户配置
  或数据库；临时探针已删除。这些请求不证明原批次恢复或稳定性，不算 G-loop 增量验收。
  先改分类夹具的显式预期：502 / 503 → `service_unavailable`，请求 / HTTP 408 超时 →
  `timeout`，断连 / HTTP 200 响应中断仍为 `network`；旧实现五项失败，前端新增类别夹具两项失败。
  实现只改变分类与九语言提示，保留重试 / 回退、Schema 校验与历史数据。
  `CGO_ENABLED=0 go test ./internal/analysis -run '^TestFailureKindClassification$' -count=1`
  及 `./scripts/gate.sh` 通过：Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、前端
  249 项单测 / typecheck / build、58 篇文档 0 问题；Windows 安装器 9 项中 4 项通过、
  5 项因需 Windows 主机跳过，不记为通过。`gofmt -l .` 无输出、`git diff --check` 通过。
  Wails 引导构建有既有 deployment target / UserNotifications 告警及只读对账日志，构建成功，
  不代替原生回归；真实 Wails 新提示及真实失败批次恢复尚未验证。
  回退：恢复原分类逻辑时保留前端两种新增 kind 的显示分支，兼容已落库的新记录，
  避免旧界面误归为内部错误；无 schema / 用户数据迁移。

- **2026-10-04 提示词契约对齐（基于 `0a34025` 的 `test` 工作树，macOS arm64）**：匿名历史卡与固定 15 / 30 分钟窗口夹具先固定预期；旧代码上历史数组 / 字段形状、结构示例、fresh 历史范围、ongoing 改写范围及批次纠错语言五项测试失败，新增多卡首尾边界夹具在修正前亦失败。实现选择是遵循已有生产 Schema 和 Go 所有权闸门，不放宽校验或改夹具期望；存储对象只在提示词边界转换为字符串数组，原 metadata 保留。结构示例由 `ai.ValidateJSON` 使用生产 Schema 校验；批次 / 单卡纠错另用持续无效输出验证两次纠错都保留所选语言。`CGO_ENABLED=0 go test ./internal/analysis -count=1` 与 `./scripts/gate.sh` 通过（Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、前端单测 / typecheck / build、58 篇文档 0 问题；Windows 安装器 9 项中 5 项因需 Windows 主机跳过）。`gofmt -l .` 无输出、`git diff --check` 通过。限制：未调用真实 Provider、未替换已安装应用、未测量输出失败率改善，不把此前匿名 Provider 探针算作本次验证；G-loop 增量待验证。回退：撤销本次提示词与语言补充，无 schema / 数据迁移。

- **2026-10-03 新录制被历史队列饿死（基于 `1d5ea7a` 的 `test` 工作树，macOS arm64）**：现场只读元数据确认当日存在未分批帧，Provider 调用仍指向历史批次；该观察不读取屏幕、卡片正文或密钥。匿名真实存储夹具先于实现固定预期：第一条历史请求前新帧已分批且当前日先行、当前日 / 历史交替并各自正序、旧请求期间追加的新帧在下个批次边界发现、限流冷却仍分批、活跃段推迟不计尝试且不挡历史。旧代码前四项失败，修复后通过，未放宽行为期望；请求夹具明确使用图片上限 5 隔离单组请求，避免误把同批转录分组计成不同批次。调度现在连续处理队列时在批次之间发现新帧，当前逻辑日与历史队列公平推进，不抢占正在运行的请求；存储 schema、重试上限、冷却与卡片生成契约不变。凌晨 4 点、上海 / 加德满都 / 纽约时区及跨 4 点批次另有夹具；额外夹具先复现优先当前日会越过待处理前卡，修复后保证会被吸收的前卡拥有窗内较早批次先行，防止后续历史改写截掉新卡末端。`CGO_ENABLED=0 go test ./internal/analysis -count=1`、`CGO_ENABLED=0 go test -race ./internal/analysis -run '^TestScheduler' -count=1` 与最终 `./scripts/gate.sh` 通过（Go 内部测试 / vet / 无 cgo 构建、三平台核心交叉构建、前端 249 项单测 / typecheck / build、58 篇文档 0 问题；Windows 安装器 9 项中 5 项因需 Windows 主机跳过）。`gofmt -l .` 无输出、`git diff --check` 通过；Wails 绑定生成输出既有 `read_only` 对账 / 启动恢复日志及原生可用性告警，构建成功，不计原生回归。真实安装应用尚未替换，G-loop 增量待真实捕获 / Provider 验证；Provider 输出或网关失败仍可导致卡片生成失败。回退：撤销本次调度与夹具，无数据迁移。

- **2026-10-03 历史生成失败诊断（`1d5ea7a` 工作树，macOS arm64）**：只读批次与 attempt 元数据证明历史有成功终态与可见卡片，同时存在转录 HTTP 400、网关 502 / 超时及 Provider `invalid_output`。attempt 成功仅代表协议 / JSON Schema 检查通过，不等同卡片时间窗验证与事务提交。历史正文按隐私约束未保存，不能回溯确定每次格式失败的字段或截断原因。一次临时匿名探针使用五张相同 320×180 合成 JPEG、生产提示词 / Schema、固定 15 分钟窗口、当前已保存配置及钥匙串（不输出密钥 / endpoint / 正文）：`deepseek-v4-flash` 的 Responses 路径返回两次 HTTP 200，转录与单卡时间窗验证通过；备用 `gpt-5.6-sol` 的 Chat Completions 路径在转录时 HTTP 502。未重试、未发送真实截图、未改写用户数据；临时源与存储已删除。此结果只验证匿名小输入，不证明历史批次或真实复杂输入稳定；不改变 Provider 配置与既有验收范围。

- **2026-10-02 真退出取消手动分析（`test` 工作树）**：手动重试 / 整日重分析记录入队前终态；
  真退出先取消并等待调度器与单卡重生成，再恢复未完成手动批次，失败批次停止自动重试。
  原卡片与已成功结果保留，关闭窗口后仍继续后台任务；强杀 / 崩溃恢复维持原规则。
  匿名真实存储夹具覆盖排队重试、处理中重分析、原成功终态恢复、已完成结果保留、原卡片
  保留、启动恢复 / 冷却不重新排队、退出取消与等待单卡任务、退出后拒绝新手动任务。
  macOS arm64 上 `./scripts/gate.sh` 通过（Go / 前端 / 三平台核心构建 / 文档检查；
  Windows 安装器 9 项中 5 项需 Windows、已跳过），`gofmt -l .` 无输出；
  `CGO_ENABLED=0 go test -race ./internal/app -run '^TestShutdown(Cancels|WaitsForScheduler|LeavesAutomatic)' -count=1`
  通过，另覆盖等待调度器最后写入完成、自动分析的启动恢复不变。限制：未在真实 macOS Wails 窗口与 Provider 请求中实测；
  内存原状态不覆盖强杀，退出恢复写入失败时只记录错误。回退：撤回本次代码，无 schema 变更。


- **2026-10-02 日视图对齐 Dayflow（`frontend-lab` 分支）**：日 / 周切换改为两种模式各自持有完整布局、叠放在同一格内
  同时交叉淡化（日 0.95 ↔ 1、周 1.05 ↔ 1，240ms ease-out-quart，取自 Dayflow `MainView`），修复切换时日视图被挤成
  单列（左右变上下）再回闪；底部按钮移入日视图并按 Dayflow `timelineFooter` 摆放——「复制时间线」改为主题次级按钮、
  轨道右下 24 / 17px，「审阅卡片」为原版橙紫渐变叠卡计数徽章、轨道下方居中且无待审时隐藏；暂停状态卡可点击或回车
  恢复记录（Dayflow `handlePausedStatusCardTap`），记录中状态卡不响应；日卡片首次出现时按 Dayflow 交错入场（右移
  12px 淡入、间隔 30ms、50ms 起），刷新同一天不重播。卡片与顶栏样式未改。验证：typecheck、unit（203 项）、build
  通过；Vite 匿名夹具在内置浏览器中测得切换全程日视图保持左右排布、按钮位置与原版间距一致、69 张卡片入场动画
  触发；在内存中把录制状态置为 paused / capturing（`perform` 打桩，未连后端）验证点击 / 回车各调用一次
  `resume`、记录中不调用。限制：未在真实 Wails 窗口与真实暂停状态下点验；未做真机帧率测量。

- **2026-09-29 本地 Qwen3-VL 配置复测**：LiteLLM 既有别名改用 8B Instruct 与 8192 上下文后，
  匿名 PNG 经生产提示词完成转录和卡片生成，严格 Schema、分类及固定时间窗检查通过。
  生产代码未改；不写用户卡片，真实历史批次重试及 Wails 展示未复测。
  配置、命令、耗时、限制及回退见 [providers 验证记录](providers.md#验证记录)。

- **2026-09-25 单卡重生成失败提示**：确认绑定失败不写入改动；详情操作区改按稳定错误码
  提示原因，覆盖未配置 Provider、Provider 失败、时段冲突、证据缺失及其他错误；
  匿名错误码夹具验证原始诊断不进入界面文案；隔离工作树的 `./scripts/gate.sh` 通过
  （Go / 前端单测、跨平台 Core 构建、前端构建和文档检查）。
  真实 Provider 失败与 Wails 详情面板尚未在本次实测。

- **2026-09-25 短末卡首次生成折叠**：匿名双批次夹具先复现首次输出两张卡时，
  10:25–10:31 短末卡被保留，而单卡重生成会并入前卡；增加同次输出末两卡折叠后该夹具通过。
  纯函数夹具覆盖 13 分钟、4 分钟间隔、60 分钟跨度及 `Idle` 前卡边界。
  `./scripts/gate.sh` 通过（Go / 前端单测、跨平台 Core 构建、前端构建和文档检查）。
  真实 Provider 输出与历史卡片未在本次重跑。

- **2026-09-25 失败归因提示**：匿名相邻 `network` / `internal` 夹具验证分组不混因；
  前端夹具覆盖各 Provider 类别与内部错误分流，中英文文案经类型检查与单测验证；
  `./scripts/gate.sh` 通过（Go / 前端单测、跨平台 Core 构建、前端构建和文档检查）。
  真实 Provider 失败展示及 Wails 窗口未在本次单独实测。

- **2026-09-23 回归修复**：空闲批次前驱越界卡片与重生成批次竞态由 Go 夹具验证；周视图“今天”改按后端逻辑日窗口判断，前端单测及 `./scripts/gate.sh` 通过。真实历史库未在本次重跑。

- **退化时钟串（2026-09-23）**：匿名 `4:30 PM`–`4:29 PM` 夹具要求校正循环提示模型，
  存储层保留同批合法卡并将退化卡计入 `SkippedCards`，不生成约 24 小时卡片。
  `go test ./internal/analysis ./internal/storage ./internal/timeutil` 通过；真实 Provider 对校正提示的响应未单独验证。
- **跨 4 点时间片（2026-09-23）**：匿名 03:30–04:30 卡片夹具先复现前一日计成 60 分钟；
  修复后 `CardsForDay` 在相邻两日均可查到同一原始卡片，`GetTimelineDay` 每日只展示并
  统计 30 分钟，周明细按 4 点分段，范围总量取交集；另覆盖纽约 DST 回拨、半小时与 45 分钟时区。
  `go test ./internal/storage ./internal/app ./internal/insight`
  通过；真实历史库与长时间跨日运行尚未单独复核。
- **存储与分析（2026-09-12—21）**：`go test ./internal/storage/ ./internal/analysis/ ./internal/app/`、`go vet`、`CGO_ENABLED=0 go build ./...` 及迁移夹具覆盖卡片事务改写、分类、批次重试、范围边界、单卡重写、appSites 回填和评分。具体算法与约束见 [03 §3.5](../03-data-model.md#35-时钟串派生) 和 [04 §4.3](../04-data-flow.md#43-分析流水线)。
- **前端（2026-09-11—21）**：typecheck、单元测试与 build 覆盖日 / 周视图、编辑、重处理状态、图标、分类本地化和详情页审阅 / 评分；Vite 预览使用匿名夹具。评分迁移为 v18，`card_ratings` 仅保存 `up` / `down`，再次点击撤销；审阅和评分都不改写卡片。
- **原生与闭环**：历史记录包括 macOS 真实像素及分段 smoke；真实 Provider、Wails 时间线与长期观察由用户于 2026-09-22 确认验收，未附逐项运行记录。搜索尚未实现，见 [09 §9.1](../09-roadmap.md#91-模块总表)。
- **2026-10-12（`test`）检查器进度条统一**：当日目标的专注 / 分心条、今日计划完成条、「你的回顾」条与审阅完成页
  的回顾条统一为 `styles/base.css` 的 `.dg-meter`（14px 轨道 + 细描边与内阴影，8px 胶囊填充，各填充投出同色阴影，
  token `--dg-meter-track` / `--dg-meter-track-shadow`）；回顾的「中性」色由 `#e7e4ec` 改为 `#bcb8c4`，否则在浅色轨道上
  不可见。饼图去掉体积 / 高光叠层，扇区改为纯色并投出同色阴影。前端 typecheck、unit、build 通过，外观由用户人工检查。
- **2026-10-12（`test`）饼图阴影修正**：上一条中扇区的 CSS `filter: drop-shadow()` 在 macOS WKWebView 中不绘制
  （WebKit 对 SVG 子元素的 CSS 滤镜支持不可靠），用户报告饼图无阴影；底盘、扇区与中心圆盘的阴影改为 SVG
  `<filter>`（扇区组用 feGaussianBlur + feOffset 取自身颜色作同色阴影）。前端 typecheck、build 通过，外观由用户人工检查。
- **2026-10-12（`test`）饼图玻璃透光**：扇区 `fill-opacity` 0.88（悬停扇区为 1），环带叠一层左上起渐隐的白色高光
  （screen 混合，只提亮不改色）与外缘细反光线（顶部 0.38、40% 处淡出，按用户反馈由 0.85 / 65% 调淡）；深色主题减半。
  前端 typecheck、build 通过，外观由用户人工检查。
- **2026-10-17（`test`）分类元类型、首次引导预设与主题色板**：v24 迁移为 `categories` 追加
  `archetype`（`forge` / `sanctum` / `nexus` / `camp` / `order`，schema CHECK 封闭，按名称回填，见
  [03 §3.3.3](../03-data-model.md#333-分类)）；新绑定 `ApplyCategoryPalette`（单事务按顺序着色）与只供首次引导使用的
  `ApplyCategoryPreset`（引导完成后返回 `conflict`）。按用户决定，**职业预设不进分类向导**（整套替换会带来删除与引用问题），
  只在新用户引导里出现，内容取自 Dayflow `OnboardingCategoryPreset` 的七个角色（名称、说明与起始配色一致，九语言本地化，
  元类型为 Daygo 自加）。分类向导保留第二步的 5 套色板（草稿有未保存修改时先确认）与编辑行的元类型选择器。
  删除分类后旧卡片保留原分类名、显示为灰色 `#7D7A84`，行为不变。
  证据：匿名 v23 夹具 `v23-category-archetype-source.db` 验证回填与 CHECK；storage / app 测试覆盖预设保留被卡片 / 计划 /
  目标引用的分类、非法颜色 / 元类型 / 内置名拒绝且不写入、引导完成后拒绝、色板循环与内置色不变、只读实例
  `not_capture_owner`；`categoryPresets.test.ts` 以 Dayflow 英文名称为夹具并检查九语言文案齐全不重名，
  `colorPalette.test.ts` 检查色板格式与亮度。`CGO_ENABLED=0 go test ./internal/storage ./internal/app`、前端 typecheck / unit 通过；
  外观由用户人工检查，真实 Wails 窗口与既有用户库升级未实测。
- **2026-10-17（`test`）暂停胶囊、切换日期与按钮统一**：顶栏暂停按钮改为复刻 Dayflow
  `PausePillView` 的 `PausePill.vue`（点击弹性展开出 ∞ / 1 小时 / 30 分钟 / 15 分钟，选定后收缩成橙色「继续」并在左侧显示
  暂停倒计时，再点恢复；宽度按渲染内容测量以适配九语言；悬停 / 按下缩放走合成层，避免文字抖动）。切换日期改为
  `load(day, { keep: true })`：旧日期保留在屏上、新上下文与数据一并提交，时间线与检查器不再卸载重建；超过 160ms 的切换
  只淡化时间线；计划 store 也不再先清空列表。时间线、分类向导、引导、录制权限面板、致命错误层、聊天抽屉与设置里的
  操作按钮统一为 `base.css` 的 `.dg-button` 家族（新增 `--sm` / `--lg` / `--block` / `--danger` / `--danger-subtle`），
  移除各处自绘的底色 / 虚线框 / 未定义变量。证据：`timelineDaySwitch.test.ts` 覆盖切换中不进入 loading、原子提交、
  失败落到新日期，以及计划列表不闪空；前端 typecheck / unit / build 通过。外观与动效由用户人工检查。
- **2026-10-17（`test`）移除主题色板**：按用户决定去掉分类向导第二步的 5 套配套色板，连同 `ApplyCategoryPalette`
  绑定、`CategoryRepo.ApplyPalette`、前端色板常量与 `presets.palette` 等九语言文案；分类颜色仍只经第二步的取色画布
  拖放设置。上一条记录中的色板能力与其测试一并撤下，其余（元类型、首次引导预设）不变。证据：`./scripts/gate.sh` 通过
  （前端 287 项单测，`bindings_test` 锁定绑定面不含该方法）；外观由用户人工检查。
- **2026-10-17（`test`）分类向导布局与交互**：向导改为「顶栏（步骤进度 + 关闭）/ 左说明 + 右列表 / 底栏」三段网格，
  关闭按钮不再浮在列表右上角；窄窗口（≤760px）改为单列。交互：行整体可点进入编辑并自动聚焦名称，Enter 保存、
  ⌘/Ctrl+Enter 在描述里保存、Esc 依次取消编辑 / 取消选色 / 关闭；空名与重名在行内提示且不收起；新建后未填写即切走会丢弃该空行；
  编辑 / 删除按钮常驻淡显；步骤进度条可点击切换；第二步除拖放外可「点选色块 → 点分类」连续上色；草稿有未保存修改时，
  关闭、Esc 与点遮罩先确认是否放弃。新增 / 改动九语言文案 `colorDragHint` `swatchDragHint` `colorPickedHint`
  `discardTitle` `discard` `keepEditing`。证据：前端 typecheck / unit（287 项，含九语言 key 一致与漏译检查）/ build 通过；
  外观与交互由用户人工检查。
