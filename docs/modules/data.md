# data — 数据管理与诊断

## 用户结果与范围

用户能限制录制占用、观察自动清理与故障诊断，并控制默认关闭的遥测。
后台数据库有迁移、备份与恢复机制；只读实例不会写数据或重复捕获。
负责 U9、F-S6/9 的设置与数据处理、DB-1–9、IT-12/13。
导出 / 批量删除及留存上限仍待产品决定；不自动增加入口。
崩溃上报实际分发接入由 delivery 协作，隐私名单 UI 与捕获双保护归 recording。

依据：[03](../03-data-model.md)、[05 storage](../05-interface-contract.md#562-storage)、
[HEVC 分段](../decisions/recording-frame-segments-hevc.md)、[录制清理回落空间](../decisions/data-recording-cleanup-headroom.md)、
[数据库锁](../decisions/data-locking.md)、[备份保留](../decisions/data-backup-retention.md)、
[损坏恢复](../decisions/data-corruption-recovery.md)、
[07](../07-privacy-security.md)、[08 DB 测试](../08-testing-strategy.md#84-数据与迁移测试)。

## 当前状态与证据

实现进度：**部分实现**。用户确认范围见 [09 §9.1.1](../09-roadmap.md#911-本轮验收记录与证据边界)，未附逐项运行记录。

| 能力 | 当前实现 | 验证与未验证边界 |
|---|---|---|
| db-core | `internal/storage` 的连接、固定 PRAGMA、迁移链（当前 v28；v2、v12 没有独立的旧库夹具，由 v1、v11 夹具连续迁移经过，其余各版都有）、可观测读写封装、只读降级与实例锁（POSIX `flock` / Windows `LockFileEx`）；`canWrite` / `isCaptureOwner` 来自实例锁；空闲连接上限与四连接上限对齐 | DB-1/2/4/6/7/8、IT-13 有自动化；用户确认 |
| 启动所有权 | 连接层只读的第二实例与未取得捕获锁的写实例都跳过迁移收尾、录制对账、分析与提醒；只有写实例启动数据库维护 | 匿名夹具；未在 Windows 双实例验证 |
| settings-store | `SettingsRepo` 往返、单事务批量写、错误路径与 `Watch`（ctx 结束关闭）；规范化留给 `internal/settings` | 用户确认 |
| 维护 | `Checkpoint`（WAL，300 秒）、每日 `VACUUM INTO` 备份保留 7 份并轮换、`IntegrityCheck`；`Maintainer` 由 app 生命周期持有，ctx 取消即退出 | 用户确认 |
| 损坏恢复（DB-7） | 写入实例遇到归类为损坏的打开失败时，还原 `backups/` 最新一份并重试一次；无备份、环境故障、只读实例都不碰文件；原库改名为 `.replaced`（不覆盖）；恢复先流式复制并同步暂存文件，成功后才替换；来源经 `DiagnosticsDTO.RecoveredFromBackup` 暴露 | 匿名夹具；用户确认。未在真实宿主触发过恢复，未测大库恢复成本 |
| 录制清理（DB-9） | 按 `segment_path` 聚合并整段软删除，事务外只删实际软删除的段文件；pending / blocked 捕获、活跃或未收尾 MP4、被 `pending` / `processing` 批次租用的分段绝不删除，卡片保留；删除事务内重查租用。每小时读取 `storage.recordingsLimitBytes`（失败按不限处理），超限后清到上限减去 `min(1 GiB, 上限 / 2)`；每批最多 32 段或 64 MiB，批间释放录制锁并可取消；孤儿清扫删除前复查引用 / 身份 / 年龄。见[回落空间决策](../decisions/data-recording-cleanup-headroom.md) | 匿名稀疏文件夹具、存储测试及清理专项 race；用户确认。真实桌面并行录制、CPU / I/O 峰值和退出延迟未测 |
| 分段记账 | `screenshots.file_size` 为分段实际字节数均摊到每帧，整数余数随逐帧份额写入，求和还原总大小；无法确认大小时返回错误并保留清理保护 | 匿名 macOS HEVC 夹具；Windows 原生与真实宿主未验证 |
| 诊断 | `GetDiagnostics` 展示数据库、原生服务、捕获所有权、最近截图、批次与容量。`skippedCardsToday` 和界面的“今日跳过”实际为进程累计，重启清零。慢查询、失败、争用、维护失败和最近一次关窗未回收原因只在进程内保留。缺失数据源由 `Unavailable` 说明 | Go / 前端夹具、隔离 macOS Wails 宿主与用户确认。无关窗原因记录不能证明回收成功。跨逻辑日统计与界面标签不一致 |
| 存储与诊断页面 | 可见时重读，展开详情后可刷新。刷新失败保留上次结果并提示过期。备份恢复警示和刷新失败提示始终位于折叠区外 | 见[设置页](../../frontend/src/views/Settings/StorageSection.vue)与[诊断 store](../../frontend/src/stores/diagnostics.ts)。真实宿主损坏恢复未验证 |
| 查询性能 | 有效卡片读查询以 4 小时跨度上限收窄索引范围；v26 `llm_calls(started_at)` 索引；v28 部分索引定位异常活跃卡片（匿名 20 万卡基准 24.94 ms → 0.0143 ms） | 匿名基准；真实长周期耗时与首屏耗时未测 |

**未实现 / 未定**：遥测消费者；导出与批量删除入口（§9.8 #14）；`llm_calls` 与卡片留存上限（§9.8 #15）；
已提交意图与软删截图的物理留存（§9.1.3 P0-1）。缺帧看门狗由 recording 提供，诊断计数尚未接入（AUD-02）。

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

- **DB-8 一小时并发**：`go test -tags long -run TestConcurrentReaderWriterOneHour -timeout 70m ./internal/storage`。
  一次 macOS arm64 运行（`893f2b3`）：3600 秒内 35431 次写入、69654 次读取，零 `SQLITE_BUSY` 风暴、零损坏，
  `integrity_check` 为 `ok`。长期稳定性属 G-stability。
- **迁移与清理**：`CGO_ENABLED=0 go test ./internal/storage` 覆盖现有旧库夹具（`internal/storage/testdata/` 与生成器）、
  DB-7 恢复、DB-9 整段清理、3 GiB → 2 GiB、批大小、取消 / 重入及批间活跃段 / 租用保护；并发边界用
  `go test -race ./internal/storage -run 'TestCleanup|TestOrphanSweep|TestCreateBatchRefuses' -count=1`。
  旧库夹具跨越 04:00 的断言须用固定时区打开。
- **Windows 锁**：Windows 11 上 `LockFileEx` 对第二实例返回 `ErrLockBusy`，正常关闭与强制终止后均可重取。
- **未测量**：真实宿主触发的 DB-7 恢复与大库恢复成本。
