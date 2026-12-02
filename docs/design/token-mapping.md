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
| 下沉区 | `surface-2` | `#eef2f5` | `#1b2226` | `palette.Sunken`（连接条/表头/状态栏） | V1 + V2 |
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

导航栏 72、表格行 30、正文 13 / 数据 12、无 FAB 是项目密度决定，不是对任何规范的例外；
它们的理由在 `DIRECTION.md` 的「密度与取舍」里，值以上表为准。

## 3. 字号

| 角色 | token | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- |
| 标题 | `title` | 15 / 650 | `typeTitle` | V5 |
| 正文 | `body` | 13 / 400 | `typeBody` | V5 |
| 数据 | `data` | 12 / 400 | `typeData` + `.Font("monospace")` | V5 |
| 行标题 | `caption` | 12.5 / 600 | `typeCaption` | V5 |
| 行说明 | `hint` | 11.5 / 400 | `typeHint` | V5 |
| 标签 | `label` | 11 / 600 | `typeLabel` | V5 |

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
| E-19 | 分段控件选中块用 1px `outline-var` 描边，画布是两段阴影 | 契约的 token 只收 `#rrggbb`，带 alpha 的阴影色无处存放；`Shadow` 只吃单个色标 | 形状仍可辨；要还原就先把带 alpha 的阴影色加进契约 |

### E-4 的接入范围

按画板 `class="mono"` 的实际用法，不按“凡是数字都等宽”推：

| 视图 | 等宽 | 保持 UI 字体 |
| --- | --- | --- |
| 账本 | 时间、类型、COT、CA、IOA、长度 | 方向、摘要 |
| 报文详情 | 值、偏移、长度、hex | 层、元素名 |
| 信息对象 | IOA、类型、品质、时标、COT、更新次数 | 值（`合`/`分`） |
| 命令结果 | 时间、目标、耗时 | 命令、结果、说明 |

### 账本为什么保留自定义行，不用 `u.Table`

`u.Table` 的行背景固定 `t.Surface`，选中用 accent 填充，没有斑马纹钩子，也没有 2px 左条；画布要求三者同时存在（斑马 + 选中主色条 + 类型 pill）。迁移会把画布的账本语义换成框架默认语义，因此不迁移。键盘导航由账本自身的 `ObserveInput` 提供：`Up/Down/Home/End` 移动选中行，`Enter` 打开详情；选中行 `Focus()` 跟随并滚入视野。命令结果与对象表同样保留自定义行，理由相同。

## 7. 维护约定

1. 改画布 token → 改 `contract.json` → `contract.mjs emit` → 跑 `go test ./ui/`。
2. 改代码颜色 → 只改 `contract.json` 与 `ui/tokens.go`，禁止在视图里写死 `#rrggbb`。
3. 新增角色 → 先加画布 token（亮暗各一条），再进契约，再进 `palette`。
4. 暗色只从 `.dark` 取，不许从亮色推导。
5. 例外只在本表写正文；`contract.json` 的 `exceptions` 只存 ID，两边对不上就是漂移。
