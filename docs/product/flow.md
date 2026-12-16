# 交付台账 · iecscope

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。台账不存在 = 流程失败；红着不许填 `done`。
>
> **2026-12-16 按新流程重整**：evidence 一格 ≤300 字符，逐字记录在 `docs/verification/<stage>-evidence.md`；
> `done` 行带快照提交号 `@<sha>`；用户批准点为 01 范围基线与 05+06 交付验收，02–04 由 `product-manager`
> 放行（见 `FLOW.md`「谁停」）。

**2026-12-10 重置**：按产品定位重新审规格，并清除 MVP / P1 / P2 分层；01 已按新口径重做，
02–08 重新走。旧台账与 2026-12-09 的遗留记录已移出仓库，备份在 `/tmp/iecscope-history-20261210/`；
本文件是唯一的交付台账（`feature-breakdown.md` §0 不再留第二份）。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 17 US · 29 场景 / 124 步，C1–C8 全部拆完 | 见 docs/verification/01-evidence.md @7960c35 | 2026-12-10 |
| 02 | done | docs/design/skeleton.md | 4 区 · 5 视图 · 4 断点 · 设置 4 页 | 见 docs/verification/02-evidence.md @7960c35 | 2026-12-10 |
| 03 | done | docs/design/contract.json | 29 flows / 124 步，74/74 覆盖 | 见 docs/verification/03-evidence.md @7960c35 | 2026-12-10 |
| 04 | done | 画布（Open Artifact） | 58 块板（29 流程板 + 29 屏板/规格板） | 见 docs/verification/04-evidence.md @7960c35 | 2026-12-10 |
| 05 | done | 代码 + 测试 | 124 步全有测试，结构 26/26 | 见 docs/verification/05-evidence.md @7960c35 | 2026-12-11 |
| 06 | done | 本行 + gates 输出 | 17/17 · 74/74 · 124/124 步 · shape 23/124 | 见 docs/verification/06-evidence.md @7960c35 | 2026-12-11 |
| 07 | done | OA verify 页（本地对照图） | 17/17 · 74/74 · 24/24 | 见 docs/verification/07-evidence.md @7960c35 | 2026-12-11 |
| 08 | done | docs/design/stage-08.md | 决策与门禁结论沉淀到位 | 见 docs/verification/08-evidence.md @7960c35 | 2026-12-11 |
