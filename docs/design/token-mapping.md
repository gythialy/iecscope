# 角色 → token → 平台表达 → 验证

源真相：`docs/design/contract.json`。画布：`artifacts/iecscope-mvp-桌面界面/project/`
（Open Artifact `art_0mx4gwopj6d686d9574bd15ca`，hash 记在契约里）。平台：MyGo v0.10.0。

- **baseline: none**：项目自有 token，不引用 M3 / HIG / 任何外部设计系统。
  颜色角色只用画布 `board.css` 的 `.light` / `.dark` 两块，不存在“偏离某规范”的例外。
- **不反相原则**：亮暗两套各自取自画布，逐条测量对比度。暗色不是把亮色取反——
  `primary` 亮 `#00658e`、暗 `#7fd0f0`，是两条独立取值。
- **改值顺序**：画布 → `contract.json` → `contract.mjs emit`。生成物不许手改。

## 1. 颜色

| 角色 | token | Light | Dark | 平台表达 | 验证 |
| --- | --- | --- | --- | --- | --- |
| 页面底 | `bg` | `#f4f7f9` | `#0d1215` | `palette.Surface` | V1 + V2 |
| 面板/表格面 | `surface` | `#ffffff` | `#141a1e` | `palette.Panel` + 1px `Hairline` 边 | V1 + V2 |
| 下沉区 | `surface-2` | `#eef2f5` | `#1b2226` | `palette.Sunken`（表头 / 状态栏 / 过滤条 / 分段轨道）——**不含工具条**：工具条是 `surface`（2026-12-26 定，差异 2-1） | V1 + V2 |
| 按压态 | `surface-3` | `#e3eaee` | `#232b31` | `palette.Pressed`（E-1 暂未使用） | V1 |
| 发丝分隔线 | `hair` | `#dbe3e8` | `#2b353b` | `palette.Hairline` | V1 |
| 控件边界 | `outline` | `#6a757b` | `#88939a` | `palette.Field`；`theme.Border` | V1 + V2 |
| 次要描边 | `outline-var` | `#c6d0d5` | `#3a444a` | `palette.OutlineVar`：激活 tab 描边、分段控件选中块描边（只作形状） | V1 |
| 正文 | `on-surface` | `#0f1518` | `#e2e8ea` | `palette.Text` | V1 + V2 |
| 次要文字 | `on-surface-var` | `#475258` | `#aeb9be` | `palette.TextMuted` | V1 + V2 |
| 强调 | `primary` | `#00658e` | `#7fd0f0` | `palette.Accent`：选中图标、ASDU 层名、主按钮 | V1 + V2 |
| 强调前景 | `on-primary` | `#ffffff` | `#00344a` | `palette.OnAccent` | V1 + V2 |
| 强调容器 | `primary-container` | `#c6e7fa` | `#004c6b` | 未接入（E-2） | V1 |
| 强调容器字 | `on-primary-container` | `#001e2c` | `#c6e7fa` | 未接入（E-2） | V1 |
| 次级容器 | `secondary-container` | `#dbe4e8` | `#2a3439` | `palette.RailActive`：选中 rail / tab 的容器底 | V1 + V2 + V12 |
| 次级容器字 | `on-secondary-container` | `#141c20` | `#dce5e9` | `palette.RailInk`：容器内次要文字（tab 端口号）；激活文字改用 `primary` | V1 + V2 |
| 成功 | `ok` | `#17653a` | `#7fd79e` | `palette.Success` | V1 + V2 |
| 成功底 | `ok-container` | `#c4efd6` | `#0d3a23` | `palette.OkBG` | V1 + V2 |
| 成功字 | `on-ok-container` | `#063a1c` | `#b6f0cc` | `palette.OkInk` | V1 + V2 |
| 警告 | `warn` | `#7a4d00` | `#f3c06b` | `palette.Warning` | V1 + V2 |
| 警告底 | `warn-container` | `#ffe6b5` | `#3f2a00` | `palette.WarnBG` | V1 + V2 |
| 警告字 | `on-warn-container` | `#3f2800` | `#ffe0a8` | `palette.WarnInk` | V1 + V2 |
| 错误 | `err` | `#b3261e` | `#ffb4ab` | `palette.Danger` | V1 + V2 |
| 错误底 | `err-container` | `#f9dedc` | `#5f120d` | `palette.ErrBG` | V1 + V2 |
| 错误字 | `on-err-container` | `#5f120d` | `#ffdad6` | `palette.ErrInk` | V1 + V2 |
| 发送帧 | `accent-tx` | `#00527a` | `#8ad3f2` | `palette.Tx`：方向列 TX | V1 + V2 |
| 接收帧 | `accent-rx` | `#475258` | `#aeb9be` | `palette.Rx`：方向列 RX | V1 + V2 |
| 选中行 | `select` | `#dceefb` | `#143543` | `palette.Selection`：行底，选中信号在 3px 主色左条 | V1 + V2 + V12 |
| 行悬停 | `row-hover` | `#f2f7fa` | `#1a2226` | 未接入：行是 `ButtonBase`，悬停走 `theme.SurfaceHover`（现为 `surface-2`） | V1 + V5 |

## 1.1 选择态（2026-12-02 加权）

底色 tint 对面板只有 1.19–1.38:1，肉眼分不出，所以**选中由指示条与主色文字承担，
底色只作容器**。这条规则适用于 rail、会话 tab、账本选中行、分段控件。

| 角色 | token | 平台表达（MyGo v0.10.0） | 验证 |
| --- | --- | --- | --- |
| 选中容器底 | `secondary-container` | `ButtonBase.Background(p.RailActive)` | V1 + V12 |
| 选中墨（次要） | `on-secondary-container` | `p.RailInk`：tab 里的端口号 | V1 + V2 |
| 选中墨（主） | `primary` | `p.Accent`：激活图标、tab 名 | V1 + V2（5.00 / 7.39）|
| 导航指示条 | `primary` | 4×28 圆角 2 的 `Column`，缩进 8px 结束于色块左缘 | V3 + V2（6.46 / 10.18）|
| 行指示条 | `primary` | 3px 宽的 `Column`，与行等高 | V3 + V2（5.43 / 7.52）|
| 选中行底 | `select` | `ButtonBase.Background(p.Selection)` | V1 + V12 |
| tab 描边 | `outline-var` | `Border(1, p.OutlineVar)`，只作形状 | V1 |
| 分段轨道 | `surface-2` | `SegmentedBase` 的 `Track`：`Sunken` | V3 |
| 分段选中块 | `surface` + `outline-var` | 选中段 `Background(p.Panel).Border(1, p.OutlineVar)`，600 字重 | V3 + V12（E-19）|
| 分段未选文字 | `on-surface-var` | `p.TextMuted` | V2 |
| 选中语义 | — | `AccessSelected(true)`；`RoleTab`（rail、会话 tab）、`RoleRow`（账本行）、分段用 radio 的 `Checked` | V12 |

`Selected(true)` 不在这里用：它会把底色刷成 accent，与画布的浅容器冲突；
这里只用 `AccessSelected`，外观由 token 画，状态另外告诉辅助技术。

## 1.2 本片新增角色（实例 / 数据集 / 点面板，2026-12-02）

实例、数据集与点面板没有新颜色，全部落在既有语义色上；新增的只有**标注层**三个
token，它们不进 `ui`。

| 角色 | token | Light | Dark | 平台表达（MyGo v0.10.0） | 验证 |
| --- | --- | --- | --- | --- | --- |
| 实例行 / 点表行 | `surface` + `hair` + `rowHeight` | `#ffffff` | `#141a1e` | `ui.Table`；行高 30，`CellSelect` | V3 + V4 |
| 行选中 | `select` + 3px `primary` 左条 | `#dceefb` | `#143543` | `p.Selection` 底 + `rowBar` 宽 `Column` | V12 + V2 |
| 状态徽标 · 就绪 / 监听 | `ok-container` / `on-ok-container` | `#c4efd6` / `#063a1c` | `#0d3a23` / `#b6f0cc` | `ui.Badge` | V2 |
| 状态徽标 · 启动中 / 握手中 | `warn-container` / `on-warn-container` | `#ffe6b5` / `#3f2800` | `#3f2a00` / `#ffe0a8` | `ui.Badge` | V2 |
| 状态徽标 · 失败 | `err-container` / `on-err-container` | `#f9dedc` / `#5f120d` | `#5f120d` / `#ffdad6` | `ui.Badge` | V2 |
| 状态徽标 · idle / closed | `surface-2` / `on-surface-var` | `#eef2f5` / `#475258` | `#1b2226` / `#aeb9be` | `ui.Badge`（低调款） | V1 |
| 角色徽标 · 主站 / 从站 | `outline-var` 描边 + `on-surface-var`；从站文字 `primary` | `#c6d0d5` | `#3a444a` | `ui.Badge` 描边款 | V1 |
| 主站计数「2 个主站」 | `on-surface-var` | `#475258` | `#aeb9be` | 行内 `ui.Text` | V2 |
| 四类页签 AI/AO/DI/DO | 复用 1.1 选择态 | — | — | `ui.Segmented` 或 `RoleTab` + `AccessSelected` | V12 |
| 类型块分段头 | `surface-2` + `hair` + `caption` | `#eef2f5` | `#1b2226` | 表内分组行 | V1 + V3 |
| 值来源（读回 / 下发值 / 规则 / 强制 / 主站写入） | `on-surface-var`；强制 `warn`、主站写入 `primary` | `#7a4d00` | `#f3c06b` | `ui.Badge` 无底色 + 彩色字 | V2 |
| 强制行左条 | `warn`，宽 3 | `#7a4d00` | `#f3c06b` | 行内 `Column` | V3 + V2 |
| 就地冲突（端口 / 串口被占） | `err` + `err-container` | `#b3261e` / `#f9dedc` | `#ffb4ab` / `#5f120d` | `theme.Border(p.Danger)` + supporting text | V2 |
| 空态说明 | `on-surface-var` | `#475258` | `#aeb9be` | `ui.Text` | V2 |
| **标注 · 文字与箭头** | `ann` | `#6b3fa0` | `#c8a6f0` | 不进实现 | V14 |
| **标注 · 虚线 / 边框** | `ann-line` | `#b9a3d6` | `#5c4a78` | 不进实现 | V14 |
| **标注 · 章底 / 卡底** | `ann-bg` | `#f4eefc` | `#241a33` | 不进实现 | V14 |

标注层为什么单列三个 token：屏幕板上只允许出现产品 token，标注只允许出现在 `flow`
页并只用 `ann*`。两者混用是上一版画布最大的问题 —— 说明文字与控件同色同层，看图的
人分不清哪个是实现。`ann*` 故意选了产品调色板里没有的紫灰色相，且不生成 Go 常量，
所以 V14 能在实现侧一票否决。

## 2. 尺寸

| 角色 | token | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- |
| 顶栏高 | `topbarHeight` | 48 | `topbarHeight` | V3 |
| 连接条高 | `stripHeight` | 44 | `stripHeight` | V3 |
| 过滤条高 | `filterHeight` | 42 | `filterHeight` | V3 |
| 状态栏高 | `statusHeight` | 28 | `statusHeight` | V3 |
| 表格行高 | `rowHeight` | 30 | `rowHeight` | V3 |
| 表头高 | `headerHeight` | 28 | `headerHeight`（实现自定，E-3） | V3 |
| 导航栏宽 | `railWidth` | 72 | `railWidth` | V3 |
| 导航指示条宽 | `railBar` | 4 | `railBar` | V3 |
| 导航指示条高 | `railBarHeight` | 28 | `railBarHeight` | V3 |
| 导航指示条缩进 | `railBarInset` | 8 | `railBarInset`：条结束时正好贴住 48px 色块左缘 | V3 |
| 行选中条宽 | `rowBar` | 3 | `rowBar`；选中行左侧内边距让出同宽 | V3 |
| 会话 tab 高 | `tabHeight` | 30 | `tabHeight` | V3 |
| 分段控件高 | `segHeight` | 28 | `segHeight` | V3 |
| 分段轨道内边距 | `segPadding` | 3 | `segPadding` | V3 |
| 分段水平内边距 | `segPadX` | 12 | `segPadX` | V3 |
| 分段间距 | `segGap` | 2 | `segGap` | V3 |
| 分段轨道圆角 | `segTrackRadius` | 10 | `segTrackRadius` | V3 |
| 检查器宽 | `inspectorWide` | 388 | `inspectorWide` | V3 |
| 卡片圆角 | `cardRadius` | 12 | `cardRadius`；`Theme.Radius` | V3 |
| 控件圆角 | `fieldRadius` | 8 | 控件 `.Radius()` | V3 |
| 设置卡片宽 | `settingsCardWidth` | 900 | `settingsCardWidth` | V3 + V9 |
| 设置标签列 | `settingsLabelWidth` | 210 | `settingsLabelWidth` | V3 + V9 |
| 侧栏断点 | `asideMinWidth` | 1280 | `asideMinWidth`：窗口 < 1280 收起信息列 | V9 |

导航栏 72、表格行 30、正文 14 / 数据 12、无 FAB 是项目密度决定，不是对任何规范的例外；
它们的理由在 `DIRECTION.md` 的「密度与取舍」里，值以上表为准。

## 2.2 本片新增几何（2026-12-02）

`badgeHeight` 与三个标注尺寸**不生成 Go 常量**（契约里没有 `go` 字段）：徽标高由
`ui.Badge` 自带内距决定，标注尺寸只服务画布。所以它们的验证在画布侧，靠 V5 量。

| 角色 | token | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- |
| 徽标高 | `badgeHeight` | 18 | `ui.Badge` 自带内距；只有当行内徽标撑破 30px 行高时才回来改这里 | V5 |
| 标注线宽 | `annStroke` | 1 | 不进实现 | V5 + V14 |
| 导航图节点 | `navNodeW` × `navNodeH` | 220 × 72 | 不进实现 | V5 + V15 |
| 故事板卡宽 | `flowCardWidth` | 360 | 不进实现 | V5 |

## 2.1 窗口（外壳，不是 token）

画板画的是内容区，窗口本身归操作系统。这条不是 token，所以不进 `geometry`（那份表会
emit 成 `ui` 包常量，而窗口尺寸在 `main`），值写在契约的 `window` 里，由 V13 断言。

| 项 | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- |
| 窗口模式 | 系统标准窗口 | `WindowOptions.Frameless` 不开、`TitleBarStyle` 留空 | V13 |
| 标题栏 / 外框 | 系统绘制 | 应用不画外框、不画标题栏 | V13 + V5 |
| 内容区 | 1440×900 | `UseContentSize: true` + `Width` / `Height` | V13 |
| 最小尺寸 | 1100×700 | `MinWidth` / `MinHeight` | V13 |
| 侧栏断点的参照 | 内容区宽度 | `asideMinWidth` 比较的是内容区，不含系统标题栏 | V9 |

理由：frameless 要自绘拖拽区、窗口按钮与全屏语义，Windows / Linux 上还得替系统补
阴影与边框；工程工具优先稳定与原生行为。详见 `DIRECTION.md` 的「窗口模式」。

## 3. 字号

**唯一真源 = `contract.json` 的 `typography`（2026-12-26 Designer 对账，差异 0-6）。**
八档逐一取自画布实际画出的壳层字号（依据记在契约每档的 `canvas` 字段），Go 常量名逐档写死。
上一版这里记的 15/13/12/12.5/11.5/11 与 `ui/type.go` 一致、与契约不一致，这一版把三方拉成一条线。

| 角色 | token | 值（size / weight / lineHeight） | 平台表达 | 画布依据 | 验证 |
| --- | --- | --- | --- | --- | --- |
| 页标题 | `pageTitle` | 17 / 700 / 24 | `typePageTitle`（新增） | `ui.css .pane-h` 17/700；Instances-A `h2`、Overview-A `.ov-h h2`、Assets-A 17/700 | V5 |
| 标题 | `title` | 15 / 700 / 20 | `typeTitle` | `ui.css .cmd-h h2`、`.wiz-h` 15/700；`board.css .dialog-h` 15/650 | V5 |
| 名称 | `name` | 14 / 600 / 18 | `typeName` | `ui.css .side-item .name` 14/600、`.cat .cnm`、`.navitem` | V5 |
| 正文 | `body` | 14 / 400 / 20 | `typeBody` | `ui.css body{font-size:var(--fs)}` = 14 | V5 |
| 数据 | `data` | 12 / 400 / 18 | `typeData` + `.Font("monospace")` | `board.css table.ledger/grid/dissect td` 12 | V5 |
| 行标题 | `caption` | 12.5 / 600 / 17 | `typeCaption` | `ui.css --fs-sm` 12.5：`.field-label` / `.seg` / `.crumb` / `.step`；`.kv-row > dt,dd` 12.5 | V5 |
| 行说明 | `hint` | 11 / 400 / 16 | `typeHint` | `ui.css .kvrow` / `.hex` / `.sbe-hint` 11；`board.css .form-row .hint` 11 | V5 |
| 标签 | `label` | 11 / 600 / 14 | `typeLabel` | `ui.css .side-head span` / `.grp-h` / `.sec-t` 10.5/700、`thead th` 9.5/600 —— 低于 11 的注释板档按 **最小字号 11** 收口 | V5 |

- **底线 11**：V2 的对比度按 11px 算，所以画布上 10.5 / 10 / 9.5 的档（`.side-item .meta`、`.grp-h`、`table thead th`、`.pill`、`.chip`、`.rtag`）一律按 `label` 11 落实现，不再新增低于 11 的档；徽标里的 9.5 / 9（`.brand b`、`.twist`）是图标级标记，不进阶梯。
- **相对上一版的改动**：`title` 16→15（画布没有 16 的壳层标题）、新增 `pageTitle` 17、新增 `name` 14、`data` 13→12、`caption` 13→12.5、`hint` 12.5→11、`label` 12→11。
- **对实现的指令（Developer）**：`typeBody` 13→14、`typeHint` 11.5→11、新增 `typePageTitle = 17`（`ui/type.go`），并把 `ui/token_test.go#TestScaleMatchesTheCanvas` 里那条「正文 13」改成「正文 14」。其余四档与实现现值一致，不动。
- **画布侧的欠账**：`ui.css` 的 `table`（10.5）与 `thead th`（9.5）、`.side-item .meta`（10.5）、`.grp-h`（10.5）仍是注释板字号；本轮不动画布 CSS（60 块板的渲染会整体位移），下一轮画布整理时统一升到 12 / 11。

## 4. 对比度

阈值 4.5:1（最小字号 11px）。脚本按 `contract.json` 的 `contrast.pairs` 两套主题各算一次，V2 覆盖。

| 角色对 | Light | Dark |
| --- | --- | --- |
| `on-surface` / `surface` | 18.41 | 14.18 |
| `on-surface-var` / `surface` | 8.03 | 8.76 |
| `on-surface-var` / `surface-2` | 7.13 | 8.04 |
| `on-surface` / `bg` | 17.11 | 15.22 |
| `on-surface-var` / `bg` | 7.46 | 9.41 |
| `primary` / `surface` | 6.46 | 10.18 |
| `on-primary` / `primary` | 6.46 | 7.66 |
| `on-primary-container` / `primary-container` | 13.27 | 7.22 |
| `on-secondary-container` / `secondary-container` | 13.38 | 9.96 |
| `on-ok-container` / `ok-container` | 10.23 | 9.91 |
| `on-warn-container` / `warn-container` | 11.38 | 10.68 |
| `on-err-container` / `err-container` | 10.46 | 10.29 |
| `accent-tx` / `surface` | 8.44 | 10.60 |
| `accent-rx` / `surface` | 8.03 | 8.76 |
| `on-surface` / `select` | 15.49 | 10.47 |
| `primary` / `surface`（指示条） | 6.46 | 10.18 |
| `primary` / `select`（行指示条） | 5.43 | 7.52 |
| `primary` / `secondary-container`（激活图标与 tab 文字） | 5.00 | 7.39 |
| `on-surface` / `surface-2` | 16.35 | 13.02 |

## 5. 验证方法

| 编号 | 方法 | 覆盖 | 现状 |
| --- | --- | --- | --- |
| V1 | `ui/contract_gen_test.go`（生成物） | 28 个角色 × 两方案，常量逐值等于 `contract.json` | ✅ 已建 |
| V1' | `ui/token_test.go` · `TestPaletteIsTheCanvas` | `paletteFor` 逐值等于画布 `board.css` | ✅ 已建 |
| V2 | `contract.mjs verify` 的对比度检查 | 16 组文字对 × 两方案 ≥ 4.5:1 | ✅ 已建 |
| V3 | `ui/contract_gen_test.go` · 几何 | 13 个尺寸常量等于契约 | ✅ 已建 |
| V4 | `ui/layout_test.go`（L0/L1） | 控件有名、目标尺寸、不越界、不重叠、阅读顺序 | ✅ 已建 |
| V5 | 人工截图 | 整体观感、字体、主题切换 | 每次交付一次，不作门禁 |
| V6 | 行为断言（`internal/**` 单测） | 颜色之外的“数字对不对” | ✅ 部分 |
| V7 | `ui/agent_test.go` | F11.13：启停、端口占用、闸门、令牌、确认框 | ✅ 已建（6 条） |
| V8 | `internal/config/settings_test.go` | 设置默认值/往返、令牌 0600、空地址回退 | ✅ 已建（3 条） |
| V9 | `ui/settings_test.go` | 设置页骨架、1100 收侧栏、另存为覆盖、日志页 | ✅ 已建（4 条） |
| V10 | `internal/mcp/audit_read_test.go` | 审计尾读、半行跳过、缺文件非错误 | ✅ 已建（3 条） |
| V11 | `contract.mjs verify` | emit 幂等、画布 hash、schema、引用 | ✅ 已建 |
| V12 | `ui/selection_test.go` | rail / tab 报 `Selected`，账本只有一行报 `Selected`，分段控件报 `Checked`；亮暗各一次 | ✅ 已建（3 条） |
| V13 | `shell_test.go` | 窗口选项：不开 `Frameless`、`TitleBarStyle` 留空、`UseContentSize` 1440×900、最小 1100×700 | ✅ 已建（1 条） |
| V14 | `06/scripts/parity.mjs` | `ui/**` 里出现 `ann*` 即红 —— 标注层泄漏进实现 | 待建（06 本片加） |
| V15 | `06/scripts/parity.mjs` | NavMap 覆盖：每条 flow 的每一步都有边、每条边指向存在的板、没有孤儿屏 | 待建（06 本片加） |

V1/V1'/V2/V3/V11 都读契约或画布文件本身，不是复制的常量表，所以它们同时是设计系统漂移的自动化检查。

## 6. 例外

例外是实现与画布之间的差异，不是“偏离某规范”。编号稳定，空号不回收。

| 编号 | 例外 | 原因 | 现状 |
| --- | --- | --- | --- |
| E-1 | `surface-3`（按压态）已映射，视图未使用 | 目前没有需要按压反馈的控件；MyGo 的 `Button` 自带悬停态 | 保留槽位，用到再取 |
| E-2 | 容器 token 部分映射 | 状态容器与 `secondary-container` 已进 `palette`；`primary-container` 仍未用 | 用到时同样进 `palette`，不改 Theme |
| E-3 | 表头高 28 | 画布只定“表格行 30”，没有表头 token；28 是实现自定 | 记在契约里，不伪造画布值 |
| E-4 ✅ | ~~数据列不是等宽~~ | `Font("monospace")` 可用，此前未接入 | 已按画板接入并关闭，范围见下 |
| E-9 | 状态 chip 用 `Box + Text`，不是 `ui.Badge` | `Badge` 不接受颜色，只有主题色；chip 必须区分 ok/warn/err | 收进 `ui/chip.go` 一个包装 |
| E-10 | 设置行是 `settingsRow`，不是 `ui.Form`/`Field` | `Form` 标签列右对齐、说明在控件下方，与画布不符 | 整页只有这一个行原语 |
| E-11 | 开关尺寸随 MyGo `Switch` | 控件尺寸由主题与平台决定，强行包一层会丢焦点与键盘行为 | V7 点击可达即可 |
| E-12 ✅ | ~~确认框与画布不同~~ | 已改 `u.DialogBase`：520 宽、`--surface` 底、`--err` 描边按钮 | 关闭 |
| E-13 ✅ | ~~行标签单行~~ | 已按画布改成“标题 + 说明”两行，共用左边缘 | 关闭 |
| E-14 | 关闭时地址行仍显示且可编辑 | 画布关闭态只画一行；不显示就没有入口改掉 7700 | 行为优先 |
| E-15 | 窗口 < 1280 收起右侧信息列 | 1100 最小窗宽减去导航栏与内边距只剩 980，压不出可读的一列 | 仅收起，不压缩；V9 断言 |
| E-16 | “源地址 OA”是画布外的第 11 行 | 画布为 Agent 分组而画；`validate()` 会解析 OA | 行为优先 |
| E-17 | 参数集行多一个“删除”按钮 | 画布只画 select + 另存为；删除是 F1.5 的既有能力 | 行为优先 |
| E-18 | 状态行“已运行 mm:ss”不自动走字 | 没有为它开每秒一帧的定时器；下一次重绘时更新 | 不为此加帧 |
| E-20 | 三张表改用 `u.Table`，账本丢了斑马纹与选中左条 | Table 不提供行背景钩子与行内左装饰位；换来键盘、焦点、只画可视行、可拖列宽 | 见 §6「三张表都用 u.Table」 |
| E-19 | 分段控件选中块用 1px `outline-var` 描边，画布是两段阴影 | 契约的 token 只收 `#rrggbb`，带 alpha 的阴影色无处存放；`Shadow` 只吃单个色标 | 形状仍可辨；要还原就先把带 alpha 的阴影色加进契约 |
| E-21 | Workspace-Min-1080-A 板面修订：顶栏补帮助钮（三钮与 Workspace-A 一致）；Workspace-A 命令类型域改段选轨（原 select 长值在卡缘裁切） | 骨架 §2 定 A 顶栏全宽含 app.help、全部视图可见；1080 板原只画主题+设置两钮与骨架冲突，按骨架胜修订板面并重算画布 hash（2026-12-12 四方验收 B-5/Designer 随批）。命令类型段选同批：板面 .seg-wrap 六段，长值不再裁切 | 已按板面实现：两屏 + 1080 均 draw app.help；结构断言见 ui/repair_batch_test.go |

### E-4 的接入范围

按画板 `class="mono"` 的实际用法，不按“凡是数字都等宽”推：

| 视图 | 等宽 | 保持 UI 字体 |
| --- | --- | --- |
| 账本 | 时间、类型、COT、CA、IOA、长度 | 方向、摘要 |
| 报文详情 | 值、偏移、长度、hex | 层、元素名 |
| 信息对象 | IOA、类型、品质、时标、COT、更新次数 | 值（`合`/`分`） |
| 命令结果 | 时间、目标、耗时 | 命令、结果、说明 |

### 三张表都用 `u.Table`（E-20）

账本、实例列表、数据集库原本各自手写行、表头和键盘。三张都改成了 `u.Table`：它带来方向键、`Home`/`End`、`Page Up`/`Down`、`Enter`、行键（过滤后跟着项走）、只构建可视行，以及可拖的列宽——手写版每一样都要自己实现一遍，而焦点与读屏语义是最容易漏掉的那部分。

**两处观感回退，记在这里：**

| 项 | 画布 | 现在 | 结论 |
| --- | --- | --- | --- |
| 账本斑马纹 | 偶数行 `surface-2` 45% 叠底（亮 1.056:1、暗 1.041:1） | 无 | 接受：Table 不提供行背景钩子；画布本身也只用了 1.04–1.06 的对比，是极轻的分隔 |
| 账本选中左条 | `inset 3px 0 0 --primary` | 无，整行 `--select` 填充 | 接受（用户 2026-12-06 决定）：Table 的行由框架绘制，没有行内左侧装饰位；硬加一列 3px 是骗过框架，且会带出一道表头分隔线 |

**保住的：** 选中背景仍是画布的 `--select`（`ListState.SelectionColor = p.Selection`），不用主题 accent；`KeepAccent` 让焦点在检查器时选中行仍然高亮——账本是边在别的栏打字边读的日志。

**命令结果与信息对象两张表仍保留自定义行**：它们的列宽按内容而非等分分配，且对象表每行是一个可点击条目，Table 的整行选中会与行内按钮争点击。

## 7. 维护约定

1. 改画布 token → 改 `contract.json` → `contract.mjs emit` → 跑 `go test ./ui/`。
2. 改代码颜色 → 只改 `contract.json` 与 `ui/tokens.go`，禁止在视图里写死 `#rrggbb`。
3. 新增角色 → 先加画布 token（亮暗各一条），再进契约，再进 `palette`。
4. 暗色只从 `.dark` 取，不许从亮色推导。
5. 例外只在本表写正文；`contract.json` 的 `exceptions` 只存 ID，两边对不上就是漂移。

## 8. 按钮档位（2026-12-25 · 三档 30 / 26 / 22）

颜色之外，按钮的**尺寸**也只有一处置放：`contract.components` 的 `button.*` + `geometry` 的 `btnHeight / iconBtnHeight / rowActionSize / linkBtnHeight`。本表只记这一档背后的依据。

| 档 | 高 | 谁 | 契约 | Alma 依据 |
| --- | --- | --- | --- | --- |
| T1 标准 | 30 | 文本按钮（实底/描边/危险）、chrome 图标钮 `.icon`/`.more` | `button.primary`、`button.danger`、`button.icon` | `mg_tokens.go#mgRowH = 30`；`settings_kit.go#mgBtn`「THE text button：27 high，一个高度」 |
| T2 紧凑 | 26 | 面板头图标钮 `.tb`、抽屉与对话框关闭、展开行 `.fold`、行内文字链 `.linkbtn` | `button.icon`(.tb 变体)、`button.fold`、`button.text` | `mg_tokens.go#mgIconBtn = 26`；`mgNavSubH = 28`（`.nav-sub > button` 本体 26） |
| T3 行内 | 22 | 行的动作 `.ra`（断开/停止/删除/更多）、实例行加号 `.add` | `button.row` | `sidebar.go#deleteButton` 的 `Height(22)` |
| 另算 | 28 | 段选段 `.seg` / `.segbtn` | `seg.view`、`button.seg` | `mg_tokens.go#mgTextMenu 12.5` + 轨距 3/2/10 |

三条规则：**文本按钮只有 30 与 26 两档**（28 的 `compactBtn` / `dangerBtn` 归 30）；**图标钮按上下文 30 / 26 / 22，不写「豁免」**；**一行里只放一档**（`sidebarNewButton` 的 20 → 22，与画布 `.add` 一致）。

`iconBtnHeight` / `linkBtnHeight` 两个 Go 常量**已在 `ui/type.go:60-61` 声明**（2026-12-26 核过），契约这两条 `geometry` 的 `go` 字段已补、`contract.mjs emit` 已同步，生成物 `ui/contract_gen_test.go` 的 `TestContractGeometry` 逐值断言 26。`linkBtnHeight` 目前零调用 —— 它的调用点是 `button.text` 的 impl `ui/parts.go#linkBtn`（Developer 在 05 新建；见 `implementation-map.md` 末节清单第 1 条）。

细则与依据见 `docs/design/alma-parity-interactions.md` §4。
