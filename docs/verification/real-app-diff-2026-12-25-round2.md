# 真机 vs 设计稿 · 逐屏视觉验收（2026-12-25 · 第 2 轮 / Evaluator 严格整体验收）

- **角色**：Evaluator，只读对比。**没有改** 源码 / 契约 / 画布 / 台账，没有 commit。
- **规矩**：FLOW 24（三层固定顺序）· 35（只有 pass / fail，缺证据即 fail）· 36（特例只能用户批）· 37（问题按归属判定）。
- **结论：fail**（第 1 层「整机整体对比」不通过；第 2、3 层按规矩不进入，见文末）。
- 上一轮报告：`docs/verification/real-app-diff-2026-12-25.md`（保留，不改）。

---

## 0. 本轮证据怎么来的（可复跑）

```sh
make app                                        # build/darwin-arm64/iecscope.app，13:50:14 签名
python3 tools/realapp/sample/fixture.py         # 夹具根 build/real-app/sample-home
python3 tools/realapp/capture.py                # 10 张真机帧，13:50:43–13:51:04
PLAYWRIGHT_DIR=$HOME/.cache/pw node build/real-app/render-boards.mjs \
  Instances-A.dc.html Overview-A.dc.html Telegrams-A.dc.html Objects-A.dc.html \
  Workspace-A.dc.html Files-A.dc.html Settings-A.dc.html
PLAYWRIGHT_DIR=$HOME/.cache/pw node build/real-app/compare.mjs side <board> <real> <out>
```

- 真机帧：`build/real-app/{instances,overview,telegrams,objects,commands,files,settings,overview-live,telegrams-live,overview-live-station}.png`（10 张，`capture.json` 记录 `generated_at 2026-12-25T05:51:04Z`）。
- **本轮重出**（上一轮的 `boards/*.png` 11:17、`compare-*.png` 11:20 已过期 —— 画布在 12:25 / 13:49 又改过）：`build/real-app/boards/*.png` 13:51:33–13:51:37、`compare-*.png` 13:51:44–13:51:51。**上一轮报告引用的并排图与当前画布不同源**，本轮一律以 13:51 的产物为准。
- 量法：本轮 `capture.py` 落的是 **1x**（`instances.png` = 1440×900，不是上一轮的 2x 2880×1800），所以 `measure.mjs` 用 `scale=1`，1px = 1pt。顶栏 0–44 + 工具条 44–84 的实测与契约 `topbarHeight 44 / stripHeight 40` 对齐，原点无偏移。
- 新增两个只读小工具（在 `build/real-app/`，被 `.gitignore` 的 `build/` 覆盖，不入库）：`render-boards.mjs`（重渲染画板）、`runsof.mjs`（按颜色找横向/纵向连续段，用来量轨道宽度）。

---

## 1. 本轮**已修**（逐条带证据，不算 fail 项）

| # | 项 | 证据 | 判定 |
| --- | --- | --- | --- |
| 2-1 | 工具条底色 `surface-2` → `surface` | `overview/telegrams/objects/commands/files.png` col@x=1000：y 0–84 全是 `#ffffff`（工具条带已变白）；`boards/Overview-A.png` row@64 轨道 `#eef2f5` 可见（`zoom-overview-toolbar.png` 两侧都有轨道） | **符合** |
| 3-2 | 空账本表头贴顶 | `telegrams.png`：表头 `时间 向 # 类型 COT CA IOA 长度 摘要` 在 y≈91–99，紧跟筛选条下（`compare-telegrams.png` 右侧） | **符合** |
| 7-1 | 设置页标题 + 副标题 | `settings.png`：`网络` + `全局设置。「保存」后生效，不需要重启；「取消」放弃本次改动。`（`compare-settings.png` 右）。实现：`ui/settings_window.go:336-350 settingsPageHead`，契约 observable `Settings.Page.Title` | **符合** |
| 7-2 | `重连` 组补两行 | `settings.png`：`掉线后自动重连`（开/关）、`退避上限`（30 秒）、`重连后重放初始化`（重放/跳过）三行齐；实现 `ui/settings_window.go:431-486` | **符合** |
| 7-3 | 组卡从 sunken 填底 → 描边卡 + 组标题分隔线 | `zoom-settings-conn.png`：「连接」带 + 下方 1px 分隔线 + 白底描边卡；实现 `ui/settings_window.go:381-393 settingsGroup` → `surfaceCard` + `BorderWidth(0,0,1,0)`。**方向已修**，剩底色/描边色差（见 2-5 类） | **部分**（余项见 §2） |
| 7-4 | 导航选中态去掉 `secondary-container` 填底 | `zoom-settings-nav.png`：真机 `网络` = 主色文字 + 主色图标，无底块。**但画板 `.navitem.on` 根本没有样式规则**（`ui.css:463` 只有 `.navitem`），画板里选中项是普通 `--text` 色 → 选中态在画板上看不出来。这条现在是**画板缺规则** | **部分**（余项见 §2） |
| 7-6 | 单位 `个` | `zoom-settings-conn.png`：数值框右侧有 `个`（`ui/settings_window.go:419-421`） | **部分**（控件形态 + 描述文案缺失，见 §2） |
| 1-4 | 侧栏 `+` 加描边圆角方框 | `zoom-instances-side.png` 两侧都是 20×20 描边圆角方框 | **符合** |
| 2-7 | 状态栏印时标值 | `zoom-overview-clock.png` 真机 `时标 UTC 05:50:44`、`zoom-instances-clock.png` `时标 UTC 05:50:43`（上一轮只有 `时标 UTC`） | **符合** |
| 0-6 / typography 八档 | 契约 ↔ 实现对齐 | `docs/design/contract.json` `typography` = pageTitle 17 / title 15 / name 14 / body 14 / data 12 / caption 12.5 / hint 11 / label 11；`ui/type.go:12-21` 逐档一致，无第三处 | **符合** |

---

## 2. 本轮**仍不符合**（每条都是 fail 理由）

### 2.1 上一轮「高阻塞 6+1」的现状

| # | 项 | 画板 | 真机 | 判定 | 判定人 |
| --- | --- | --- | --- | --- | --- |
| **2-4** | 概览键值卡行高 | `Overview-A.png` col@x=700：卡内 hairline `#ccd0d2` 落在 **208 / 251 / 291 / 331 / 374 /417 / 457 / 500** → **40–43pt/行（≈41）**，带分隔线 | `overview.png` col@x=1100：卡 **162–360 = 198pt / 8 行 = 24.75pt**，**卡内 0 条分隔线** | **不符合** | designer（PM 已列「下一批不做」→ 规矩 35：不得用「已排期」放行；要留必须走规矩 36 用户特例） |
| **6-1** | 文件屏整屏骨架 | `Files-A.png` col@x=700：卡描边在 **y=96 `#6a757b`**；`Files-A.dc.html:12 .fmain{background:var(--surface);border:1px solid var(--line);border-radius:var(--r-card)}` | `files.png` col@x=1000：**84–872 之间没有任何卡片描边**（只有 872 的状态栏 hairline）；真机是裸页面 + 三段堆叠 | **不符合** | designer + PM（PM 列「下一批不做」→ 同上） |
| **3-1** | 报文筛选条结构 | `Telegrams-A.dc.html`：4 个 chip（CA 1 / IOA 全部 / 全部方向 / 主站-1）+ `命中 4 812` `账本 50 000` + 3 个图标钮 | `telegrams.png`：两个文本输入框（CA / IOA）+ COT 七段（全部 6 7 3 20 10 44–47）+ `高级过滤 · 0` + `命中 0 / 0` + `暂停` / `清空` 文字钮 | **不符合**（结构级） | designer + PM |
| **4-6** | 对象屏右栏检查器 | `Objects-A.dc.html`：选中态检查器（选中 2004 · 无功功率 + 值/来源/品质/COT/更新/时标 + 强制/取消强制 + 本类别块 + 导出） | `objects.png` 右栏只有「导出」卡（保存为点表 / 导出 CSV）。**源码里 `a.inspector` 只被 `ui/view.go:1506`（报文视图）调用，对象视图没有检查器**；`capture.json` 10 张帧里也**没有一张 objects 选中帧** | **不符合 + 缺证据** | PM（功能缺口）+ developer（补选中帧工具）。若 PM 认定检查器不在本期范围 → 走 01 范围变更 / 规矩 36 |
| **3-2** | 空账本表头贴顶 | — | — | **已符合**（见 §1） | — |
| **2-1** | 工具条底色 | — | — | **已符合**（见 §1） | — |
| **7-1/7-2** | 设置页头 / 重连两行 | — | — | **已符合**（见 §1） | — |
| **6-2** | 文件屏表单区 | `Files-A.dc.html:128-137` **已补画**（IOA / 目录 / 文件 + 列目录 / 下载 / 上传） | 真机有同三项 + 同三个钮 | **画板已补齐**，但表单行在画板上属 `.fmain` 卡内、真机在裸页面 → 随 **6-1** 一并**不符合** | designer |

### 2.2 上一轮「中 / 低」仍未收敛（逐屏）

**全局**

| # | 项 | 画板 | 真机 | 判定 |
| --- | --- | --- | --- | --- |
| 0-4 / 2-5 | 分隔线与描边的**深浅角色两侧相反** | 卡片描边 `#ccd0d2`/`#6a757b`；侧栏右边框 `#dbe3e8`（`Overview-A.png` row@400：239） | 卡片 hairline `#dbe3e8`；侧栏右边框 **`#6a757b`**（`overview.png` row@400：240） | **不符合** —— `--line`(outline `#6a757b`) 与 `--hairline`(hair `#dce3e7`) 的角色在两处互换。判定人 designer（token 角色）+ developer（取用点） |
| 0-5 / 1-14 | 侧栏底 `资产库` | `Instances-A / Overview-A / Telegrams-A / Objects-A / Files-A` **都没有** `list.assets`（只有 `Workspace-A` 有） | 五屏都有（`compare-*.png` 左下角） | **不符合**（画板过期） → designer |
| 2-2 | 工具条页签轨道宽度 | `.seg{padding:0 12px}`；`runsof row@51 #eef2f5`：轨道 **253–509 = 256pt** | 轨道 **257–588 = 331pt**（差 **+75pt**，每段宽约 14pt） | **不符合**。真机按契约 `geometry.segMinWidth 64`，画板没有这条 → 契约↔画板不一致，designer |

**instances（`instances.png` ↔ `Instances-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 1-1 | 顶栏 `实例列表` | `实例` | 不符合 |
| 1-2 | `实例 5 / 10` | `实例 4` | 不符合 |
| 1-3 | 无页头带，`--bg` 直接铺 | 44–84 一条 **40pt `#eef2f5` 带**（`instances.png` col@700） | 不符合 |
| 1-5 | `.side-card .name` 12.5/650、meta 10.5（`board.css:161-168`） | `typeName` 14/600 + `typeHint` 11（`ui/sidebar.go`）；**契约 `typography.name = 14` 与画板相反** | 不符合 → designer（契约与画板先对齐） |
| 1-6 | `104 主站 · 192.168.5.10`、`101 主站 · ttyUSB0` | `104 主站 · 2404`、`101 主站 · /dev/ttyUSB0` | 不符合 |
| 1-9 | 7 行 + 底部「上限提示」块 | 9 行（多 `连接` / `规则` / `收发（窗口总量）`），无上限提示 | 不符合 |
| 1-10 | 无此标签 | `收发（窗口总` / `量）` **折成两行** | 不符合 |
| 1-11 | `装置 A · 32 点` | `装置 A · AI 5 · AO 2 · DI…`（省略号截断） | 不符合 |
| 1-12 | `2 / 16`、`inst-2` | `0 个主站已连接`、`~/.../inst-1` | 不符合 |
| 1-13 | 工作区式状态栏（`listening｜RTU-2 104 从站 · 2404｜2 个主站已连接｜CA 1 · K 12 · W 8 · T0 30s`） | 列表式（`4 个实例｜收发 0/0 · 错误 0 · 账本 0/50000 ‖ 数据根目录 …｜时标 UTC 05:50:43`） | 不符合（**画板错**：实例屏画了工作区状态栏）→ designer |
| **1-15（新）** | 侧栏实例图标**自相矛盾**：RTU-2（104 从站）文件夹、RTU-3（**同为** 104 从站）机架、RTU-1（104 主站）文件夹、SITE-A（101 主站）文件夹 | 按角色统一：从站=文件夹，主站=机架 | **不符合** → designer。证据 `zoom-instances-side.png` |

**overview（`overview.png` ↔ `Overview-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 2-3 | `RTU-2 / 主站-1` | `RTU-2 / 主站 1` | 不符合 |
| 2-6 | `CA 1` / `收发` / `账本 4 812 / 50 000` / `UTC 10:26:04` | `公共地址 CA 1` / `收发（窗口总量）` / `账本 0 / 50000` / `时标 UTC 05:50:44` | 不符合（文案 + 千分位 + 时标前缀） |
| 2-10 | `~/.../iecscope/RTU-2` | `~/.../iecscope/inst-1` | 不符合 |

**telegrams（`telegrams.png` ↔ `Telegrams-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 3-3 | 画板没有空态板 | 中间栏「还没有报文」与右栏「还没有报文」**同一句各出现一次** | 不符合 |
| 3-4 | 右栏 3 块（帧内容 / 字段解析 / 命令结果） | 有帧时多 `本会话` / `针对选中对象` 两块（`telegrams-live.png`） | 不符合（画板过期） |
| 3-5 | 每字段**两行**（灰标签在上、值在下） | 每字段**一行**（标签左、值右） | 不符合 |
| 3-6 | `.hexrow` 26px 高、7 字节一行 + 地址列 | 单行等宽串 + 浅底块 | 不符合 |
| 3-7 | 类型列纯等宽 | 类型后有浅底 pill | 不符合 |
| 3-8 | 无此提示行 | 有帧时 `总召完成 · N 个对象`（`telegrams-live.png`） | 不符合 |

**objects（`objects.png` ↔ `Objects-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 4-1 | 类别行有图标 + 计数右对齐 | 无图标，`AI 模拟量输入 5` 计数紧贴 | 不符合 |
| 4-2 | `断路器合` 全名（`colPointName 56` 不截） | `断路器合…1001` 省略号 + 与 IOA 列无间距 | 不符合 |
| 4-3 | `12.48`（2 位小数） | `0.9799798…` 贴到「来源」列 （浮点未格式化） | 不符合 |
| 4-4 | `NA_1 / NC_1 / NB_1` | `M_SP_NA_1 / M_ME_NA_1` 全名 | 不符合 |
| 4-5 | 表内**无**组头（块在 chip 里） | 表内插 `M_SP_NA_1 1001–1006`、`M_ME_NA_1 2001–2005` 组头，与 chip 双份 | 不符合 |
| 4-7 | 无状态行 | 表上方一行 `尚未应答总召` | 不符合 |

**commands（`commands.png` ↔ `Workspace-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 5-1 | `过程命令` + `单点遥控 · 先选中再执行` | `过程命令` + `关掉即直接执行` | 不符合 |
| 5-2 | 第 6 段 `读点位` | `读` | 不符合 |
| 5-3 | `选中 68 0E 02 00 …`（字节间有空格，前缀「选中」） | `选择 2D010600010089130081` / `执行 2D010600010089130081`（无空格，前缀「选择」） | 不符合 |
| 5-4 | 右栏常驻报文带筛选条 | 只有表头 + `账本 0 / 50000`，无筛选条 | 不符合（与 3-1 同源） |
| 5-5 | `发送到 主站-1` + `执行确认 ACT_CON · 10:24:38 · IOA 5001 合` | `发送到 —` + 一个无名圆点钮 + `计数器 · 参数` | 不符合 |

**files（`files.png` ↔ `Files-A.png`）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| 6-3 | 卡头 `全部方向` 是 chip，`导出`/`清空` 在卡头；`列目录`/`下载`/`上传` 在表单行；`重试该段` 在「当前失败」卡 | 一行 6 个平铺：`下载 上传 重试该段 导出 全部方向 清空` | 不符合 |
| 6-5 | `传输参数` 在**右栏独立卡**（`Files-A.dc.html` `.fside`） | 在**中间栏最底部**，无卡片边框（`compare-files.png` 右） | 不符合 |
| 6-6 | 独立「当前失败」卡 + `重试该段` | **没有失败态**（夹具无失败传输），`重试该段` 混在按钮行 | 不符合（实现缺展示位 + 夹具缺） |
| 6-4 | `结果` | `结果` | **已符合**（画板 2026-12-25 改列名） |
| 6-7 | 右栏 `回放` 卡 | 右栏 `回放` | **已符合**（画板已补 `回放` 卡） |

**settings（`settings.png` 760×732 ↔ `Settings-A.png` 画板内 760×622）**

| # | 画板 | 真机 | 判定 |
| --- | --- | --- | --- |
| **7-10（新）** | `.detail-win{width:760px;height:622px}`（`Settings-A.dc.html:47`）→ 板上窗口占 **139–761** | `settings.png` = **760×732**；契约 `geometry.settingsWindowH = 700` | **不符合** —— **同一个量三个值**（622 / 732 / 700），规矩 29「同一尺度只存一处」→ designer |
| 7-4 残 | `.navitem.on` **无 CSS 规则**（`ui.css:463` 只有 `.navitem`），选中项画成普通 `--text` | 主色文字 + 主色图标 | 不符合 → designer（补 `.navitem.on`） |
| 7-5 | `.navitem{font-size:var(--fs)}` = **14**；契约 `typography.name` 也写 `.navitem 14` | `typeData` = **12**（`ui/settings_window.go` `settingsNav`） | 不符合 → developer（应读契约） |
| 7-6 残 | 单个描边步进器 `[− 16 +]` + `个`；标签下有 `.why` 描述「1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。」 | `[16] [−] [+]` 三个分开的框 + `个` + `1–64`；**标签下没有描述行**（`settingsRow(p, i18n.SettingsMasterCeiling, "", …)`，`ui/settings_window.go:397`） | 不符合，且**描述文案是本轮新丢的**（上一轮还有） → developer（描述）+ designer（步进器形态） |
| 7-3 残 | `.grp:has(.grp-h){background:var(--surface-2);border:1px solid var(--line)}` | 白底 + `#dbe3e8` hairline | 不符合（底色 + 描边色，见 2-5） |

---

## 3. 夹具缺口（**不计为实现缺陷**，与上一轮 §10 一致，本轮未补）

8 条主站连接进 RTU-2（`connRowsShown=3` 折叠行）、AO/DO 进运行中的从站点表、点表 3 块 2 规则、3 个「站上有、点表没有」的 IOA、总召后的时标/品质/COT/更新、101 串口 pty、8 条文件传输记录 + 1 条失败段、实例列表 5 行 5 态 + 到顶（10/10）、连续流量数值（`1 284 / 2 016`、`4 812`）、设置四页各抓一张、**Objects 选中一行**、实例目录名用实例名。

---

## 4. 第 1 层结论

**fail** —— 上一轮 6 条高阻塞中 **2-1 / 3-2 / 7-1 / 7-2 已修**，**2-4 / 6-1(+6-2/6-5) / 3-1 未修且被 PM 列为「下一批不做」**，**4-6 既未实现也无法验证（无选中帧）**；此外还有 §2.2 的 30+ 条中/低级画板↔实现偏差，以及本轮新发现的 1-15、7-10、7-6 描述回归、7-5 违反契约。

按规矩 35：「已排期 / 下一批不做」不是放行理由；按规矩 36：要留到下一批，必须由用户原话批准的特例文件（`docs/product/decisions/<日期>-<slug>.md` 或 `docs/design/decisions/`），本轮**没有**这样的文件。

第 2 层（`make visual` 逐帧目视）与第 3 层（单元测试 / 门禁）因第 1 层不通过 **不进入**；参考信息见 `docs/verification/07-evidence.md` 本轮小节。
