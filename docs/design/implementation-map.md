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
| button.text | `ui/parts.go#btn` | `ui.ButtonBase` | default, pressed, disabled, focus | TestContractGeometry |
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
| field.input | `ui/comp_surface.go#fieldInput` | widget | default, focused, error | TestContractGeometry, TestComponentBoundary |
| row.form | `ui/comp_surface.go#formRow` | widget | default | TestContractGeometry, TestComponentBoundary |
| row.side | `ui/comp_surface.go#sideRow` | widget | default, hover, selected | TestContractGeometry, TestComponentBoundary |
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
| workspacea | Workspace-A.dc.html | button.icon, button.primary, chip.status, row.list, seg.view, table.head, table.row | default, connecting, ready, listening | 28 | 17 项（见 contract） |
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

- 逐块 screen 板补 `elements[]`：`id / kind / source / sample / state.when`，画布节点标 `data-el / data-kind / data-bind`。
- `components[]` 每条补 `api {in[], out[]}` 与 `geom {}`（当前部分组件只有 `height/padX/radius`）。
- 迁移完成后由 designer + product-manager 复核本表与 `documents` 决策记录。
