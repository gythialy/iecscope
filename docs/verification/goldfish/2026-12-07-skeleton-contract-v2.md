---
target: docs/design/skeleton.md + docs/design/contract.json
mode: comprehension
agent: fresh (no conversation context)
date: 2026-12-07 17:18 (UTC+8)
---

## 复述

（agent 原话，未改写）

### 1. 窗口分成几个区，每个区多高多宽？

按 `skeleton.md` §1「骨架图」的图例，一共 **5 个区**（4 个定值区 + 1 个弹性区）：

| 区 | 尺寸 | 原文 |
| --- | --- | --- |
| A 顶栏 | 全宽 × 高 44 | "A 顶栏全宽 44"（§1 图例） |
| B 工具栏 | 全宽 × 高 40 | "B 工具栏全宽 40"（§1 图例） |
| C 侧栏 | 宽 240，通栏高 | "C 侧栏通栏高 240（在 B 与 D 之间，不占 A/D 横向）"（§1 图例） |
| 工作区 | 弹性 | "工作区弹性"（§1 图例） |
| D 状态栏 | 全宽 × 高 28 | "D 状态栏全宽 28"（§1 图例） |

### 2. 一级视图有几个

**5 个**，顺序：概览 `overview` → 报文 `telegram` → 对象 `object` → 命令 `command`（默认）→ 文件 `file`
（§3 视图清单 + "**视图数量 = 5，没有「更多」**"）

### 3. 入口归属

- **A 顶栏**：`app.brand`、`app.breadcrumb`、`app.theme`、`app.help`、`app.settings`
- **B 工具栏**：`view.switch`、`action.interrogate`、`action.clockSync`、`action.record`、`action.disconnect`
- **C 侧栏**：`list.root`、`list.new`、`list.instance`、`list.connection`
- **工作区**：无独立入口 id
- **D 状态栏**：无（只读）

### 4. 断点与最小窗口

- "宽 < 1080 或 高 < 720 → 把 `file` 收进「更多」"
- "宽 < 1280 → 对象页右侧详情条收起"
- "高 < 640 → 状态栏折成单行"
- 最小窗口：§1 与 §4 都写 **1080×720**

### 5. 不确定 / 对不上

共有 9 处。摘要：

| # | 骨架说 | 契约说 |
|---|---|---|
| 1 | 最小 1080×720，「与契约 `window.min` 相同」 | `window.min = [1100, 700]` |
| 2 | 顶栏 44 | `geometry.topbarHeight = 48` |
| 3 | 工具栏 40 | 无对应字段（只有 `stripHeight: 44` / `filterHeight: 42`） |
| 4 | 顶栏全宽，品牌在顶栏 | `titleBarNote` 写「侧栏整窗高…品牌在侧带内，顶栏从 x=256 开始」 |
| 5 | 侧栏 240 | 无 `sidebarWidth`；有 `railWidth: 72`，骨架无 rail |
| 6 | 断点「宽 < 1080」 | 两边 min（1080 / 1100）都 ≥ 1080，条件不可达 |
| 7 | §1 画了常驻报文区（命令视图） | §3 表 `command` 常驻区写「无」（**骨架内部矛盾**） |
| 8 | 「没有更多」 | §4 窄窗「收进更多」，但归属表里没有 `more` 入口 |
| 9 | 视图 id `object` | S14.10 断言 `expect: "objects"` |

其他零散：`stateMatrix.screen` 用 `points`/`commands`/`settings` 等名字，与 5 视图 id 不是 1:1；
`flows.why` 写「照抄 46 步」但实际 63 步；`geometry.rowHeight: 30` vs 骨架表格行 24；
`settingsLabelWidth: 210` vs 骨架标签列 200；「新建实例」归属不明（侧栏 `list.new` vs 空态主按钮）；
设置是独立窗口还是顶栏面板两份文件没对齐。

## 差异判定

| # | 判定 | 性质 |
|---|---|---|
| 1 | **真矛盾** | 骨架自称与契约相同，实际不等 |
| 2 | **真矛盾** | 44 vs 48 |
| 3 | **真矛盾** | 契约缺字段 |
| 4 | **真矛盾** | 结构描述互斥（全宽顶栏 vs 侧栏整窗高） |
| 5 | **真矛盾** | 契约缺 `sidebarWidth` |
| 6 | **真矛盾** | 断点不可达 |
| 7 | **真矛盾（骨架内部）** | §1 图与 §3 表冲突 |
| 8 | 半真 | 「更多」作为溢出容器合理，但没定义归属 |
| 9 | **真矛盾** | 单复数不一致 |

## 结论

**9 处矛盾**，其中 7 处是真矛盾。按 skill 的规矩，矛盾处必须先回上一步修，再进 `06`。

这些矛盾的共同根因：**契约是 12-02 写的，骨架是 12-07 才补的**，两者没有互相对齐过。
骨架按 12-07 定稿写（5 视图 / 240 侧栏 / 44 顶栏），契约还是旧结构（6 视图 / rail 72 / 48 顶栏 / 1100×700）。

修复方向（需用户批准，因为要改 `contract.json`）：

1. 契约 `window.min` → `[1080, 720]`，与骨架对齐
2. 契约 `geometry.topbarHeight` 48 → 44，`stripHeight`/`filterHeight` 按 40 重定
3. 契约补 `sidebarWidth: 240`，删 `railWidth`（rail 已不存在）
4. 契约 `window.titleBarNote` 重写：顶栏全宽，侧栏不占顶栏
5. 骨架 §3 `command` 常驻区改为「报文（右栏 380）」，与 §1 图一致
6. 骨架 §3 视图 id 统一 `object`（或契约 S14.10 改 `object`）
7. 骨架 §4 断点改为「宽 < 1180」等可达值，或把 min 降到 1080 以下
8. `flows.why` 的「46 步」改为现算值
