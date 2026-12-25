---
date: 2026-12-16
contract_schema: 3
status: mapped
---

# 实现映射表 · iecscope

本表是 `contract.json`（schema 3）到实现锚点的现状映射：每个组件对应一个 `file#Symbol` 与测试；每块 screen 板列出它引用的契约组件、状态与流程步。schema 4 的逐元素 `artboards[].elements[]`（`kind` / `source` / `sample` / `state.when`）尚未迁移，先在 04 板逐块补 `data-el` / `data-kind` / `data-bind`，再升 schema 4。

## 组件 → 实现

| 组件 | impl | 栈映射 / custom | 状态 | 测试 |
| --- | --- | --- | --- | --- |
| button.primary | `ui/parts.go#primaryBtn` | `ui.ButtonBase` | default, pressed, disabled, focus | TestContractGeometry |
| button.text | `ui/parts.go#linkBtn`（05 新建） | `ui.ButtonBase` | default, hover, pressed, disabled, focus | TestContractGeometry, TestComponentGeometryMatchesContract |
| button.icon | `ui/parts.go#toolbarButton` | `ui.ButtonBase` | default, pressed, disabled, focus | TestContractGeometry |
| field.row | `ui/detail.go#fieldRow` | custom | default, focused, error | TestContractGeometry |
| table.row | `ui/commands.go#residentRow` | custom | default, hover, selected | TestContractGeometry |
| chip.status | `ui/chip.go#statusChip` | custom | default, ok, warn, err | TestContractGeometry |
| tag.rule | `ui/datasets.go#datasetRulePanel` | custom | rule, paused, forced | TestContractGeometry |
| card.group | `ui/overview.go#overviewCard` | `ui.Column` | default | TestContractGeometry |
| row.list | `ui/instances.go#instancesTable` | custom | default, hover, selected | TestContractGeometry |
| seg.view | `ui/parts.go#segmentedKey` | `ui.SegmentedBase` | default, selected, focus | TestContractGeometry |
| table.head | `ui/assets.go#assetsTable` | custom | default | TestContractGeometry |
| filter.bar | `ui/filterbar.go#filterbar` | custom | default, open | TestContractGeometry |
| card.surface | `ui/comp_surface.go#surfaceCard` | widget | default | TestContractGeometry, TestComponentBoundary |
| pane.body | `ui/comp_surface.go#paneBody` | widget | default | TestContractGeometry, TestComponentBoundary |
| band.filter | `ui/comp_surface.go#filterBand` | widget | default | TestContractGeometry, TestComponentBoundary |
| band.head | `ui/comp_surface.go#headBand` | widget | default | TestContractGeometry, TestComponentBoundary |
| field.input | `ui/comp_row.go#fieldInput` | widget | default, focused, error | TestContractGeometry, TestComponentBoundary |
| row.form | `ui/comp_row.go#formRow` | widget | default | TestContractGeometry, TestComponentBoundary |
| row.side | `ui/comp_row.go#sideRow` | widget | default, hover, selected | TestContractGeometry, TestComponentBoundary |
| menu.panel | `ui/comp_menu.go#menuPanelStyle` | widget | default | TestContractGeometry, TestComponentBoundary |
| menu.item | `ui/comp_menu.go#menuItemOf` | widget | default, hover, focus | TestContractGeometry, TestComponentBoundary |

## screen 板 → 映射

| 板 | 文件 | 契约组件 | stateMatrix 状态 | 流程步 | 功能点（F-ID） |
| --- | --- | --- | --- | ---: | --- |
| instancesa | Instances-A.dc.html | button.icon, button.primary, chip.status, row.list | default, idle, listening, failed | 8 | F10.1, F12.1, F12.2, F12.5, F13.2 |
| wizard2a | Wizard2-A.dc.html | button.icon, button.primary, row.list | — | 3 | F12.4, F1.3, F14.2 |
| wizard3a | Wizard3-A.dc.html | button.icon, button.primary, button.text, row.list | — | 3 | F1.3, F12.4, F13.4, F14.1, F5.5 |
| settingsa | Settings-A.dc.html | button.primary, card.group, field.row | default | 5 | F9.6, F9.5, F9.8, F9.9 |
| settingsappearancea | SettingsAppearance-A.dc.html | button.primary, card.group, field.row | appearance | 0 | F9.6, F9.3 |
| settingsdataa | SettingsData-A.dc.html | button.primary, card.group, field.row | data | 0 | F9.6, F2.7, F2.1–F2.4, F2.6 |
| settingsrecordsa | SettingsRecords-A.dc.html | button.primary, card.group, field.row | records | 0 | F9.6, F2.8, F2.9 |
| settingsagenta | SettingsAgent-A.dc.html | button.primary, card.group, field.row | agent, default | 4 | F11.12, F11.13 |
| assetsa | Assets-A.dc.html | button.icon, button.primary, chip.status, row.list | default, empty, list | 2 | F13.3, F5.5 |
| dataseteditora | DatasetEditor-A.dc.html | button.icon, button.primary, button.text, chip.status, row.list, table.head, table.row, tag.rule | default, editing | 7 | F13.1, F13.2, F13.6 |
| detaila | Detail-A.dc.html | button.icon, button.primary, row.list, seg.view | default | 8 | F3.1–F3.5 |
| overviewa | Overview-A.dc.html | button.icon, button.primary, row.list, seg.view | — | 4 | F1.6, F10.1, F10.2, F5.2, F7.1, F9.2 |
| overviewedita | OverviewEdit-A.dc.html | button.icon, button.primary, button.text, row.list, seg.view | — | 0 | F1.3, F1.4 |
| workspacea | Workspace-A.dc.html | button.icon, button.primary, chip.status, row.list, row.side, seg.view, table.head, table.row | default, connecting, ready, listening | 43 | 17 项（见 contract） |
| objectsa | Objects-A.dc.html | button.icon, button.primary, chip.status, row.list, seg.view, table.head, table.row | default, degraded, empty, forced, client-read-only, listening, failed | 19 | 17 项（见 contract） |
| telegramsa | Telegrams-A.dc.html | button.icon, button.primary, chip.status, filter.bar, row.list, seg.view, table.head, table.row | — | 9 | F1.4, F2.1–F2.4, F2.6–F2.9, F3.1, F3.4, F3.5, F6.3 |
| filesa | Files-A.dc.html | button.icon, button.primary, chip.status, row.list, seg.view, table.head, table.row | — | 4 | F6.1, F6.2, F6.3 |
| instancesettingsa | InstanceSettings-A.dc.html | button.icon, button.primary, button.text, chip.status, row.list, seg.view, table.head, table.row | default | 7 | F1.4, F1.5, F13.4, F14.1, F9.7 |
| sidebarmenusa | SidebarMenus-A.dc.html | button.icon, button.primary, row.list, seg.view | — | 0 | F12.2 |
| wizardfailurea | Wizard-Failure-A.dc.html | button.icon, button.primary, row.list | error | 0 | F1.6, F1.3, F14.2 |
| workspacemina | Workspace-Min-1080-A.dc.html | button.icon, button.primary, chip.status, row.list, seg.view, table.head, table.row | min-1080x720 | 0 | F9.9 |
| wizard2-101a | Wizard2-101-A.dc.html | button.icon, button.primary, row.list | — | 3 | F12.4, F1.3, F14.2 |
| workspace101a | Workspace101-A.dc.html | button.icon, button.primary, chip.status, row.list, seg.view, table.head, table.row | — | 2 | 同 workspacea |
| telegramsnarrowa | Telegrams-Narrow-A.dc.html | button.icon, button.primary, chip.status, filter.bar, row.list, seg.view, table.head, table.row | — | 1 | F1.4, F2.1–F2.4, F2.6–F2.9, F3.1, F3.4, F3.5, F6.3 |

## 待迁移（schema 4）

- 逐块 screen 板补 `elements[]`：`id / kind / source / sample / state.when`，画布节点标 `data-el / data-kind / data-bind`。**第一个**带上这三个标注的是 `Workspace-A.dc.html` 的侧栏 `list.assets`（2026-12-25，`data-el="list.assets"` / `data-kind="row.side"` / `data-bind="ActionAssets"`），其余板尚未迁移。
- `components[]` 每条补 `api {in[], out[]}` 与 `geom {}`（当前部分组件只有 `height/padX/radius`）。
- 迁移完成后由 designer + product-manager 复核本表与 `documents` 决策记录。

## 2026-12-25 · 主体框架 / 侧栏 / 设置窗的交互标注（Designer 交 Developer）

三块交互已落契约：`flows.S31`（主体框架 8 步）、`flows.S32`（设置窗 12 步）、`flows.S14` 增 8 步（S14.33–S14.40）；逐条依据见 `docs/design/alma-parity-interactions.md`。

**按钮统一（新增/改动的组件行）**

| 组件 | impl | 栈映射 | 状态 | 高度 |
| --- | --- | --- | --- | --- |
| button.primary | `ui/parts.go#primaryBtn` | `ui.ButtonBase` | default, hover, pressed, disabled, focus | 30（不变） |
| button.text | `ui/parts.go#linkBtn`（05 新建；原指 `#btn` 是 30 的 T1 helper，2026-12-26 收口） | `ui.ButtonBase` | default, hover, pressed, disabled, focus | **24 → 26** |
| button.icon | `ui/parts.go#toolbarButton` | `ui.ButtonBase` | default, hover, pressed, disabled, focus | 30；`.tb` 变体 26 |
| button.danger | `ui/parts.go#dangerBtn` | `ui.ButtonBase` | default, hover, pressed, disabled, focus | **28 → 30** |
| button.row | `ui/parts.go#sideAction` | `ui.ButtonBase` | default, hover, danger-hover, disabled, focus | 22（新登记） |
| button.fold | `ui/parts.go#foldBtn` | `ui.ButtonBase` | default, hover, focus, disabled | **22 → 26**（新登记） |
| button.seg | `ui/parts.go#segPairBtn` | `ui.ButtonBase` | default, hover, selected, focus, disabled | 28（新登记，不属三档） |

**要改的代码点（按风险排序）**

1. `ui/parts.go#compactBtn` 28 → 30；`#dangerBtn` 28 → 30（文本按钮一档 30）。
2. `ui/sidebar.go#sidebarNewButton`：`squareButton(20)` → `squareButton(sidebarActionSize)`（22，画布 `.add` 已是 22）。
3. `ui/parts.go#foldBtn` 22 → 26。
4. `ui/type.go` 增 `iconBtnHeight = 26`、`linkBtnHeight = 26`；随后在 `contract.json` 的这两个 `geometry` 条目补 `go` 字段并 `contract.mjs emit`。
5. 画布 `ui.css` 的 `.linkbtn` 24 → 26（一处）；`.fold` 26、`.add` 22、`.ra` 22、`.tb` 26 不动。
6. `.seg` / `.segbtn` 的 28 **不要动** —— 它们是 `seg.view` / `button.seg` 的几何，不是按钮档。

**要挂的 observable id（8 个新 id + 3 个既有 id 补挂）**

`App.Theme` / `App.Help` / `App.Settings` → `ui/view.go#topbar` 的三个 `iconButton`（`.Description`）；`App.Notice` → `a.notice` 落的那一行；`App.Breadcrumb.Tail` → `ui/view.go#breadcrumb` 第二段；`Instances.Header` → 实例列表屏页头；`Status.Bar` → `ui/view.go#status` 的 `statusBandRow`；`Toolbar.More` → `ui/view.go#moreMenu` 触发钮；`SidebarConn.Menu` → `ui/connections.go` 的 `parts.Popup`（照 `SidebarRow.ContextMenu` 的 `panel.Label` 写法）；`Settings.Window` / `Settings.Page` / `Settings.Page.Title` / `Settings.MasterCeiling` / `Settings.Footer.Error` / `Settings.Theme` / `Settings.Nav.{Network,Data,Records,Appearance,Agent}` → `ui/settings_window.go` 各处；`ActionNewInstance` → `ui/sidebar.go#sidebarNewButton`；`SidebarConn.Row` → `ui/connections.go#sidebarConnRow`。

测试名已在契约里定好（S31 八个、S32 十二个、S14 八个），06 的 flow 覆盖按契约名查；`TestSidebarNewDisabledAtCeiling` 与 `TestSidebarFoldLineCountsPastTheThreshold` 已存在，不要改名。

## 2026-12-26 · 四条口径确认 + 6+1 归属（Designer 交 Developer）

### 一、契约/画布已改完（本轮 Designer 做掉的）

| 改在哪 | 改了什么 |
| --- | --- |
| `contract.json#typography` + `#typographyRule` | 八档唯一真源：pageTitle 17/700 `typePageTitle`(新) · title 15/700 `typeTitle` · name 14/600 `typeName` · body 14/400 `typeBody` · data 12/400 `typeData` · caption 12.5/600 `typeCaption` · hint 11/400 `typeHint` · label 11/600 `typeLabel`；底线 11；每档带 `canvas` 依据 |
| `contract.json#flows.S14.40` | `Wizard.Summary` → `SidebarRow.Name` = `RTU-1 2`（scope `instancerow`），board `wizard3a` → `sidebarmenusa`，action 改成「复制为新实例」，note 记口径 |
| `contract.json#flows.S32.{6,8,9}` + `#observables` | `Settings.Foot` / `Settings.Discard` 标 `by: "name"`（按可访问名读，不挂 Description）；S32.8 / S32.9 的可观测量改成 `Settings.Window` visible false（`pressed` 读不到）；`Settings.Page.Title` 保持挂标题行，catalog 的 prop 由 `text` 改 `visible` |
| `contract.json#geometry` | 新增 `kvRowHeight` 40、`kvLabelWidth` 150（**不带 `go`**，见下第 1 条） |
| `contract.json#stateMatrix` | 增 `telegramsa/empty-ledger`、`objectsa/no-selection`、`filesa/transfer-failed` 三条（都不出图，写 `why`） |
| `contract.json#viewNotes` | telegramsa 的内容写清筛选条构成；filesa 写成「文件传输卡 + 传输参数卡 + 当前失败卡 + 回放卡」 |
| 画布 `Telegrams-A.dc.html` | 筛选条重画（差异 3-1）：CA / IOA 输入框 + COT 七段 + 高级过滤 + 命中/账本 + 暂停/清空 |
| 画布 `Files-A.dc.html` | 补传输表单行（6-2）+ 列名 `状态`→`结果`（6-4）+ 右栏「回放」卡（6-7）；按钮归属写进画板注释 |
| `token-mapping.md` | §3 换成八档表（含底线与对实现的指令）；§1 的 `surface-2` 用途去掉「连接条」；密度那句 正文 13→14 |

### 二、6+1 高阻塞归属（`docs/verification/real-app-diff-2026-12-25.md §11`）

| # | 差异 | 判定 | 依据 |
| --- | --- | --- | --- |
| 2-1 | 工具条底色 `surface` vs `surface-2` | **改实现** | 画布 `ui.css .toolbar{background:var(--surface)}`，`.status` 才是 `surface-2`；实现若把条带画成 sunken，`surface-2` 的分段轨道就同色消失（0-3 的连带） |
| 2-4 | 概览键值卡行高 ~41 vs ~22 | **改实现** | 画布 `.kv{padding:11px 16px;border-bottom:1px solid …}`，标签列 150；正是「档案卡」的读数节奏 |
| 3-1 | 报文筛选条 4 chip vs 输入框+COT 段选+高级过滤 | **画板过期 → 改画板（已改）** | S19.4 / S19.5 早已把 CA / IOA / 命中数写进契约，`filterbar.go#filterRow` 是照着流程步长出来的 |
| 3-2 | 空账本表头落到底部 | **改实现（bug）** | 不是设计分歧：0 行时表头必须贴在筛选条下沿（`telegrams-live.png` 有行时表头正常，说明是 0 行分支的 Grow/对齐） |
| 6-1 / 6-2 | 文件屏骨架 | **改画板 + 改实现，两边都动（画板已改）** | 画板补表单行后是目标形态「卡壳 + 表单 + 表 + 底条 + 右栏三卡」；实现要把自写面板包进卡片容器 |
| 6-7 | 右栏「回放」 | **画板过期 → 改画板（已改）** | `files.go#filesPanel` 注释写明回放已从筛选条移到文件屏右栏；归属（是否回报文屏）下一轮 S18 定 |
| 7-1 | 设置页头 | **上轮已实现，无残余** | `settingsPageHead` + `Settings.Page.Title` 在标题行 |
| 7-2 | 重连两行 | **上轮已实现，无残余** | `settingsNetwork` 三行齐（AutoReconnect / Backoff / ReplayInit） |
| 4-6 | 对象右栏检查器 | **不是缺陷：夹具 + 画板各缺一块** | `ui/panels.go` 两分支都在（未选中→导出/保存点表；选中→`Inspector.SelectedPoint…` 五项读数）；截图那帧没选中行。补夹具选中帧，画板补「未选中」分支（本轮用 `stateMatrix` 记，不另出板） |
| 2-7 | 状态栏时标 | **上轮已实现，无残余** | `ui/view.go#statusStamp` 印 `时标 UTC hh:mm:ss` |

### 三、Developer 改法清单（精确到文件与条目）

1. **`ui/type.go`**：`typeBody` 13 → **14**；`typeHint` 11.5 → **11**；新增 `typePageTitle = 17`。其余四档不动（title 15 / name 14 / data 12 / caption 12.5 / label 11 已对）。
2. **`ui/token_test.go#TestScaleMatchesTheCanvas`**：把 `{"body", typeBody, "正文 13", 13}` 改成「正文 14 / 14」，并把新 `typePageTitle` 一起钉进去（画布 `ui.css .pane-h 17`）。
3. **`ui/comp_surface.go#stripBand`**：`s.Background(p.Sunken)` → **`p.Panel`**（差异 2-1；`statusBandRow` / `filterBand` 保持 sunken 不动）。改完顺带确认分段控件的轨道（`p.Sunken`）在工具条上看得见。
4. **`ui/overview.go`**：键值行改成契约的 `kvRowHeight` 40（在 `ui/type.go` 加 `kvRowHeight = 40`、`kvLabelWidth = 150`，随后在 `contract.json` 的这两条补 `go` 字段并 `contract.mjs emit`），行底加 `p.Hairline` 1px 分隔线，标签列 150、值右对齐到 8 列网格；`typeData` 用于值（等宽）。
5. **`ui/filterbar.go`（3-2，最高优先）**：0 行时表头必须贴筛选条下沿；查 `u.Table` 在空数据时的 `Grow` / `Align` 分配，别让表头随内容落到内容区底部。
6. **`ui/files.go`**：把自写面板包进卡片容器（`cardRadius` 12 + 1px `Hairline` 边，照 `ui/overview.go#overviewCard`）；列名 `结果`（已是）；按钮归位——`下载 / 上传` 跟表单行，`重试该段` 回右栏「当前失败」卡，`全部方向` 回筛选 chip（`filterBar` 的方向筛选或 chip 形态）；右栏按 `传输参数 / 当前失败 / 回放` 三张卡排。
7. **`ui/s14_parity_test.go#TestSidebarMenuDuplicateOpensWizard`**：断言改成契约的可观测量——复制后侧栏多出一行，其 `SidebarRow.Name` 读 `RTU-1 2`（外加原名行仍在）。**测试名不改**（台账按它引用）。
8. **`ui/s32_test.go`**：`TestSettingsCancelDiscardsDraft` / `TestSettingsSaveCommitsDraft` 按新可观测量补一条「窗关 + 草稿丢弃 / 提交」的断言（现在只断言内部值）；两条测试的注释里删掉「pressed」的说法。`TestSettingsTabOrderReachesFooter` 无需改（按 `Name == 保存` 匹配，正是 `by: "name"` 的依据）。
9. **`ui/settings_window.go#settingsFooter`**：`cancel.Label(observableText(l, ObsSettingsDiscard))` / `save.Label(observableText(l, ObsSettingsFoot))` 保持原样（**不加** `Description`）；把 `observables.go` 里这两个 id 的注释改成「按可访问名读」。
10. **夹具**（`tools/realapp/sample/fixture.py`）：Objects 选中一行再抓一张（4-6）；一条失败传输（6-6）；8 条文件传输记录（6-8）；其余按 `real-app-diff §10` 顺序做。
11. **不要做的**：别再往视图里写字号数字（规矩 15/32）；本轮不动画布 CSS 的字号（`ui.css table` 10.5 / `thead th` 9.5 收口到 12 / 11 记在 `token-mapping §3` 末尾的欠账里，下一轮画布整理一起做）。

## 2026-12-26 · Developer 实现清单（最终版 · 按 PM 验收 P1–P6 收口）

上两节是过程记录，**这一节是唯一执行口径**。做完 1–9 是本周期的硬门；10–17 是既有的实现改动；
18 是禁区；19 是明确排到下一批的。文件:行以 2026-12-26 工作区实测为准。

### A. 契约收口（P1 / P3 ① —— 动代码前先做）

1. **新建 `ui/parts.go#linkBtn`** —— 契约 `components["button.text"]`（26 / 8 / 6，`.linkbtn`）。
   写法照 `btn`：`u.Button(label).Style(s.Height(linkBtnHeight), s.PaddingX(8), s.Radius(btnRadius), s.NoShrink(true))`。
   `linkBtnHeight`（`ui/type.go:61`）**现在零调用**，这里就是它的调用点。把画布 5 块板上的文字链
   （`重新导入` / `选择…` / `改块` / `+ 加类型块` / `块内批量套规则` / `去「对象」查看点表`）从 `btn`（30）改到
   `linkBtn`（26）。**不要动 `ui/parts.go#btn`** —— 它产 30/12/6，是 `button.primary` 那一档。
2. **新增 `ui/parts_geometry_test.go#TestComponentGeometryMatchesContract`** —— 契约 ↔ impl 的几何断言：
   对 7 条 `button.*`（`button.primary` / `.text` / `.icon` / `.row` / `.fold` / `.danger` / `.seg`）逐条断言
   「该 `impl` helper 实际用的常量 == 契约条目的 `height / padX / radius`」（30/12/6、30/0/8（`.tb` 26）、22/0/4、
   26/8/6、26/8/6、30/16/6、28/12/8）。`TestContractGeometry` 只断言「Go 常量 == 字面量」，**断言不到契约条目**，
   这条补的正是那一段。测试名已写进契约这 7 条的 `tests[]`。

### B. helper 收敛 + 按钮几何字面量归零（P3 ②）

3. **一个档一个 helper**（`ui/parts.go` 现在 9 个按钮族 helper，收敛到三档 + 段选另算）：
   T1 `btn` / `primaryBtn` / `dangerBtn`（30）；T2 `linkBtn`（新建）/ `closeButton` / `foldBtn`（26）；
   T3 `sideAction` / `squareButton(sidebarActionSize)`（22）；段选 `segPairBtn`（28，不属三档）。
   `compactBtn`（`ui/parts.go:77`）归 30 之后没有独立档位 —— 改成 `btn` 的别名或删掉；
   `ui/sidebar.go#sidebarNewButton` 的 `squareButton(20)` → `squareButton(sidebarActionSize)`（22）。
4. **按钮几何字面量归零**：`ui/**` 里对本项目按钮族直接写 `s.Height(30|28|26|24|22|20)` /
   `s.PaddingX(12|8|6)` 的一律换成常量或 helper。已知几处：`ui/filterbar.go:118`
   （`btn(...).Style(s.Height(26), s.PaddingX(6))`）、`ui/instances.go:233,241,249`（`Height(24)` + `btnRadius`）、
   `ui/comp_surface.go:110,291`（`Height(22)`）、`ui/parts.go:305`（`foldBtn`）、`ui/parts.go:329`（`squareButton(20)`）。
   收尾自检：按钮调用链上 `grep -n "s.Height(2[0-9]\|s.Height(3[0-9]" ui/*.go` 应为 0 命中。
5. **扫描扩项**：06 的 `parity.mjs`（V14 style-leak）加一条「按钮几何字面量」规则 ——
   `ButtonBase / Button / PrimaryButton` 调用链上出现 `Height(数字)` / `PaddingX(数字)` 即红（常量与 helper 放行）；
   `ui/**` 出现 `ann*` 的既有规则照旧。

### C. 门（P3 ③ —— 每次改完按这个顺序，全绿才算完）

6. `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs emit --contract docs/design/contract.json`
   → `… contract.mjs verify --contract docs/design/contract.json`（emit 幂等 + 画布 hash + 结构检查）；
   `make stack-check`（`tools/stack-check.mjs`，实测绿：`mygo v1.0.0-beta.16 — 3 skill(s) agree`）；
   `node scripts/check-style-ownership.mjs`；06 的 `parity`（NavMap 覆盖 + 上面第 5 条两个扫描）。
   画布变了要同步 `contract.json#canvas.hash`（算法：`.css/.html/.js/.json` 按相对路径排序，依次
   `update(路径)\0内容\0`，`sha256:` 前缀）。

### D. 7-3 / 7-4 / 7-6（P3 ④ —— 上轮定稿、还没落到任何一条上的三条）

7. **7-4 导航选中无底块**：`ui/comp_row.go:146-151` 的 `navItem` 选中分支 `s.Background(p.Selection)` **删掉**
   （注释一起改）。Alma 的设置导航选中项没有 `secondary-container` 底块 —— 选中只留主色文字 + 主色图标 + 字重 500
   （`alma-parity-interactions.md §3` 行 3-3）。
8. **7-3 组卡是描边卡**：`ui/settings_window.go:370` `settingsGroup` 现在用 `sunkenCard`（填底）→ 换 `surfaceCard`
   （`cardRadius` 12 + 1px `p.Hairline` 边，照 `ui/comp_surface.go#surfaceCard`），组标题下加一条 1px `p.Hairline`
   分隔线（§3 行 3-5 / 画布 `.grp` + `.grp-h`）。
9. **7-6 步进器**：`ui/comp_row.go:160-163` `numberField` 的壳取 `inputHeight`（`ui/comp_row.go:20` = 28）→
   契约 `fieldHeight` 30（`s.Height(fieldHeight)`）；次序与单位按「− / 值 / +」三段 + 单位「个」，
   `ui/settings_window.go:396`（主站上限）与 `:449`（重连退避）两处。

### E. 既有改动（照上节「三、Developer 改法清单」执行，编号对应关系见括号）

10. （原 1）`ui/type.go`：`typeBody` 13 → **14**；`typeHint` 11.5 → **11**；新增 `typePageTitle = 17`。
11. （原 2）`ui/token_test.go#TestScaleMatchesTheCanvas`：正文改 14，并把 `typePageTitle` 钉进去。
12. （原 3）`ui/comp_surface.go#stripBand`：`s.Background(p.Sunken)` → **`p.Panel`**（差异 2-1）。
13. （原 5，最高优先）`ui/filterbar.go`：**0 行时表头必须贴筛选条下沿**（3-2 的 bug），查空数据时的
    `Grow` / `Align` 分配。
14. （原 7）`ui/s14_parity_test.go#TestSidebarMenuDuplicateOpensWizard`：断言改成侧栏多一行、其
    `SidebarRow.Name` 读 `RTU-1 2`（原名行仍在）。**测试名不改**（台账按它引用）。
15. （原 8）`ui/s32_test.go`：`TestSettingsCancelDiscardsDraft` / `TestSettingsSaveCommitsDraft` 补
    「窗关（`Settings.Window` visible false）+ 草稿丢弃 / 提交」；注释里删掉「pressed」的说法。
16. （原 9）`ui/settings_window.go#settingsFooter`：两个 observable 保持按可访问名读（**不加** `Description`）；
    `ui/observables.go` 里这两个 id 的注释改成「按可访问名读」。
17. （原 10）**夹具**（`tools/realapp/sample/fixture.py`，归 `operator` 排期）：Objects 选中一行（4-6）、
    一条失败传输（6-6）、8 条文件传输记录（6-8）。

### F. 禁区与下一批

18. **不要做**：别再往视图里写字号数字（规矩 15/32）；本轮**不动**画布 CSS 的字号
    （`ui.css table` 10.5 / `thead th` 9.5 收到 12 / 11 的欠账记在 `token-mapping §3`，下一轮画布整理一起做）；
    不进口侧栏七项与设置窗额外页（`alma-parity-interactions.md §8` 的 X-1 – X-11）。
19. **本轮不做，排下一批**：（原 4）**2-4 概览键值卡行高** —— `kvRowHeight 40` / `kvLabelWidth 150` 已在契约里、
    本轮**不加 `go`**；（原 6）**6-1 / 6-2 文件屏骨架** —— 自写面板包进卡片容器 + 按钮归位 + 右栏三卡
    （画板已改完，实现跟下一批）。

### G. 本轮 Designer 改了什么（P1–P6 收口备忘）

| 条 | 改了哪儿 |
| --- | --- |
| P1 | 契约 `components["button.text"]`：`impl` → `ui/parts.go#linkBtn`、`tests` + `TestComponentGeometryMatchesContract`、note 写清 26/8/6 与 `linkBtnHeight` 零调用；7 条 `button.*` 的 `tests[]` 都挂上几何断言；画布 `Files-A:132` 的 `列目录` 由 `button.text` 改 `button.primary`（那行是 30 的一档，`.linkbtn` 才是 26） |
| P2 | 画布 `Telegrams-A.dc.html`：`seg.cot` → `seg.view`（1 处）、`button.secondary` → `button.primary`（3 处）；`Spec-Answering` 的 `.linkbtn` 补挂 `button.text`；contract `canvas.hash` 重算 |
| P3 | 本清单 A / B / C / D 四节（几何断言 · helper 收敛 + 字面量归零 + 扫描 · 门 · 7-3/7-4/7-6） |
| P4 | `alma-parity-interactions.md` 新增 §8「不进口」11 行（侧栏七项 + 滑动高亮 + 悬停淡入 + 设置窗额外页 + 窄窗自动隐藏）；`canvas.json` 新增 `alma-parity-not-imported` 说明条 |
| P5 | 清单 `2-16` / `3-10` / `3-11` 三行改成契约的可观测量（`SidebarRow.Name` / `Settings.Window` visible false）；`alma-parity §4.4`、`token-mapping §8`、契约两条 `geometry` note 的「常量未声明」全部改成「已声明 + go 已补 + emit 已同步」 |
| P6 | `skeleton.md §5`：高度 / 内距 / 圆角 / 使用屏数四列换成「契约条目」引用（同一批数字不再两处真源）；删掉「B 区 / 各视图 2026-12-26 定案」一节，改一句引用；`stack-mygo.md` 的 skill 版本行写成实值 `1.0.0-beta.4` 并标出 `make stack-check` 实测绿（不改成 beta.16 —— 那会写成假事实） |

## 2026-12-26 第二批 · 03/04 定稿（Designer 交 Developer / operator）

上节是第一批的执行口径；**这一节是第二批（05 的输入）**，两节冲突时以本节为准（本节只覆盖下面六项）。
判定与理由见 `docs/design/decisions/2026-12-26-batch-2-finalization.md`。

### A. 2-4 概览键值卡行高（契约 `geometry.kvRowHeight 40` / `kvLabelWidth 150`，note 已写「本轮用」）

1. **`ui/type.go`**：布局块加两个常量 `kvRowHeight = 40`、`kvLabelWidth = 150`（与 `topbarHeight` 同处，名字与契约 `geometry` 的键同名）。
2. **常量进仓之后**，在 `contract.json` 这两条 geometry 各补 `"go": "kvRowHeight"` / `"go": "kvLabelWidth"`，再
   `contract.mjs emit`（emit 会把它们写进 `ui/contract_gen_test.go#TestContractGeometry`）。**顺序不能反** ——
   本轮契约里故意没写 `go`：`ui/type.go` 还没有这个常量，写进去 emit 出的测试会引用不存在的符号。
3. **`ui/overview.go`**：键值行高取 `kvRowHeight`；行底 `s.BorderWidth(0, 0, 1, 0)` + `s.BorderColor(p.Hairline)`
   的 1px 分隔线（**不是** sunken 填底、**不是**卡片描边）；标签列 `s.Width(kvLabelWidth)`；值列吃剩余、右对齐，
   值用 `typeData` 等宽。
   **2-4 验收点（三条一起）**：行高 **40** · 行间 1px **`p.Hairline`** · 标签列 **150**。

### B. 3-1 / 5-4 COT 七段快选 → 契约新增 `S19.7`

4. **`ui/s19_test.go` 新增 `TestCotQuickPickFiltersTheLedger`**（名字已写进契约 `flows.S19.7`，**测试名不可改**）：
   10 行账本里 3 行 COT=7 → 点快选「7」→ `accessByDescription(ObsFilterHitCount)` 读到的文本等于 `i18n.FilterHits`
   拼出的「命中 3 / 10」；再点「全部」回到 10 / 10。**不新增 observable 常量**（S19.7 复用 S19.4 那条命中数；
   快选与高级过滤共用同一个 `filter.COT`）。
5. 实现侧已经就绪（`ui/filterbar.go#cotQuickBar`），本项只补测试，不改视图。

### C. 回放归属（`flows.S18.2.board` 已从 `telegramsa` 改成 `filesa`）

6. **代码零改动**，只复核现状：`ObsReplayFrameCount` 只在 `ui/files.go#filesPanel` 右栏「回放」卡渲染，
   账本筛选条不再有回放入口。**回放不回报文屏**（要回另开变更单）。

### D. 6-1 / 6-2 文件屏卡片壳 + 按钮归位 + 右栏三卡（目标形态）

7. **`ui/files.go#filesPanel` / `#fileSection`**：
   - **卡片壳**：中栏整块包进一张卡 —— `cardRadius` 12 + 1px `p.Hairline` 描边，照
     `ui/overview.go#overviewCard` / `ui/comp_surface.go#surfaceCard`（背景 `p.Panel`；不新造内距数字）。
   - **卡头**：`全部方向` 是 **chip**（筛选，回到 `.chip` 形态，不再是一个 `btn`）；`导出` / `清空` 是
     `button.icon`（`.tb`，26 一档），留卡头右侧。
   - **传输表单行**：IOA / 目录 / 文件 三个 `field.input` 一行；`列目录` / `下载` / `上传` 三个
     `button.primary`(30) 紧随表单行 —— **不要**再挪到卡头或右栏。
   - **`重试该段`** 回 `当前失败` 卡（它是失败那一行的动作）；整屏不要再出现「一行 6 个平铺按钮」。
   - **右栏三卡**（现有 `paneBody` `s.Width(inspectorWide)` 那一列，自上而下）：`传输参数` → `当前失败` → `回放`；
     `回放` 卡里是 路径 / 速度 / 开始·停止 / `Replay.FrameCount`（把 `replayControls` 搬进卡片）。
   - 目录表列序不动（`结果` 已是）。

### E. operator 夹具（`tools/realapp/sample/fixture.py` + `tools/realapp/capture.py`）

8. **4-6**：`objects` 屏**选中一行**的一帧（右栏检查器五项读数 值 / 来源 / 品质 / COT / 更新 + 强制·取消强制 两钮）
   + **未选中**的一帧（右栏只有导出卡：保存为点表 / 导出 CSV）。两帧进 `capture.json`。
9. **6-6 / 6-8**：一条失败传输（`当前失败` 卡有内容、`重试该段` 可点）+ 8 条文件传输记录；上一节第 17 条的
   其余夹具照旧。

### F. Evaluator 高阻塞的收口（7-10 / 7-6 / 7-5 / 1-15）

10. **7-6 描述文案**：`ui/settings_window.go:397` 的 `settingsRow(p, i18n.SettingsMasterCeiling, "", …)` →
    第二个参数改回 `i18n.T(l, i18n.SettingsMasterCeilingWhy)`（画板 `.fld .lbl .why` 那句
    「1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。」）。
11. **7-5 `.navitem` 字号**：`ui/settings_window.go#settingsNav` 的导航项 `typeData`(12) → **`typeBody`(14)**
    （画板 `.navitem{font-size:var(--fs)}` = 14，契约 `typography` 也是 14 那一组；12 是 telegram cells 的角色）。
12. **1-15 侧栏 glyph**：`ui/sidebar.go:314-316` 删掉 `if inst.Spec.Role != instance.Slave { icon = iconClient }`
    这一支，所有实例行用 `iconFolder`（画布 21 块板已统一成文件夹，角色写在 meta 行「104 从站 / 104 主站」）。
    `iconClient` 若因此无人引用，一并删。
13. **7-10 设置窗高**：**代码零改动**。真源是契约 `settingsWindowH = 700`（内容区高）；真机 732 = 700 + macOS
    标题栏 32。只复核「内容区 = 700、超出在窗内滚动」。画板框 622 → 700 已由 Designer 改掉。

### G. 禁区（本轮仍然生效）

14. 不改画布 CSS 字号（`ui.css table` 10.5 / `thead th` 9.5 的欠账在 `token-mapping §3`）；不再往视图里写数字
    （规矩 15/32）；不进口 `alma-parity-interactions.md §8` 的 X-1 – X-11；契约里已有的**测试名一律不改**
    （台账按名字引用）。

