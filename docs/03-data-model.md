# 03 数据模型

> 本文定义 Daygo 自有的持久化结构。当前 `PRAGMA user_version = 28`，下文所列业务表均已落盘；
> 实际 DDL 以 [`internal/storage/migrate.go`](../internal/storage/migrate.go) 为准，冲突时以代码为准并同步修正本文。

表与 repository 随功能增量落盘，全部位于 `internal/storage`。[data](modules/data.md) 负责唯一连接、
迁移机制 / 编号、锁与可观测封装；功能负责业务表和查询，归属见 [09 §9.7](09-roadmap.md#97-需求接口与测试归属)。
迁移链只有一条，不因开发模块并行而分叉；类型化设置访问归 preferences，没有第二套设置数据库。

## 3.1 磁盘布局

```text
~/Library/Application Support/Daygo/
├── daygo.sqlite (+ -wal, -shm)   业务数据库
├── daygo.sqlite.lock             写入锁（flock / LockFileEx）
├── capture.lock                  捕获所有者锁，与写入锁相互独立
├── recordings-location.guard     录制目录迁移后，阻止自动恢复更早的数据库备份
├── recordings/segments/          活跃帧段与已收尾不可变段
├── recordings/staging/           legacy JPEG 与旧 pending 兼容路径
├── recordings/timelapses/        每张卡片的时间压缩视频（目标，未实现）
├── favicons/                     网站图标缓存
├── backups/daygo-<UTC>-<seq>.db  每日数据库副本，保留 7 份
├── agent.sock                    外部写入通道，0600
└── agent-writes.log              外部成功写入来源审计，0600
```

目录以 `0700` 创建。两把锁是独立文件而不是库内的行，这样只读实例也能观察争用，
见 [data 实例锁](decisions/data-locking.md)。Windows 可把 `recordings/` 整棵迁移到其他位置
（[决策](decisions/recording-directory-windows.md)），其余文件仍留在应用数据目录；
`screenshots.segment_path` 始终相对录制根目录。

数据库是唯一的结构化事实来源。**设置也在数据库里**（`app_settings` 表），不使用
`UserDefaults` / plist，这样设置能与受其影响的数据在同一事务内变更。

密钥**不在**这里：provider 密钥存系统钥匙串，service 为
`io.github.jwz-git.daygo.apikeys.<provider>`，见 [07 §7.3](07-privacy-security.md#73-密钥)。

## 3.2 凌晨 4 点逻辑日

**一天从本地时间凌晨 4 点开始，而不是午夜。** 凌晨 2:00 的活动属于时间线上的*前一天*。
这是产品决策：深夜工作在用户心智里属于前一天。

两个日期概念并存，不可混用：

| 概念 | 边界 | 字段名 | 用途 |
|------|------|--------|------|
| 逻辑日 `day` | 凌晨 4 点 | `day` | 时间线、日记、目标、卡片归属 |
| 日历日 `standupDay` | 午夜 | `standupDay` | 每日站会摘要 |

三条硬规则：

1. **逻辑日只能由 `internal/timeutil` 生成。** 禁止 `time.Truncate(24*time.Hour)` 或任何
   简单午夜计算。前端**不得**用 `Date` 自行推算逻辑日——午夜到凌晨 4 点之间自算必然错一天。
2. 实现必须覆盖 DST 切换日、半小时时区（如 `Asia/Kolkata`）和 45 分钟时区
   （如 `Asia/Kathmandu`）。这些是夹具测试的必测项。
3. 逻辑日窗口是**左闭右开** `[dayStartTs, dayEndTs)`。

跨凌晨 4 点的活动仍是一张卡片：`timeline_cards.day` 永远是开始时刻所属的逻辑日，
卡片 ID、审阅与编辑归属不变。日视图按卡片与当天窗口的**交集**展示，前后两日可看到
同一 ID 的不同时间片；显示用的 `startTs` / `endTs` 和时长裁剪到当天窗口，原始时钟串及
数据库时间戳不改。日、周总量只累计各自窗口内的分钟；周明细按 4 点边界拆为两个时间片。
边界时刻只属于后一天，故两侧时间片无重叠、无缺口。

## 3.3 表结构

`PRAGMA user_version` 从 `1` 起，配套版本化迁移链（`internal/storage/migrate.go`）。
连接层固定 `journal_mode=WAL`、`synchronous=NORMAL`、`busy_timeout=5000`、`foreign_keys=1`，
并在打开后**回读校验**这四项确实生效（DB-6）——只检查“没报错”发现不了被静默忽略的 PRAGMA。
`foreign_keys` 自 v4 起必须开启：`chat_messages` 的外键与级联删除依赖它，SQLite 默认
按连接关闭。

迁移链的三条纪律，违反其中任何一条都会让用户库和代码分叉：

1. **只追加，不修改。** 已发布的版本永远不能改：用户库已经停在那个版本，改动对他们不生效。
2. **每个版本配一个“旧库 → 新库”夹具**，与该版本同一个 commit 合入。证明迁移保数据的唯一
   方式，是拿上一版本写出的真实文件跑一遍（DB-2）。夹具从 v18 开始：它是首个公开版本 v0.1.0 的
   schema，更早的库没有公开发布过，对应的迁移步骤只在新建数据库时执行。
3. **DDL 与 `user_version` 在同一个事务里提交**，因此崩溃后重跑是幂等的（DB-1）。

版本号比本 build 支持的更高时**拒绝打开**而不是尝试兼容；只读实例根本不跑迁移。

| 版本 | 内容 |
|---|---|
| 1–3 | `app_settings`；`analysis_batches` / `timeline_cards` / `categories`（含 `System`、`Idle` 种子）；`pending_captures` / `screenshots` |
| 4–7 | `providers` 与 chat 会话 / 消息；日记与每日目标；`llm_calls` 与 chat 工具列；会话级 `model` |
| 8–11 | `batch_screenshots` / `observations`；批次 `attempts`；批次软删除；`providers.max_images` |
| 12–14 | 首启分类种子；`daily_standup_entries`；`card_reviews` |
| 15–16 | `pending_captures.frame_index`；分段 `file_size` 均摊到每帧 |
| 17–19 | `providers.model` → `models` JSON 数组；`card_ratings`；移除 `journal_entries.summary` |
| 20–22 | `plan_blocks`；`providers.user_agent`；`chat_messages.error_code` |
| 23–25 | `timeline_cards.is_user_edited`；`categories.archetype`；为已在使用的库标记首次引导完成 |
| 26–28 | `llm_calls(started_at)` 索引；`analysis_batches.transcription_ready`；异常存活卡片的部分索引 |

### 3.3.1 捕获与分析

```sql
-- 分段路径在追加成功后登记，legacy 单图路径在捕获前登记。提交时写入 screenshots 并保留 committed 意图。
CREATE TABLE pending_captures (
  id            INTEGER PRIMARY KEY,
  relative_path TEXT    NOT NULL,              -- 相对 recordings/ 的路径
  frame_index   INTEGER NOT NULL DEFAULT 0,
  captured_at   INTEGER NOT NULL,
  idle_seconds  INTEGER,                       -- NULL 表示采样不可用
  width         INTEGER NOT NULL,
  height        INTEGER NOT NULL,
  redacted      INTEGER NOT NULL DEFAULT 0,
  file_size     INTEGER NOT NULL DEFAULT 0,
  state         TEXT    NOT NULL,
  created_at    INTEGER NOT NULL,
  UNIQUE (relative_path, frame_index)
);
CREATE INDEX idx_pending_captures_state ON pending_captures (state, id);

-- 帧索引。一行 = 一帧。像素本身在分段文件里。
CREATE TABLE screenshots (
  id                      INTEGER PRIMARY KEY,
  segment_path            TEXT    NOT NULL,   -- 相对 recordings/ 的路径
  frame_index             INTEGER NOT NULL,   -- 分段内序号，从 0 开始
  captured_at             INTEGER NOT NULL,   -- Unix 秒
  idle_seconds_at_capture INTEGER,            -- NULL 表示采样不可用
  width                   INTEGER NOT NULL,
  height                  INTEGER NOT NULL,
  redacted                INTEGER NOT NULL DEFAULT 0, -- 1 = 脱敏占位帧
  file_size               INTEGER,            -- 分段总字节均摊到每帧，见 §3.4
  is_deleted              INTEGER NOT NULL DEFAULT 0,
  UNIQUE (segment_path, frame_index)
);
CREATE INDEX idx_screenshots_captured_at ON screenshots (captured_at);

-- 批次状态机。
CREATE TABLE analysis_batches (
  id            INTEGER PRIMARY KEY,
  start_ts      INTEGER NOT NULL,
  end_ts        INTEGER NOT NULL,
  status        TEXT    NOT NULL,   -- 见下方枚举
  failure_kind  TEXT,               -- 失败时的面向用户分类
  failure_note  TEXT,               -- 已脱敏
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER NOT NULL,
  attempts      INTEGER NOT NULL DEFAULT 0,  -- 进入失败状态的次数（v9）
  is_deleted    INTEGER NOT NULL DEFAULT 0,  -- 用户忽略的失败批次（v10，软删除）
  transcription_ready INTEGER NOT NULL DEFAULT 0  -- 1 = 转录已保存，重试时直接复用
                CHECK (transcription_ready IN (0, 1))
);
CREATE INDEX idx_batches_status ON analysis_batches (status);

CREATE TABLE batch_screenshots (
  batch_id      INTEGER NOT NULL REFERENCES analysis_batches(id) ON DELETE CASCADE,
  screenshot_id INTEGER NOT NULL REFERENCES screenshots(id),
  PRIMARY KEY (batch_id, screenshot_id)
);
CREATE INDEX idx_batch_screenshots_screenshot ON batch_screenshots (screenshot_id);

-- 每批次的 LLM 转录输出。
CREATE TABLE observations (
  id            INTEGER PRIMARY KEY,
  batch_id      INTEGER NOT NULL REFERENCES analysis_batches(id) ON DELETE CASCADE,
  start_ts      INTEGER NOT NULL,
  end_ts        INTEGER NOT NULL,
  observation   TEXT    NOT NULL,
  metadata      TEXT,               -- JSON
  created_at    INTEGER NOT NULL
);
CREATE INDEX idx_observations_batch ON observations (batch_id, start_ts);
CREATE INDEX idx_observations_span ON observations (start_ts, end_ts);

-- 每次真实 HTTP attempt 的脱敏元数据；不保存 endpoint、正文、图片、密钥或费用。
CREATE TABLE llm_calls (
  id                 INTEGER PRIMARY KEY,
  batch_id           INTEGER REFERENCES analysis_batches(id),
  purpose            TEXT    NOT NULL,
  attempt_no         INTEGER NOT NULL,
  provider_id        TEXT    NOT NULL,
  protocol           TEXT    NOT NULL,   -- 协议枚举，见 05 §5.3.3
  requested_model    TEXT    NOT NULL,
  actual_model       TEXT,
  started_at         INTEGER NOT NULL,
  finished_at        INTEGER NOT NULL,
  latency_ms         INTEGER NOT NULL,
  outcome            TEXT    NOT NULL,
  error_kind         TEXT,
  http_status        INTEGER,
  input_tokens       INTEGER,
  output_tokens      INTEGER,
  cache_read_tokens  INTEGER,
  cache_write_tokens INTEGER
);
CREATE INDEX idx_llm_calls_batch ON llm_calls (batch_id, purpose, attempt_no);
CREATE INDEX idx_llm_calls_started_at ON llm_calls (started_at);
```

`analysis_batches.status` 是封闭枚举：

| 值 | 含义 |
|----|------|
| `pending` | 已创建，等待处理 |
| `processing` | 正在处理（进程异常退出后由下次启动重新拾取） |
| `succeeded` | 成功终态 |
| `failed` | 失败，冷却后可重试，`attempts` 达到上限后不再入队 |
| `failed_empty` | provider 返回空结果 |
| `skipped_short` | 跨度不足最小分析时长，不送 LLM；正常终态，不进失败面板 |

**只有一个成功终态。** 不设置语义重复的第二个成功值。
`attempts` 在每次进入 `failed` / `failed_empty` 时自增；达到 `MaxBatchAttempts`（5）后
`RequeueFailed` 拒绝重新入队——确定性失败（帧文件丢失、时钟串不可解析）不应在冷却时钟上
无限重复消耗 LLM 调用。手动 `RetryBatches` 绑定会显式重置该计数；反向地，`StopRetries`
把该计数封顶到 `MaxBatchAttempts`，让用户主动停止一个批次的自动重试而不删除它。

### 3.3.2 时间线

```sql
CREATE TABLE timeline_cards (
  id               INTEGER PRIMARY KEY,
  batch_id         INTEGER REFERENCES analysis_batches(id),
  day              TEXT    NOT NULL,   -- 逻辑日 yyyy-MM-dd，凌晨 4 点边界
  start            TEXT    NOT NULL,   -- 时钟串，LLM 原始输出，如 "10:21 AM"
  end              TEXT    NOT NULL,
  start_ts         INTEGER NOT NULL,   -- 由时钟串派生，见 §3.5
  end_ts           INTEGER NOT NULL,
  category         TEXT    NOT NULL,   -- 分类名称字符串，见 §3.3.3
  subcategory      TEXT,
  title            TEXT    NOT NULL,
  summary          TEXT    NOT NULL,   -- shellsFromModel 限制生成摘要为 135 个字符以内
  detailed_summary TEXT,               -- 生成的分段日志最多 15 段、2500 个字符
  video_summary_path TEXT,             -- timelapse 相对路径
  metadata         TEXT,               -- JSON，含 appSites、distractions、activityPoints 等
  is_deleted       INTEGER NOT NULL DEFAULT 0,
  created_at       INTEGER NOT NULL,
  updated_at       INTEGER NOT NULL,
  is_user_edited   INTEGER NOT NULL DEFAULT 0 CHECK (is_user_edited IN (0,1)) -- v23
);
CREATE INDEX idx_cards_day     ON timeline_cards (day, start_ts);
CREATE INDEX idx_cards_span    ON timeline_cards (start_ts, end_ts);
CREATE INDEX idx_timeline_cards_invalid_live ON timeline_cards(id)
  WHERE is_deleted = 0 AND (end_ts <= start_ts OR (end_ts - start_ts) > 14400);
```

**时间戳存两次是有意的**：`start`/`end` 是 LLM 输出的本地化时钟串，`start_ts`/`end_ts` 是
由它派生的 Unix 秒。两者必须一起返回给前端，且**任何一方都不得由前端重算**（§3.5）。

### 3.3.3 分类

分类是一等实体，不是设置里的一个数组。

```sql
CREATE TABLE categories (
  id          TEXT    PRIMARY KEY,   -- UUID
  name        TEXT    NOT NULL UNIQUE,
  color_hex   TEXT    NOT NULL,      -- "#RRGGBB"
  details     TEXT    NOT NULL DEFAULT '',  -- 提供给 LLM 的分类说明
  sort_order  INTEGER NOT NULL,
  is_system   INTEGER NOT NULL DEFAULT 0,   -- 内置，不可删除
  is_idle     INTEGER NOT NULL DEFAULT 0,   -- 该分类计入空闲而非跟踪时长
  created_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL,
  archetype   TEXT    NOT NULL DEFAULT 'forge'  -- v24 追加；封闭集合，见下
              CHECK (archetype IN ('forge', 'sanctum', 'nexus', 'camp', 'order'))
);
```

`archetype` 是分类的视觉元类型（创造 / 思考 / 连接 / 休憩 / 秩序），把用户自由命名与渲染层
资产解耦，**不进入 LLM 提示**。写入空串按 `forge` 处理，集合外的值在 storage 与 schema 两层都拒绝。
v24 按去空格、小写后的名称回填内置与 v12 起始分类及常见短名（`System`→`order`、`Idle`→`camp`、
`Focus Work`→`forge`、`Communication`→`nexus`、`Learning` / `Research`→`sanctum`、
`Distraction` / `Personal`→`camp` 等，表见 `migrate.go` 的 `categoryArchetypeBackfill`），其余保持默认。

职业预设（`ApplyCategoryPreset`）**只在首次引导中提供**：`system.onboardingCompleted` 已设置后绑定返回
`conflict`。它按名称（忽略大小写与首尾空格）匹配已有用户分类：命中者保留 id、存储名与空闲标记，只改颜色 /
说明 / 元类型，因此不触发卡片改名；未命中者新建；其余用户分类除**被卡片（含软删除）、计划块或每日目标引用**者外
一律删除，有引用的保留在预设之后。预设内容取自 Dayflow 的 `OnboardingCategoryPreset`（七个角色），单事务写入。

`timeline_cards.category` 存的是**名称字符串**而不是外键，因为它同时是给 LLM 的输出约束
（模型被要求从名称列表里选一个）。代价是重命名分类必须同步改写已有卡片——这是一次事务，
在 `SaveCategories` 内完成，不能留给前端。

全量保存按 ID 更新现有行，只删除负载中缺失的自定义分类，不删除再重建。
因此未改动、改名或名称互换均保留每日目标与计划的分类引用；真正删除时，
仍被每日目标引用的分类受外键约束拒绝删除，计划的分类引用按现有外键置空。
重复 ID 或冒用内置分类 ID 的负载被拒绝，整个事务回滚。

分类的 `name` / `details` 种子文案是英文：它们是模型匹配用的数据，不是界面文案。界面只对
**仍保持种子原文**的内置分类显示本地化文案（`frontend/src/lib/categoryLabel.ts` 的名称表与
描述表，描述表由 `frontend/tests/categoryDefaults.test.ts` 与迁移种子对账）；用户改写过的行
按原样显示。分类管理向导的编辑框预填的也是这份本地化文案，因此"编辑并保存"等同于一次
重命名：该分类从种子文案变成用户自己的文案，历史卡片随之改写。

内置分类：`System`（系统事件，合计时排除）、`Idle`（空闲，`is_idle = 1`）。

### 3.3.4 洞察与用户输入

```sql
-- 已生成的日报；手动与后台补生成的触发规则见 05 §5.5.1。
CREATE TABLE daily_standup_entries (
  standup_day      TEXT PRIMARY KEY,   -- 日历日 yyyy-MM-dd
  highlights_title TEXT NOT NULL,
  highlights       TEXT NOT NULL,      -- JSON 数组
  tasks_title      TEXT NOT NULL,
  tasks            TEXT NOT NULL,      -- JSON 数组
  blockers_title   TEXT NOT NULL,
  blockers_body    TEXT NOT NULL,
  generated_at     INTEGER NOT NULL
);

-- 日记只存用户输入；当日的 AI 摘要即日报。
CREATE TABLE journal_entries (
  day          TEXT PRIMARY KEY,   -- 逻辑日
  intentions   TEXT,
  notes        TEXT,
  goals        TEXT,
  reflections  TEXT,
  status       TEXT NOT NULL,      -- draft | intentions_set | complete
  updated_at   INTEGER NOT NULL
);

-- 每日目标。保存时分类引用整体替换。
CREATE TABLE day_goals (
  day                       TEXT PRIMARY KEY,
  focus_target_minutes      INTEGER NOT NULL,
  distraction_limit_minutes INTEGER NOT NULL,
  is_skipped                INTEGER NOT NULL DEFAULT 0,
  updated_at                INTEGER NOT NULL
);

CREATE TABLE day_goal_categories (
  day         TEXT NOT NULL REFERENCES day_goals(day) ON DELETE CASCADE,
  category_id TEXT NOT NULL REFERENCES categories(id),
  role        TEXT NOT NULL,   -- focus | distraction
  sort_order  INTEGER NOT NULL,
  PRIMARY KEY (day, category_id, role)
);

-- 计划时间块（docs/modules/plan.md）：day 为 Go 由 start_ts
-- 推出的逻辑日；status 是显式完成标记（planned|done|skipped），块被卡片覆盖多少只在读时派生、
-- 从不存储；分类删除时 category_id 置 NULL 而不连带删除计划；remind 控制开始通知。
CREATE TABLE plan_blocks (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  day          TEXT    NOT NULL,
  start_ts     INTEGER NOT NULL,
  end_ts       INTEGER NOT NULL CHECK (end_ts > start_ts),
  title        TEXT    NOT NULL,
  notes        TEXT,
  category_id  TEXT    REFERENCES categories(id) ON DELETE SET NULL,
  status       TEXT    NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'done', 'skipped')),
  completed_at INTEGER,
  remind       INTEGER NOT NULL DEFAULT 1,
  created_at   INTEGER NOT NULL,
  updated_at   INTEGER NOT NULL
);
CREATE INDEX plan_blocks_day ON plan_blocks (day, start_ts);

-- 卡片审阅流的判定：每卡一行，重判覆盖，撤销删除行。
-- day 与 minutes 在判定时从卡片快照，卡片之后被编辑也不会改变当日统计；
-- verdict 只进统计，从不改写卡片自己的分类。软删除的卡片经 join 退出统计。
CREATE TABLE card_reviews (
  card_id    INTEGER PRIMARY KEY REFERENCES timeline_cards(id) ON DELETE CASCADE,
  day        TEXT    NOT NULL,
  verdict    TEXT    NOT NULL CHECK (verdict IN ('distraction', 'neutral', 'focus')),
  minutes    INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX idx_card_reviews_day ON card_reviews (day);

-- 对卡片 AI 摘要的拇指评分：每卡一行，重评覆盖，
-- 再次点击已激活的拇指删除行。只评价摘要文本，不改写摘要或卡片分类。
-- 独立成表而非并入 card_reviews：那里的 verdict 是 NOT NULL，只评分未判定的行无处存。
CREATE TABLE card_ratings (
  card_id    INTEGER PRIMARY KEY REFERENCES timeline_cards(id) ON DELETE CASCADE,
  rating     TEXT    NOT NULL CHECK (rating IN ('up', 'down')),
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
```

```sql
-- Chat 会话与消息，模型见 decisions/chat-session-model.md。
-- tool_call 行的 tool_name / tool_arguments 皆填；tool_result 行按 tool_name 配对、tool_arguments 为空。
CREATE TABLE chat_conversations (
  id          TEXT PRIMARY KEY,   -- UUID
  title       TEXT,
  provider_id TEXT,               -- 该会话显式选择的供应商；NULL = 尚未选择
  created_at  INTEGER NOT NULL,
  updated_at  INTEGER NOT NULL,
  model       TEXT NOT NULL DEFAULT ''  -- v7，空串表示跟随 provider 配置的模型
);

CREATE TABLE chat_messages (
  id              INTEGER PRIMARY KEY,
  conversation_id TEXT NOT NULL REFERENCES chat_conversations(id) ON DELETE CASCADE,
  role            TEXT NOT NULL,  -- user | assistant | tool_call | tool_result
  content         TEXT NOT NULL,  -- tool_result 行为结果 JSON 信封
  status          TEXT,           -- assistant 消息：ok | failed | canceled
  created_at      INTEGER NOT NULL,
  tool_name       TEXT,           -- tool_call / tool_result 行的工具名
  tool_arguments  TEXT,           -- 仅 tool_call，紧凑 JSON 参数
  error_code      TEXT NOT NULL DEFAULT ''  -- v22，终结回合的 assistant 行记录失败原因
);
CREATE INDEX idx_chat_messages_conversation ON chat_messages (conversation_id, id);
```

### 3.3.5 设置与 Provider

```sql
-- 类型化访问在 internal/settings，这里只是键值存储。
CREATE TABLE app_settings (
  key        TEXT PRIMARY KEY,
  value      TEXT NOT NULL,     -- JSON 标量或对象
  updated_at INTEGER NOT NULL
);

-- 用户自定义 provider。密钥不在此表。无 sort_order：展示顺序按
-- display_name，路由顺序由 providers.routing 链表达。
CREATE TABLE providers (
  id           TEXT PRIMARY KEY,   -- 生成的不透明标识
  display_name TEXT NOT NULL,
  protocol     TEXT NOT NULL,      -- openai | openai_responses | anthropic | gemini | chatgpt
  endpoint     TEXT NOT NULL,      -- 绝对 http(s) 基地址，不含凭据
  models       TEXT NOT NULL DEFAULT '[]',  -- v17：JSON 字符串数组，同一 endpoint/key 下的有序模型列表（至少 1 个，上限 20）
  max_images   INTEGER NOT NULL DEFAULT 0,   -- v11：单请求图片上限，0 = ai.MaxImages 默认；与模型无关，按 provider 计
  created_at   INTEGER NOT NULL,
  updated_at   INTEGER NOT NULL,
  user_agent   TEXT NOT NULL DEFAULT ''      -- v21，覆盖请求的 User-Agent，空串沿用 Go/SDK 默认值
);
```

- `chatgpt` 为订阅登录协议，endpoint 固定官方地址；OAuth token、账号 / client 映射、首次使用确认与
  额度暂停状态都在系统凭据存储，不在此表或 `app_settings`（[决策](decisions/providers-chatgpt-subscription.md)）。
- `user_agent` 是出站 HTTP 头，随 Provider 配置经设置界面写入。CLI / agent 的封闭写操作不含 Provider 编辑。`internal/app` 在保存前校验
  （≤512、仅可打印 ASCII、拒绝 CR/LF）。
- 模型没有独立身份，只是附在 provider 上的有序字符串列表；`max_images` 与具体模型无关，按 provider 计
  （[决策](decisions/providers-multi-model.md)）。

`app_settings` 的键按 `SettingsDTO` 分组命名
（结构见 [`internal/app/settings_dto.go`](../internal/app/settings_dto.go)，语义见 [05 §5.5.2](05-interface-contract.md#552-dto-目录)）。
`providers.routing` 与 `storage.recordingsDirectory` 不在该 DTO 里，分别经路由和录制位置绑定读写；
录制目录迁移的中间状态另存于内部键 `storage.recordingsMigration`：

| 键 | 类型 | 默认 |
|----|------|------|
| `capture.intervalSeconds` | int | `10` |
| `capture.heightPixels` | int | `1080` |
| `privacy.blockedApplicationIds` | string[] | `[]` |
| `storage.recordingsLimitBytes` | int64 | `0`（不限） |
| `storage.recordingsDirectory` | string（仅 Windows 可改；空串=默认目录） | `""` |
| `notifications.journalReminderEnabled` | bool | `false` |
| `notifications.journalReminderTime` | string `HH:mm` | `"18:00"` |
| `appearance.theme` | string | `"system"` |
| `appearance.language` | string（BCP 47，空串=跟随系统） | `"zh-CN"` |
| `system.launchAtLogin` | bool | `false` |
| `system.showDockIcon` | bool（界面入口已移除，仍影响重开窗口时的激活策略） | `true` |
| `system.agentEditsEnabled` | bool | `false` |
| `system.mcpHttpEnabled` | bool | `false` |
| `system.testToolsEnabled` | bool | `false` |
| `system.onboardingCompleted` | bool（首次引导完成或跳过；v25 为已有 provider / 截图 / 卡片 / 任一设置的库写入 `true`，全新库保持未设置以显示引导） | `false` |
| `telemetry.analyticsOptIn` | bool | `false` |
| `telemetry.crashReportingOptIn` | bool | `false` |
| `providers.routing` | `{"chain": [{"providerId","model"}, …]}`（有序，`chain[0]` 为主，按对去重，上限 8；`model` 为空跟随该 provider 的首个模型） | `{"chain":[]}` |
| `llm.showTokenUsage` | bool（日报 / 周报末尾 Token 用量卡片是否渲染） | `false` |
| `chat.memory` | string（全局聊天记忆，自由文本） | `""` |
| `chat.editMode` | string（`readonly` \| `edits`） | `"readonly"` |

`providers.routing` 的两种旧形状（`{"primary","secondary"}` 与裸字符串数组）在**读取时**折叠为
「供应商 + 模型」对，无需 SQL 迁移（[决策](decisions/providers-multi-model.md)）。会话级 provider 选择
存在 `chat_conversations.provider_id`，不在设置里。

`chat.memory` 非空时注入每个会话的系统提示尾部；`chat.editMode` 是 chat 沙箱门禁
（[05 §5.12](05-interface-contract.md#512-chat应用内对话式-agent)）。
模型生成内容的语言**跟随界面语言** `appearance.language`，没有独立设置。
读取时未知键被忽略，不影响快照与默认值，因此已移除的旧键不做迁移删除。

## 3.4 帧与分段

像素**不进入 SQLite BLOB**，只写入分段文件，按 `(segment_path, frame_index)` 寻址；活跃段在收尾前
不交给分析读取。各平台编码按运行时探测降级：macOS 为 HEVC / MP4，Windows 为 HEVC → H.264 → 单帧 JPEG，
Linux 为 VAAPI HEVC → VAAPI H.264 → libx264 → 单帧 JPEG。旧 `recordings/staging/` JPEG 保留兼容读路径，
不做一次性转码。决策见 [帧存储](decisions/recording-frame-segments-hevc.md)、
[Windows 编码](decisions/recording-windows-segment-codec.md)与 [Linux 编码](decisions/recording-linux-segment-codec.md)。

分段必须满足以下要求（单帧 JPEG 段只有 `frame_index=0`）：

| # | 要求 | 原因 |
|---|------|------|
| 1 | 支持按帧序号随机访问 | 帧条 UI 要跳着取帧 |
| 2 | 第 N 帧的呈现时间为第 N 秒（1 fps 恒定） | 让"帧序号 ↔ 时间"是纯算术，不依赖容器时间轴解析 |
| 3 | 分段在尺寸变化、达到帧数上限或时长上限时轮换 | 单个分段不会无限增长 |
| 4 | 未收尾的分段可被检测并安全丢弃或修复 | 崩溃、断电、强制退出都会留下半个文件 |
| 5 | 清理以**整个分段**为单位 | 无法单独删除流中的一帧 |

三条不变量：

1. **绝不删除活跃分段。** MP4 从 Begin 注册到原生收尾后的 AmortizeSegment 成功一直受 Store
   保护；逐帧 Commit 不释放。清理与注册 / 释放互斥，孤儿扫描也遵守该集合；重启先 Reconcile。
2. 收尾后将分段总字节均摊到 `screenshots.file_size`。有效行的和用于统计录制占用，
   软删除减少的是逻辑字节，文件删除成功后才可能回收物理空间。
3. 捕获所有者在录制目录可用时执行[启动对账](04-data-flow.md#416-崩溃恢复)。检查 MP4 的 `moov`
   可识别未收尾段，不能证明媒体可解码。无数据库引用的文件不进入分析，交由孤儿清扫按年龄处理。

### 清理

用 `SELECT COALESCE(SUM(file_size), 0) FROM screenshots WHERE is_deleted = 0` 计量有效帧占用。严格超过 `storage.recordingsLimitBytes` 才开始一轮，
清到上限减去 `min(1 GiB, 上限 / 2)`，规则与取舍见[回落空间决策](decisions/data-recording-cleanup-headroom.md)：

1. 按最旧优先选整段，排除 pending / blocked、活跃、未收尾及被分析批次租用的分段；
2. 每批最多 32 段或 64 MiB（单个超大段独占一批），批间释放录制锁并等待 100 ms；
3. 短事务内复查保护条件并软删除对应 `screenshots` 行，提交后在事务外删除文件；
4. 删除失败的文件由后续孤儿清扫复查引用、身份与年龄后重试。

时间线卡片与 observations 不删除：用户仍能看到那段时间做了什么，只是没有帧可看。

## 3.5 时钟串派生

这是最容易造成**无声数据错误**的地方。

LLM 以本地化时钟串输出时间（`"10:21 AM"`）。派生 Unix 时间戳的规则：

```text
anchor = from + (to - from) / 2                 // 改写窗口的中点

resolveClock(h, m):
    candidates = [anchor 当日 - 1, anchor 当日, anchor 当日 + 1] 各自的 h:m
    return 使 |candidate - anchor| 最小的 candidate

startTs = resolveClock(startHour, startMinute)
endTs   = resolveClock(endHour,   endMinute)
if endTs <= startTs or endTs - startTs > 14400: skip card
day     = 由 startTs 按凌晨 4 点边界得出
```

派生和校验时须同时满足以下条件。

1. **在前后共三天中选最近的候选。** 跨午夜时，`11:50 PM` 和 `12:10 AM` 可落到相邻两日。
   按实际时间差选最近值，等距时保留按日期顺序先遇到的候选。
2. **解析后 `end <= start` 或跨度超过 4 小时均拒绝**。不得给反转区间的结束时间盲加一天，
   否则 `4:30pm` 到 `4:29pm` 会被误存为接近 24 小时的卡片。生成阶段校验不通过可请求校正，
   存储层将无效项计入 `SkippedCards` 并跳过。
3. **`day` 用凌晨 4 点边界算**，不是日历日期。
4. 全过程依赖宿主时区，必须在 DST 切换和非整点偏移时区中验证——这是基于属性的测试的
   首要候选（[08 §8.3](08-testing-strategy.md#83-行为测试)）。

接受的时钟串形态：契约格式 `"h:mm a"`（`"10:21 AM"`，大小写不敏感、句点可选）、无空格的
粘着形式（`"10:21AM"` / `"10:21pm"`——模型常见的偏差，拒绝它会让整批卡永久失败）、以及
裸 24 小时制 `"H:mm"`。其他形态是解析错误，调用方必须当作 skipped card 上报，不得静默丢弃。

改写窗口的重叠谓词：

```sql
WHERE ((start_ts < :to AND end_ts > :from) OR (start_ts >= :from AND start_ts < :to))
  AND is_deleted = 0
```

自动批次、重试、整日重分析与空闲短路调用 `ReplaceGeneratedCardsInRange`：编辑标记为 1、
仍有审阅或评分的卡片保留原 ID、完整时间范围与内容，人工删除的时间范围同样被保护；
模型输出先扣除这些范围再插入，结构化时间信息随新片段裁剪。保护判定与改写在同一事务内，
覆盖生成期间发生的人工写入。详情见[人工输入保留决策](decisions/timeline-human-card-preservation.md)。

`MergeCards` 是显式人工写入：单事务软删除指定来源并插入受保护的新行。
时间取已存 Unix 秒，拒绝空隙、超过 4 小时、内置分类或覆盖未选中卡片。来源的原文、完整
metadata、视频和反馈保持在旧行，新行不继承评分 / 审阅或视频路径；显示证据与来源 ID
保存在新 metadata。字段和串行化契约见 [05 §5.9.2](05-interface-contract.md#592-agent-bridge写入通道)。

其余存活卡片在改写中吸收，`System` 回退卡也不例外；失败状态仍由 `analysis_batches` 承载。
用户明确单卡「重新生成」使用 `ReplaceCardsInRange` 的显式替换规则，可替换人工卡并使旧反馈
退出统计；不能把该方法用于自动分析或批次重处理。

删除整张重叠卡之前，改写所有权必须覆盖该卡完整的 `[start_ts, end_ts)`。卡片若只与改写窗口
部分重叠，而生成结果没有把所有权扩到它的完整起止，事务必须以约束错误回滚，保留原卡；不得
整张软删除后只重建交集，造成窗口外前缀或后缀无声消失。分析重处理遇到横跨批次起点的旧卡时，
从旧卡起点确定 `rewriteStart`，保留跨界前缀。

[普通模型融合](04-data-flow.md#434-提示词与输出解析)按输出中向前扩展的分类集合检查前卡，`System` 豁免。
分类不匹配时将输出起点夹紧回窗口。跨越批次起点的卡片按上面的完整所有权规则处理。
[短卡折叠](decisions/timeline-short-single-card-merge.md)另按时长和间隔判断，可以跨分类。折叠已提交前驱时，
最终写入左边界前移到前驱起点，写前仍需校验预留范围。自动改写保留人工区间，显式单卡重新生成可能连带替换前驱。

**解析失败不得静默丢弃。** 两种改写均返回 `ReplaceResult.SkippedCards`。存储层在事务成功后将跳过数计入诊断，
调用方处理结果时避免重复累计。现有字段 [`skippedCardsToday`](05-interface-contract.md#552-dto-目录) 实际按进程累计。

## 3.6 维护任务

| 任务 | 周期 | 说明 |
|------|------|------|
| WAL checkpoint | 300 秒 | `PASSIVE`：不阻塞读写，宁可 WAL 大一会儿也不要卡住一次捕获写入 |
| 数据库备份 | 启动后 1 小时，之后每 24 小时 | `VACUUM INTO`，保留最近 **7** 份（[决策](decisions/data-backup-retention.md)） |
| 录制清理 | 启动后 1 小时，之后每小时 | 规则见 [§3.4](#34-帧与分段) |
| `llm_calls` 与卡片留存 | 未实现 | 上限待定（[09 §9.8](09-roadmap.md#98-待定设计清单) #15） |

维护循环由 app 生命周期持有（`storage.Maintainer`），`ctx` 取消即退出。
仅持有数据库写入权的实例启动维护循环。捕获对账与分析还要求持有捕获所有者锁。
