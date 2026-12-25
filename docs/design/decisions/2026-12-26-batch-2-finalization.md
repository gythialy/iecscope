# 2026-12-26 · 第二批 03/04 定稿（2-4 · 3-1/5-4 · 6-1/6-2 · 4-6 · 回放归属 · Evaluator 高阻塞）

- 角色：`designer`（只改 `docs/design/` 与画布 `artifacts/iecscope-mvp-桌面界面/project/`；**不改 `ui/*.go`，不 commit**）。
- 输入：`docs/product/decisions/2026-12-26-designer-confirmations-acceptance.md §5`（下一轮顺序）、
  `docs/verification/real-app-diff-2026-12-25-round2.md §2`（Evaluator 严格验收 fail 的清单）。
- 真源：`docs/design/contract.json`（schema 3）。本文件只记结论与理由；执行清单在
  `docs/design/implementation-map.md` 末节「2026-12-26 第二批 · 03/04 定稿」。

## 一、七条定稿结论

| # | 项 | 结论（一句话） | 落在哪儿 |
| --- | --- | --- | --- |
| 1 | **2-4** 概览键值卡行高 | 一行 **40**、标签列 **150**、行底 **1px `p.Hairline`**（不是 sunken 填底），三者一起是 2-4 的验收点；`go` 字段名定为 `kvRowHeight` / `kvLabelWidth`，**本轮不写 go**（`ui/type.go` 还没有这两个常量，写 go 会让 emit 出的 `ui/contract_gen_test.go` 引用不存在的符号）—— Developer 加完常量再补 `go` 并 emit | `contract.json#geometry.kvRowHeight/.kvLabelWidth`（note 改成「本轮用」+ 定名） |
| 2 | **3-1 / 5-4** COT 七段快选 | **给它一条 step**：`S19.7`（F2.6，action「点 COT 快选「7」（确认）」，可观测量取效果 = `Filter.HitCount` text expect 3，test `TestCotQuickPickFiltersTheLedger`，board `telegramsa`）；不新造 observable id —— 快选与高级过滤共用同一个 `filter.COT`，读同一条命中数。画板 `Telegrams-A` 的筛选条（CA / IOA 输入框 + COT 七段 + 高级过滤 + 命中·账本 + 暂停·清空）与 S19.1–S19.5 + S19.7 一一对上，**S19 原有 6 步一行不改** | `contract.json#flows.S19.steps[6]` |
| 3 | **6-1 / 6-2** 文件屏骨架 | 目标形态 = 中栏一张 `cardRadius 12` + 1px `p.Hairline` 描边的卡片（`overviewCard` / `surfaceCard` 同一写法）装「卡头（`全部方向` chip + 导出 / 清空）+ 传输表单行（IOA / 目录 / 文件 → 列目录 / 下载 / 上传）+ 目录表 + 底条」；右栏三卡 = **传输参数 / 当前失败 / 回放**；按钮归位：`下载`/`上传` 随表单行、`重试该段` 回「当前失败」卡（它是那一行的动作，不是整屏的动词）、`全部方向` 回 chip（筛选） | 画板已改（`Files-A.dc.html`，含 `fside` 右栏三卡）；实现改造写在 `implementation-map.md` 末节 D |
| 4 | **4-6** 夹具选中帧 | 判定不变（不是缺陷，缺的是夹具）：operator 补 `objects` **选中一行**的一帧（右栏检查器五项读数：值 / 来源 / 品质 / COT / 更新 + 强制·取消强制）与**未选中**的一帧（右栏只有导出卡：保存为点表 / 导出 CSV）；两分支都在 `ui/panels.go`，不另出板（`stateMatrix` 的 `objectsa/no-selection` 已记） | `implementation-map.md` 末节 E（operator） |
| 5 | **回放归属** | S18.2 的 board 从 `telegramsa` 改成 **`filesa`** —— 回放控件（`ObsReplayFrameCount`）只在 `ui/files.go#filesPanel` 的「回放」卡里渲染，账本筛选条只剩 CA / IOA / COT / 高级过滤 / 命中·账本 / 暂停·清空；S18.1（录制状态，在工作区工具条上，五屏共用）留 `telegramsa`，S18.3（回放中命令被拒）留 `workspacea`。**回放不回到报文屏**（要回就单独开变更单） | `contract.json#flows.S18.2.board` + `note` |
| 6 | **7-10** 设置窗高三个值 | 真源 = **契约 `settingsWindowH = 700`（内容区高）**；画板框 `622 → 700`（已改）；真机 732 − 700 = **32，正好是 macOS 标题栏**，判定为口径差不是缺陷（Developer 只复核内容区 = 700、超出在窗内滚动）。规矩 29「同一尺度只存一处」：700 只在契约 `geometry` 出现，画板引用它 | 画板 `Settings-A.dc.html:40`（加注释写明三个值的处置）；实现零改动 |
| 7 | **7-6 / 7-5 / 1-15** 三条 Evaluator 高阻塞 | **7-6**：恢复描述行 —— `ui/settings_window.go:397` 传空串丢了「1–64，默认 16。…」，画板 `.why` 有这句，改回 `i18n.SettingsMasterCeilingWhy`。**7-5**：**改实现** —— `.navitem` 是 14（画板 `--fs`、契约 `typography.name/body` 都是 14），实现读 `typeData` 12 是取错角色，改 `typeBody`。**1-15**：**改画板（21 块板）** —— 侧栏实例行统一一个文件夹 glyph（角色写在 meta 行「104 从站 / 104 主站」），`ui/sidebar.go:314-316` 那个「从站=文件夹、主站=机架」的分支删掉（画布从没画过机架给主站，只有 RTU-3 一个例外，本身就是笔误） | 画板 21 块板（`fold-ico`）；`implementation-map.md` 末节 F / G |

## 二、为什么三条「改实现 / 改画板」这样分

- **7-5 改实现**：画板 13 块板全是 14，契约 `typography` 的 name/body 也是 14，`--fs` 就是 14。实现读 `typeData`（12，注释写的是「telegram cells」）是角色取错，不是设计分歧。
- **1-15 改画板**：`iconClient`（机架）在 21 块板里只出现过 1 次，且画在 RTU-3（从站）身上 —— 说明「按角色换 glyph」从来不是画布的设计，是实现自己加的。画布是视觉唯一真源（`AGENTS.md`：没画在画布上的屏不实现），所以删分支、统一文件夹，角色信息交给 meta 行。
- **7-10 不改实现**：732 = 700 + macOS 标题栏 32，两个数说的是两件事；真要统一的是画板的 622（旧值），已改。

## 三、门

```sh
node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify
```

改动后实测：**all checks passed**（`canvas hash matches`，31 flows / **168** step(s)，stateMatrix 50，
`docs/design/tokens.css` 与 `ui/contract_gen_test.go` 均 in sync）。

画布 hash 复算口径（与 `hashCanvas` 一致）：`.css/.html/.js/.json` 按相对路径排序，依次
`update(相对路径)\0内容\0`，`sha256:` 前缀，跳过 `.artifact*` / `_agent/` / `history/` / `.sharing.json` /
`*.log` / `.DS_Store`；本轮 64 个文件 → `sha256:5bb0db2d885fbdaabbb31b8f93689c75e3cc9f3cee80aadd7b160f2b9dcc17bf`。

## 四、本轮没做的（留给下一批，不装懂)

- 画布 CSS 字号欠账（`ui.css table` 10.5 / `thead th` 9.5 → 12 / 11）仍在 `token-mapping §3` 末尾；
- 2-4 / 6-1 / 6-2 的**实现**、S19.7 的测试、7-5 / 7-6 / 7-4 / 7-3 的代码都归 Developer（05），本文件不动 `ui/`；
- 夹具（4-6 选中帧 / 6-6 失败传输 / 6-8 八条记录）归 operator 排期。
