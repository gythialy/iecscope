# 2026-12-25 · 侧栏缺口补齐：本轮范围、依据与台账退回

> 决策人：`product-manager`（在已批范围内裁决，规矩 37 的设计问题不代判）
> 触发：用户要求「按照完整的开发流程，补齐现有的缺口」；上一轮（2026-12-25 早）把
> S14.18–S14.22 实现进工作区（`ui/*.go`、`internal/config/layout.go`、`contract.json` 未提
> 交）却没有按 FLOW 规矩 12 退回台账行。本文件把「收什么、不收什么、凭什么、退哪几行」定下来。

## 1. 原话

用户（2026-12-25，本轮指令）：

> 按照完整的开发流程，补齐现有的缺口。

同一条指令里列出的已知缺口清单（Designer/PM 调研 + 上一轮未做项，逐字）：

> A. 行内改名（F2 / 双击行；Enter 或失焦保存、Esc 取消；trim 空或未改不发请求；重名按 F12.1「refused in place, no automatic suffix」）
> B. 右键菜单键盘操作（Shift+F10 / ContextMenu 键打开，菜单内 ↑↓/Enter/Esc 回焦）
> C. 连接折叠阈值 3 无契约条目（tree.go connRowsShown=3，skeleton/contract 无记录）
> D. list.assets（资产库入口）无 flow step、无 observable、无画板元素
> E. 侧栏空态 stateMatrix 未登记（实现已在上轮补上，契约 stateMatrix 里 instances/empty 挂在实例屏，不是侧栏）
> F. 选中滑动高亮块（Alma navGlide 300ms）—— 视觉/动效改动，需要改画布 + canvas hash
> G. 多选批量操作条、侧栏搜索/过滤、拖拽排序、折叠成 collapsed rail、窄窗自动隐藏 —— 产品规格（feature-breakdown）里没有
> H. 悬停动作淡入 —— 上轮已判：mygo Invisible 无插值，需要改 S14.1–3 已验收行为

## 2. 结论

**本轮收 A、B、C、D、E 五条**（全部落在已批范围内，不需要用户批范围），**F、G、H 不收**：

| 项 | 本轮 | 一句话理由 |
| --- | --- | --- |
| A 行内改名 | **收** | F12.1 触发里就写着 `rename`，重名处置是 01 决策表第 32 条 |
| B 右键菜单键盘操作 | **收** | F9.9 键盘可达 + F9.9 可见焦点；S14.5 的菜单已存在，只是没有键盘入口 |
| C 折叠阈值 3 | **收** | 值已在画布上（`data-when="masters>3"`），契约没记 —— 属于「把画布已有的值写进契约」 |
| D list.assets 入口 | **收** | 02 §41 与 §5.4 都写了「入口是侧栏的 `list.assets`」，契约无 step、画布无元素 = 已批规格没落地 |
| E 侧栏空态 stateMatrix | **收** | F12.1 的 `none` 状态；实现已在，只差状态矩阵登记 |
| F 选中滑动高亮 | **不收（搁置）** | 动效值不在画布上，属设计侧判定；改动画布 = 改 canvas hash + 重出已验收帧 |
| G 多选批量 / 搜索 / 拖拽排序 / collapsed rail / 窄窗自动隐藏 | **不收（交用户做范围变更）** | 01 里一个字都没有，其中三项还要改 01 已定行为 |
| H 悬停动作淡入 | **不收（维持上轮否决）** | 会改 S14.1/S14.2 已验收的 `visible` 断言与 reduce-motion 语义，收益低 |

本轮**只改 03 起的契约 → 04 画布（仅 D）→ 05+06 → 07 → 08**；**01 / 02 不动**。

## 3. 逐条依据

### A · 行内改名（收）

- **01 依据**：`F12.1` 触发段「new (opens the wizard) / start / stop / **rename** / delete」——
  rename 是已批入口；验收段「given a duplicate name then it is refused in place (no automatic
  suffix)」；决策表第 32 条「Duplicate instance names | Refused in place, no automatic suffix
  (F12.1)」。
- **02 依据**：`skeleton.md` §41 侧栏 owns `list.instance`（实例行是侧栏的一个行）。
- **缺什么**：契约 29 个 flow 里 **没有一个 rename step**（`rename` 全文只出现在 S6.3 的
  failure 文案里）；`ui/` 里实例行只有右键菜单与折叠箭头，**没有改名的任何实现**（全仓
  `rename` 只命中 `ui/assets.go` 的注释与 `writeFileAtomic`）。
- **本轮要落的三件事**：① 契约加 step（触发 F2 / 双击行；Enter 或失焦保存、Esc 取消）+
  observable + test 名；② 该 step 的 observable 必须能表达「未改/trim 空不发请求」与「重名
  就地拒绝」两个分支（画布上没有读法就先由 designer 在 04 补画板元素）；③ 实现 + 测试。
- **边界（PM 定的）**：只改**显示名**，不动 F9.7 的数据目录（「renaming does not move it」）。

### B · 右键菜单键盘操作（收）

- **01 依据**：`F9.9` 触发段「keyboard reach, focus order, contrast, state not by colour
  alone, reduced motion and scaling apply across the window」；验收段「given the whole window
  when navigating by keyboard only then every control is reachable in reading order with a
  visible focus」。S14.5 是 01 已批步骤（右键实例行 → 菜单打开），菜单本身是已批行为。
- **缺什么**：契约里 `SidebarRow.ContextMenu` 只在 S14.5（`prop: open`）出现一次，**没有
  任何键盘入口**（契约全文 0 处 `Shift+F10`）；`ui/sidebar.go` 的菜单是
  `u.ContextMenuBase`，没有键盘开/关/回焦的路径。
- **本轮要落**：Shift+F10 / ContextMenu 键打开（焦点在哪一行就开哪一行）；菜单内 ↑↓ 走位、
  Enter 执行、Esc 关闭并把焦点还给触发它的行。

### C · 连接折叠阈值 3（收）

- **画布依据（值已经存在）**：`artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html:58`
  `<button class="fold" data-slot="list.connection.more" data-when="masters>3">展开其余 5 个连接…</button>`
  —— 阈值 3、触发器文案、`data-slot` 都在画布上，`Workspace-Min-1080-A` 与 `Workspace101-A`
  同样有。
- **01 依据**：`F12.1`「a server row also shows "N masters"」+ `F10.1`「104 only… One 104
  server instance can be connected by several masters at once（上限默认 16）」—— 16 个主站
  子行放不进 240 的侧栏，折叠是兑现这条规格的必要 affordance。
- **缺什么**：契约全文 0 处 `connRows`、0 处折叠阈值条目（折叠只出现在 S14.19/S14.20 的
  action 文案里）；实现里是 `ui/tree.go:21 const connRowsShown = 3`，值只活在 Go 代码里。
- **本轮要落**：把画布已有的 3 写进契约（阈值 + 「展开其余 N 个连接」这一行的 observable
  + 测试名）。属「画板有值、契约没记」的补记，不是新设计。

### D · list.assets 资产库入口（收）

- **02 依据**：`skeleton.md` §41 侧栏 owns 含 `list.assets`，描述列写「`list.assets` 打开
  资产库窗口」；§192「入口是侧栏的 `list.assets`：它打开资产库，数据集编辑器再从库里的条目
  打开」；§5.4 资产库 760×600 次级窗口= F13.3、F14.1。
- **01 依据**：`F13.3`（数据集库 save / rename / copy / delete）+ `F13.4`（导入进实例是拷贝），
  库是要被走到的地方。
- **缺什么**：① 契约 29 个 flow 里没有一条以 `list.assets` 为入口的 step（S6/S8 直接落
  在 `assetsa` 板上，相当于「你已经在库里了」）；② **画布 0 处 `list.assets`**（grep 全
  项目 58 块板，`list.assets` 命中 0 次）——Workspace-A 系列都没把入口画出来；
  ③ `stateMatrix` 里 `assets` 三行齐，但没有「从侧栏进库」的 flow 归属。
- **本轮要落**：画布在 Workspace-A（以及带侧栏的屏板）补 `list.assets` 元素 + canvas hash
  更新 → 契约加 flow step（`list.assets` → 资产库打开，observable 指向 `Assets.*` 的
  现成 id）→ 实现 + 测试。**这是本轮唯一要改画布的项，所以 04 一起退。**

### E · 侧栏空态 stateMatrix（收）

- **01 依据**：`F12.1` Output/state 首项 `none`（no instance yet）。
- **缺什么**：`stateMatrix` 38 行里没有一行是侧栏；`instances/empty` 行的 `board: null`
  + why「空列表由空态文案承担，不单独出图」说的是**实例屏**，不是侧栏。而 S14.21
  （「还没有任何实例时看侧栏」→ `Sidebar.Empty` visible）已经在契约里、实现也在。
- **本轮要落**：在 `stateMatrix` 登记侧栏空态（screen 字段叫什么、要不要单独出板，按规矩 37
  由 designer 在 03 里定；PM 只要求「有登记、能对上 S14.21」）。

### 上轮 S14.18–S14.22 的补记（同一轮里清掉）

上一轮把五步写进了契约与实现、没退台账。本轮把它们收进来一并补记：

| step | 01 出处 | PM 判定 |
| --- | --- | --- |
| S14.18 ↓↑/Home/End 焦点走位 | F9.9 键盘可达 + 阅读顺序 | 出处明确，直接收 |
| S14.19 折叠箭头折叠子树 | F12.1「N masters」（同上 C） | 收；挂在 F12.1 侧栏链路下 |
| S14.20 折叠持久化 | 同上 + 02 §41 | 收（与 S14.19 同源） |
| S14.21 侧栏空态 | F12.1 `none` | 收（同 E） |
| S14.22 打开远处行时滚进视野 | F9.9「every control is reachable… with a visible focus」 | 收 |

**遗留不一致（本轮必须顺手清掉，且不影响 01 台账行）**：`feature-breakdown.md` 的 S14 表
只有 S14.1–S14.17，**没有这五步**；契约里是 129 步，`flow.md` 还写着 124 步。
PM 处置：把这五步写回 `feature-breakdown.md` 的 S14 表属 **01 文档补记**（不是重开 01 行，
本轮不改 01 台账行），交给 03 放行前的实现侧一并改；契约与 01 的步数必须一致。

## 4. 本轮不做（含理由）

### F · 选中滑动高亮块（Alma navGlide 300ms）—— **搁置，交 designer 判**

- 动效的时长、曲线、位移量是**设计值**，规矩 37：设计问题由 designer 判，PM 不代判。
- 它没有 01 依据：F9.2 只要求「有报文时动画、无报文停、减弱动态效果停」，F9.9 只要求
  reduce motion 下停动画——**没有一条要求选中态滑动**。
- 改它的代价在本轮末尾最大：要改画布 → canvas hash 变 → 04 的 `self-check.md` 与 07 的
  对照图全部重出，而且它与 C/D 的画布改动混在同一轮里会让「哪一块板因为什么变的」查不清。
- 处置：PM 不否决，**搁置**。designer 若要收，单独一轮从 03 进（把时长/曲线写进契约）→ 04
  → 05+06 → 07；本轮不做。

### G · 多选批量、搜索/过滤、拖拽排序、collapsed rail、窄窗自动隐藏 —— **交用户做范围变更**

`feature-breakdown.md` 全文检索：`多选` / `批量` / `搜索` / `过滤` / `拖拽排序` / `折叠` /
`collapsed` —— **除了一句形容报文重试的 collapse 之外，一个都没有**。按 FLOW 规矩 11，这
是需求变更，不是 PM 能当轮收下的：要写变更单（`docs/product/changes/...`）由用户批。逐条
PM 初评（供用户判断，本轮不执行）：

| 项 | 与已批规格的关系 | 初评 |
| --- | --- | --- |
| 多选 + 批量操作条 | 新功能；会把 F12.1 的 delete（需先停）、F12.2 隔离、F12.5 复制的单实例语义扩成批量语义 | 需求变更，要新 F-ID 与场景 |
| 侧栏搜索 / 过滤 | 新功能；依赖「N 个实例时怎么找」的定位场景（US1 目前只到「同时跑几个」） | 需求变更 |
| 拖拽排序 | **与 F12.1 已批验收相冲**：「given an app restart then the list, **its order** and the directories are restored」——排序要持久成用户顺序 | 需求变更，且要改已批验收 |
| 折叠成 collapsed rail | **改 02 骨架**：§41 侧栏是 240 宽带了列表与 `list.assets`；§84 断点按窗口宽算 | 需求变更 + 结构变更（从 02 进） |
| 窄窗自动隐藏侧栏 | **与 S14.14 相冲**：<1180 现在是顶栏溢出按钮；自动藏侧栏要重新定窄窗策略 | 需求变更，且要改已批步骤 |

建议：这几条写在一张变更单里交用户，**不要掺进本轮**（否则本轮 03/04 的放行判据会被两个
不同性质的问题混在一起）。

### H · 悬停动作淡入 —— **维持上轮否决**

- 上一轮已判：mygo 的 `Invisible` 没有插值，淡入要自己持有时长状态，等于把 S14.1（悬停
  出现）/ S14.2（移出隐藏）的 `visible` 布尔断言改成时间相关断言——**改已验收行为**。
- 收益：一条 0→1 的过渡；成本：两个已验收步骤的断言重写 + reduce-motion 多一个分支。
- 处置：不做，除非 designer 把它当设计值抬到画布上（那就走 F 那条路，另起一轮）。

### 新发现（不属于 A–H，本轮不做，记账待另轮）

**F13.3 的 rename / copy 在资产库里也没有**。F13.3 写的是「save / rename / copy / delete」，
而 `ui/assets.go` 的行操作只有「编辑 / 删除」（注释还写着「the row's three: open, rename,
delete」——注释与实现对不上），i18n 里也没有 rename/copy 的库条目文案。这是已批范围内的
缺口，但它在**资产库屏**、不在侧栏，混进来会把本轮从「侧栏缺口」变成「两个屏的缺口」。
处置：记在本文件，交下一轮另开一件（已批范围内，不需用户批范围）。

## 5. 台账退回（`docs/product/flow.md`）

本轮**改契约（A/B/C/E）且改画布（D）**，从 `03` 进、下游全部退：

| 行 | 改前 | 改后 | 依据 |
| --- | --- | --- | --- |
| 01 | done | **不动** | 01 的 US / F-ID 没变（五步的出处已在 §3 逐条对上）；S14 表补记按「01 文档补记」处理 |
| 02 | done | **不动** | `skeleton.md` §41 / §5.4 已写 `list.assets` 入口；折叠与空态都是契约层，不改骨架 |
| 03 | done | **in-review** | 契约要加：A rename step、B 菜单键盘 step、C 折叠阈值、D `list.assets` step、E stateMatrix 侧栏空态 |
| 04 | done | **in-review** | D 要改画布（补 `list.assets` 元素 + canvas hash 更新） |
| 05 | done | **in-review** | A/B/C/D/E 的实现与测试；上一轮 S14.18–22 的未提交改动也在这里重走 |
| 06 | done | **in-review** | 覆盖率与 shape 挂在 06 行，实现变了它就过期 |
| 07 | done | **in-review** | 04 的画布重出后对照图要重跑 |
| 08 | done | **in-review** | 收口行的结论随本轮重走重出；决定与门禁结论要重写 |

- `approved` 列**保留**上一轮的日期（2026-12-10 / 2026-12-11）——那是上一轮放行人的记录；
  PM 本轮**不填 approved、不填 done**。
- `evidence` 列清空等重跑（写成 `—`）。
- 退回原因：**2026-12-25 侧栏缺口补齐（A–E）+ 上一轮 S14.18–S14.22 补记**。
- 注（给跑门的人）：同批多行一起 `in-review` 时，G7 的顺序检查会报
  `stages run in order`——那是「退回中」的已知灯塔，不是跳步；按 03 → 04 → 05+06 → 07 →
  08 的顺序重跑并回填后自然转绿。本轮 PM 未跑任何 gate。

## 6. 交接

| 交给谁 | 什么 |
| --- | --- |
| designer | 04：Workspace-A 系列补 `list.assets` 元素 + canvas hash；E 的 stateMatrix screen 字段怎么叫（规矩 37） |
| 实现侧（05） | A/B/C/D/E + S14.18–22 重走；顺手把五步写回 `feature-breakdown.md` S14 表（01 文档补记） |
| 用户 | G 的变更单（如果需要）；F 由 designer 提，不自动做 |
| `evaluator` / `operator` | 07 / 08 在本轮 05+06 回绿后重跑 |
