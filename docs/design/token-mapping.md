# 角色 → token → 平台表达 → 验证

源真相：`artifacts/iecscope-mvp-桌面界面/project/board.css` 的 `.light` 与 `.dark`
两块（画布本体已入库），加 `DIRECTION.md`。平台：MyGo v0.10.0。

**不反相原则**：亮暗两套各自取自画布，逐条测量对比度。暗色不是把亮色取反——
`--primary` 亮色 `#00658e`、暗色 `#7fd0f0`，是两条独立取值，不是同一条的补色。

下表每条都要能落到一句可执行的验证。已建的是 `ui/token_test.go` 里的三个测试，
它们直接读 `board.css`，所以画板改了而代码没跟上，测试就红。

## 1. 颜色 · 亮色

| 角色 | token | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- |
| 页面底 | `--bg` | `#f4f7f9` | `palette.Surface` → `u.Column(...).Background(p.Surface)` | V1 |
| 面板/表格面 | `--surface` | `#ffffff` | `palette.Panel` → `.Background(p.Panel)` + 1px `Hairline` 边 | V1 |
| 下沉区（连接条/表头/状态栏） | `--surface-2` | `#eef2f5` | `palette.Sunken` | V1 |
| 按压态 | `--surface-3` | `#e3eaee` | `palette.Pressed`（暂无使用，见 E-1） | V1 |
| 发丝分隔线 | `--hair` | `#dbe3e8` | `.BorderWidth(0,0,0,1).BorderColor(p.Hairline)` | V1 |
| 控件边界 | `--outline` | `#6a757b` | `palette.Field`；输入框由 `theme.outline` 取 | V1 + V2 |
| 正文 | `--on-surface` | `#0f1518` | `palette.Text` | V1 + V2 |
| 次要文字 | `--on-surface-var` | `#475258` | `palette.TextMuted` | V1 + V2 |
| 强调 | `--primary` | `#00658e` | `palette.Accent`：选中 rail 图标、ASDU 层名 | V1 + V2 |
| 强调前景 | `--on-primary` | `#ffffff` | `palette.OnAccent`：主按钮文字 | V1 + V2 |
| 选中行 | `--select` | `#dceefb` | `palette.Selection` → 账本行 `.Background(p.Selection)` | V1 + V2 |
| 发送帧 | `--accent-tx` | `#00527a` | `palette.Tx`：方向列 TX | V1 + V2 |
| 接收帧 | `--accent-rx` | `#475258` | `palette.Rx` | V1 + V2 |

## 2. 颜色 · 暗色

同一批角色，取值独立；`--hair` 曾误取 `--outline-var`（`#3a444a`），
被 V1 抓到并已改正为 `#2b353b`。

| 角色 | token | 值 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- |
| 页面底 | `--bg` | `#0d1215` | `palette.Surface` | V1 |
| 面板/表格面 | `--surface` | `#141a1e` | `palette.Panel` | V1 |
| 下沉区 | `--surface-2` | `#1b2226` | `palette.Sunken` | V1 |
| 按压态 | `--surface-3` | `#232b31` | `palette.Pressed` | V1 |
| 发丝分隔线 | `--hair` | `#2b353b` | `palette.Hairline` | V1 |
| 控件边界 | `--outline` | `#88939a` | `palette.Field` | V1 + V2 |
| 正文 | `--on-surface` | `#e2e8ea` | `palette.Text` | V1 + V2 |
| 次要文字 | `--on-surface-var` | `#aeb9be` | `palette.TextMuted` | V1 + V2 |
| 强调 | `--primary` | `#7fd0f0` | `palette.Accent` | V1 + V2 |
| 强调前景 | `--on-primary` | `#00344a` | `palette.OnAccent` | V1 + V2 |
| 选中行 | `--select` | `#143543` | `palette.Selection` | V1 + V2 |
| 发送帧 | `--accent-tx` | `#8ad3f2` | `palette.Tx` | V1 + V2 |
| 接收帧 | `--accent-rx` | `#aeb9be` | `palette.Rx` | V1 + V2 |

## 3. 语义色（三态 × 两方案）

| 角色 | token | 亮 | 暗 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- | --- |
| 成功 | `--ok` | `#17653a` | `#7fd79e` | `palette.Success`：命令结果「成功」、连接态 | V1 + V2 |
| 警告 | `--warn` | `#7a4d00` | `#f3c06b` | `palette.Warning`：品质位非空、超时、参数集提示 | V1 + V2 |
| 错误 | `--err` | `#b3261e` | `#ffb4ab` | `palette.Danger`：否定、校验失败、偏移空洞 | V1 + V2 |

画布另有 `*-container` / `on-*-container`（背景块），MyGo 的 `Theme` 每个语义角色
只有一个槽，没有容器对。F11.13 的状态 chip 需要成对取值，所以它们进的是 `palette`
而不是 `Theme`——见 §3.1 与 E-2。

## 3.1 Agent access 分组（F11.13）· 角色 → token → 平台表达 → 验证

亮暗各自取值，逐条测；没有一条是从另一套推出来的。容器对进 `palette`，不进 `Theme`：
MyGo `Theme` 每个语义角色只有一个槽，撑不起 chip 的「底 + 字」两值。

### 颜色（两套独立取值）

| 角色 | token | 亮 | 暗 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- | --- |
| 状态底 · 正常 | `--ok-container` | `#c4efd6` | `#0d3a23` | `palette.OkBG` → `statusChip` 的 `.Background` | V1 + V2 |
| 状态字 · 正常 | `--on-ok-container` | `#063a1c` | `#b6f0cc` | `palette.OkInk` → chip 的 `.TextColor` | V1 + V2 |
| 状态底 · 警告/闸门 | `--warn-container` | `#ffe6b5` | `#3f2a00` | `palette.WarnBG` | V1 + V2 |
| 状态字 · 警告/闸门 | `--on-warn-container` | `#3f2800` | `#ffe0a8` | `palette.WarnInk`：`下发已开启` | V1 + V2 |
| 状态底 · 失败 | `--err-container` | `#f9dedc` | `#5f120d` | `palette.ErrBG` | V1 + V2 |
| 状态字 · 失败 | `--on-err-container` | `#5f120d` | `#ffdad6` | `palette.ErrInk`：`端口被占用`、`令牌不可写` | V1 + V2 |

实测对比（V2 覆盖）：亮 10.23 / 11.38 / 10.46；暗 9.91 / 10.68 / 10.29，均 ≥4.5:1。

### 控件与文字

| 角色 | token | 亮 | 暗 | 平台表达 | 验证 |
| --- | --- | --- | --- | --- | --- |
| 行标题 | `--on-surface` | `#0f1518` | `#e2e8ea` | `Text(...).FontSize(typeCaption).TextColor(p.Text)` | V1 + V2 |
| 行说明 | `--on-surface-var` | `#475258` | `#aeb9be` | `typeHint`，与标题共用 210 左边缘 | V1 + V2 |
| 行内值（地址、开关词） | `--on-surface` | `#0f1518` | `#e2e8ea` | `p.Text` | V1 + V2 |
| 服务开关 | `--primary` / `--on-primary` | `#00658e` / `#ffffff` | `#7fd0f0` / `#00344a` | `u.Switch`（控件自带配色，取自 `c.SetTheme` 的 accent） | V7 |
| 地址输入（关闭时） | `--outline` | `#6a757b` | `#88939a` | `u.TextInput`；边界由 `theme.Border` 取 | V1 + V7 |
| 令牌掩码 | `--on-surface` | `#0f1518` | `#e2e8ea` | `Text(maskToken(...))`，固定 16 个 `•`，不泄漏长度 | V7 |
| 复制 / 重新生成 | `--outline-var` | `#c6d0d5` | `#3a444a` | `u.Button`（次要按钮，主题描边） | V7 |
| 禁用/失败说明 | `--err` | `#b3261e` | `#ffb4ab` | `Text(...).TextColor(p.Danger)` | V1 + V2 |
| 确认对话框 | `--surface` / `--hair` | `#ffffff` / `#dbe3e8` | `#141a1e` / `#2b353b` | `u.DialogBase`：520 宽、14 圆角、1px 边；危险按钮用 `--err` 描边 | V7 |
| 行间分隔线 | `--hair` | `#dbe3e8` | `#2b353b` | `Column.Gap(1).Dividers(1, p.Hairline)`：行与行之间只有一条，分组边界不再额外补线 | V5 |
| 状态圆点 | `--on-*-container` | 同 chip 字色 | 同 chip 字色 | 6×6 的 Box，不用字形 | V1 |

## 4. 尺寸与字号

| 角色 | 画布 | 平台表达 | 验证 |
| --- | --- | --- | --- |
| 导航栏宽 | 72 | `railWidth` | V3 |
| 设置页卡片宽 | 900 | `settingsCardWidth` | V9 |
| 设置页标签列 | 210 | `settingsLabelWidth` | V9（标题与说明共用左边缘） |
| 设置行内边距 | 12 / 16 | `settingsRow` 的 `Padding(12, 16)` | V9 |
| 侧栏断点 | — | 窗口 < 1280 收起右侧信息列（`asideMinWidth`） | V9 |
| 连接条高 | 44 | `stripHeight` | V3 |
| 表格行高 | 30 | `rowHeight` | V3 |
| 状态栏高 | 28 | `statusHeight` | V3 |
| 正文 | 13 | `typeBody` | V3 |
| 行标题（F11.13 分组） | 12.5 | `typeCaption` | 目视 + E-3 |
| 行说明（分组副行） | 11.5 | `typeHint` | 目视 + E-3 |
| 次要/标签 | 11 | `typeLabel` | V3 |
| 标题 | 15 | `typeTitle` | 目视 + E-3 |
| 数据列 | 12（SF Mono） | `dataCell()`：`.Font("monospace")`；值本身（如「合」）仍用 UI 字体 | V5 |
| 圆角 | 12 卡片 / 8 控件 / 999 胶囊 | `Theme.Radius` + `.Radius()` | 目视 |
| 间距基准 | 4 | `.Gap()` / `Theme.Spacing` | 目视 |

## 5. 验证方法

| 编号 | 方法 | 覆盖 | 现状 |
| --- | --- | --- | --- |
| V1 | `ui/token_test.go` · `TestPaletteIsTheCanvas` | 22 个颜色角色 × 两方案逐值等于 `board.css` | ✅ 已建（并已抓到一处漂移） |
| V2 | `ui/token_test.go` · `TestTextPairsStayAboveAA` | 19 组文字对 × 两方案 ≥ 4.5:1 | ✅ 已建 |
| V3 | `ui/token_test.go` · `TestScaleMatchesTheCanvas` | 画布定死的 5 个尺度 token | ✅ 已建 |
| V4 | golden 图快照（`ui.NewTester` + 逐像素比较） | 布局回归，不靠人眼 | ⬜ 待建 |
| V5 | 单次人工截图验收 | 整体观感、主题切换 | 每个交付一次 |
| V6 | 行为断言（`internal/**` 单测） | 颜色之外的「数字对不对」 | ✅ 部分（config 8 / ledger 4 / objects 3 / session 10） |
| V7 | `ui/agent_test.go` | F11.13：启停、端口占用、闸门重启与落盘、重启恢复、令牌掩码/重生成、确认框取消 | ✅ 已建（6 条） |
| V8 | `internal/config/settings_test.go` | 设置默认值/往返、令牌 0600 与重生成、空地址回退 | ✅ 已建（3 条） |
| V9 | `ui/settings_test.go` | 设置页骨架（标题/侧栏/10 行标签列同左边缘）、1100 宽收起侧栏、另存为命名与二次确认覆盖、日志页读审计 | ✅ 已建（4 条） |
| V10 | `internal/mcp/audit_read_test.go` | 审计尾读（最新在前、半行跳过、文件缺失非错误）、端点确实写审计 | ✅ 已建（3 条） |

V1–V3 读的是画布文件本身，不是复制的常量表，所以它们同时是
design-system-drift 的自动化版本。

## 6. 例外与原因

| 编号 | 例外 | 原因 | 现状 |
| --- | --- | --- | --- |
| E-1 | `--surface-3`（按压态）已映射，视图未使用 | 目前没有需要按压反馈的控件；MyGo 的 `Button` 自带悬停态 | 保留槽位，用到再取 |
| E-2 | 容器 token 部分映射 | F11.13 引入状态 chip 后，`--ok/warn/err-container` 与 `on-*` 共 6 个进 `palette`（§3.1）；`--primary-container` / `--secondary-container` 仍未用 | 用到时同样进 `palette`，不改 Theme |
| E-3 | 表头高 28 | 画布只定「表格行 30」，没有表头 token；28 是实现自定 | 已从 V3 移出，避免伪造 token |
| E-4 ✅ | ~~数据列不是等宽~~ | `Font("monospace")` 可用，此前未接入 | 已按画板接入并关闭，范围见下 |
| E-5 | 导航栏 72（M3 为 80） | 项目级偏离：工程工具密度优先 | 已记于 `DIRECTION.md` |
| E-6 | 表格行 30（M3 list 56） | 同上，一屏要放 25 行以上 | 已记于 `DIRECTION.md` |
| E-7 | 正文 13（M3 为 14） | 同上 | 已记于 `DIRECTION.md` |
| E-8 | 无 FAB | 主操作在连接条与命令中心，不需要悬浮按钮 | 已记于 `DIRECTION.md` |

### E-4 的接入范围

按画板 `class="mono"` 的实际用法，不按「凡是数字都等宽」推：

| 视图 | 等宽 | 保持 UI 字体 |
| --- | --- | --- |
| 账本 | 时间、类型、COT、CA、IOA、长度 | 方向、摘要 |
| 报文详情 | 值、偏移、长度、hex | 层、元素名 |
| 信息对象 | IOA、类型、品质、时标、COT、更新次数 | 值（`合`/`分`，画板也是 UI 字体） |
| 命令结果 | 时间、目标、耗时 | 命令、结果、说明 |

验证：V5 目视。MyGo 的 `tt.Texts()` 只返回字符串、不带字体，所以字体选择没有自动断言，
这一点如实记在这里，不假装有。

| E-9 | 状态 chip 用 `Box + Text`，不是 `ui.Badge` | `Badge` 不接受颜色，只有主题色；chip 必须区分 ok/warn/err | 已收进 `ui/chip.go` 一个包装，注释写明核对过的控件与版本；`Badge` 一旦支持语义色就替换 |
| E-10 | 设置行是 `settingsRow`（`Row + Column + 控件`），不是 `ui.Form`/`Field` | 已按 `mygo-components` 复核 `Form`：标签列右对齐、宽度取最宽者、说明在控件下方，与画布的「左对齐 210 标签列 + 说明在标题下」不合。现在整页只有这一个行原语，不是逐处手搓 | 记录（复核版本 v0.10.0） |
| E-11 | 开关尺寸随 MyGo `Switch`，未对齐画布 36×20 | 控件尺寸由主题与平台决定，强行包一层会丢焦点与键盘行为 | V7 点击可达即可，像素差异记在这里 |
| E-12 ✅ | ~~确认框与画布不同~~ | 已改 `u.DialogBase`：520 宽卡片、`--surface` 底、`--err` 描边按钮，焦点/Escape/dialog 角色由控件提供 | 关闭 |
| E-13 ✅ | ~~行标签单行~~ | 已按画布改成「标题 + 说明」两行，说明与标题共用左边缘 | 关闭 |
| E-14 | 关闭时地址行仍显示且可编辑 | 画布关闭态只画一行；不显示就没有入口改掉 7700 | 记录，行为优先 |
| E-15 | 窗口 < 1280 时收起右侧信息列 | 最小窗宽 1100 减去导航栏与内边距只剩 980，900 卡片旁边只有 64px，压不出可读的一列 | 仅收起，不压缩；V9 断言 |
| E-16 | 「源地址 OA」是画布外的第 11 行 | 画布为 Agent 分组而画；`validate()` 会解析 OA，删行等于留一个改不了的参数 | 记录，行为优先 |
| E-17 | 参数集行多一个「删除」按钮 | 画布只画 select + 另存为；删除是 F1.5 的既有能力，删掉就是功能回退 | 记录，行为优先 |
| E-18 | 状态行「已运行 mm:ss」在两帧之间不自动走字 | 没有为它开每秒一帧的定时器；下一次重绘时更新 | 记录，不为此加帧 |

## 7. 维护约定

1. 改画布 token → 先跑 `go test ./ui/`，红了就说明代码没跟上。
2. 改代码颜色 → 只改 `paletteFor`，禁止在视图里写死 `#rrggbb`。
3. 新增角色 → 先加 `board.css` 的 token（亮暗各一条），再进本表，再进 `palette`。
4. 暗色只从 `.dark` 取，不许从亮色推导。
