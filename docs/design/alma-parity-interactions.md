# 主体框架 / 侧边栏 / 设置窗口 · 交互标注清单 + 按钮统一档位

> 2026-12-25 · 本轮 Designe 交付物（不改代码、不 commit）。
> 用户原话：「主体框架、侧边栏与设置窗口需要复刻 Alma 的实现。请 @Product Manager @Designer 把所有交互标注清楚。当前 make app 生成的 UI 中按钮大小不一致，需要统一按钮尺寸与样式。」
>
> 参考实现：`/tmp/yetone-alma/desktop-native/internal/app`（`sidebar.go` / `sb_*.go` / `settings.go` / `settings_kit.go` / `settings_grid.go` / `hds_sidebar.go` / `mg_tokens.go` / `theme.go`）。
> 契约真源：`docs/design/contract.json`（本轮新增 flow `S31`、`S32`，`S14` 增 8 步；`components` 增 4 条、改 3 条；`geometry` 增 3 条；`stateMatrix` 增 8 条）。
> 画布：`artifacts/iecscope-mvp-桌面界面/project/`（`canvas.json` notes 增三条「设计说明 · 不进实现」；`Flow-S31/S32` 由 `docs/design/gen-flow.mjs` 生成）。

---

## 0.1 2026-12-26 · 四条遗留口径的确认（Designer，改契约不改语义）

上一轮 S31 / S32 / S14.33–40 落实现后留下四条口径分歧，逐条定案如下，契约已改、实现按清单跟：

| 条 | 分歧 | 定案 | 落在哪 |
| --- | --- | --- | --- |
| A · typography | 契约 16/14/13/13/12.5/12、`ui/type.go` 15/14/13/12/12.5/11.5/11、`token-mapping §3` 同实现 —— 三方不一致 | **唯一真源 = 契约 `typography` 八档**（pageTitle 17 / title 15 / name 14 / body 14 / data 12 / caption 12.5 / hint 11 / label 11），逐档写死 Go 常量名（`typePageTitle` 新增）；底线 11。实现改两处：`typeBody` 13→14、`typeHint` 11.5→11 | `contract.json#typography` + `#typographyRule`；`token-mapping.md §3` |
| B · S14.40 | 契约 observable 写 `Wizard.Summary`（复制应进向导）；实现是菜单「复制为新实例」直接 `duplicateInstance()` | **改契约**：复制不进向导（角色创建时定死，复制是把同一形状再要一份，F12.4）。可观测量取效果 = 侧栏多出一行副本（`SidebarRow.Name` = `RTU-1 2`，`uniqueName` 取名），board 由 `wizard3a` 改 `sidebarmenusa` | `contract.json#flows.S14.40`（含 note） |
| C · S32.6/8/9 的 id | `Settings.Foot` / `Settings.Discard` 只挂了 `Label(observableText(...))`，没有 Description；`Settings.Page.Title` 挂在标题那一行 | **不挂 Description，按可访问名读**（按钮的 Label 就是它的 Name，Tab 序测试本来按 Name 匹配）；`Settings.Page.Title` 保持现状（Column 不进可访问树，id 落在标题行）。另外 `pressed` 读不到（AccessInfo 无此字段），S32.8 / S32.9 的可观测量取效果 = 窗关（`Settings.Window` visible false） | `contract.json#observables`（`by: "name"`）+ `flows.S32.{6,8,9}` |
| E · 上轮残余 | 7-1 设置页头、7-2 重连两行、2-7 状态栏时标 | **三条都已落实现**（`settingsPageHead`、`settingsNetwork` 三行齐、`statusStamp` 印 `时标 UTC hh:mm:ss`），无残余不一致；真机截图需重拍才能见到 | 无（只记录） |

---

## 0. 三块的分工（谁是哪条 flow）

| 块 | 契约 flow | 管什么 | 不管什么 |
| --- | --- | --- | --- |
| 主体框架（顶栏 / 工具条 / 状态栏 / 窗口框） | **S31**（新增，8 步） | 框上的入口、只读状态栏、最小宽行为 | 侧栏（S14）、设置窗（S32）、视图内容本身 |
| 侧边栏 | **S14**（原 32 步 + 新 8 步 = 40 步） | 树的构造、悬停动作、键盘、就地改名、折叠、宽度 | 资产库屏自己（S13/F13.3） |
| 设置窗口 | **S32**（新增，12 步） | 开/关、导航、页头、步进器、Tab 序、Esc/取消/保存、双窗同主题 | 设置项的语义（S29：语言、上限、数据根、日志） |

判据：**框上的入口进 S31，树上的一切进 S14，那扇独立窗自己的一切进 S32。** 同一条交互只写在一条 flow 里，别处引用它的编号。

---

## 1. 主体框架 · 逐条标注（S31）

区域尺寸来自骨架 §2：A 顶栏 44 / B 工具条 40 / C 侧栏 240 / D 状态栏 28 / 工作区弹性。

| # | 交互 | 规则（Alma 依据） | 契约步骤 | 可观察 | 画板 |
| --- | --- | --- | --- | --- | --- |
| 1-1 | 顶栏右三枚图标钮（主题 → 帮助 → 设置），30×30 r8，无边框、悬停只换底 | `hds_sidebar.go#hdsIconButton`：`Size(mgIconBtn, mgIconBtn)` = **26**、`Radius(8.125)`、hover 换 `p.Muted` 底、`disabled → Opacity(.5)`；`mg_tokens.go` 的 `mgIconBtn = 26` 是「.icon」的档。iecscope 顶栏 44 比 Alma 的 39 高，chrome 图标钮取 **30**（与画布 `.icon` 一致），半径 8 照抄 | S31.1（主题）、S31.2（帮助）、S32.1（设置钮开窗） | `App.Theme.state / App.Notice.visible / Settings.Window.visible` | workspacea · instancesa |
| 1-2 | 帮助钮说的是「手册还没写」，不弹空窗 | `a2_shortcuts.go` / Alma 的 tip 约定：一个不做事又不说话的按钮比一句话更差；iecscope 的做法写在 `ui/view.go#topbar` 注释里 | S31.2 | `App.Notice.visible = true`（文案 `help.pending`「手册还没写；每个面板的说明就在面板上。」） | instancesa |
| 1-3 | 面包屑第一段＝实例名，点它回实例列表；列表屏上它是静态文字 | Alma 的设置窗头是「Settings / <页>」两段（`settings.go` 829–832），主窗侧栏选中的那一行就是位置本身 —— 所以面包屑只说「我在哪」，返回靠侧栏。iecscope 保留 `crumbBtn`：工作区里是可点的 20px 目标，列表屏上是 `span.cur` | S31.3 | `Instances.Header.visible = true` | workspacea |
| 1-4 | 面包屑第二段＝当前连接，跟着侧栏选中的连接变 | `sidebar.go`：一行同时是按钮与选中态（`sbOnLook` 的 `SidebarAccent` + 发丝描边）；选中即「现在看的连接」 | S31.4（换选连接）、S14.37（点连接行选中） | `App.Breadcrumb.Tail.text = "主站 2"` / `SidebarConn.Row.selected` | workspacea |
| 1-5 | 工具条左半是五段视图切换（seg.view 28），段选旁是「更多」面板入口 | Alma 的开关轨距：`.seg button` 字号 `mgTextMenu 12.5`（`mg_tokens.go`）；段钮高 28、轨 3/2/10（`geometry.segHeight/segPadding/segGap/segTrackRadius`） | S14.10（切视图）、S31.7（更多） | `ViewSegment.Selected.value` / `Toolbar.More.open` | workspacea |
| 1-6 | 工具条右半四动作（总召 / 校时 / 录制 / 连接-断开）都是**文本按钮 30**，跨过 1180 收进溢出钮 | `settings_kit.go#mgBtn`：「THE text button … 27 high (26 small), radius 6, 12.5px/500, fills with no edge or shadow, scale(.96) while pressed, disabled at half opacity」——Alma 的文本按钮**只有一个高度**；iecscope 的文本按钮同理只有 30 | S14.14（溢出）、S31.6（最小宽仍留三枚图标钮） | `Toolbar.Overflow.visible` / `App.Help.visible` | workspacemina |
| 1-7 | 状态栏是只读一行：不放按钮、Tab 不停 | Alma 没有等价的底部条（它的 side status 在档里），规则取骨架 §2 D 区「不可点、不放按钮、单行不折行」；状态胶囊的语义归 S10.4 | S31.5 | `Status.Bar.focused = false` | workspacea |
| 1-8 | 键盘阅读顺序：顶栏三枚图标钮 → 工具条 → 侧栏列表 → 工作区 → 状态栏（不停） | Alma 用 `ButtonBase(c.Key(...))` 给每个控件一个 key（`sidebar.go` / `settings.go`），可寻址即可达；iecscope 对应 F9.9 的 `TabStop(false).AutoFocus()` 根约定（见 `ui/settings_window.go#settingsEscapeRoot` 的注释） | S31.8 | `App.Settings.focused = true` | workspacea |
| 1-9 | 窗口框：系统红绿灯，应用只留白；顶栏与侧栏顶行可拖窗 | Alma `ui.Box(c).Height(39).Shrink(0).DragWindow()`（`sidebar.go:47`）；iecscope `topbar(...).DragWindow()` + `sidebarTop(...).DragWindow()`，留白取 `titleBarLeft(bar)` 的 69 下限 | 不进 flows（桌面行为，无面板可断言） | — | — |

---

## 2. 侧边栏 · 逐条标注（S14）

结构（自上而下，`ui/sidebar.go#sidebar` + `ui/connections.go`）：

1. `.side-top` 红绿灯行 + 品牌（可拖窗）→ 2. 「实例」行（标题 + 到顶说明 + 加号）→ 3. 树（实例行）→ 4. 连接子行 → 5. 「展开其余 N 个连接…」→ 6. 侧栏脚的 `list.assets`。

| # | 交互 | 规则（Alma 依据） | 契约步骤 | 可观察 | 画板 |
| --- | --- | --- | --- | --- | --- |
| 2-1 | 行高 30、圆角 7、内距左右 8，两行文字（名字 + 副标题，副标题贴右） | `mg_tokens.go`：`mgRowH = 30`、`mgRowRadius = 7`；`sidebar.go` 行构造 `Radius(mgRowRadius).PaddingStart(...).Height(denH)`；副标题字号 `mgTextSub 11.5` | 结构条（不出步） | — | workspacea |
| 2-2 | 悬停只换底，不改字重；选中行是重底 + 发丝边（暗色加 1px 落差） | `mg_tokens.go#sbHoverFill`（= `p.Muted`）、`sbOnLook`（`SidebarAccent` + 浅色 0/0/0/1 ring、暗色 `InsetShadow`）；字重 `sbRowWeight(active)` 400→**500** | S14.1 / S14.2 / S14.4 | `SidebarRow.Hover.Actions.visible`、`SidebarRow.Meta.visible` | workspacea · sidebarmenusa |
| 2-3 | 悬停/聚焦时副标题让位给行尾动作：两个 22 图标钮（断开-停止 + 删除-更多），危险项平时中性、只有自身悬停转红 | `sidebar.go#deleteButton`：`ui.ButtonBase(...).Height(22).Radius(radiusMd)`——**行内动作钮是 22**，不是 30；危险态平时 `MutedForeground.Alpha(0.4)`，悬停才 `Destructive.Alpha(0.75)` | S14.3、S14.4、S14.11 | `SidebarConn.Hover.Actions.visible`、`InstanceRow.RTU2.State.label` | workspacea |
| 2-4 | 删除不再二次确认对话框是不可接受的：Alma 是「再点一次确认」，iecscope 走确认框（`InstanceDelete.Confirm`），取消等于没发生 | Alma `deleteButton` 的 armed 分支（3 秒内再点才删）；iecscope 的等价语义进了 F12.1 的确认框 | S14.6、S14.38 | `InstanceDelete.Confirm.visible` | workspacea |
| 2-5 | 行是 `RoleGroup + Focusable + AccessSelected`（不是 tab）：Enter/Space 打开，↑↓ 走行，Home/End 到首尾 | Alma 行是 `ButtonBase(c.Key(id))`，一个 key 一个可寻址控件；iecscope 用 group 是为了让行尾动作也在可访问树里 | S14.18、S14.39 | `SidebarRow.Focus.focused` | workspacea |
| 2-6 | F2 / 双击就地改名：Enter 与失焦同一条保存路径，Esc 取消（不写盘），空名与重名就地拒绝 | Alma 的改名输入 `ui.TextInputBase(c.Key("sbRename"), ...).PlainSelection().AutoFocus().Height(16.25)`（`sidebar.go:547`）；Alma 无失焦保存，iecscope 取「失焦=Enter」（写进 S14.25 的理由） | S14.23–S14.29 | `SidebarRow.Rename.visible`、`SidebarRow.Name.label`、`SidebarRow.Rename.Error.visible` | workspacea |
| 2-7 | 右键菜单＝行上的弹出层：`Shift+F10` / ContextMenu 键等价，Esc 关并把焦点还给那一行 | Alma 每个按钮带 key，菜单项 `Height(26)`（`settings_kit.go:492` on 选项行）——浮层里的项比行矮一档 | S14.5、S14.30 | `SidebarRow.ContextMenu.open` | sidebarmenusa |
| 2-8 | 连接子行：点它选中（面包屑第二段跟着变）、右键或「更多」开同一个菜单、悬停露「断开」 | Alma 的连接行同实例行同一套 `ButtonBase` + 选中外观（`sbSideOnLook` 用单色 tint + 发丝边，与父行的滑动 pill 分开） | S14.37、S14.36、S14.35 | `SidebarConn.Row.selected`、`SidebarConn.Menu.open`、`SidebarConn.LiveIndicator.animating` | workspacea · sidebarmenusa |
| 2-9 | 活动连接的状态点会脉冲；「减弱动态效果」开着时停 | Alma 用 `Spinner` / `ux26Dot` 的 6×6 点（`sidebar.go:517`）；iecscope 的点是 `translate(-50%,-50%)` 定位，减弱动态时静止 | S14.7 / S14.8 / S14.9 | `SidebarConn.LiveIndicator.animating` | workspacea |
| 2-10 | 展开其余 N 个连接：第 4 条起收进一行，高 26（紧凑档）、左内缩 20 与子行对齐，`geometry.connRowsShown = 3` | `mg_tokens.go`：`mgNavSubH = 28`（`.nav-sub > button` 本体 26，多出来的 2 是一行的喘息）；iecscope 取 26 | S14.31 | `SidebarRow.Fold.More.text = "展开其余 5 个连接…"` | workspacea |
| 2-11 | 站的折叠箭头：丢子树，重启后还记得 | Alma 的 row 是按钮，折叠状态由它自己的组件管；iecscope 用 `Expanded` 暴露，写进 `layout.json` 的 `collapsed_instances` | S14.19、S14.20 | `SidebarRow.Fold.expanded` | workspacea |
| 2-12 | 「实例」行的加号：22 见方、离线才描边；到上限时禁用并在同一行说明原因 | Alma 的行内小钮一律 22（`Height(22)`）；到顶的话要写在行上，tooltip 不够 | S14.33、S14.34 | `ActionNewInstance.visible` / `disabled` | instancesa |
| 2-13 | 空态一句话，不是空列 | —  | S14.21 | `Sidebar.Empty.visible` | workspacea |
| 2-14 | 宽度可拖 200–400、双击复位 240、开着的行滚进视野 | `mg_tokens.go` 没有等价物（Alma 侧栏定宽）；这一条是 iecscope 自己的 F9.3 | S14.12 / S14.13 / S14.22 | `Sidebar.Split.width`、`SidebarRow.Reveal.visible` | workspacea |
| 2-15 | 侧栏脚的 `list.assets` 是行、不是页：点它窗口换屏到资产库 | Alma 侧栏脚也是导航行（同一 `ButtonBase` 行几何） | S14.32 | `Assets.New.visible` | workspacea |
| 2-16 | 右键菜单「复制为新实例」直接复制出一行副本，不进向导（角色在创建时定死，复制是把同一形状再要一份，F12.4） | — （Alma 的行菜单没有「复制」，这条是 iecscope 自己的 F12.5） | S14.40 | `SidebarRow.Name.label = "RTU-1 2"`（scope `instancerow`；名字按 `uniqueName` 取名） | sidebarmenusa |

---

## 3. 设置窗口 · 逐条标注（S32）

形态（骨架 §5.1）：独立窗口 760×700；系统标题栏 38（应用只留白不画）；导航 176（分组标题 + 五个 30 高的 navitem）；内容列 584（页标题 + 一句话 + 组卡）；底栏 52（左取消右保存）。

| # | 交互 | 规则（Alma 依据） | 契约步骤 | 可观察 | 画板 |
| --- | --- | --- | --- | --- | --- |
| 3-1 | 顶栏的设置钮开这扇窗；已经开着时不再开第二扇 | Alma 的 settings 是独立子窗（`settings.go`），一个 window key | S32.1 | `Settings.Window.visible` | settingsa |
| 3-2 | 打开落「网络」页，不记上次页 | Alma `settingsNavRow` 的选中由 `active` 决定；Alma 的导航是列表，进入即第一页 | S32.2 | `Settings.Nav.Network.selected` | settingsa |
| 3-3 | 导航项 30 高、圆角 7、左右 8，图标 15 + 文字 12，选中只换主色（**无底块**） | `settings.go`：`swNavH = mgRowH`（30）、`settingsNavRow` 的 `Height(swNavH).Padding(0,8).Radius(mgRowRadius)`、文字 `mgText 13`、字重 `sbRowWeight = 400/500`；Alma 的选中项没有 `secondary-container` 底块 —— iecscope 的 7-4 就以这条为准，去掉底块 | 步 + 视觉规则（见 §5） | `Settings.Nav.*.selected` | 五块设置板 |
| 3-4 | 每页有页标题 + 一句话说明（内容列不能从组卡直接开始） | Alma 的设置页头是「Settings / <页>」13.5px 的面包屑（`settings.go:829–832`）＋每节 `swTitleSize` 标题；组标题下一条分隔线 | S32.3 | `Settings.Page.Title.visible` | settingsa |
| 3-5 | 组卡是**描边卡 + 组标题下一条分隔线**，不是 sunken 填底 | Alma `settings_grid.go`：行 `Padding(sgRowPadY, sgCardPadX)`、`Radius(sgRadius)`、`MinHeight(sgRowH = 48)`，卡有 1px 边；组卡圆角取 `mgCardRadius 12` | 步 + `card.group` 组件 | — | settingsa |
| 3-6 | 一行 ＝ 左标题（可带一句 why）+ 右控件；控件高 30（数字 26/28 的步进器用 30 的壳） | `settings_kit.go`: `swControlH = 27`（控件的标准高）、`mgPickH = 24`（下拉）、`sgRowH = 48`（行最小高）；iecscope 的 `fieldHeight = 30` 与 `settingsNavRow = 30` 同档 | 结构条 | — | settingsa |
| 3-7 | 主站上限用步进器 `[− 16 +]` + 单位「个」，1–64 是控件边界 | Alma 的 number 行是「− / 值 / +」三段（`settings_grid.go` 的控件族） | S32.5 | `Settings.MasterCeiling.value = "15"` | settingsa |
| 3-8 | Tab 顺序：导航五项 → 内容列按行 → 取消 → 保存 | Alma 每个控件 `c.Key(...)` 有 key，顺序即可读；F9.9 的硬门 | S32.6 | `Settings.Foot.focused` | settingsa |
| 3-9 | Esc 丢草稿关窗；输入法组字中 Esc 只取消组字（窗还开着） | Alma 无此层（它的设置不是子窗）；iecscope 的三层到达日志写在 `ui/settings_window.go#settingsFieldEsc` | S32.7 | `Settings.Window.visible = false` | settingsa |
| 3-10 | 「取消」丢草稿并关窗 | `settings_kit.go#mgBtn` 的 `btnGhost` / `btnOutline` 族，底栏两钮同高 | S32.8 | `Settings.Window.visible = false`（按可访问名读「取消」；`AccessInfo` 没有 pressed） | settingsa |
| 3-11 | 「保存」提交；写盘失败时窗不关、底栏就地一句原因 | 同上（Alma 的按钮自己不做校验位，原因写在它旁边的行里） | S32.9 / S32.10 | `Settings.Window.visible = false`（按可访问名读「保存」）/ `Settings.Footer.Error.visible` | settingsa |
| 3-12 | 切页不丢草稿；关窗后主窗的视图与实例不变 | Alma 设置各页是同一个 window 的 section，切页即导航 | S32.4 / S32.11 | `Settings.Page.value` / `ViewSegment.Selected.value` | settingsappearancea · workspacea |
| 3-13 | 主窗与设置窗同一主题真源（跟随系统时框架随系统、内容随 `Dark` 镜像） | Alma 全应用一个 `theme.Palette`（`theme.go` + `mg_tokens.go` 的 `popAlpha`/`lineSoft` 都从这个 palette 派生）；F9.6 的硬门 | S32.12 | `Settings.Theme.state` | settingsappearancea |
| 3-14 | 导航分组标题是 11/700 大写小字 | Alma `mgTextLabel = 11`（`.nav-gl` 的组标签） | 结构条 | — | 五块设置板 |

---

## 4. 按钮统一档位（三档 + 段选另算）

### 4.1 现在的家族盘点（改前）

| 家族 | 实现 | 画布 | 高 | 问题 |
| --- | --- | --- | --- | --- |
| `btn` / `primaryBtn` | `ui/parts.go#btn` / `#primaryBtn` | `.btn` / `.btn.on` | 30 | 基准 |
| `dangerBtn` | `ui/parts.go#dangerBtn` | `.btn.err` | **28** | 和旁边 30 的取消差 2 |
| `compactBtn` | `ui/parts.go#compactBtn` | `.btn` | **28** | 同一屏两个文本按钮高度 |
| `closeButton` | `ui/parts.go#closeButton` | `.tb` | **26** | 文本按钮里唯一 26 |
| `toolbarButton` | `ui/parts.go#toolbarButton` | `.icon` / `.more` | 30 | 基准 |
| `.tb`（面板头图标钮） | `closeButton` / `toolbarButton` 混用 | `.tb` | **26** | 文档里叫「豁免」 |
| `foldBtn` | `ui/parts.go#foldBtn` | `.fold` | **22** | 22 是行内档，却是个整行按钮 |
| `sideAction` / `squareButton(22)` | `ui/parts.go#sideAction` | `.ra` | 22 | 基准（行内档） |
| `sidebarNewButton` | `ui/parts.go#squareButton(20)` | `.add`（22） | **20** | 画布 22、代码 20 |
| `segPairBtn` | `ui/parts.go#segPairBtn` | `.segbtn` | 28 | 段选，不是按钮档 |
| `button.text`（契约） | `ui/parts.go#btn` | `.linkbtn` | **24** | 第四个数 |
| 步进器按钮 | `numberField` | `.stepper button` | 26×28 | 控件内部 |

→ 12 个家族，**7 个不同的高度**（20 / 22 / 24 / 26 / 28 / 30 / 26×28）。

### 4.2 Alma 的实际档位（依据）

| 常量 / 符号 | 值 | 出处 | 用途 |
| --- | --- | --- | --- |
| `mgRowH` | 30 | `mg_tokens.go:15` | 侧栏行、`.pop li`、设置导航行（`swNavH = mgRowH`） |
| `mgRowRadius` | 7 | 同上 | 行圆角 |
| `mgIconBtn` | 26 | `mg_tokens.go:22` | `.icon` 图标钮；`hdsIconButton` 用它作 `Size()` |
| `mgNavSubH` | 28 | `mg_tokens.go:17` | `.nav-sub > button`（本体 26）+ 一行的喘息 |
| `swControlH` | 27 | `settings_kit.go` | `mgBtn` 的标准高（`Sm` → **26**） |
| `sgRowH` | 48 | `settings_grid.go:42` | 设置一行的最小高 |
| `md` / `sm` 圆角 | 7 / 6 | `view.go:25-26` | 行与图标钮 7、控件 6 |
| `mgBtn` 的 `Scale(.96)` | — | `settings_kit.go#mgBtn` | 按下缩放（Alma 唯一的按下反馈） |

**Alma 的规则可以压成三句**：① 文本按钮只有一个高度（27，小号 26）；② 图标钮 26；③ 行内小动作 22（`sidebar.go#deleteButton` 的 `Height(22)`）。**行**是 30，和按钮不是一档。

### 4.3 iecscope 采用的三档

| 档 | id | 高 | 半径 | 内距 | 谁 | 走哪条 `components` |
| --- | --- | --- | --- | --- | --- | --- |
| **T1 标准** | 30 | 30 | 文本 6 / 图标 8 | 文本 12、图标 0 | 所有实底与描边文本按钮（保存、取消、总召、校时、录制、连接、危险删除）＋chrome 图标钮（顶栏 `.icon`、工具条 `.more`） | `button.primary`、`button.danger`、`button.icon` |
| **T2 紧凑** | 26 | 26 | 6 | 图标 0、文字链 8 | 面板头图标钮 `.tb`、抽屉/对话框关闭、展开行 `.fold`、行内文字链 `.linkbtn` | `button.icon`（`.tb` 变体）、`button.fold`、`button.text` |
| **T3 行内** | 22 | 22 | 4 | 0 | 侧栏行的动作 `.ra`（断开/停止/删除/更多）、实例行的加号 `.add` | `button.row` |
| 另算 | 28 | 28 | 8 | 12 | 段选段 `.seg` / `.segbtn`（不属按钮档，属 `seg.view` 的几何） | `seg.view`、`button.seg` |

**三条落地规则**

1. **文本按钮只有 30 和 26 两档**：整行的、主要的一定 30；长在行里跟 22 图标钮做邻居的才 26。**不再出现 28 的文本按钮**（`compactBtn` / `dangerBtn` → 30）。
2. **图标钮按上下文三档 30 / 26 / 22，不按「例外」**：chrome 30、面板头 26、行内 22。`.tb` 的 26 从此是第二档，不是「豁免」。
3. **一行里只放一档**：30 的行里放 30 的按钮，26 的行里放 26 的，22 的行里放 22 的。`sidebarNewButton` 的 `squareButton(20)` → 22（画布一直是 22）。

### 4.4 契约与几何

- `components`：`button.primary`(30/12/6) · `button.text`(26/8/6，原 24；**impl = `ui/parts.go#linkBtn`**，2026-12-26 收口：Developer 在 05 新建的 helper —— `ui/parts.go#btn` 产的是 30/12/6，是 `button.primary` 那一档，不是这里) · `button.icon`(30/0/8，变体 `.tb` 26) · **新增** `button.row`(22/0/4) · **新增** `button.fold`(26/8/6) · **新增** `button.danger`(30/16/6，原 28) · **新增** `button.seg`(28/12/8)；每条都带 `states` / `impl` / `tests` / `stack.widget`。
- `geometry`：新增 `iconBtnHeight = 26`、`rowActionSize = 22`（`go: sidebarActionSize`，符号已存在）、`linkBtnHeight = 26`。**两个符号已在 `ui/type.go:60-61` 声明**（`iconBtnHeight = 26` / `linkBtnHeight = 26`，2026-12-26 核过），契约两条的 `go` 字段已补、`contract.mjs emit` 已同步（生成物 `TestContractGeometry` 逐值断言 26）。`linkBtnHeight` 目前零调用 —— 它的调用点随 P1 的 `ui/parts.go#linkBtn` 一起出现。
- `docs/design/tokens.css`、`ui/contract_gen_test.go` 已随 `contract.mjs emit` 同步（verify 全过）。

---

## 5. 画布标注（data-slot / data-when / data-el / data-kind / data-bind）

先例是 `Workspace-A.dc.html` 的 `list.assets` 与 `list.connection.more`。这一轮已落入标注的板：

| 板 | 标注了哪块 | 备注 |
| --- | --- | --- |
| `Workspace-A.dc.html` | 主体框架三区 + 侧栏整棵树 | 三块的基准板；S31/S14 的步都以它为 board |
| `Instances-A.dc.html` | 主体框架三区 + 侧栏 + 列表页头 | S31.2/S31.6/S14.33/S14.34 的 board |
| `Settings-A.dc.html` | 标题栏 / 导航 / 页头 / 组卡 / 底栏 | S32 的基准板 |
| `Settings{Data,Records,Appearance,Agent}-A.dc.html` | 导航 + 底栏 | 与 Settings-A 同模板，只换选中项与内容 |
| `SidebarMenus-A.dc.html` | 侧栏行与菜单浮层 | S14.5/S14.30/S14.36 的 prototypeBoard |

**其余带外壳的板**（Files-A / Detail-A / Telegrams-A / Telegrams-Narrow-A / Objects-A / Overview-A / OverviewEdit-A / Workspace-Min-1080-A / Workspace101-A / Spec-Answering-A / Wizard*-A / Assets-A / DatasetEditor-A / InstanceSettings-A）**沿用同一映射、本轮没有逐板补标注**——它们用的是同一段模板，`data-*` 只在基准板写一次，避免 14 个文件各自漂移。映射写在 `canvas.json` 的三条 note（`alma-parity-shell` / `alma-parity-sidebar` / `alma-parity-settings`，page `specs`，属于「设计说明 · 不进实现」层）。

标注词表（新增的这批）：`data-slot` 只给骨架 §2 的入口 id（`topbar` / `toolbar` / `sidebar` / `statusbar` / `list.*` / `settings.*`）；`data-el` 是实现能找到的那个元素；`data-kind` 取 `row.side` / `control` / `content-static` / `list`；`data-bind` 是 handler 或 cell 的名字（`ActionNewInstance` / `Sidebar.Split` / `SettingsTab`…）；`data-when` 只写条件（`masters>3`、`width<1180`）。

---

## 6. 留给 Developer 的实现要点

### 6.1 新 id 要挂在源码的哪一处

| 契约 observable id | 挂哪儿 | 怎么挂 |
| --- | --- | --- |
| `App.Theme` / `App.Help` / `App.Settings` | `ui/view.go#topbar` 的三个 `iconButton` | `.Description(id)`（现在是 tooltip 文案；id 走 Description，别把 id 画成文字） |
| `App.Notice` | `a.notice` 落的那一行（`ui/instances.go` 等各屏的 notice 行） | `.Description(ObsAppNotice)` |
| `App.Breadcrumb.Tail` | `ui/view.go#breadcrumb` 的第二段 `u.Text(...)` | `.Description("App.Breadcrumb.Tail")` |
| `Instances.Header` | 实例列表屏页头（`ui/instances.go` 的 strip/头） | 根元素 `.Description` |
| `Status.Bar` | `ui/view.go#status` 的 `statusBandRow` | 根 `.Description`；只读，不加焦点 |
| `Toolbar.More` | `ui/view.go#moreMenu` 的触发钮 | `.Tooltip` 已有名字，id 走 `.Description` |
| `SidebarConn.Menu` | `ui/connections.go` 的 `parts.Popup` 面板 | `panel.Label(ObsSidebarConnMenu)`（照 `SidebarRow.ContextMenu` 的写法） |
| `Settings.Window` | `ui/settings_window.go#settingsWindow` / `#SettingsView` 的根 | `.Description` |
| `Settings.Nav.{Network,Data,Records,Appearance,Agent}` | `settingsNav` 的五个 `navItem` | `.Description("Settings.Nav." + page)`，`AccessSelected(chosen)` 已经有 |
| `Settings.Page` | `settingsContent` 的内层 `u.Column` | `Value(pageKey)` 或 `.Description("Settings.Page")` + `AccessValue` |
| `Settings.Page.Title` | 新增的页标题元素（7-1 缺的那个） | `.Description` |
| `Settings.MasterCeiling` | `settingsNetwork` 的 `numberField` 壳 | `.Description` + `Value` 读当前值 |
| `Settings.Footer.Error` | `settingsFooter` 里 `a.settings.err` 那行 | `.Description` |
| `Settings.Theme` | 设置窗根（`SettingsView` 的帧） | `.Description` + `State(theme)` |
| `ActionNewInstance` | `ui/sidebar.go#sidebarNewButton` | `.Description(ObsActionNewInstance)`（现在只有 Label/Tooltip） |
| `SidebarConn.Row` | `ui/connections.go#sidebarConnRow` 的行 | `.Description(ObsSidebarConnActions)`（`AccessSelected` 已有） |
| `SidebarConn.LiveIndicator` | `a.liveDot` | 已有 `ObsSidebarConnLive`，确认 `animating` 可读 |
| `Wizard.Summary` | 向导第 3 步的摘要块 | 已有 `ObsWizardSummary` |

### 6.2 要写的测试（名字已在契约里定好）

S31：`TestTopbarThemeTogglesMode`、`TestTopbarHelpSaysManualPending`、`TestBreadcrumbReturnsToInstanceList`、`TestBreadcrumbTailFollowsChosenConn`、`TestStatusBarTakesNoFocus`、`TestTopbarIconsSurviveMinimumWidth`、`TestToolbarMoreOpensPaneMenu`、`TestTabOrderReachesTopbarSettings`。
S32：`TestSettingsOpensFromTopbar`、`TestSettingsOpensOnNetworkPage`、`TestSettingsPageCarriesTitleAndSub`、`TestSettingsNavSwitchesPage`、`TestSettingsStepperStepsAndClamps`、`TestSettingsTabOrderReachesFooter`、`TestSettingsEscDiscardsDraft`、`TestSettingsCancelDiscardsDraft`、`TestSettingsSaveCommitsDraft`、`TestSettingsSaveRefusalStaysInPlace`、`TestSettingsCloseKeepsMainView`、`TestSettingsWindowSharesThemeWithMain`。
S14 新增：`TestSidebarPlusOpensWizard`、`TestSidebarNewDisabledAtCeiling`（**已有，别改名**）、`TestConnRowDisconnectStopsPulse`、`TestConnRowMoreOpensMenu`、`TestConnRowSelectsOnClick`、`TestDeleteConfirmCancelKeepsInstance`、`TestSidebarRowFocusRingFromTab`、`TestSidebarMenuDuplicateOpensWizard`。

注意：`ui/settings_window.go` 里已有 `TestSettingsWindowTitleFollowsPageAtOpen` / `TestSettingsPageSwitchInPlace` / `TestSettingsEscWithTextFieldFocused` / `TestSettingsCancelRestoresTextCells` 等一批状态级测试 —— 它们可以留作实现细节，但契约里的名字（上面这 12 个）必须存在，因为 06 的 flow 覆盖是按契约名查的。

### 6.3 按钮统一的改法（按风险从低到高）

1. `ui/parts.go#compactBtn` 28 → 30；`#dangerBtn` 28 → 30（两处都是「文本按钮一档 30」）。
2. `ui/sidebar.go#sidebarNewButton` 的 `squareButton(20)` → `squareButton(sidebarActionSize)`（22，与画布 `.add` 一致）。
3. `ui/parts.go#foldBtn` 22 → 26（`iconBtnHeight`）。
4. `ui/type.go:60-61` 的两个常量**已在**，契约 `go` 已补、emit 已同步；本轮剩的是新建 `ui/parts.go#linkBtn`（26/8/6）把 `linkBtnHeight` 用起来。权威清单看 `implementation-map.md` 末节「2026-12-26 · Developer 实现清单（最终版）」。
5. 画布的 `.linkbtn` 24 → 26（`ui.css` 一处）、`.fold` 26 不动、`.add` 22 不动。
6. `closeButton` 保留 26（T2），但注释从「.tb 变体」改成「紧凑档」。
7. 别动 `.seg` / `.segbtn` 的 28：它们是 `seg.view` / `button.seg` 的几何。

---

## 7. 待办（不在本轮范围，已记录）

- 14 块非基准板的外壳 `data-*` 未逐板补（映射见 §5 与 `canvas.json` 的 notes）。
- `list.assets` 仍缺在 Instances / Overview / Telegrams / Objects / Files 五块板上（上一轮验收 0-5 已记）。
- `docs/verification/real-app-diff-2026-12-25.md` 的高阻塞项与本轮的关系：7-1（页标题）、7-2（重连组两行）、7-3（组卡描边）、7-4（导航选中无底块）、7-6（步进器顺序与单位）已由 S32.3 / S32.5 与 §3 的规则表定稿，实现归 Developer。

---

## 8. 不进口（复刻边界的证据 · 2026-12-26）

这三块是「复刻 Alma」的范围：**主体框架 / 侧栏 / 设置窗只落 01 已批的交互**（S31 / S14 / S32）。
下面这些是 Alma 有、iecscope 没有的 —— **一个字都不进口**：要做得单独走变更单（规矩 11）由用户逐条批。
口径出自 `docs/product/decisions/2026-12-25-frame-sidebar-settings-alma-parity.md §2.2 / §5` 与
`2026-12-25-sidebar-gap-closure.md §4 F / G / H`，画布同一份边界写在 `canvas.json` 的 `alma-parity-not-imported`（page `specs`）。

| # | 不进口的 | 属于 | 理由（为什么一个字都不进） |
| --- | --- | --- | --- |
| X-1 | 多选 + 批量操作条 | 侧栏 | 01 里一个「多选 / 批量」都没有（F12.1 删除、F12.2 隔离、F12.5 复制都是**单实例**语义）；扩成批量要新 F-ID 与场景 = 需求变更 |
| X-2 | 侧栏搜索 / 过滤框 | 侧栏 | 01 没有「N 个实例时怎么找」的定位场景（US1 只到「同时跑几个」）；F2.6 的过滤是**报文账本**的，不是侧栏的 |
| X-3 | 分组（站点分组 / 自定义分组） | 侧栏 | 01 的树只有实例 → 连接子行两层；加一层分组要改 `skeleton.md §2` 的 `list.*` 入口表 = 结构变更 |
| X-4 | 置顶（pin 到顶） | 侧栏 | 新功能，01 无依据；且与 F12.1「its order is restored」（顺序持久）叠在一起会变成第三个排序真源 |
| X-5 | 拖拽排序 | 侧栏 | **与已批验收相冲**：F12.1 写「重启后顺序恢复」，拖拽排序要把「顺序」改成用户自定义顺序 = 改已批验收 |
| X-6 | 折叠成窄条 rail（`collapsed rail`） | 侧栏 | **改骨架**：`skeleton.md §2` 侧栏是 240 宽并带 `list.assets`，断点按窗口宽算；折叠 rail 要重开 02 = 结构变更 |
| X-7 | 行尾「更多」菜单（Alma 三点菜单里的那几项） | 侧栏 | iecscope 的行菜单只有已批的两个动作（断开/删除、复制、隔离——见 S14.5 / S14.30 / S14.36）；Alma 菜单里其余项（置顶、批量、在访达中显示…）没有 01 依据 |
| X-8 | 选中行的滑动高亮（Alma `sidebar.go:345 sbGlideRow`，300ms） | 侧栏 | designer 判（2026-12-26，规矩 37）：**不收**。选中态是重底 + 发丝边，换选是即时状态变更（S14.36 / S14.37 都是 `selected` 的布尔断言）；滑动高亮只是过渡，还要多一条 reduce-motion 分支，收益不抵成本 —— 与 F9.2 / F9.9「减弱动态效果停」的口径也别扭 |
| X-9 | 悬停动作淡入（0→1 过渡） | 侧栏 | `Invisible` 没有插值，淡入要自己持有时长状态 → 会把 S14.1 / S14.2 的 `visible` 布尔断言改成时间相关断言 = 改已批行为；维持上轮否决 |
| X-10 | 设置窗里 iecscope 五页之外的页（活动 / 模型 / Agents / About …） | 设置窗 | F9.6 写明「设置窗五页，不含业务项」；五页之外的页面没有 01 依据，属需求变更 |
| X-11 | 窄窗自动隐藏侧栏 | 侧栏 | **与已批步骤相冲**：宽 <1180 现在是「工具条右半收进 `toolbar.overflow`」（S14.14 / 骨架 §4）；自动藏侧栏要重定窄窗策略 |

同一张边界也记在 `canvas.json` 的 `alma-parity-not-imported` 说明条上（人读层，不进实现）。

