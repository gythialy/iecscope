# 技术栈 · mygo（本项目）

> 这份文件是 **iecscope 自己的**技术栈事实。全局的 `~/.config/alma/STACKS.md` 只登记
> "`mygo` 这个 id 存在、官方 skill 在哪"，不替项目决定用哪一版、哪些 skill 适用。
>
> 契约里的指针：`"stackProfile": "project:docs/design/stack-mygo.md"`。
> 核对命令：`make stack-check`（`tools/stack-check.mjs`）。

## 1. 版本

| 项 | 值 |
| --- | --- |
| `go.mod` | `github.com/egoist/mygo v1.0.0-beta.16` |
| 模块目录 | `go list -m -f '{{.Dir}}'` 解析到的那份（**以 `go.mod` 为准**） |
| 上游最新 | `v1.0.0-beta.16`（2026-12-25 `go list -m -versions`） |

已于 2026-12-25 从 `v1.0.0-beta.9` 升级到 `v1.0.0-beta.16`（`go get` 同时把
`golang.org/x/sys` 从 v0.48.0 带到 v0.50.0），并执行 `go tool mygo migrate-ui -write .`：
3 个文件、0 个 TODO。其中 `ui/overview.go` 的 `u.Text(fmt.Sprintf(…))` → `u.Textf(…)`
是照收的机械改写；`ui/view.go` 与 `ui/redundancy.go` 的 `*u.Context` 参数**不能**改——
migrate-ui 把任何 `*u.Context` 参数都当成 1.0 前的 view context 抹掉，而这里的
`setPhaseOn(ctx, …)` / `interrogateOn(winCtx)` 是 goroutine 启动前捕获的那份窗口上下文，
抹掉后 `u.Current()` 要在 goroutine 里调，那里它 panic；两处已还原，理由写进了
`setPhaseOn` 的注释。`go build ./...`、`go vet ./...`、`go tool mygo vet .`、
`go test ./...`、`gofmt -l .` 均通过（653 passed / 17 packages）。

上一次升级（2026-12-09，`v1.0.0-beta.4` → `v1.0.0-beta.9`）走的是同一套流程：
`migrate-ui -write .` 迁移 10 个文件、0 个 TODO，`go build`/`go vet`/`mygo vet`/
`go test`/`CGO_ENABLED=0 go test` 均通过。

**beta.9 → beta.16 的 API 变化（本项目因此改到的写法，两处）**：

1. `ui.NumberInput` 返回 `*ui.NumberInputElement`，且它的 `Style` 保持这个类型，不再是
   `ui.Element` —— `ui/comp_row.go` 的 `numberField` 取它内嵌的那份 `.Element`。
2. `Tester.Access()` 没了（它把框架自己的 platform 树交出来）——测试改读
   `tt.AccessAll()` 的 `u.AccessInfo`：`Label` 换成 `Name`，`States` 的两个位换成
   `Disabled` 与 `Checked`（页签、列表行、网格单元上的同一位读作 `Selected`）；要
   **未被裁剪的框**就取 `UnclippedBounds`（`AccessInfo.Bounds` 是被滚动容器和 clip 切过的
   那一份），`ui/repair_batch_test.go` 与 `ui/structure_dump_test.go` 要的正是前者。

**读文档时的规矩**：只读 `$MYGO/docs/ui/`（pin 住与 `go.mod` 同版的那一份），不读官网另一版文档 —
版本不同时，官网可能写有本项目 `go.mod` 里没有的 API。

## 2. 官方 skill 的适用性

| skill | metadata `mygo:` | 对本项目 |
| --- | --- | --- |
| `mygo-usage` | 1.0.0-beta.4（skill 自带 metadata 的实值；本项目按 `go.mod` 的 `v1.0.0-beta.16` 写代码） | ✅ 适用 |
| `mygo-components` | 1.0.0-beta.4（同上） | ✅ 适用 |
| `mygo-desktop` | 1.0.0-beta.4（同上） | ✅ 适用 |

三个 skill 的 metadata 与 `go.mod` **都是 1.0 系**，所以它们讲的 API 就是这里编译的那套。
这一条是 `stack-check` 的判据：版本对不上就红。

这一行 2026-12-26 复核过（`~/.agents/skills/mygo-*/SKILL.md` 的 `metadata.mygo` 确实仍写
`1.0.0-beta.4`，上游没跟）—— 表里写实值，不写我们希望的版本：**`make stack-check` 实测绿**
（`stack-check: mygo v1.0.0-beta.16 — 3 skill(s) agree`），它比的是 1.0 这条版本线；但这些 skill 没写 beta.9 → beta.16
的两处 API 变化（§1），碰到 `NumberInput` 或 `Tester.Access` 时以 `$MYGO` 的源码和
`docs/ui/` 为准。

## 3. 这一版有什么（决定写法的三件事）

1. **view 跑一次。** `ui.View(f)` 的 `f` 在窗口打开时调用一次，元素活到窗口关闭。
   信号要在那里**绑定**（`u.Text(func() string {…})`、`s.Width(func() s.Length {…})`），
   不能在那里 `Get()` 一次当成值 —— `go tool mygo vet` 会抓（`ui/sidebar.go:304` 那次的教训）。
2. **状态是 `Signal` / `Store` / `Async`。** 本仓库用 `u.NewSignal` 45 处、`u.NewSignalFunc` 2 处
   （后者用于不可比较的值：`[]*instance.Instance`、`map[string]bool`，等式传 `nil` 让它每次都唤醒）。
3. **结构变化走 `Show` / `For` / `Dynamic` / `DynamicOn`。** 本仓库 `Show` 32 处、`Dynamic` 7 处、
   `DynamicOn` 10 处、`For` 1 处。

## 4. 对账表（需求 → 落到哪个 widget）

只记**本项目真的用到**的，不是抄库存目录。

| 需求 | 用的 | 核过什么 |
| --- | --- | --- |
| 账本表（65 列宽的帧列表） | `u.Table` + `TableColumn` | `table.go` 的 `TableColumn` 全文：宽度/`MinWidth`/`Sortable`/`Fixed`/`Frozen`/`ID`；键盘与虚拟化由它给，没有手搓 |
| 侧栏实例行 | `u.ButtonBase` + `RoleGroup` | 见 §5 第 1 条 |
| 折叠行「展开其余 N 个连接…」 | `u.ButtonBase` | 2026-12-09 前是 `u.Text`，点不动；板画的是 `<button>` |
| 分段控件（合/分、组 1–4） | `u.SegmentedBase` + radio 语义 | `segmented.md`；焦点与方向键留在框架里（`ui/parts.go:83`） |
| 命令列滚动 | `u.ScrollView` | 2026-12-09 前没有，`发参数` 被挤成 2px |
| 详情卡 | `u.Column` + `u.Text` | 无对应 widget，是纯排版 |
| 对话框 / 右键菜单 | `u.DialogBase` / `u.ContextMenuBase` | 焦点陷阱、`Esc`、定位由框架给 |
| 表单输入 | `u.TextInput` / `u.TextArea` / `u.Toggle` / `u.Switch` | 各自的 `Label()` 是可达名，不要另加隐藏标题 |

## 5. 自造件（都是"核过原生件、语义不同"的）

三条，都在 `ui/`：

### 5.1 侧栏树：`ButtonBase` 手搭，**没有**用 `ui.Tree`

- **核过**：`$MYGO/ui/tree.go:381` 的 `ui.Tree` / `:399` 的 `TreeBase`，虚拟化、展开折叠、
  `TreeRow` 全都有。
- **为什么不同**：本项目侧栏的行**不是一个可展开的层级列表** —— 每个实例行带三个常驻动作
  （启动/停止、删除、右键菜单），连接行带 hover 才出现的「断开」。`TreeRow` 的契约是
  "一行一个 item"，把动作塞进 `TreeRow` 会顶掉它自己的选中/展开语义。
- **代价**：节点很少（实例上限 10 × 主站上限 64，实际几十行），虚拟化没有价值。
- **核对时的版本**：`v1.0.0-beta.16`。

### 5.2 折叠行按钮 + `connsOpenCell`

- **核过**：`u.ButtonBase`（原生）、`ui.Tree` 的展开（语义是层级，不是"还有 N 个"）。
- **为什么自造**：契约画的是「展开其余 N 个连接…」这一行文字按钮，`Tree` 的展开是节点级的，
  两者语义不同。
- **核对时的版本**：`v1.0.0-beta.16`。

### 5.3 `inspectorSection` / `dcard` 卡片

- **核过**：`u.Column`、`u.Box`、`ui.Accordion`（是折叠面板，不是静态卡片）、
  `ui.Card`（beta.4 无此件）。
- **为什么自造**：只是"标题 + 一行说明 + 内容"的排版，没有可交互语义。
- **核对时的版本**：`v1.0.0-beta.16`。

## 6. 验证路径

门禁只认 L0 与 L1；L3 截图只做交付证据。

| 层 | 本项目怎么取 |
| --- | --- |
| L0 语义 + 交互可达 | `go test ./ui`（`u.NewTester` + `tt.AccessAll()` / `AccessByRole`）；结构 dump 在 `ui/structure_dump_test.go` → `build/canvas/structure.json` |
| L1 几何 | 同一批测试里的 `Bounds` / `tt.Find` / `tt.Click` 的 error |
| L2 栅格化 | 未使用（不做 golden） |
| L3 截图 | `build/canvas/shots/`（playwright 直渲染板 + `oa.mjs` snapshot），只作证据 |

## 7. 这一份只管本项目

`compose` / `swiftui` / `web` 的规矩不适用；`baseline` 是独立的另一个轴（本项目 `none`）。
换栈时改的是契约的 `stack` / `stackSkills` / `stackProfile` 与本文件，流程不动。
