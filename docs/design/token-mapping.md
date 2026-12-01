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
只有一个槽，没有容器对——见 E-2。

## 4. 尺寸与字号

| 角色 | 画布 | 平台表达 | 验证 |
| --- | --- | --- | --- |
| 导航栏宽 | 72 | `railWidth` | V3 |
| 连接条高 | 44 | `stripHeight` | V3 |
| 表格行高 | 30 | `rowHeight` | V3 |
| 状态栏高 | 28 | `statusHeight` | V3 |
| 正文 | 13 | `typeBody` | V3 |
| 次要/标签 | 12 | `typeLabel` | 目视 + E-3 |
| 标题 | 15 | `typeTitle` | 目视 + E-3 |
| 数据列 | 12（SF Mono） | `dataCell()`：`.Font("monospace")`；值本身（如「合」）仍用 UI 字体 | V5 |
| 圆角 | 12 卡片 / 8 控件 / 999 胶囊 | `Theme.Radius` + `.Radius()` | 目视 |
| 间距基准 | 4 | `.Gap()` / `Theme.Spacing` | 目视 |

## 5. 验证方法

| 编号 | 方法 | 覆盖 | 现状 |
| --- | --- | --- | --- |
| V1 | `ui/token_test.go` · `TestPaletteIsTheCanvas` | 16 个颜色角色 × 两方案逐值等于 `board.css` | ✅ 已建（并已抓到一处漂移） |
| V2 | `ui/token_test.go` · `TestTextPairsStayAboveAA` | 16 组文字对 × 两方案 ≥ 4.5:1 | ✅ 已建 |
| V3 | `ui/token_test.go` · `TestScaleMatchesTheCanvas` | 画布定死的 5 个尺度 token | ✅ 已建 |
| V4 | golden 图快照（`ui.NewTester` + 逐像素比较） | 布局回归，不靠人眼 | ⬜ 待建 |
| V5 | 单次人工截图验收 | 整体观感、主题切换 | 每个交付一次 |
| V6 | 行为断言（`internal/**` 单测） | 颜色之外的「数字对不对」 | ✅ 部分（config 8 / ledger 4 / objects 3 / session 10） |

V1–V3 读的是画布文件本身，不是复制的常量表，所以它们同时是
design-system-drift 的自动化版本。

## 6. 例外与原因

| 编号 | 例外 | 原因 | 现状 |
| --- | --- | --- | --- |
| E-1 | `--surface-3`（按压态）已映射，视图未使用 | 目前没有需要按压反馈的控件；MyGo 的 `Button` 自带悬停态 | 保留槽位，用到再取 |
| E-2 | `--primary-container` / `--secondary-container` 等 6 个容器 token 未映射 | MyGo `Theme` 每角色一槽，无 container/on-container 对；当前没有 chip/banner 类色块 | 用到时以 `palette` 增字段解决，不改 Theme |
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

## 7. 维护约定

1. 改画布 token → 先跑 `go test ./ui/`，红了就说明代码没跟上。
2. 改代码颜色 → 只改 `paletteFor`，禁止在视图里写死 `#rrggbb`。
3. 新增角色 → 先加 `board.css` 的 token（亮暗各一条），再进本表，再进 `palette`。
4. 暗色只从 `.dark` 取，不许从亮色推导。
