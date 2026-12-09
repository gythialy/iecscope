# 交付台账 · iecscope

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。台账不存在 = 流程失败；红着不许填 `done`。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 11 US · 16 场景 / 69 步 | `contract.mjs verify docs/design/contract.json` → `all checks passed` | 2026-12-07 |
| 02 | done | contract §stack / §baseline | — | 同一条命令 → `✓ schema: schema 2, track=ui, stack=mygo, baseline=none` | 2026-12-07 |
| 03 | done | docs/design/contract.json | — | `contract.mjs verify` → `✓ canvas: canvas hash matches`；`✓ artboards: 32 board(s)`；`✓ stateMatrix: 44 screen/state pair(s)` | 2026-12-07 |
| 04 | in-review | open-artifact://artifact/art_0mx4gwopj6d686d9574bd15ca | 20 屏 / 42 板 / 5 页 | `parity.mjs --skip-build`（2026-12-09）→ 17/18 绿，`✗ structure: action.disconnect declared, never rendered`。`build/canvas/self-check.md` 记两条画布自身缺陷：6 块设置/实例板 17 处说明文字装不下、19 块全窗板底部 56px 死白（修法已验证，改共享 `board.css` 待批） | — |
| 05 | blocked | 代码 + 测试 | 16 条 flow 全实现 | `go test ./...` → 全绿（含 `-race`，2026-12-09）；新增对象页检查器（强制… / 取消强制）、文件页导出 / 重试该段 / 当前失败、概览「修改」；`field_parity` → overview/objects/files 三屏一致。阻塞理由：04 未 done（画布缺陷待批） | — |
| 06 | blocked | 本行 + gates 输出 | 11/11 US · 79/79 F · 69/69 step | `debt.mjs` → `69 step(s) · test 69 (100%) · id 69 (100%) · shape 5 (7%) · text-observable 19`；`gates.mjs` → G1/G3/G4/G5/G10 绿，G7 因 04 未 done 拦顺序，G8 SKIP，G9 红（goldfish 报告旧于所审文件）。阻塞理由：04 未 done | — |
| 07 | pending | OA verify 页 | — | — | — |
| 08 | pending | MEMORY.md 或 docs/design/ | — | — | — |

## 2026-12-09 状态

- 画布 42 板全部绑定单画布；四个屏的 field parity 已与板一致（overview / objects / files），
  ledger 与 commands 两屏仍是「代码有、板无」的字段（见下）。
- 栈：`stack/01-canvas` → `stack/02-workspace` → `stack/03-flow-tests`，PR #52–54 保持 draft。
  旧 dependabot #56 已关（本栈用 mygo v1.0.0-beta.9）。

## 画布欠账（field parity 提示，不算红）

2026-12-09 口径：板不可能画全功能规格，**代码实现了规格而板没画，是画布欠账，不是代码缺陷**。
`field_parity` 只在「板有、代码无」或契约漂移时判红；「代码有、板无」只打印提示。

| 屏 | 代码有、板无 | 说明 |
| --- | --- | --- |
| ledger（Telegrams-A） | 命令结果 · 读点位 · 过滤此 IOA · 通道 · 针对选中对象 · 链路 | 检查器的命令结果 / 本会话 / 针对选中对象三块和链路列；板只画帧内容 + 字段解析 |
| commands（Workspace-A） | 参数 · 发计数器 · 复位 · 总请求 · 计数器 | 命令列的两组请求族，板上装不下；计划新增 `Workspace-P2` 板 |

## 不一致的根因

见 `docs/verification/design-parity-causes.md`（2026-12-09 归类，含已落地修法与流程建议）。

## 其它遗留

- `action.disconnect` 的结构计数帧（`waitFrame` 等 Ready）在结构转储里仍可能挂起；详见
  `build/canvas/self-check.md` §1。
- shape 断言偏低：`debt.mjs` 的 `shape` 只统计测试里出现 `Bounds/AccessAll/AccessInfo/measure`
  的步，多数流仍只断言文字。
- G9：`docs/verification/goldfish/` 最新报告早于 `contract.json` 与 `docs/design/stack-mygo.md`
  的改动，需要重跑 goldfish 才能转绿。
