# stage 04 · 证据快照

| 字段 | 内容 |
| --- | --- |
| artifact | 画布（Open Artifact） |
| flow | 58 块板（29 流程板 + 29 屏板/规格板）；Workspace-A 补 `list.assets` |
| evidence | Evaluator 复跑 2026-12-25（本文件 §2026-12-25）；OA `check` → problems: 0（2026-12-10） |
| approved | 2026-12-10（保留上一轮，本轮未重新放行） |

---

## 2026-12-25 · 侧栏缺口补齐（画布只改 D 项：`list.assets`）

本轮画布的唯一改动（`git status` 只列出一个板文件）：

```
 M artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html     | 11 +
```

```
$ grep -n 'list\.assets' artifacts/*/project/*.dc.html
artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html:86:  <!-- list.assets（骨架 §2 / §5.4）：资产库的入口。它不是实例，所以落在树的下边、
artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html:91:       data-slot="list.assets" data-el="list.assets" data-kind="row.side" data-bind="ActionAssets"
```

`data-bind="ActionAssets"` 与实现侧的 `ObsActionAssets = "ActionAssets"`（`ui/observables.go:79`，
挂在侧栏那一行的 `Description` 上）对得上；S14.32 的 `why` 也写明「点的入口是 ActionAssets…
断言落在资产库屏自己的 Assets.New 上」。

画布哈希与单画布绑定（逐字，parity 输出，与 06 同一次运行）：

```
✓ single canvas: 58/58 board(s) bound to project/canvas.json; pages style-a, flows, app, windows, specs
✓ prototype: 6 interactive board(s) inside the same canvas
✓ themes: no board declares a dark render
✓ board refs: every 板 reference names a board in the canvas
✓ emit refs: 58/58 board(s) link tokens.css
✓ duplicate: no component class declared twice across 24 screen board(s)
✓ structure: 26 control id(s) counted, every declared entry has exactly one
✓ components-use: 24/24 screen board(s) carry data-component (1457 reference(s))
✓ dangling classes: 58 board(s) render only classes ui.css or themselves define
all checks passed
```

`contract.mjs verify` 侧的画布项：`✓ canvas: canvas hash matches` /
`✓ artboards: 58 board(s) in the single canvas`。

**Evaluator 发现（本轮未修）**：`build/canvas/self-check.md` 仍是 2026-12-16 那一版，逐字引用的
parity 行已经与现树不符 —— 文件里写 `components-stack: 12 component(s): 5 widget-mapped, 7 custom`
与 `1456 reference(s)`，今日 parity 是 `21 component(s): 14 widget-mapped, 7 custom` 与
`1457 reference(s)`。04 的规则要求交付前产出 `build/canvas/self-check.md`，本轮 04 已退回重走、
画布也已改过，该文件没有按本轮重出。Evaluator 只允许改 `docs/verification/` 与 `flow.md` 03–07 行，
未代改 `build/`。

---

## 历史

| 字段 | 内容 |
| --- | --- |
| artifact | 画布（Open Artifact） |
| flow | 58 块板（29 流程板 + 29 屏板/规格板） |
| evidence | OA `check` → problems: 0；`build/canvas/self-check.md`（视口级快照，用户 2026-12-10 决定采用）；parity 画布项全绿 |
| approved | 2026-12-10 |
