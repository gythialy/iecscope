# 交付台账 · iecscope

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。台账不存在 = 流程失败；红着不许填 `done`。
>
> **2026-12-16 按新流程重整**：evidence 一格 ≤300 字符，逐字记录在 `docs/verification/<stage>-evidence.md`；
> `done` 行带快照提交号 `@<sha>`；用户批准点为 01 范围基线与 05+06 交付验收，02–04 由 `product-manager`
> 放行（见 `FLOW.md`「谁停」）。

**2026-12-10 重置**：按产品定位重新审规格，并清除 MVP / P1 / P2 分层；01 已按新口径重做，
02–08 重新走。旧台账与 2026-12-09 的遗留记录已移出仓库，备份在 `/tmp/iecscope-history-20261210/`；
本文件是唯一的交付台账（`feature-breakdown.md` §0 不再留第二份）。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 17 US · 29 场景 / 139 步，C1–C8 全部拆完（2026-12-25 补记 S14.18–S14.32） | 见 docs/verification/01-evidence.md @1b0f086 | 2026-12-10 |
| 02 | done | docs/design/skeleton.md | 4 区 · 5 视图 · 4 断点 · 设置 4 页 | 见 docs/verification/02-evidence.md @1b0f086 | 2026-12-10 |
| 03 | in-review | docs/design/contract.json | 31 flows / 167 步（01 的 139 + 派生 28：S14.33–40 · S31 · S32），74/74 覆盖，50 stateMatrix，按钮三档 30/26/22（段选 28 另算）+ typography 八档 | —（2026-12-25 复刻轮退回，待重跑；上一轮逐字记录在 docs/verification/03-evidence.md） | 2026-12-10 |
| 04 | in-review | 画布（Open Artifact） | 58 块板（29 流程板 + 29 屏板）；Workspace-A 补 `list.assets` + canvas hash 更新；另提前落地 3-1（Telegrams-A 筛选条）/ 6-1·6-2·6-7（Files-A）画板，不计入本轮放行判据 | —（2026-12-25 复刻轮退回，待重跑；上一轮在 docs/verification/04-evidence.md） | 2026-12-10 |
| 05 | in-review | 代码 + 测试 | 167 步全有测试（上轮 139 + 派生 28）；本轮改按钮三档 + typography 对账 + 2-1 + 3-2；2-4 概览行高与 6-1/6-2 文件屏排下一批；结构 26/26 | —（2026-12-25 复刻轮退回，待重跑；上一轮在 docs/verification/05-evidence.md） | 2026-12-11 |
| 06 | in-review | 本行 + gates 输出 | US 17/17 · 功能 74/74 · 167/167 步 · shape 28/167（上一轮数字，本轮实现变后即过期，待重出） | —（2026-12-25 复刻轮退回，待重跑；上一轮在 docs/verification/06-evidence.md） | 2026-12-11 |
| 07 | in-review | OA verify 页（本地对照图） | 整机对比验收（2026-12-25）：**不通过**，高阻塞 6+1 → 第 2 层 Tester 帧 / 第 3 层单测本轮不进入（FLOW 规矩 24 新顺序） | `整机对比验收` → **不通过**（高阻塞 6+1，docs/verification/real-app-diff-2026-12-25.md）；按 FLOW 规矩 24 新顺序第 1 层未过，第 2/3 层不进入 → docs/verification/07-evidence.md | 2026-12-25 |
| 08 | in-review | docs/design/stage-08.md | 待重跑：收口结论随本轮重走重出 | — | 2026-12-11 |

**2026-12-25 退回（侧栏缺口补齐 + 上轮 S14.18–S14.22 补记）**：上一轮把 S14.18–S14.22
（键盘走位 / 折叠 / 折叠持久化 / 侧栏空态 / ScrollIntoView）落进了 `ui/*.go`、
`internal/config/layout.go` 与 `contract.json`，台账没按 FLOW 规矩 12 退回，违反规矩 12。
本轮改契约 + 改画布 + 改实现，故从 `03` 起退：`03 / 04 / 05 / 06 / 07 / 08` 全部改回
`in-review`，`approved` 保留上一轮日期，`evidence` 清空等重跑；`01 / 02` 不动（US 与 F-ID
没变，`skeleton.md` §41 / §5.4 已有 `list.assets` 入口）。范围、依据与搁置项见
`docs/product/decisions/2026-12-25-sidebar-gap-closure.md`（本轮收 A 行内改名 / B 右键菜单键盘
/ C 折叠阈值 3 / D `list.assets` 入口 / E 侧栏空态 stateMatrix；F 选中滑动高亮搁置交
designer，G 多选批量等属需求变更交用户，H 悬停淡入维持否决）。PM 本轮未跑 gate、未填
`approved` 与 `done`；同批多行 `in-review` 期间 G7 的顺序检查会报 `stages run in order`，
那是退回中的已知灯，按 03 → 04 → 05+06 → 07 → 08 回填后自然转绿。**另**：`feature-breakdown.md` 的 S14 表已补记 S14.18–S14.32（15 步），01 行步数已改 139（2026-12-25）。

**2026-12-25 退回（主体框架 / 侧栏 / 设置窗口 复刻 Alma + 按钮尺寸统一）**：用户 12:17 要求
把主体框架、侧边栏、设置窗口的交互与实现复刻 Alma、把所有交互标注清楚、并统一按钮尺寸与样式；
整机对比（`docs/verification/real-app-diff-2026-12-25.md`）判**不通过**（高阻塞 6+1）是这一轮的
入口。PM 判定：**四类都在已批范围内（`F9.1` / `F9.2` / `F9.6` / `F9.9` / `F12.1` / `F9.3` /
`F13.3`），不是范围变更**；但「复刻」只复刻交互与实现手法，**不复刻 Alma 的数值**
（`sidebarW 256` / `topBarH 47` / `iconBtn 26` 一律不搬，沿用已批 240 / 44 / 档位表），
**也不进口 Alma 的功能**（多选批量 / 搜索过滤 / 分组 / 置顶 / 拖拽排序 / 折叠 rail / 更多菜单
仍是需求变更，材料见 `docs/product/decisions/2026-12-25-sidebar-gap-closure.md` §4 G）。
本轮改契约（按钮档位表、typography 定值、三块 stateMatrix 与 step 补齐）+ 改画布（三块标注板、
`list.assets` 补另四块板、`Instances-A` 状态栏修正）+ 改实现，故从 `03` 起退：`03 / 04 / 05 / 06`
保持 `in-review`、`evidence` 清空等重跑，`approved` 保留上一轮日期；**`07` 不动**（上一轮
「不通过」的结论仍在，本轮重跑后预期仍不通过——`2-4` / `3-1` / `6-1` / `4-6` 非四类项未收进本轮）；
`01 / 02` 不动（US 与 F-ID 没变；`skeleton.md` §5 组件清单只做「高度列改引用契约条目名」的
02 文档更正，不重开 02 行）。范围边界、逐条依据、交付物与验收判据见
`docs/product/decisions/2026-12-25-frame-sidebar-settings-alma-parity.md`；「把所有交互标注清楚」
的交付物是 `docs/design/interaction-annotations.md`（A/B/C/D 四节七列，含 Alma 对照列「复刻 /
等价改写 / 不进口」）。PM 本轮未跑 gate、未填 `approved` 与 `done`、未 commit。

**2026-12-26 验收（Designer 本轮的确认与修改）**：PM 只读复核，**结论 = 通过（有条件）**，全本在
`docs/product/decisions/2026-12-26-designer-confirmations-acceptance.md`。在已批范围内：typography 八档
（6 档与画布实测对上；`label 11` / `data 12` 是收口值，画布 `table 10.5` / `thead th 9.5` 的欠账已记账，
本轮不许改画布 CSS 补）、2-1 工具条底色改实现、按钮三档 30/26/22 + 段选 28 另算、S14.40 与 S32.6/8/9
的口径、`stateMatrix` +3 条、3-2 bug、4-6 非缺陷、7-1/7-2/2-7 已实现（PM 核过代码）。**2 条出范围**：
2-4 概览键值卡行高、6-1/6-2 文件屏卡片壳 —— 判定留下、**执行排下一批**（上轮 §10 第 1 / 第 3 条），
Developer 清单第 4 / 第 6 条本轮不做；3-1 / 6-7 / 4-6 的画板改动照收为「提前落地」，**不计入本轮
03/04 放行判据**。**6 条问题**：P1 高（`button.text` 26 仍指向产 30 的 `ui/parts.go#btn`，`linkBtnHeight`
零调用，缺 contract↔impl 断言）· P2 高（画布新增 `seg.cot` / `button.secondary` 两个 data-component
契约里没有条目）· P3 中（Developer 清单缺 helper 收敛 / style-leak 扫描 / 门 / 7-3·7-4·7-6；
`ui/comp_row.go:146-151` 导航选中态仍有底块）· P4 中（标注清单里「不进口」一节没写）· P5 中（清单
`2-16` / `3-10` / `3-11` 三行与契约脱节 + 两处过期 note）· P6 低（02 文档更正只做一半、02 正文多一节）。
**交付物文件名以 `docs/design/alma-parity-interactions.md` 为准**（上轮写的 `interaction-annotations.md`
是预留名，PM 追认改名）。契约现为 31 flows / 167 步（01 的 139 + 派生 28：S14.33–40 · S31 · S32），
01 的 17 US / 74 F-ID / 139 步一行不动。PM 未跑 gate、未填 `approved` 与 `done`、未 commit。
