# data — 数据管理与诊断

## 用户结果与范围

用户能限制录制占用、观察自动清理与故障诊断，并控制默认关闭的遥测。
后台数据库有迁移、备份与恢复机制；只读实例不会写数据或重复捕获。
负责 U9、F-S6/9 的设置与数据处理、DB-1–9、IT-12/13。
导出 / 批量删除及留存上限仍待产品决定；不自动增加入口。
崩溃上报实际分发接入由 delivery 协作，隐私名单 UI 与捕获双保护归 recording。

依据：[03](../03-data-model.md)、[05 storage](../05-interface-contract.md#562-storage)、
[图片存储流水线](../decisions/recording-image-storage.md)、
[数据库锁](../decisions/data-locking.md)、[备份保留](../decisions/data-backup-retention.md)、
[损坏恢复](../decisions/data-corruption-recovery.md)、
[07](../07-privacy-security.md)、[08 DB 测试](../08-testing-strategy.md#84-数据与迁移测试)。

## 当前状态与证据

实现进度：**部分实现**。“用户确认”指 10-13 及之前的用户确认验收（无逐项记录，见
[09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)）。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| db-core | `internal/storage` 的连接、固定 PRAGMA、迁移链（当前 v28，每版有匿名旧库夹具）、可观测读写封装、只读降级与实例锁（POSIX `flock` / Windows `LockFileEx`）；`canWrite` / `isCaptureOwner` 来自实例锁；空闲连接上限与四连接上限对齐 | DB-1/2/4/6/7/8、IT-13 有自动化；用户确认 |
| 启动所有权 | 连接层只读的第二实例与未取得捕获锁的写实例都跳过迁移收尾、录制对账、分析与提醒；只有写实例启动数据库维护 | 匿名夹具；11-21 修正未在 Windows 双实例验证 |
| settings-store | `SettingsRepo` 往返、单事务批量写、错误路径与 `Watch`（ctx 结束关闭）；规范化留给 `internal/settings` | 用户确认 |
| 维护 | `Checkpoint`（WAL，300 秒）、每日 `VACUUM INTO` 备份保留 7 份并轮换（互斥区内单调序号命名）、`IntegrityCheck`；首轮备份与每小时清扫共用一个定时器；`Maintainer` 由 app 生命周期持有，ctx 取消即退出 | 用户确认 |
| 损坏恢复（DB-7） | 写入实例遇到归类为损坏的打开失败时，还原 `backups/` 最新一份并重试一次；无备份、环境故障、只读实例都不碰文件；原库改名为 `.replaced`（不覆盖）；恢复先流式复制并同步暂存文件，成功后才替换；来源经 `DiagnosticsDTO.RecoveredFromBackup` 暴露 | 匿名夹具；用户确认。未在真实宿主触发过恢复，未测大库恢复成本 |
| 录制清理（DB-9） | 按 `segment_path` 聚合候选并整段软删除，事务外只删实际软删除的段文件；pending / blocked 捕获、未收尾 MP4 与被 `pending` / `processing` 批次租用的分段绝不删除，卡片保留；活跃 MP4 由 Store 的保护集合记录（Begin 注册，收尾记账成功才释放）；删除事务内重查租用，批次创建拒绝已删除帧；孤儿清扫遍历目录时释放录制锁、删除前复查引用 / 身份 / 年龄；每小时读取 `storage.recordingsLimitBytes`，读取失败按不限处理；严格超限后清到上限减去 `min(1 GiB, 上限 / 2)`；每批最多 32 段或 64 MiB（单个超大段独占一批），批间释放录制锁并可取消地等待 100 ms；重入返回 busy，详见[回落空间决策](../decisions/data-recording-cleanup-headroom.md) | 原有清理经用户确认；双阈值与分批的匿名稀疏文件夹具、存储全量测试及清理专项 race 已通过；固定 Go 1.26.10 的完整门禁退出 0，缺少 makensis 跳过 12 项 Windows 安装器夹具，其余检查通过，命令见下方；真实桌面并行录制、CPU / I/O 峰值和退出延迟未验证，不宣称性能降幅 |
| 分段记账 | `screenshots.file_size` 为分段实际字节数均摊到每帧，整数余数随逐帧份额写入，求和还原总大小；无法确认大小时返回错误并保留清理保护 | 匿名 macOS HEVC 夹具；Windows 原生与真实宿主未验证 |
| 诊断 | `Store.Stats` 与 `GetDiagnostics`：数据库状态、原生服务、捕获所有者、最近截图（指针表达“尚无帧”）、待处理 / 失败批次、今日跳过卡片数、数据库大小及本进程慢查询 / 查询失败 / 争用 / 维护失败计数（定长原子计数，不持久化、不上报、不含错误文本）；无数据源的字段经 `Unavailable` 说明而非裸零；错误映射集中在 `mapStorageError`；设置页“存储与诊断”展示，详情默认折叠；另含最近一次关窗未回收原因（`windowReleaseHold`，封闭状态词 + 秒级时间，仅内存）。存储分区首次可见和从隐藏恢复时重读诊断，等待已有查询完成后再刷新。无记录只表示没有收到或保留原因，不证明回收成功 | 用户确认；关窗未回收原因与重开刷新有 Go / 前端夹具和隔离 macOS Wails 离屏验证（模拟 document 可见，3 秒计时），未验收安装版 |
| 查询性能 | 有效卡片读查询以 4 小时跨度上限收窄索引范围；v26 `llm_calls(started_at)` 索引；v28 部分索引定位异常活跃卡片（匿名 20 万卡基准 24.94 ms → 0.0143 ms） | 匿名基准；真实长周期耗时与首屏耗时未测 |

**未实现 / 未定**：遥测消费者；导出与批量删除入口（§9.8 #14）；`llm_calls` 与卡片留存上限（§9.8 #15）；
已提交意图与软删截图的物理留存（§9.1.3 P0-1）。最近提交帧时间可查询，但不等于独立的长时间缺帧告警（AUD-02，需与 recording 协作）。

## 能力与跨层职责

**已可供消费者接入**（`09 §9.3`）：db-core、settings-store、diagnostics、维护与按段清理。

| 输入 | 可独立推进 | 真实接入条件 |
|---|---|---|
| 03 schema 与 05 repository 契约 | 匿名新库、旧库、损坏库与并发 fixture | db-core 独立门禁；只用隔离测试目录 |
| recording: 活跃 / 收尾分段、Media.ProbeSegment | 假分段、故障与字节均摊 fixture | 真实生命周期和 media-read 接入后验证清理 / 恢复 |
| 各模块诊断数据 | 匿名计数 / 耗时、错误码与 DTO fixture | 计数从真实行为产生，禁止敏感活动信息 |
| preferences: settings-access / ui-bridge | 磁盘上限 / 遥测配置 fixture | 已接入类型化访问与生成绑定 |

internal/storage 是唯一 SQL、连接、schema 和迁移 owner；data 维护统一读写可观测封装、
锁及迁移编号。其他功能提交自身表与 repository 到此包，按实际需求新增版本，
禁止一次性建设未使用的全部目标表。preferences 在 app_settings repository 上做类型化访问，不新开数据库。
Go 负责清理决策、备份与诊断；像素读取经 Media，适配层不写 SQLite。
维护 goroutine 由 app 生命周期管理，退出可取消，不引入全局数据库单例。

## 实验与失败条件

| 实验 | 输入与操作 | 预期结果 | 失败条件 / 证据 |
|---|---|---|---|
| DB-1/2/3/4/6 | 空库、旧版本与边界库；迁移两次、往返、回读 PRAGMA | 迁移幂等、逐版本保留数据、完整性 ok、固定 PRAGMA | 修改真实数据、遗漏版本夹具或 schema 漂移失败 |
| DB-7 | 截断库、只读目录、磁盘满；尝试打开 / 恢复 | 区分损坏与环境故障；后两者只告警不删文件 | 将所有失败当损坏、删除原文件失败 |
| DB-8 / IT-13 | 一个 writer 与只读实例并发 1 小时；直接尝试只读连接写入 | 唯一 writer / capture owner、连接层拒写、无忙锁风暴 / 损坏 | 调用层自律代替只读、两个捕获者失败 |
| DB-9 / IT-12 | 小上限、已关闭与活跃分段、解码失败、恢复重放 | 以整段清理，从不删活跃段，file_size 总和正确 | 单帧删除、活跃段丢失或错误字节占用失败 |
| 诊断与备份 | 模拟慢查询、争用、解析跳过与崩溃；检查持久化 / 上报载荷 | 匿名计数可查询，默认不上传，密钥与活动内容不泄漏 | payload 泄漏或错误静默失败 |

## 实现切片与集成

1. 物理留存：先定已提交意图与软删截图的保留期、稳定 ID 与重放规则，再用匿名旧库验证外键、重复提交和库大小。
2. 遥测：与 delivery 先定设置和载荷边界，再接实际消费者。
3. 导出 / 批量删除与留存上限：等产品决策（§9.8 #14 / #15）。

## 验收、阻塞与回退

完成要求：所交付 schema 的 DB-1–9、IT-12/13、真实维护 / 诊断用户闭环通过，
opt-in 和隐私载荷符合 07；已完成 db-core 可提前被接入。
纯 Go WAL 实验失败时记录 G-core 阻塞并重新决策，不自动引入 cgo。
清理按表内字节与状态工作，不做解码。

回退：变更前用匿名夹具验证备份恢复；实际 schema 升级不能仅靠 git revert 降级，
回退应用代码时保留兼容新版本的迁移，旧程序不直接打开已升级的库。
故障先停止写入、保留原库与备份，按已验证恢复步骤处理；不得拿用户库测试破坏性迁移。

## 验证记录

只保留仍有效的关键证据；单次运行的命令输出见对应提交说明。

- **DB-8 一小时并发**：`go test -tags long -run TestConcurrentReaderWriterOneHour -timeout 70m ./internal/storage`。
  2026-09-12（`893f2b3`，macOS arm64）3600.11 秒内 writer 35431 次写入、reader 69654 次读取，零 `SQLITE_BUSY`
  风暴、零损坏，`integrity_check` 为 `ok`。单次运行，长期稳定性属 G-stability。
- **迁移与清理**：`CGO_ENABLED=0 go test ./internal/storage` 覆盖每版旧库夹具（`internal/storage/testdata/` 与生成器）、
  DB-7 恢复、DB-9 整段清理、3 GiB → 2 GiB、批大小、取消 / 重入及批间活跃段 / 租用保护；并发边界用
  `go test -race ./internal/storage -run 'TestCleanup|TestOrphanSweep|TestCreateBatchRefuses' -count=1`；
  完整门禁使用 `GOTOOLCHAIN=go1.26.10 ./scripts/gate.sh`（Windows 安装器的 12 项 NSIS 夹具因缺少 makensis 跳过）。
  旧库夹具跨越 04:00 的断言须用固定时区打开（UTC 下曾误判为 0 条）。
- **Windows 锁**：2026-09-11 Windows 11 上 `LockFileEx` 对第二实例返回 `ErrLockBusy`，正常关闭与强制终止后均可重取。
- **用户确认**：10-13 确认 Windows 跨盘 / 拔盘 / 重启恢复 / 长时录制迁移、整段清理、维护与诊断增量、DB-8 及长期观察。
- **未验证**：真实宿主触发的 DB-7 恢复与大库恢复成本；11-21 后启动所有权、记账与查询改动在 Windows 与真实长周期下的表现。
