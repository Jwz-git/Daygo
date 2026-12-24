# 时间线卡片搜索

状态：已决定，2026-12-02。绑定字段见 [05 时间线](../05-interface-contract.md#时间线)，实现与验证状态见
[timeline 执行册](../modules/timeline.md)。

## 候选与决定

| 候选 | 匹配边界 |
|---|---|
| SQLite `LIKE` 子串 | 支持任意字符长度的子串，默认仅折叠 ASCII 大小写；前置通配符需要扫描候选卡片 |
| FTS5 `unicode61` | 以连续字母 / 数字类字符为 token，不按中文词界切分；连续中文文本内部的两字词会漏掉 |
| FTS5 `trigram` | 支持子串索引，全文查询中少于三个 Unicode 字符的子串无法命中；带 `ESCAPE` 的 `LIKE` 也无法利用该索引 |

采用现有卡片表上的 `LIKE`。中文连续文本中的两字词必须可查，个人库扫描是否可接受由下列性能目标验证。
参见 [SQLite LIKE](https://sqlite.org/lang_expr.html#the_like_glob_regexp_match_and_extract_operators)、
[FTS5 unicode61](https://sqlite.org/fts5.html#unicode61_tokenizer) 与
[FTS5 trigram](https://sqlite.org/fts5.html#the_trigram_tokenizer)。

## 匹配与分页

- 搜索字段为 `title`、`summary`、`detailed_summary`、`category`、`subcategory`，
  以及 metadata JSON 中的 `appSites.primary`、`appSites.secondary`。
- 查询去首尾空白后长 1–100 rune，按空白拆分为最多 8 个词。每个词至少在一个上述字段中出现，
  各词按 AND 组合。字段内做字面子串匹配；`%`、`_`、`\` 转义，使用 `ESCAPE '\'`。
- 仅 ASCII 大小写不敏感。德语、法语、西班牙语、葡萄牙语中的重音与非 ASCII 大小写均保留，
  例如 `Ä` 与 `ä` 分开匹配。
- 排除 `is_deleted = 1` 的卡片和 `System` 回退卡。可按归属逻辑日筛选，起止日期包含当天；
  分类按存储名精确匹配。查询只读，只读实例也可运行。
- 按 `start_ts DESC, id DESC` 排序。下一页游标编码上一页末条的 `(start_ts, id)`，同一
  `start_ts` 下分页不重不漏。默认 20 条，显式限额为 1–50 条。
- `matchField` 依次检查 `title`、`summary`、`detailedSummary`、`appSite`、`category`、
  `subcategory`，取第一个含查询首词的字段。`snippet` 围绕该字段首个命中截取，
  总长最多 160 rune，截断处含 … 并保持 UTF-8 完整。前端以同一 ASCII 大小写规则高亮。
- CLI、MCP 与应用内 Chat 的后续搜索入口应复用同一个 storage 查询。

无日期过滤时先按现有 `idx_cards_span` 取时间靠前的 256 个候选。若命中数足够返回一页并确认还有
下一页，直接返回。否则在同一只读事务中执行完整查询。完整查询可用某个查询词必含的相邻字符组合
预筛候选，随后逐字段验证所有词。有转义的 JSON 保留到字段验证阶段。SQLite 的 `LIKE` 遇零字节
会提前结束，该字段或词带零字节时改用同样只折叠 ASCII 的字面查找。

## 验证与回退

用 20 万张匿名卡片测量单页查询，目标中位数 ≤ 150 ms，记录机器型号与复现命令。超过
150 ms 时停止并报告，由用户决定是否重新评估 FTS5 或迁移。

在 Apple M4（Mac16,12，macOS 26.0.1）上，每个查询预热一次后取 9 次单页查询的中位数。
近期应用名与文本双词查询为 1.38 ms，稀有词命中最旧一页为 96.07 ms。
复现命令为 `CGO_ENABLED=0 go test -tags long ./internal/storage -run '^TestSearchCardsPerformance$' -count=1 -v`。
搜索界面与跳转随 2026-12-16 用户确认验收；真实库的查询分布与冷启动没有测量值。

回退时撤销搜索入口、绑定及查询实现。该方案直接查询既有卡片表，无需数据库迁移或删除历史数据。
