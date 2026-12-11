# 交付台账 · iecscope

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。台账不存在 = 流程失败；红着不许填 `done`。

**2026-12-10 重置**：按产品定位重新审规格，并清除 MVP / P1 / P2 分层；01 已按新口径重做，
02–08 重新走。旧台账与 2026-12-09 的遗留记录已移出仓库，备份在 `/tmp/iecscope-history-20261210/`；
本文件是唯一的交付台账（`feature-breakdown.md` §0 不再留第二份）。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 17 US · 29 场景 / 124 步，C1–C8 全部拆完 | PM 复审通过（2026-12-10） | 逐项评审 2026-12-10：68 保留 / 6 改 / 3 砍 / 1 并入 / 1 已取代；按定位重写（非目标、NFR、实例术语、MCP 工作台端点、依赖顺序）；复查后 3 个依赖环清零、F13.5 并入 F10.1、await 改每实例、101 向导补 CA/OA、补 NFR12–16（无障碍）；再补 S1.7（复制实例）、F9.8（应用日志）、数据目录不自动删除；去掉实例上限（F12.3、US10、S9）；S13–S16 写回规格（S9 作废） | 2026-12-10 |
| 02 | done | docs/design/skeleton.md | 4 区 · 5 视图 · 4 断点 · 设置 4 页 | `make stack-check` → `mygo v1.0.0-beta.9 — 3 skill(s) agree`；骨架 v1 经 goldfish（18 条已处置）并经用户 2026-12-10 批准；本轮未改动，用户确认按完成记 | 2026-12-10 |
| 03 | done | docs/design/contract.json | 29 flows / 124 步，74/74 覆盖 | PM 复审通过 + Evaluator 终审通过（2026-12-10） | `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json` → all checks passed | — |
| 04 | done | 画布（Open Artifact） | 58 块板（29 流程板 + 29 屏板/规格板） | OA `check` → problems: 0；`build/canvas/self-check.md`（视口级快照，用户 2026-12-10 决定采用）；parity 画布项全绿 | 2026-12-10 |
| 05 | done | 代码 + 测试 | 124 步全有测试，结构 26/26 | `go test ./... -count=1` → 552 passed（17 包）；parity → all checks passed（flow tests 124/124）；契约 verify / semantics / style-ownership 全绿。PM 首轮复核不通过后逐项修复（手动断开改走 `a.link()`、定时器持锁赋值 + 失败循环重拨、S22.2 真链路、ReplayInit 只作用于重连、SkipVerify 不丢证书、观察者改到主站分发处修 ACT_CON 时序竞态），Evaluator 按 PM 清单复验通过（必须修 6/6、应修 5/5）；follow-up 的 ReplayInit 仅重连、证书装配断言、ze_debug 删除均已在本轮一并关闭 | 2026-12-11 |
| 06 | done | 本行 + gates 输出 | `make check` 与 `make canvas-audit` 重走全绿；`docs/design/stage-08.md` 汇总终态证据 | `make check` → `check: clean`；`tools/canvas-audit/run.sh` → ①–⑫ 全通过 | 2026-12-11 |
| 07 | done | OA verify 页（本地对照图） | `make visual` 24 对照图全覆盖，0 缺口；五块新增板逐张目检（wizardfailurea、wizard2-101a、workspace101a、telegramsnarrowa、workspacemina） | `make visual` → `24 comparison(s), 0 gap(s)`；截图驱动对目标状态逐项断言后落帧 | 2026-12-11 |
| 08 | done | docs/design/stage-08.md | 决策与门禁结论沉淀到位，含终态基线、逐提交指针、entity gaps 口径、06/07 证据命令与环境遗留登记 | 本文与 `docs/design/stage-08.md` §4 命令在干净克隆中同口径复跑通过（见 stage-08.md §6 授权边界） | 2026-12-11 |
