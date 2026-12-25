# 2026-12-26 · Designer 本轮确认与修改的验收（主体框架 / 侧栏 / 设置窗 复刻 Alma + 按钮统一）

> 验收人：`product-manager`（只读复核 + 只写 `docs/product/`；**不改代码 / 契约 / 画布，不 commit，
> 不填 `approved` / `done`**）。
> 上轮决策：`docs/product/decisions/2026-12-25-frame-sidebar-settings-alma-parity.md`（下称「上轮」）。
> 被验对象：`docs/design/contract.json`、`docs/design/token-mapping.md` §1/§3/§8、
> `docs/design/skeleton.md` §5、`docs/design/implementation-map.md` 末节（2026-12-26）、
> `docs/design/alma-parity-interactions.md`（含 §0.1）、画布 `Telegrams-A` / `Files-A` / `ui.css`。

## 0. 结论

**通过（有条件）**。A–D 四块的确认、typography 八档、S14.40 与 S32.6/8/9 的口径、按钮三档 + 段选另算、
`stateMatrix` +3 条、画布 hash 更新，**都在上轮已批范围内**（US / F-ID 一条没动，没进口 Alma 的功能，
没搬 Alma 的数值 256 / 47 / 26）。可以进 05 由 Developer 动手。

条件：**6 条问题（2 高 2 中 2 低）**，其中 **P1 / P2 必须在 Developer 动代码之前收口**，
P4 / P5 是「把所有交互标注清楚」这条交付物的判据未过（上轮 §6.2 判据 3）。另 **2 条出范围**
（2-4 改实现、6-1/6-2 改实现）判定留下、执行排下一批。

## 1. 逐条核对（在不在已批范围内）

| # | Designer 的判定 | PM 裁定 | 依据 / 我核过什么 |
| --- | --- | --- | --- |
| 1 | typography 八档（pageTitle 17 · title 15 · name 14 · body 14 · data 12 · caption 12.5 · hint 11 · label 11），底线 11 | **通过，附注** | 6 档与画布实测直接对上（`ui.css .pane-h 17`、`.side-item .name 14/600`、`--fs 14`、`--fs-sm 12.5`、`.kvrow 11`、`.cmd-h h2 15/700`）。**`label 11` 与 `data 12` 是收口值，不是画布现值**：画布 `table 10.5` / `thead th 9.5` / `.side-item .meta 10.5` / `.grp-h 10.5`。取 11 的理由（`F9.9` + V2 对比度按 11 算）成立，且 `token-mapping §3` 已把画布侧的欠账写明 → 收；**但不许在本轮偷偷改画布 CSS 补**，07 第 1 层在侧栏 meta / 表头字号上仍会漂，归下一轮画布整理 |
| 2 | 2-1 工具条底色 → **改实现**（`stripBand` `Sunken` → `Panel`） | **通过** | 落在上轮 §3.1「工具条」四类里；画布 `ui.css .toolbar` 是 `surface`、`.status` 才是 `surface-2`，分段轨道同色消失的连带成立 |
| 3 | 按钮档位（T1 30 / T2 26 / T3 22 + 段选 28 另算，≤4 档；一个档一处定义、带 `impl` / `tests` / `states`） | **通过，但契约自己那条矛盾没解掉（P1）** | 上轮 §3.4 的 5 条要求逐条对过；问题在 `button.text`，见 P1 |
| 4 | S14.40 改契约（复制不进向导；可观测量取效果 = 侧栏多出 `RTU-1 2` 一行；board → `sidebarmenusa`） | **通过** | `S14.33–40` 是本轮新增的派生步（01 只写到 S14.32），改契约不改 01；`F12.4` / `F12.5` 支持「复制是把同一形状再要一份」，测试名不改是对的 |
| 5 | S32.6 按可访问名读；S32.8 / S32.9 可观测量改 `Settings.Window` visible false | **通过** | 理由站得住（`AccessInfo` 无 pressed 字段；Footer 两钮的 Label 就是 Name，Tab 序测试本来就按名匹配）；契约里带 note 记了口径 |
| 6 | `stateMatrix` +3 条（`telegramsa/empty-ledger`、`objectsa/no-selection`、`filesa/transfer-failed`），都不出图 | **通过** | 沿用既有 `board: null` + `why` 写法（原来已有 11 行同样写法），不是新规矩 |
| 7 | 3-2 空账本表头落底 → **改实现（bug）** | **通过** | 上轮 §3.6 的例外条款；`filterbar.go` 的 0 行分支，排最高优先没错 |
| 8 | 4-6 对象右栏「非缺陷」（两分支都在，缺的是夹具选中帧），用 `stateMatrix` 记、不另出板 | **通过** | 判定成立；不另出板改用矩阵行，正是上轮 §3.6 要的「先定性」 |
| 9 | 7-1 / 7-2 / 2-7「已实现，只需重拍」 | **通过（我核过代码）** | `ui/settings_window.go:313,332` `settingsPageHead`；`:416,454` `SettingsAutoReconnect` / `SettingsReplayInit` 两行都在；`ui/view.go:2355` `statusStamp` 印 `UTC hh:mm:ss`（`i18n.StatusUTC` + `15:04:05`） |
| 10 | 6+1 归属表（七条判定） | **通过（执行时点见 §2）** | 七条判定本身都对；两条执行我退回下一批 |

## 2. 两条出范围的（判定留下，执行排下一批）

上轮 §3.6 把 2-4 / 3-1 / 6-1–6-9 / 4-1–4-6 判「不收，下一批」，§10 的排队第 1–4 条就是它们。本轮 Designer
把四条全做了。处置：**不追责（都是 01 已批规格的落地差，没有新需求，不违反规矩 11），但执行分开**。

| 项 | 判定 | 本轮处置 |
| --- | --- | --- |
| **2-4** 概览键值卡行高（`kvRowHeight 40` / `kvLabelWidth 150`，改实现） | 确认（画布 `.kv` `padding:11px 16px` + 1px 分隔线 ≈41，标签列 150 是「档案卡」的读数节奏） | **实现排下一批**（§10 第 1 条）。它改的是**概览屏 = 上轮 §3.5 冻结的「工作区五屏屏内结构」**，不是三块。契约里两条 geometry 保留（设计值归 designer），note 改成「下一批 2-4 用」；Developer 清单第 4 条本轮**不做** |
| **6-1 / 6-2** 文件屏骨架（画板 + 实现两边动） | 确认（画板补表单行后是目标形态；`F6.1`–`F6.3` 批了「读目录 → 下载 / 上传」） | **画板已改照收**（画布领先实现是 03 → 04 → 05 的正常顺序）；**实现改造排下一批**（§10 第 3 条）。Developer 清单第 6 条整条后移 —— 它含「包进卡片容器 + 按钮归位 + 右栏三卡」，全是文件屏骨架 |
| **3-1** 报文筛选条（只改画板） | 确认「画板过期」 | **照收为「提前落地」**：两边现在一致，实现零改动；**不进本轮 03/04 的放行判据**，台账记「提前」 |
| **6-7** 右栏回放卡（只改画板） | 确认「画板过期」 | 同上照收；**归属未定**（回放属报文屏还是文件屏，S18.2 的 board 仍是 `telegramsa`）—— 记在本文 §5「下一轮」，不许在实现里二次挪位 |
| **4-6** 画板补未选中分支 | 确认 | 照收（用 `stateMatrix` 记，不另出板）；夹具选中帧仍归 `operator` 排期 |

**3-1 与 `S19` 冲不冲突（点名要核的）**：**不冲突，S19 一行不用改**。核过 `feature-breakdown`：

- `S19.4`「按 CA 与 IOA 过滤 → 命中数可见 + 非数字输入被标记」= CA / IOA 输入框 + `Filter.HitCount`；
- `S19.2` / `S19.5` = 暂停 / 清空；
- **`F2.6`「Filter form (**quick and advanced**)」** 才是「高级过滤 · N」与 COT 快选的 01 依据。

所以画板补的是 01 早已批的形态，**不是新的设计要素**。唯一的小口子：COT 七段快选**没有 step、也没有 observable**
（S19.4 只读 `Filter.HitCount`）→ 下一轮要么给它一条 step，要么在标注清单里写成「结构条，不出步」（见 P6 附注）。

## 3. 问题清单（必须处理）

### P1 · 高 · `button.text` 仍自相矛盾，只是把 24 改成了 26

- 位置：`contract.json#components["button.text"]`（`height 26 / padX 8 / cls ".linkbtn"`，`impl` 仍指
  `ui/parts.go#btn`）↔ `ui/parts.go:37-41`（`btn` 产 `btnHeight 30 / btnPadX 12 / btnRadius 6`）。
- 佐证：`ui/type.go:61` `linkBtnHeight = 26` **存在但零调用**（全仓只有 `ui/contract_gen_test.go:96` 引用它）；
  `TestContractGeometry`（`ui/contract_gen_test.go:51`）只断言「Go 常量 == 字面量」，**断言不到「契约 `components[]`
  ↔ 该 `impl` 产出的几何」**。
- 这正是上轮 §7.2 点名「**先把契约自己那条矛盾解掉再动手**」的那一条，11 条清单里**没有对应项**。
- 建议（二选一，由 designer 定，developer 落）：**(a)** 新增 `linkBtn` helper（26 / 8 / 6）并把 `button.text.impl`
  指向它 —— 我倾向这条，因为画布 `.linkbtn` 就长在 5 块板上（`DatasetEditor-A`、`InstanceSettings-A`、
  `OverviewEdit-A`、`Wizard3-A`、`Spec-Answering`）；**(b)** 取消 T2 的文字链档，`button.text` 并入
  `button.primary`（30 / 12）。**并且补一条 contract↔impl 的几何断言**（上轮 §7.2 的原文要求）。
- 附带：`Files-A.dc.html:132` 写 `data-component="button.text" class="btn"` —— `button.text` 是 `.linkbtn`（26），
  `.btn` 是 30，**同一处画布自己打架**，按上面结论一起改。

### P2 · 高 · 画布新增两个 `data-component` 在契约里没有条目

- 位置：`Telegrams-A.dc.html:112` `data-component="seg.cot"`（全仓 1 处，本轮新增）；
  `:115/:118/:119` `data-component="button.secondary"`（全仓 3 处，其中 2 处本轮新增）。
- 契约 `components` 只有 `seg.view` / `button.seg` / `button.primary`，没有 `seg.cot` 与 `button.secondary`。
- 违反：规矩 21（画布元素分类必须能追到契约组件）+ 上轮 §6.1 红线（追不到契约的画布元素不算清，不进实现）。
- 建议：`seg.cot` → `seg.view`（或补一条 `components` 条目并写 `impl`）；`button.secondary` → `button.primary`
  （它自己的 note 已经写了「实底/描边文本按钮一档 30」）。改完重出 canvas hash。

### P3 · 中 · 11 条 Developer 清单缺 4 条上轮明确要的

| 上轮要的 | 清单里的情况 |
| --- | --- |
| §7.2 契约↔impl 几何断言（补全按钮类） | **无**（P1） |
| §7.1「一个档一个 helper，8 个 helper 收敛，**按钮上 `Height(…)` 字面量归零**」+ §7.6「style-leak 扫描覆盖按钮几何」 | **无**（清单只改了几个 helper 的数值，没有收敛项、没有扫描项 —— 规矩 15/32） |
| §7.6 门：`contract.mjs verify` / `parity` / `emit` 生成物与画布 hash 同步 | **无** |
| 7-3 / 7-4 / 7-6 的实现项（`alma-parity §3` 已把三条定稿：「导航选中**无底块**」「组卡描边 + 组内分隔线」「步进器 30 壳 + 次序与单位」） | **无**。我核过 `ui/comp_row.go:146-151`：`navItem` 选中态仍 `s.Background(p.Selection)` → **真机还有底块**，7-4 的改动没落在任何一条上 |

### P4 · 中 · 「不进口」清单没写（上轮 §6.2 判据 3 未过）

- `docs/design/alma-parity-interactions.md` 里 grep「不进口」= **0 命中**；`canvas.json` 里也找不到这七项。
- 上轮 §6.2 判据 3：「`不进口` 的行必须列出 §5 的七项 + 设置窗多出来的页，**一条不漏**（这是复刻边界的证据）」。
  用户点名「把所有交互标注清楚」，这条是给用户的**边界证据**，缺了就是交付物不完整。
- 建议：在 `alma-parity-interactions.md`（或它指向的人读页）加一节 A/B/C 三块通用的「不进口」表：
  多选批量 · 搜索/过滤 · 分组 · 置顶 · 拖拽排序 · 折叠成 rail · 更多菜单 · 设置窗五页之外的页，每条一行理由。

### P5 · 中 · 标注清单与契约脱节 3 处 + 2 处过期 note

同一份文档里新旧并存（改完就是自相矛盾的人读件）：

| 位置 | 清单里还写着 | 契约已经改成 |
| --- | --- | --- |
| `alma-parity-interactions.md` §2 行 `2-16` | 「右键菜单『复制』走向导的最后一步」/ 可观察 `Wizard.Summary.visible` / 画板 `wizard3a` | `SidebarRow.Name = RTU-1 2` / `sidebarmenusa`（S14.40） |
| §3 行 `3-10` | `Settings.Discard.pressed = true` | `Settings.Window` visible false（S32.8） |
| §3 行 `3-11` | `Settings.Foot.pressed` | `Settings.Window` visible false（S32.9） |

过期 note（同样要清）：`alma-parity §4.4` 与 `token-mapping §8` 末尾那句「`iconBtnHeight` / `linkBtnHeight`
还没在 `ui/type.go` 声明，所以这一轮 `go` 字段先空着」—— `ui/type.go:60-61` 早就有了，契约两条的 `go` 也已经补上；
`contract.geometry` 里 `iconBtnHeight` / `linkBtnHeight` 的 note 仍写着「加好后把 go 字段补回来再 emit」。

### P6 · 低 · 02 文档更正只做了一半，且 02 正文多了一节

- `skeleton.md` §5 的**高度列仍写 30 / 26 / 22 数字**（上轮 §3.5 + §7 要求「改成引用契约条目名，不写数字」），
  现在只是加了三行 + 备注里写条目名 → **数字仍是两处真源**（skeleton + contract），漂移风险照旧。
- 同文件新增「B 区 / 各视图 2026-12-26 定案」一节，内容与 `implementation-map` §二、`token-mapping §8` **三处重复**。
  建议：定案的真源只留一处（我倾向 `decisions/` + `implementation-map`），02 正文只留一句引用。
- 附注（不在本轮验收线内，但同一工作区）：`go.mod` 的 mygo 已 `beta.9 → beta.16`，`stack-mygo.md` 第 48–50 行的
  三个 skill metadata 却写成 `1.0.0-beta.4` —— 那是 `operator` / `developer` 的事，`stack-check` 会红。
  P6 附注：COT 七段快选在 01 / 契约里**没有 step、没有 observable**（见 §2 末）→ 下一轮给它一条 step，
  或写「结构条，不出步」。

## 4. 台账（`docs/product/flow.md`）

已按下面改（**不填 `approved` / `done`，`01` / `02` 行不动，`07` 的「不通过」照旧**）：

| 行 | 改了什么 |
| --- | --- |
| 03 | 步数 `29 flows / 139 步` → **`31 flows / 167 步`**（01 的 139 + 本轮派生 28：`S14.33–40` 8 · `S31` 8 · `S32` 12）；`stateMatrix` 39 → **50**；补记按钮三档 + typography 八档 |
| 05 | `139 步全有测试` → **`167 步全有测试（上轮 139 + 派生 28）`** |
| 06 | `139/139 步` → **`167/167 步`**（数字仍是上一轮的，本轮实现变后即过期） |
| 全文 | 追加「2026-12-26 验收」段：结论、6 条问题、2 条出范围的处置、下一批顺序 |

派生 28 条的口径：它们映射到**已批的 F-ID**（`F9.1` / `F9.2` / `F9.6` / `F9.9` / `F12.1` / `F12.5`），
01 的 17 US / 74 F-ID / 139 步**一行不动**；`feature-breakdown.md` 的 S14 索引行仍写 `S14.1–S14.32`，
这是 01 的口径，不追改（事后如需对齐，由 PM 单独开 01 的文档更正）。

## 5. 交接

| 交给谁 | 什么 |
| --- | --- |
| `designer`（04 放行前） | **P2**（`seg.cot` / `button.secondary` 两个无主 data-component + `Files-A:132` 的 class 打架）· **P4**（「不进口」一节，七项 + 设置窗多出来的页）· **P5**（`2-16` / `3-10` / `3-11` 三行 + 两处过期 note）· **P6**（02 文档收口）· **P1 的 (a)/(b) 二选一**（选完把 `button.text.impl` 钉死） |
| `developer`（05） | 清单 **只做 1 / 2 / 3 / 5 / 7 / 8 / 9 / 11** 八条；**再加** P1（`linkBtn` helper 或并入 `button.primary` + contract↔impl 几何断言）· P3（helper 收敛 / 按钮几何字面量归零 + 扫描 / 门 / **7-3 / 7-4 / 7-6**）；第 **4**（2-4 概览行高）与第 **6**（文件屏卡片壳）**本轮不做**；第 10（夹具）照排 |
| `operator` | 夹具排期（4-6 选中帧 / 6-6 失败传输 / 6-8 八条记录）；mygo `beta.16` 与 `stack-mygo.md` 版本行对齐 |
| 下一轮（03 进，按上轮 §10 顺序） | 1. **2-4** 概览键值卡行高（`kvRowHeight 40` / `kvLabelWidth 150` 已在契约里，补 `go` 再 emit）· 2. **3-1 / 5-4** 收口（画板已提前改完，只余 step 与 COT 快选的口径）· 3. **6-1 / 6-2** 文件屏卡片壳 + 按钮归位 + 右栏三卡 · 4. **4-6** 夹具选中帧 · 5. 雷放归属（S18.2 的 board 定在报文屏还是文件屏） |
| 用户 | **本轮不需要批范围**（没进新需求，没进口 Alma 的功能）；侧栏七项功能仍待变更单；07 第 1 层的结论仍是**不通过**，本轮重跑后预期仍不通过（2-4 / 6-1 / 6-2 已明确排下一批） |
