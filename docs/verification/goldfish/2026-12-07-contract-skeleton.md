---
target: docs/design/contract.json + artifacts/iecscope-mvp-桌面界面/project/canvas.json
mode: comprehension
agent: fresh (no conversation context)
date: 2026-12-07
---

# Goldfish 复述测试 · 2026-12-07

第一次跑 `goldfish-review` 的复述模式。派了一个无对话上下文的 agent，只给它两个文件路径，
让它回答 5 个问题。**原文照抄，未改写。**

## 复述（agent 原话）

### 1. 主窗口分成几个区、各区尺寸与 id

**文件里没有。** contract.json 里没有 `chrome` 字段，也没有任何"区"的 id。

能给到的只有分散的数字，且都没说明对应哪个区：topbarHeight 48、stripHeight 44、filterHeight 42、statusHeight 28、tabHeight 30、rowHeight 30、headerHeight 28；railWidth 72、inspectorWide 388、asideMinWidth 1280、settingsCardWidth 900、settingsLabelWidth 210、cardRadius 12/fieldRadius 8。

画布只有整窗尺寸（主窗口 1440×900，设置窗 840×548…840×742）。带数字的内部尺寸只在标注文字里：命令列 340px、实例设置抽屉 420、侧栏复位 240。

### 2. 一级视图有几个、叫什么

**"几个"文件里没有**（没有 `views` 字段）。

间接证据三处：S14.10 只出现过 `objects`；画布 style-a 页说明写"六个视图 + 抽屉 + 菜单"；该页 screen 板只有五块（概览/命令/对象/报文/文件）+ 抽屉。所以"六个"要么把抽屉算进去，要么第六个没被点名。

### 3. 入口归属

（略，27 行表格。多数标"属于哪个区文件里没有"。

关键缺口：**"打开设置"和"主题切换"在 flows 里完全没有对应步骤**。）

### 4. 视图收起条件

**整块视图被收起：文件里没有。** 只有局部：`Toolbar.Overflow` 在 <1080 时可见、`SidebarRow.Meta` 悬停让位、报文详情条仅在选中时占高。

### 5. 不确定 / 前后对不上（9 条）

1. **前提缺失**：contract.json 没有 `chrome`、没有 `views`。第 1、2 问在这份文件里根本不存在——确定，因为列了顶层全部 25 个键。
2. **1080 与 1100 冲突**：S14.14 要求"拉窄到 1080 以下"，但 `window.min` 宽是 1100，到不了 1080；`geometry.asideMinWidth` 又是 1280。三个数，一个动作。
3. **flows 自称与内容不符**：`why.flows` 写"照抄 S1–S12 与 46 步"，实际 S1–S14 共 **14 条 63 步**。
4. **流程与画布不对齐**：画布有 `Flow-S13.dc.html` 但没有 S14 板；artboards 里既无 `flow-s13` 也无 `flow-s14`（S14 那 17 步全指 `workspacea`）。反向：画布的 `Style-A`、`Dynamics-Spec`、`SendStates` 在 artboards 里没有条目。
5. **US11 没有归属板**：S10 的 story 是 US11，但没有任何 artboard 的 `us[]` 含 US11。
6. **`states` 与 `stateMatrix.state` 是两套名**：`states` 是 none/draft/editing/idle…，stateMatrix 用 default/error/empty/at-ceiling…，无映射说明；flows 的 from/to 用第一套。
7. **报文 / 文件 / 概览三个视图既不在 stateMatrix 里，也没被任何 flow step 引用**。
8. **实例上限到底还有没有**：stateMatrix 有 `instances/at-ceiling`、noDesign 里 F12.3 写"retired 2026-12-07"、flows S9 叫 "no instance ceiling"、画布 `Flow-S9` 标题是"实例上限"。四处口径不一。
9. **画布页码断号**：pages 是 ①②③⑥⑥⑦（specs 与 windows 都编 ⑥），notes 里还留着"④ 屏 Light / ⑤ 屏 Dark"，page 指向已删除的 `screens-light`/`screens-dark`。`Style-A` 的 page 写 `style-pick`，而该页只剩它一块板——"四选一"只剩一个。

### 唯一确认自洽的

79 条 features 逐条对照 artboards 的 `features` 与 `noDesign`，**既没漏也没多余**；11 条 stories 全部被至少一条 flow 覆盖。

## 差异判定

| # | 原文说 | 复述说 | 判定 |
| - | ------ | ------ | ---- |
| 1 | 有 chrome[]（schema 3 要求） | 没有这个字段 | **口径未落地**：契约仍是 schema 2 |
| 2 | 最小窗口 1080（07:12 定稿） | `window.min` 1100，`asideMinWidth` 1280 | **真矛盾**：三个数一个动作 |
| 3 | flows 是 S1–S12 / 46 步 | 实际 S1–S14 / 63 步 | **真过期**：`why` 字段在撒谎 |
| 4 | 每块板都被 step 引用 | S14 无板；3 块画布板无 artboard 条目 | **真缺口** |
| 5 | 每条 US 有板 | US11 无板 | **真缺口** |
| 6 | 两套状态名 | 无映射 | **真缺陷**：flows 的 from/to 校验用的是 `states`，但状态矩阵用另一套 |
| 7 | 概览/报文/文件是视图 | 不在 stateMatrix、无 flow 引用 | **真缺口**：13:12 定稿新增的「概览」视图，契约里不存在 |
| 8 | 实例上限已退役 | 四处口径不一 | **真矛盾** |
| 9 | 画布分页 | ⑥ 重复，④⑤ 指向已删页 | **真脏** |

## 结论

**9 处矛盾，其中 4 处（#2 #3 #6 #9）是这几天反复看过都没发现的。**

最值得记的一条：**「概览」视图是你 12-07 13:12 逐条确认后新增的第 6 个视图，
而契约里它根本不存在**（没有 views 字段、没有 overview 板、没有 flow 引用）。
这正是 `skeleton.md` 那条规矩要解决的病，而病还在。

必须先回 `02` 出 `skeleton.md`，再回 `03` 升 schema 3，才能消掉 #1 #6 #7。
#2 #3 #8 #9 是纯文档错误，可以直接修。
