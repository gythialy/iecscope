# stage 06 · 证据快照

| 字段 | 内容 |
| --- | --- |
| artifact | 本行 + gates 输出 |
| flow | US 17/17 · 功能 74/74 · 139/139 步 · shape 28/139 |
| evidence | Evaluator 独立复跑 2026-12-25：contract verify / parity `all checks passed`；debt.mjs steps=139、testPct=100、idPct=100、shapePct=20；见本文件 §2026-12-25 |
| approved | 2026-12-11（保留上一轮，本轮未重新放行） |

---

## 2026-12-25 · 侧栏缺口补齐（覆盖率与 shape 重算）

### 1. `contract.mjs verify`（G1）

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

### 2. `parity.mjs`（G3）

```
$ node ~/.config/alma/skills/06-check-parity/scripts/parity.mjs --contract docs/design/contract.json
parity: docs/design/contract.json (track=ui)
✓ raw values: no bare hex/duration in scanned files
✓ single canvas: 58/58 board(s) bound to project/canvas.json; pages style-a, flows, app, windows, specs
✓ prototype: 6 interactive board(s) inside the same canvas
✓ themes: no board declares a dark render
✓ board refs: every 板 reference names a board in the canvas
✓ presentation: 24 screen board(s): page 14 · sheet 3 · window 5 · drawer 1 · popover 1
✓ flow tests: 139 step(s) across 29 flow(s) each name a test that exists (the project gate runs them)
✓ flow ids: every observed widget id exists in source
✓ skeleton: 5 region(s), 5 view(s) agree with docs/design/skeleton.md
✓ region literals: 4 region(s) not re-measured per board
✓ structure: 26 control id(s) counted, every declared entry has exactly one
✓ duplicate: no component class declared twice across 24 screen board(s)
✓ emit refs: 58/58 board(s) link tokens.css
✓ scope: 29 text observable(s), all scoped
✓ feature edge: 74 feature(s), each walked by a step or listed in noDesign
✓ components-stack: 21 component(s): 14 widget-mapped, 7 custom
✓ components-impl: 21 component(s) with impl anchor
✓ component-tests: 21 component(s) name a test that exists
✓ components-use: 24/24 screen board(s) carry data-component (1457 reference(s))
✓ style leak: no component geometry or comp* wrappers outside impl files
✓ dangling classes: 58 board(s) render only classes ui.css or themselves define

all checks passed
EXIT=0
```

### 3. 覆盖率与 shape（`debt.mjs`，06 行 flow 列的口径）

```
$ node ~/.config/alma/skills/06-check-parity/scripts/debt.mjs --contract docs/design/contract.json --json
{
 "contract": "docs/design/contract.json",
 "flows": 29,
 "steps": 139,
 "testCovered": 139,
 "idPresent": 139,
 "textObservables": 29,
 "shapeAware": 28,
 "testPct": 100,
 "idPct": 100,
 "shapePct": 20,
 "annotations": { "threads": 101, "open": 0 },
 "belowMin": false
}
```

对照：US 17/17（`✓ stories: 17 story(ies), each reached by a flow`）、功能 74/74
（`✓ feature edge: 74 feature(s), each walked by a step or listed in noDesign`）、
步 139/139（`✓ flow tests: 139 step(s) … each name a test that exists` + `flow ids` 139/139）、
shape 28/139（shapeAware 28，`belowMin: false`）。

### 4. `gates.mjs`（G5 / G7）

```
$ node ~/.config/alma/skills/06-check-parity/scripts/gates.mjs --contract docs/design/contract.json --only G5,G7 --json
{
  "verdict": "fail",
  "gates": [
    { "id": "G5", "title": "numbers: every measured number names its limiter",
      "status": "PASS", "detail": "no numeric claims recorded", "ms": 1 },
    { "id": "G7", "title": "ledger: 8 stage row(s)",
      "status": "FAIL",
      "detail": "5 invalid: 04: in-review while 03 is still in-review — stages run in order; 05: in-review while 03 is still in-review — stages run in order; 06: in-review while 03 is still in-review — stages run in order; 07: in-review while 03 is still in-review — stages run in order; 08: in-review while 03 is still in-review — stages run in order",
      "ms": 107 }
  ]
}
```

G7 这条红不是跳步，是台账退回中的已知灯：`03` 起六行同为 `in-review`，G7 的顺序检查按
`03 → 04 → 05+06 → 07 → 08` 回填后自然转绿（`docs/product/decisions/2026-12-25-sidebar-gap-closure.md`
§5 注、`flow.md` 2026-12-25 退回段都写明）。G7 的其余判据（`done` 需 `@<sha>` / 需
`approved` 日期 / 证据 ≤300 字 / 06 需 coverage pair 与 shape / 06 步数须等于 debt 的
`steps`）在本轮因 03–07 全为 `in-review` 而不触发；Evaluator **未**填 `done` 与 `approved`。

### 5. 结论（06 侧）

机器能查的全绿。上一轮两处阻塞已在 2026-12-25 由他人补齐，Evaluator 逐条读过原文复核：

1. `docs/product/feature-breakdown.md` 的 S14 表已含 **S14.18–S14.32 共 15 行**（L312–L326，
   覆盖键盘走位 / 折叠 / 折叠持久化 / 侧栏空态 / ScrollIntoView / 行内改名 S14.23–S14.29 /
   右键菜单键盘 S14.30 / 折叠阈值 3 S14.31 / `list.assets` 入口 S14.32）；
   `docs/product/flow.md` 的 01 行已是 **17 US · 29 场景 / 139 步**。
   （遗留小疵，非阻塞、不属本步可改范围：该文件 L161 的 S14 分组摘要仍写 `S14.1–S14.17`，范围摘要未随补记更新。）
2. `build/canvas/self-check.md` 已于 **2026-12-25** 重出，§1 记录 `flows: 29 flow(s), 139 step(s)`、
   `components-stack: 21 component(s)`、`components-use: 24/24 screen board(s) (1457 reference(s))`。

Evaluator 2026-12-25 独立复跑（代码 / 契约 / 画布未再变动）：

```
$ node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json
✓ canvas: canvas hash matches
✓ flows: 29 flow(s), 139 step(s) with observable + test + board
✓ stateMatrix: 39 screen/state pair(s)
✓ components: 21 component(s), widest reuse 20 screen(s)
all checks passed

$ node ~/.config/alma/skills/06-check-parity/scripts/parity.mjs --contract docs/design/contract.json
✓ single canvas: 58/58 board(s) bound to project/canvas.json
✓ components-stack: 21 component(s): 14 widget-mapped, 7 custom
✓ components-use: 24/24 screen board(s) carry data-component (1457 reference(s))
✓ style leak: no component geometry or comp* wrappers outside impl files
all checks passed
```

`go test` 本轮未重跑：用户要求只读复核，且上一轮 Evaluator 已在同代码状态上跑过
`go test ./ui -count=1`（ok）与 `go test ./... -count=1`（17 包全绿、653 passed），本轮
`git status` 显示 `internal/`、`ui/` 与 `internal/config` 自那之后无新增改动。

**结论：通过（06 侧）**。本行 `approved` 属用户批准点，Evaluator 未填；`done` 未填。

---

## 历史

| 字段 | 内容 |
| --- | --- |
| artifact | 本行 + gates 输出 |
| flow | `make check` 与 `make canvas-audit` 重走全绿；`docs/design/stage-08.md` 汇总终态证据 |
| evidence | `make check` → `check: clean`；`tools/canvas-audit/run.sh` → ①–⑫ 全通过 |
| approved | 2026-12-11 |

## 真机验证（2026-12-25，G11）

mygo 升到 v1.0.0-beta.16 与侧栏缺口补齐后，按 `docs/verification/real-app.md` 的 `verify:` 命令真机复核：

```
$ make clean app
  MyGo!!!!! v1.0.0-beta.16  build
  ✓ Compiled darwin/arm64  1.3s
  ✓ Signed iecscope.app  29ms
  ✓ Built iecscope 0.1.0 in 1.6s  (build/darwin-arm64/iecscope.app 19.6 MB)

$ python3 tools/realapp/verify.py
real-app: window 1442x863 (design content 1440x900); captured build/real-app/workspace.png
```

窗口 1442×863 ≥ `window.min` 1080×720；截图显示侧栏 `Instances` 标题、RTU-2 / RTU-3 两行、
底部 `Assets` 入口（本轮 `list.assets`），右侧检查器与状态栏正常。
