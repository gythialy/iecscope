# stage 05 · 证据快照

| 字段 | 内容 |
| --- | --- |
| artifact | 代码 + 测试 |
| flow | 139 步全有测试（100%），S14.18–S14.32 共 15 条行为测试全绿 |
| evidence | Evaluator 独立复跑 2026-12-25：`go test ./... -count=1` → 653 passed / 17 包全绿；见本文件 §2026-12-25 |
| approved | 2026-12-11（保留上一轮，本轮未重新放行） |

---

## 2026-12-25 · 侧栏缺口补齐（A–E 实现 + S14.18–S14.32 十五步）

工作区基线 `16a158f` + 本轮未提交改动（Evaluator 复跑时逐字核对 `git status --short`）：

```
 M artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html
 M docs/design/contract.json
 M docs/design/implementation-map.md
 M docs/product/flow.md
 M internal/config/layout.go
 M internal/config/layout_test.go
 M internal/i18n/i18n.go
 M ui/comp_row.go
 M ui/contract_gen_test.go
 M ui/observables.go
 M ui/shell.go
 M ui/sidebar.go
 M ui/theme.go
 M ui/view.go
?? docs/product/decisions/
?? ui/s14_menu_test.go
?? ui/s14_rename_test.go
?? ui/s14_tree_test.go
```

上述每一项都能对上本轮范围：契约（A/B/C/E）、画布 + hash（D）、实现与测试（A–E）、
i18n（`SidebarRenameDuplicate`）、layout 持久化（S14.20）、决策记录。无余项。

### 1. 门禁逐字

```
$ go test ./ui -count=1
ok  	github.com/gythialy/iecscope/ui	36.944s
EXIT=0

$ go test ./... -count=1
ok  	github.com/gythialy/iecscope	0.145s
ok  	github.com/gythialy/iecscope/internal/applog	0.080s
ok  	github.com/gythialy/iecscope/internal/config	0.219s
ok  	github.com/gythialy/iecscope/internal/dataset	0.158s
ok  	github.com/gythialy/iecscope/internal/filetransfer	0.967s
ok  	github.com/gythialy/iecscope/internal/i18n	0.107s
ok  	github.com/gythialy/iecscope/internal/instance	0.452s
ok  	github.com/gythialy/iecscope/internal/ledger	0.089s
ok  	github.com/gythialy/iecscope/internal/mcp	3.903s
ok  	github.com/gythialy/iecscope/internal/objects	0.089s
ok  	github.com/gythialy/iecscope/internal/plan	0.272s
ok  	github.com/gythialy/iecscope/internal/record	0.108s
ok  	github.com/gythialy/iecscope/internal/redundancy	0.232s
ok  	github.com/gythialy/iecscope/internal/session	1.149s
ok  	github.com/gythialy/iecscope/internal/sim	1.275s
?   	github.com/gythialy/iecscope/tools/screenshots	[no test files]
ok  	github.com/gythialy/iecscope/ui	36.708s
EXIT=0

$ gofmt -l .
（无输出）
EXIT=0

$ go vet ./...
（无输出）
EXIT=0
```

### 2. 十五条 step 逐一核对（test 名 / observable.id / 行为断言）

`go test ./ui -count=1 -v -run 'TestSidebar'` → 30 条 `--- PASS`，`ok … 0.854s`，其中本轮与上轮
的十五条（逐字）：

```
--- PASS: TestSidebarRowRenameOpensInPlace (0.01s)         # S14.23
--- PASS: TestSidebarRowRenameSavesOnEnter (0.01s)         # S14.24
--- PASS: TestSidebarRowRenameSavesOnBlur (0.02s)          # S14.25
--- PASS: TestSidebarRowRenameCancelsOnEscape (0.01s)      # S14.26
--- PASS: TestSidebarRowRenameRefusesBlankName (0.01s)     # S14.27
--- PASS: TestSidebarRowRenameNoopWritesNothing (0.01s)    # S14.28
--- PASS: TestSidebarRowRenameRefusesDuplicateInPlace (0.01s) # S14.29
--- PASS: TestSidebarRowContextMenuOpensFromKeyboard (0.04s)  # S14.30
--- PASS: TestSidebarFoldLineCountsPastTheThreshold (0.02s)   # S14.31
--- PASS: TestSidebarAssetsEntryOpensLibrary (0.01s)          # S14.32
--- PASS: TestSidebarKeyboardMovesFocus (0.01s)               # S14.18
--- PASS: TestSidebarTwistFoldsTheSubtree (0.01s)             # S14.19
--- PASS: TestSidebarFoldSurvivesARestart (0.01s)             # S14.20
--- PASS: TestSidebarShowsEmptyState (0.01s)                  # S14.21
--- PASS: TestSidebarRevealsTheOpenRow (0.11s)                # S14.22
```

observable.id 在非测试源码中出现（逐条 `grep -rn '"<id>"' ui/`，均 1 处）：

| step | 契约 observable.id | 实现落点 | 测试读法 |
| --- | --- | --- | --- |
| S14.18 | `SidebarRow.Focus` | `ui/observables.go:442` | `rowFocused()` 读 `AccessAll` 的 `Focused` |
| S14.19 / S14.20 | `SidebarRow.Fold` | `sidebarTwist(...).Tooltip(ObsSidebarRowFold).Expanded(unfolded)` | `twistState()` 读 `Expanded` |
| S14.21 | `Sidebar.Empty` | `sidebarEmpty(...).Tooltip(ObsSidebarEmpty)` | 读同名节点 + `len(a.sidebarRows)==0` |
| S14.22 | `SidebarRow.Reveal` | `revealOpenRow` → `el.ScrollIntoView` | 读该行 `Bounds` 由 0 变可见 |
| S14.23 | `SidebarRow.Rename` | `fieldInput(...).Description(ObsSidebarRowRename)` | 读 `Visible/Value` + `Bounds.X < sidebarWidth` |
| S14.24–S14.28 | `SidebarRow.Name` | `u.Text(inst.Spec.Name).Description(ObsSidebarRowName)` | `s14RowName()` 读该行的 `Name` |
| S14.29 | `SidebarRow.Rename.Error` | `u.Text(err).Description(ObsSidebarRowRenameError)` | 读该行文案 == `SidebarRenameDuplicate`，且字段仍在 |
| S14.30 | `SidebarRow.ContextMenu` | `ContextMenuBase` 的 `panel.Label(ObsSidebarRowContextMenu)` | `shown(tt, …)` + 菜单项 `Focused` |
| S14.31 | `SidebarRow.Fold.More`（text，`展开其余 5 个连接…`） | `sidebarFold` 的 `b.Description(ObsSidebarRowFoldMore)` | 文案 == `i18n.Tf(SidebarMasterMore, 8-connRowsShown)` |
| S14.32 | `Assets.New` | 入口 `ObsActionAssets`（`ui/sidebar.go:80`），断言落 `ui/assets.go:40` 的 `ObsAssetsNew` | `AccessByRole(RoleButton, observableText(ObsAssetsNew))` |

S14.32 用 `Assets.New` 作 observable 而入口挂的是 `ActionAssets`，契约该步的 `why` 已写明这是
「点的入口 → 断言目的地屏控件」的分工（同 S13.1 的读法），指向实现与 docs 一致，不判为偏离。

### 3. 数值一致性

- S14.24 / S14.25 期望 `RTU-3B`：测试断言 `name != "RTU-3B"` 直接判死（`s14_rename_test.go:208`）。
- S14.26 / S14.27 / S14.28 期望 `RTU-3`：夹具第一个实例名即 `RTU-3`，断言 `name != inst.Spec.Name`。
- S14.31 期望 `展开其余 5 个连接…`：测试里写死字面量比对
  （`if want != "展开其余 5 个连接…" { t.Fatalf(...) }`），8 条连接 − `connRowsShown`(3) = 5。
- `geometry.connRowsShown = 3` == `ui/tree.go:21 const connRowsShown = 3`；`sidebarFold` 用
  `i18n.Tf(…, total-connRowsShown)`，`shown` 截到 `connRowsShown`，两者同源。

### 4. 变异验证（去掉行为则测试失败，改完已还原）

四处临时改动（改前改后 `shasum -a 256` 逐字一致：`sidebar.go 20bb3176…`、`tree.go 52920ab1…`，
工作区无 `MUTATION` 残留）：

| 变异 | 改法 | 结果（逐字） |
| --- | --- | --- |
| M1 → S14.24 | `submitRename` 直接 `closeRename(); return`（Enter 不写盘） | `--- FAIL: TestSidebarRowRenameSavesOnEnter` — `s14_rename_test.go:208: the row reads "RTU-3", want RTU-3B` |
| M2 → S14.31 | `ui/tree.go` `connRowsShown` 3 → 4 | `--- FAIL: TestSidebarFoldLineCountsPastTheThreshold` — `s14_menu_test.go:108: the fixture's line reads "展开其余 4 个连接…", want the contract's 展开其余 5 个连接…` |
| M3 → S14.19 / S14.20 | `sidebarTwist` 的 `OnClick` 改成空操作 | `--- FAIL: TestSidebarTwistFoldsTheSubtree` — `s14_tree_test.go:165: the folded station still draws its links`；`--- FAIL: TestSidebarFoldSurvivesARestart` — `s14_tree_test.go:223: the press did not fold the subtree, so there is nothing to remember` |
| M4 → S14.21 | 去掉 `a.sidebarEmpty(p, l)` 调用 | `--- FAIL: TestSidebarShowsEmptyState` — `s14_tree_test.go:273: the empty rail does not say "还没有实例"` |
| M5 → S14.23 / S14.30 | `KeyF2` 分支不调 `beginRename`；`KeyF10` 直接吞掉 | `--- FAIL: TestSidebarRowContextMenuOpensFromKeyboard` — `s14_menu_test.go:53: Shift+F10 did not open the row's menu`；`--- FAIL: TestSidebarRowRenameOpensInPlace` — `s14_rename_test.go:157: F2 opened no field on the row` |

五条变异全部被杀 → 15 条测试是真行为断言，不是空壳。

### 5. i18n 与 layout 持久化

```
$ go test ./internal/i18n -count=1 -v
--- PASS: TestViewsDrawEveryStringFromTheCatalogue (0.01s)
--- PASS: TestEveryKeyConstantIsInTheCatalogue (0.00s)
--- PASS: TestBothLanguagesHoldTheSameKeys (0.00s)
--- PASS: TestCatalogueIsComplete (0.00s)
--- PASS: TestEveryKeyResolvesInBothLanguages (0.00s)
--- PASS: TestMissingKeyIsLoud (0.00s)
--- PASS: TestLanguagesDiffer (0.00s)
PASS
ok  	github.com/gythialy/iecscope/internal/i18n	0.259s
```

- 新 key 双语齐（`internal/i18n/i18n.go:282` 定义，`:1299` 值）：
  `SidebarRenameDuplicate: {ZH: "这个名字已被占用", EN: "That name is taken"}`。
- `TestViewsDrawEveryStringFromTheCatalogue` 以 `const uiDir = "../../ui"` 解析 AST 扫 `ui/` 全部
  非注释字符串字面量，CJK 即失败 → 本轮改动的 `ui/sidebar.go` 无中文字面量，已由该门证明。

```
$ go test ./internal/config -count=1 -v -run 'Layout'
--- PASS: TestLayoutRoundTrip (0.01s)
--- PASS: TestLayoutFallsBackOnAMalformedFile (0.00s)
--- PASS: TestLayoutClampsOutOfRange (0.00s)
--- PASS: TestLayoutWritesNothingWithoutADirectory (0.00s)
--- PASS: TestLayoutRemembersCollapsedInstances (0.01s)
--- PASS: TestLayoutNormalizesCollapsedIDs (0.00s)
--- PASS: TestLayoutKeepsFoldsWithoutAWidth (0.00s)
PASS
ok  	github.com/gythialy/iecscope/internal/config	0.341s
```

- `internal/config/layout.go:35` `CollapsedInstances []string \`json:"collapsed_instances,omitempty"\``，
  `:52` 归一化；三条新测试（round trip / 归一化 / 无宽也有折叠）覆盖。
- 端到端由 S14.20 `TestSidebarFoldSurvivesARestart` 接上：`tt.Advance(layoutSaveDelay)` 后读
  `config.LoadLayout(root).CollapsedInstances`，再开第二扇窗验证折叠读自文件而不是上一扇的内存。

### 6. 上轮遗留改动（S14.18–S14.22）无回归

`ui/sidebar.go`、`ui/shell.go`、`ui/view.go`、`internal/config/layout.go` 的未提交改动全部
被 `go test ./ui -count=1`（313 passed）与 `go test ./... -count=1`（653 passed / 17 包）覆盖：
折叠（S14.19）、折叠持久化（S14.20）、键盘走位（S14.18 / S14.21 空态下无行可走）、空态
（S14.21）、ScrollIntoView（S14.22）五条全绿；`TestSidebar*` 共 30 条无一失败，`TestLayout*`
7 条全绿。未发现回归。

---

## 历史

| 字段 | 内容 |
| --- | --- |
| artifact | 代码 + 测试 |
| flow | 124 步全有测试，结构 26/26 |
| evidence | `go test ./... -count=1` → 全绿（17 包，1 包无测试）；统一双口径：`go test -list ".*" ./...` 顶层 Test = 530（根 3 · applog 3 · config 17 · dataset 19 · filetransfer 14 · i18n 7 · instance 31 · ledger 20 · mcp 50 · objects 4 · plan 25 · record 5 · redundancy 3 · session 37 · sim 17 · ui 275），`go test -v ./... -count=1` 含子测 RUN = 623、--- PASS = 530、FAIL = 0（2026-12-12 批一复测）。收口批一更正（2026-12-12）：上轮「List 本就经 note 落行」结论有误——`ui/files.go:listFiles` 失败分支曾只写信息行（msg），结果行与 CSV 只读 `Results()`，目录失败不落行；client 层 `Directory` 的 note/do 本就记录，本批已修 UI 对齐（msg+Results 同写、失败块与导出自洽，断言 `TestFilesListFailureRecordedAndExported`），不得再引旧口径；折叠字形与 IOA 预览的 Tester 证据只证应用侧机制，真机到达/真键盘待四门。旧数 552/271 与 502/618 均非此口径：552 是 stage-05 当日混合计数、271 是 ui 顶层旧数（今 275）、502/618 对应批一前树（今 +5 断言：根 +1、ui +4，净 +28/+5 系整改期他批新增，非本批引入）；parity → all checks passed（flow tests 124/124）；契约 verify / semantics / style-ownership 全绿。PM 首轮复核不通过后逐项修复（手动断开改走 `a.link()`、定时器持锁赋值 + 失败循环重拨、S22.2 真链路、ReplayInit 只作用于重连、SkipVerify 不丢证书、观察者改到主站分发处修 ACT_CON 时序竞态），Evaluator 按 PM 清单复验通过（必须修 6/6、应修 5/5）；follow-up 的 ReplayInit 仅重连、证书装配断言、ze_debug 删除均已在本轮一并关闭 |
| approved | 2026-12-11 |
