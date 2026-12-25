# stage 03 · 证据快照

| 字段 | 内容 |
| --- | --- |
| artifact | docs/design/contract.json |
| flow | 29 flows / 139 步（本轮 124 → 139），74/74 覆盖 |
| evidence | Evaluator 复跑 2026-12-25（本文件 §2026-12-25）；PM 复审 + Evaluator 终审（2026-12-10） |
| approved | （待放行人填；上一轮 2026-12-10 记录见 §历史） |

> 上一轮 `approved` 格误抄了一条命令（不是日期）。Evaluator 按「不改无关行」保留在
> §历史 里，日期列待放行人重填。

---

## 2026-12-25 · 侧栏缺口补齐（A 行内改名 / B 菜单键盘 / C 折叠阈值 3 / D `list.assets` / E 侧栏空态 stateMatrix）

Evaluator 独立重跑，工作区 = `16a158f` + 本轮未提交改动（14 改 + 3 新增测试文件）。

```
$ node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json
contract: docs/design/contract.json
✓ schema: schema 3, track=ui, stack=mygo, baseline=none
✓ docs/design/tokens.css: in sync
✓ ui/contract_gen_test.go: in sync
✓ contrast: 19 pairs × 2 themes, worst 5.00:1 (primary/secondary-container light)
✓ canvas: canvas hash matches
✓ artboards: 58 board(s) in the single canvas
✓ features: 74 feature(s); every one has a board or a written noDesign reason
✓ stories: 17 story(ies), each reached by a flow
✓ flows: 29 flow(s), 139 step(s) with observable + test + board
✓ stateMatrix: 39 screen/state pair(s)
✓ components: 21 component(s), widest reuse 20 screen(s)
✓ chrome: 5 region(s), 26 owned entry/entries, 5 view(s)

all checks passed
EXIT=0
```

本轮新登记（逐字取自 `docs/design/contract.json`）：

- `geometry.connRowsShown = {"value":3,"go":"connRowsShown", ...}` → 与 `ui/tree.go:21 const connRowsShown = 3` 一致（D/C 项）。
- `stateMatrix` 新增一行：`{"screen":"sidebar","state":"empty","board":null,"why":"由空态文案承担：S14.21 的 Sidebar.Empty 就是这一行（侧栏还没有任何实例），不单独出图；与 instances/empty 不是一回事，那一行说的是实例屏"}` → 39 行（上轮 38）。
- S14 从 17 步扩到 32 步（新增 S14.18–S14.32 共 15 步）；全契约 124 → 139 步。

**Evaluator 发现（本轮未修，见 §2026-12-25 结论）**：`docs/product/feature-breakdown.md`
的 S14 表仍停在 S14.1–S14.17，缺 S14.18–S14.32 共 15 行；`docs/product/flow.md` 的 01 行
仍写「29 场景 / 124 步」。本决策文件 §3 末与 §6 交接把这件事判给本轮实现侧并写明
「本轮必须顺手清掉」「契约与 01 的步数必须一致」。Evaluator 只允许改 03–07 行，未代改。

---

## 历史

| 字段 | 内容 |
| --- | --- |
| artifact | docs/design/contract.json |
| flow | 29 flows / 124 步，74/74 覆盖 |
| evidence | PM 复审通过 + Evaluator 终审通过（2026-12-10） |
| approved | （上一轮该格误填命令）`node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json` → all checks passed |
