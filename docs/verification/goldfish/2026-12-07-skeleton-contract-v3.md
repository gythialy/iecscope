---
target: docs/design/skeleton.md + docs/design/contract.json
mode: comprehension (round 2 — after the batch-1 fix)
agent: fresh (no conversation context)
date: 2026-12-07 17:58 (UTC+8)
---

## 复述

### 1. 区（5 个，数值两边一致）

| 区 | id | 高 | 宽 | 出处 |
|---|---|---|---|---|
| A 顶栏 | `topbar` | **44** | 通栏 | 骨架 §1 ／ `geometry.topbarHeight=44` |
| B 工具栏 | `toolbar` | **40** | 通栏 | 骨架 §1 ／ `geometry.stripHeight=40` |
| C 侧栏 | `sidebar` | B–D 之间弹性 | **240** | 骨架 §1 ／ `geometry.sidebarWidth=240` |
| 工作区 | `workspace` | 弹性 | 弹性 | `size:0, elastic:true` |
| D 状态栏 | `statusbar` | **28** | 通栏 | 骨架 §1 ／ `geometry.statusHeight=28` |

### 2. 视图（5 个，id 逐字一致）

`overviews` → `telegrams` → `objects` → `commands`(默认) → `files`

### 3. 入口归属

- A 顶栏：`app.brand` / `app.breadcrumb` / `app.theme` / `app.help` / `app.settings`
- B 工具栏：`view.switch` + 5 个 `view.*` + `action.interrogate` / `clockSync` / `record` / `disconnect` + `toolbar.overflow`
- C 侧栏：`list.root` / `list.new` / `list.instance` / `list.connection`
- 工作区：`pane.resident`
- D 状态栏：无

### 4. 断点与最小窗口

宽<1180（文件视图隐藏修改时间列、4 个操作收进溢出）、宽<1280（对象详情条收起）、高<780（状态栏省略）。
最小窗口 1080×720，两边一致。

## 对得上的（逐项核过）

顶栏 44 / 工具栏 40 / 侧栏 240 / 状态栏 28 —— 四个尺寸完全一致；
最小窗口 1080×720 一致；五个视图 id 拼写与顺序逐字一致；
断点 1180 / 1280 / 780 与「为什么」文案一致；
组件 9 项 height/padX/radius/screens/cls 全对；`settingsLabelWidth:200` = 骨架「标签列固定 200」。

## 差异

| # | 处 | 骨架 | 契约 | 判定 |
|---|---|---|---|---|
| 1 | `toolbar.overflow` 登记 | §3 说「不进 §2 的拥有入口清单」 | `owns` 里列了 `toolbar.overflow` | **真矛盾** |
| 2 | 文件视图窄窗行为 | §3 表「宽<1080 收进更多」，同节又说「没有更多这个视图」 | `views` 只有 5 项 | **骨架内部矛盾** |
| 3 | 溢出阈值 | 1180 | `breakpoints` 1180，但 `flows.S14.14` 写「1080 以下」 | **契约内部矛盾** |
| 4 | 工具栏 shared | 「左半共享 / 右半按视图」 | `shared: true` 无 nuance | 表述粒度不同 |
| 5 | 视图入口数 | `view.switch`（5 个） | `view.switch` + 5 个 `view.*` 并列 11 项 | 表述粒度不同 |
| 6 | 常驻报文区宽 | 380 | `inspectorWide: 388` | **需确认是否同一物** |
| 7 | 「可折叠」触发 | §3 说可折叠 | 断点表与 breakpoints 都没有 | 缺定义 |
| 8 | 断点登记位置 | §3 正文写 1 条，§4 表 3 条 | 4 条 | 位置不同，内容不冲突 |
| 9 | 侧栏可拖拽 | 240 当固定，无手柄/上下限 | `S14.12/13` 有拖拽与双击复位 | **骨架缺这一节** |
| 10 | `filterHeight:42` | 无对应区 | 有 | 缺归属 |
| 11 | 行高分工 | §5 只有表格行 24 | 30/28/24 三个 | 缺说明 |
| 12 | 多值组件 | `.stt/.pill/.chip` = 18/20/18；`.icon/.act/.more` = 28/26/26 | 各压成单值 18 / 28 | 契约表达不了 |
| 13 | 「通栏高 240」措辞 | 字面读像高度 | `sidebarWidth:240` 是宽度 | 措辞歧义 |
| 14 | 工作区 owns | 「当前视图内容、`pane.resident`」 | 只有 `pane.resident` | 表述粒度不同 |

## 结论

**核心结构已一致**（区数、四组尺寸、视图数与 id、最小窗口、断点阈值）。

剩 4 处真矛盾要修：①②③ 与 ⑥。其中 ③ 是契约自己前后不一致（`breakpoints` 1180 vs `flows.S14.14` 的 1080）。

骨架缺一节：**侧栏可拖拽**（S14.12/S14.13 有 2 步流程，骨架 §2 却把 240 当固定值）。

其余 9 项是表达粒度问题，不再是矛盾——留作后续细化，不阻塞收口。
