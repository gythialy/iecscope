# 实现核对 · 2026-12-07

stage 02：契约 `flows.S14`（17 步）↔ 代码。只读核对，未改任何业务文件。

验证手段：`go build ./...`（通过）、`go test ./ui/`（149 passed）、逐条 grep 调用点 +
读 `github.com/egoist/mygo@v0.11.1` 的 `Label` / `Hovered` / `Animated` / `Size` 语义。

## 结论

**10 步落实 / 7 步有问题**（S14.1、S14.3、S14.7、S14.8、S14.9、S14.11、S14.15）。
另有 1 个系统性缺陷贯穿全部 17 步：**所有 S14 的 `observable.id` 都没有 i18n 词条，
经 `observableText()` 渲染出来是 `!SidebarRow.Hover.Actions!` 这样的字面量**（见问题 #1）。
另外 5 处死代码/半成品。

关键结论先说三句：

1. **S14.3（连接行悬停动作）根本没实现** —— `sidebarConnRows` 里没有任何 `Hovered()`，没有「断开/更多」按钮；测试 `TestConnRowActionsAppearOnHover` 断言的是实例行，且 fixture `masters=0` 所以侧栏根本没有连接行。
2. **S14.7 的脉冲不脉冲** —— `Animate()` 的返回值被 `_ = throbbed` 丢掉，ring 的 opacity 被写死 `0.6`；而且 `instance.Instance.Tx/Rx` 在**整个仓库的生产代码里从没有任何一处写入**，`liveAt` 在真实窗口里恒为 false。
3. **S14.9 的 `reduceMotionOn` 永远是 false** —— 注释说「read once at startup」，但全仓除测试外没有任何赋值，也没读 mygo 的 `Preferences.ReduceMotion`。

## 逐步核对

| 步 | 契约 expect | 代码在哪 | 判定 |
|---|---|---|---|
| S14.1 | `SidebarRow.Hover.Actions` visible=true | `ui/sidebar.go:126-130`（`hovered`）、`:160`（分支）、`:245-282`（`sidebarRowActions`） | **有问题**：station 实例行的 id 被换成 `SidebarConn.Hover.Actions`（`:248-252`）；120ms 淡出未实现；id 渲染成 `!…!` |
| S14.2 | 同上 visible=false | `ui/sidebar.go:160` `if hovered` | 落实（离开即不建，无淡出） |
| S14.3 | `SidebarConn.Hover.Actions` visible=true | `ui/sidebar.go:200-227` `sidebarConnRows` | **未实现**：连接行无 hover、无动作按钮、无断开 |
| S14.4 | `SidebarRow.Meta` visible=false | `ui/sidebar.go:147-152` `if !hovered` | 落实（行高固定 `sidebarRowHeight`，不跳） |
| S14.5 | `SidebarRow.ContextMenu` open=true | `ui/sidebar.go:164-177` `card.ContextMenu` | 落实（菜单有 打开/启停/删除；画布还画了「复制为新实例」「实例设置…」，契约未要求） |
| S14.6 | `InstanceDelete.Confirm` visible=true | `ui/confirm_delete.go:48-95` `deleteDialog`；调用点 `ui/view.go:595` | 落实（菜单 `sidebar.go:175` 与行内按钮 `:278` 都走 `askDelete`） |
| S14.7 | `SidebarConn.LiveIndicator` animating=true | `ui/sidebar.go:289-312` `sidebarDot`；`ui/live.go:33-45` `liveAt` | **有问题**：动画值被丢弃、opacity 写死；计数器从不增长 |
| S14.8 | 同上 animating=false（3 秒） | `ui/live.go:18` `liveQuiet=3s`、`:44` | **有问题**：判定逻辑在，但指示器本身是静态的，「脉冲停止」不可观察；且依赖从不变化的计数器 |
| S14.9 | 同上 animating=false（减弱动效） | `ui/sidebar.go:301-304`；字段 `ui/view.go:230` | **有问题**：`reduceMotionOn` 全仓无赋值，真实窗口恒走动画分支 |
| S14.10 | `ViewSegment.Selected` value="objects" | `ui/view.go:807-831` `viewSwitch`；`ui/parts.go:51-78` `segmented` | 落实（点 对象 → `panelObjects`；测试断言恰好 1 个 radio checked）。id 只挂在 track 的 label 上，不携带 value |
| S14.11 | `InstanceRow.RTU2.State` label="idle" | 动作：`ui/sidebar.go:262-270` → `ui/instances.go:357` `toggleInstanceRun`；状态单元：`ui/instances.go:214-236` | **有问题**：状态单元只在实例**管理列表**渲染，侧栏行不画 `InstanceRow.*`，工作区帧里找不到这个 id |
| S14.12 | `Sidebar.Split` width="dragged" | `ui/sidebar.go:46-58` `sidebarSplitter`；`ui/view.go:611` 调用 | 落实（`setSidebarWidth` 夹在 200–400）。注：画布动态板写 180–420，与契约 200/400 不一致，代码随契约 |
| S14.13 | 同上 width=240（双击） | `ui/sidebar.go:53-55`、`:86-88` `resetSidebarWidth` | 落实（测试直接调 `resetSidebarWidth`，未驱动 `DoubleClicked()`） |
| S14.14 | `Toolbar.Overflow` visible=true（<1180） | `ui/view.go:873-880`、`ui/type.go:30` `overflowAt=1180`、`ui/view.go:891-908` `stripOverflow` | 落实（`>=1180` 四个动作，`<1180` 收进 popover；视图段选不动） |
| S14.15 | `Command.Send` state="sending"（标签 发送中） | `ui/sendstate.go:45-76`；`ui/commands.go:230-233` 调用 | **有问题**：只有文字，注释说的「with the spinner」和画布的图标切换都没画（`_ = icon`） |
| S14.16 | `Command.Send` label="已发送" | `ui/commands.go:316-327` `endCommand`、`ui/sendstate.go:34-38` `settleSend` | 落实（`doneLinger=1200ms` 后回 发送，`ui/view.go:575-578` 无指针也能结算） |
| S14.17 | `Command.Send` label="重试" | `ui/commands.go:323-324`、`ui/sendstate.go:57-60` | 落实（失败态不自愈，`settleSend` 只处理 `sendDone`） |

## 问题（含文件:行号）

| # | 步 | 契约要求 | 代码实际 | 严重度 |
|---|---|---|---|---|
| 1 | 全部 17 步 | `observable.id` 要挂在渲染元素上、可被找到 | 所有 S14 id 都只经 `observableText()` 渲染，而 `observableKeys`（`ui/observables.go:154-213`）**没有任何 S14 条目** → `observableKey` 回退 `i18n.Key(id)`（`:231`）→ `i18n.T` 回退 `"!"+key+"!"`（`internal/i18n/i18n.go:1692`）。于是 `ui/sidebar.go:49`、`:163`、`:210`、`:294`、`ui/confirm_delete.go:74`、`ui/sendstate.go:64`、`ui/view.go:827`、`:900` 画出来/命名的是字面量 `!Sidebar.Split!`、`!SidebarConn.Row!`、`!Command.Send!` 等 | 高 |
| 2 | 全部 W 步的 id 定位 | id 应作为**可查找的名字**存在 | `Element.Label()` 是**覆盖**语义（mygo `ui/element.go:2188 func (e *node) Label(s string) { e.label = s }`）。`ui/sidebar.go:209-210` 连续两次 `Label(name)` → `Label(observableText(...))`，后者覆盖前者，行名字直接丢失；`:293-294`、`ui/parts.go:33-54` 同理 | 中 |
| 3 | S14.3 | 鼠标移到活动连接行 → `SidebarConn.Hover.Actions` visible=true | `ui/sidebar.go:200-227` 的 `sidebarConnRows` 只画「圆点 + 主站-N」，**没有 `Hovered()`、没有动作按钮、没有 断开**。`ui/sidebar.go:245-252` 里 `ObsSidebarConnHoverActions` 被用在 **role==Slave 的实例行**上，不是连接行 | 高 |
| 4 | S14.1 | 悬停任一个实例行 → `SidebarRow.Hover.Actions` | `ui/sidebar.go:248-252`：实例行只要是 station（`Role == instance.Slave`）就改挂 `SidebarConn.Hover.Actions`。S14.1 的 fixture 正是 `Role: Slave` 的 RTU-2（`ui/s14_sidebar_test.go:29`），所以它永远不会报 `SidebarRow.Hover.Actions` | 高 |
| 5 | S14.7 | 有收发 → 脉冲 animating=true | `ui/sidebar.go:307-310`：`t` 是时间取模、`ring.Animate("pulse", t, pulseCycle)` 的返回值被 `_ = throbbed` 丢弃，ring 尺寸固定 12×12、`Opacity(0.6)` 写死 → 静态光圈，无 scale/opacity 变化。画布要的是 scale 1→2.8、opacity .5→0 | 高 |
| 6 | S14.7 | 「连接有报文收发」 | `internal/instance/instance.go:200` 声明了 `Tx, Rx uint64`，但**全仓生产代码无一处写入**（只有 `ui/instances.go:165`、`ui/live.go:39-43` 在读）。`liveAt` 在真实窗口里只会走「首个观察 / 3 秒内恒真」两条分支，指示灯不会因真实报文点亮 | 高 |
| 7 | S14.9 | 系统开启减弱动效 → 不脉冲 | `ui/view.go:227-230` 的 `reduceMotionOn` 除 `ui/s14_live_test.go:70` 外**无任何赋值**；注释「read once at startup」与代码不符，也没有读 mygo 的 `Preferences.ReduceMotion` | 高 |
| 8 | S14.1/S14.2 说一套做一套 | 画布动态板（`artifacts/…/Dynamics-Spec.dc.html`，本 flow 的 board 依据）写「淡出 120ms；副标题立即回来」 | 代码里动作集是**按帧重建**（`ui/sidebar.go:160 if hovered`），没有 `Animate`/`Loop`、没有 opacity 过渡；`ui/sidebar.go:152-159` 的注释甚至写「the canvas's fade covers that」，实际没有这段淡出 | 中 |
| 9 | S14.11 | `InstanceRow.RTU2.State` = idle（scope instancerow） | 该 id 由 `ui/instances.go:227` 的 `instanceState` 产生，只出现在**实例管理列表**（`ui/instances.go:160`），侧栏卡片（`ui/sidebar.go:120-190`）不画状态文字，只有颜色点（`:289-312`）。S14.11 的 board 是 `workspacea`，在该帧里这个 id 不存在 | 中 |
| 10 | S14.15 | `Command.Send` state="sending"，注释写「with the spinner」 | `ui/sendstate.go:49/56/59` 计算了 `icon`（play/check/retry），`ui/sendstate.go:75` 一句 `_ = icon` 丢弃 → 按钮只有文字变化，没有 spinner、没有图标切换。同理 `key` 变量 `:48/:68 _ = key` 无用 | 中 |
| 11 | S14.3 的测试 | 应有能失败的断言 | `ui/s14_sidebar_test.go:218-232` `TestConnRowActionsAppearOnHover` 断言 `countRowActions(tt) >= 2`，数的是**实例行**的按钮；fixture `ui/s14_sidebar_test.go:29` 建的 station `masters` 为 0，侧栏一行连接行都没有。这个测试在 S14.3 完全没实现的情况下照样通过 | 中 |
| 12 | S14.7/S14.9 的测试 | 应证明「点/圈在动」 | `ui/s14_live_test.go` 三个测试只调 `liveAt()`（一个纯函数式判定），从不构造窗口帧、不检查 ring 是否存在、不检查是否有动画帧；`TestReducedMotionStopsPulse` 的注释说「only the animation should change」，但它只断言 `liveAt` 返回 true | 中 |
| 13 | S14.12 | 拖拽范围 | 画布动态板写「180–420px 实时跟随」，契约 geometry 与代码是 200/400（`ui/sidebar.go:19-20`、`:75-84`）。代码随契约，但画布板与契约互相矛盾，07 视觉验收会按画布判负 | 低 |
| 14 | S14.12 | 宽度应「记住，重启后保留（F9.3）」 | `ui/view.go:239-242` 注释声称持久化，实际 `sidebarW` 只有内存字段，无读/写配置的代码 | 低 |

## 死代码

（定义/赋值了但没有任何生产路径使用）

| # | 位置 | 现象 |
|---|---|---|
| 1 | `ui/sendstate.go:49,56,59,75` | `icon` 变量算出来后 `_ = icon` 丢弃；`iconCheck`、`iconRetry`（`ui/icons.go:16-17`）只在这里被「赋值」，从未被画 |
| 2 | `ui/sendstate.go:48,68` | `key` 变量同样 `_ = key` 丢弃 |
| 3 | `ui/sidebar.go:307-309` | `throbbed := ring.Animate(...)` + `_ = throbbed`：动画句柄被丢弃，`ring.Opacity(0.6)` 是常量 |
| 4 | `ui/view.go:230` `reduceMotionOn` | 除测试外无赋值；`ui/sidebar.go:301-304` 那条减弱动效分支永远走不到 |
| 5 | `ui/view.go:218-237` `testHover` / `mastersOverride` | 生产结构体里的纯测试 seam，真实窗口恒 nil；`mastersOverride` 只被 `ui/structure_dump_test.go:36` 用 |
| 6 | `ui/structure_dump_test.go:75,79,86-90` | dump 里 `counts["view.switch"]=1`、`counts["pane.view"]=1`、`counts["pane.resident"]=1`、`counts["pane.resident"]=1` 是**无条件写死**的，不是量出来的；`list.connection` 用 `app.mastersOverride` 伪造（`:36`）后按 `+= n` 填。`build/canvas/structure.json` 里满屏的 `1` 因此不能当证据用 |
| 7 | `ui/sidebar.go:19` `sidebarHandleW` 等 | 常量本身都有使用，未发现「定义了没人用」的常量；`pulseCycle`/`connRowsShown`/`liveQuiet`/`doneLinger` 均在用 |

## 附：图上/契约上对不上的两处文案

- 侧栏行的右键菜单（`ui/sidebar.go:165-177`）只有 打开 / 启停 / 删除；画布 `SidebarMenus-A.dc.html` 的「完整动作集」还画了「复制为新实例」「实例设置…」，并声明「按钮里有、菜单里没有」的动作不会出现。契约 S14.5 只要求 `open=true`，故不算违约，但属于「说一套做一套」的画布侧欠账。
- 连接行在画布上有「切换到该连接 / 断开此连接 / 只看该连接的报文 / 复制端点」，代码里一行都没有（与问题 #3 同源）。
