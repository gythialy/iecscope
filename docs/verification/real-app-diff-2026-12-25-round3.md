# 真机 vs 设计稿 · 逐屏视觉验收（2026-12-25 · 第 3 轮 / Evaluator 严格整体验收）

- **角色**：Evaluator，只读对比。**没有改** 源码 / 契约 / 画布 / 台账，没有 commit。
- **规矩**：FLOW 24（三层固定顺序）· 35（只有 pass / fail，缺证据即 fail）· 36（特例只能用户批）· 37（问题按归属判定）· 29（同一尺度只存一处）。
- **结论：fail**（第 1 层不通过；第 2、3 层按规矩不进入，参考信息见文末）。
- 上一轮：`docs/verification/real-app-diff-2026-12-25-round2.md`（保留，不改）。

---

## 0. 本轮证据怎么来的（可复跑）

```sh
make app                                        # build/darwin-arm64/iecscope.app，14:39:36 签名
python3 tools/realapp/sample/fixture.py         # 夹具根 build/real-app/sample-home
python3 tools/realapp/capture.py                # 12 张真机帧 + capture.json（06:40:40Z）
PLAYWRIGHT_DIR=$HOME/.cache/pw node build/real-app/render-boards.mjs \
  Instances-A.dc.html Overview-A.dc.html Telegrams-A.dc.html Objects-A.dc.html \
  Workspace-A.dc.html Files-A.dc.html Settings-A.dc.html   # boards/*.png，14:47 重出
PLAYWRIGHT_DIR=$HOME/.cache/pw node build/real-app/compare.mjs side <board> <real> <out>  # 14:48 重出
```

- 真机帧：`build/real-app/{instances,overview,telegrams,objects,objects-selected,commands,files,settings,overview-live,telegrams-live,files-failed,overview-live-station}.png`（12 张，`capture.json` `generated_at 2026-12-25T06:40:40Z`）。
- **量法（本轮先校准）**：本轮 `pixel_size` = **2880×1722（2x）**，不是 1x。`kCGWindowBounds` 报 1416×847（比真窗口小 20 多 px，单测口径见 `tools/realapp/README.md`），PNG 实际是 **1440×861 点**。所以**点 = px / 2**；`measure.mjs` 用 `scale=2`。顶栏 0–44 + 工具条 44–84 实测与契约 `topbarHeight 44 / stripHeight 40` 对齐，原点无偏移。
- **`capture.json` 的 `scale` 字段与实际不符（新发现，工具侧）**：脚本硬编码 `"1x: one PNG pixel is one point (the window capture is 1440x900, not 2880x1800)"`，而本轮每张图都写着 `pixel_size [2880,1722]`；`capture.py` 顶部 docstring 同样还写「1x」。README 的「按 pixel_size 换算」写对了，落盘的 `scale` 字段与 docstring 是错的 —— 下一位按 `scale` 字段量的人会差一倍。证据：`build/real-app/capture.json`（`scale` 与 `shots[].pixel_size` 互相矛盾）、`tools/realapp/capture.py:22-32,589`。
- 本轮自建的只读小工具（在 `build/real-app/`，被 `.gitignore` 覆盖）：`diff2.mjs`（两帧逐像素差，报 bbox 与分带计数）、`probe_objects.py` / `probe2.py` / `probe_ax.py` / `probe_files.py` / `probe5.py`（点击探针）。

---

## 1. 上一轮 8 条高阻塞的现状（逐条复核）

| # | 项 | 本轮实测 | 判定 |
| --- | --- | --- | --- |
| **2-4** | 概览键值卡行高 / 标签列 150 / hairline | `overview.png` col@x=2200（2x）：卡内 hairline `#dce3e7` 落在 **161.5 / 201.5 / 241.5 / 281.5 / 321.5 / 361.5 / 401.5 / 441.5 / 481.5** → **40.0pt/行 + 1px hairline**；`boards/Overview-A.png` col@1100：208/251/291/331/374/417/457/500 → ≈41pt。契约 `geometry.kvRowHeight = 40`、`kvLabelWidth = 150`，`ui/type.go:34-35` 两个常量都在，`TestContractGeometry` 断言 40/150 | **符合**（画板 ≈41 是契约 note 里写明的取整差，设计侧已定；实机 40 = 契约值） |
| **6-1** | 文件屏整屏骨架（卡片壳） | `files.png` col@x=2000：**96.0pt 有 `#dce3e7` 卡描边**，97 起白底；`boards/Files-A.png` col@1000：96.0pt `#6a757b`（同位置）。真机中栏从裸页面变成一张卡片，右栏三卡独立 | **结构符合**（描边色角色仍差，见 §3 的 0-4/2-5） |
| **6-2** | 文件屏表单行 | `files.png`：`IOA [1] 目录 […] 文件 […] 列目录 下载 上传` 一行，在卡片内、卡头之下；`boards/Files-A.png` 同形态 | **符合** |
| **6-5** | 传输参数 / 当前失败 / 回放 三卡在右栏 | `files.png` 右栏 1035–1425：三张独立卡（传输参数 / 当前失败 / 回放）；画板 `Files-A.png` 同为三卡 | **符合** |
| **6-3** | 卡头 chip + 卡片内按钮归位 | 卡头有 `文件传输` + `全部方向` chip；`列目录/下载/上传` 回到表单行；`重试该段` 回「当前失败」卡 | **部分**（卡头右侧按钮形态不同，见 §3） |
| **3-1** | 报文筛选条结构 | 画布已改：`Telegrams-A.dc.html:108,112,115,117` = CA / IOA 输入框 + COT 七段快选 + `高级过滤 · 0` + `命中 4 812 / 50 000` + 暂停/清空，与实现同构 | **符合**（画板侧已收口；见 §3「COT 快选无 step」已由 S19.7 补上） |
| **4-6** | 对象屏右栏检查器（选中分支） | **仍无证据，且本轮查出真机侧是死按钮**：`objects-selected.png` 与 `objects.png` 逐像素比对，**差异只有 5137 px，全在 y 1686–1707px 的状态栏时标带**（`diff2.mjs`）→ 行没被选中。见 §2.1 | **不符合（高，新根因）** |
| **7-10** | 设置窗高三个值 | 画板 `Settings-A.dc.html:42` 已改 `height:700px`；真机 `settings.png` = 760×732（内容区 700 + macOS 标题栏 32），契约 `settingsWindowH = 700` | **符合** |
| **7-6** | `104 从站的主站上限` 描述文案 | `ui/settings_window.go:399` 已传 `i18n.T(l, i18n.SettingsMasterCeilingWhy)`；`settings.png` 标签下可见「1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。」 | **符合**（步进器形态残，见 §3） |
| **7-5** | 导航字号 | `ui/settings_window.go:302` 已改 `s.FontSize(typeBody)`（14），与画板 `.navitem{font-size:var(--fs)}`、契约 `typography.name 14` 一致；`settings.png` 导航文字明显大于上一轮 | **符合** |
| **1-15** | 侧栏实例图标 | 真机侧栏四行（RTU-2 / RTU-3 / RTU-1 / SITE-A）**统一文件夹 glyph**（`objects.png` 侧栏裁切）；画布 21 块板 `iconClient` 出现次数 = **0**（`grep -c iconClient *.dc.html` 全 0），`ui/sidebar.go` 的角色分支已删 | **符合** |

**小结**：上一轮 8 条高阻塞里 **7 条已消除**（2-4 / 6-1 / 6-2 / 6-5 / 3-1 / 7-10 / 7-6 / 7-5 / 1-15），**4-6 仍未消除**，并且这次查出了它的真根因（下一节）。

---

## 2. 本轮新发现（高）

### 2.1 【高】真机上「工作区面板正文里的控件」点了没反应（不是夹具坐标问题）

`objects-selected` 与 `objects` 画面相同，developer 自报「点表行点了没选中」。本轮把它查清了：

**结论：不是夹具坐标问题，是实现（渲染命中）问题。**

证据链（可复跑）：

1. **坐标是对的** —— `build/real-app/probe_ax.py` 用 `AXUIElementCopyElementAtPosition` 问 macOS 点下面是什么，在本轮同一次启动里拿到
   `(600,241) -> role=AXButton title='点位 1001'`、`(600,271) -> AXButton title='点位 1002'`、`(1230,186) -> AXButton title='保存为点表'`。
   像素侧也一致：`measure.mjs col@1800` 得出第一段点表行区 **225–405pt（6 行 × 30pt）**，241pt 正落在第一行。
2. **同一个窗口里，工具条 / 侧栏 / 视图页签的点击是有效的**（本轮导航就是靠它们走到的 objects、files 屏；回环轮 `连接` / `总召` 也在工具条上，链路起来了）。
3. **面板正文里的控件一律无效**（本轮探针，每次点击后 1.2s 截图逐像素比对，只有状态栏时标变）：
   - `objects` 点表行：`(600,241) (500,241) (700,241) (800,241) (600,230) (600,236) (600,246) (600,252) (600,271) (600,211) (600,201) (600,261)` —— **12 个点全部无变化**（`probe_objects.py` + `diff2.mjs`）。
   - `objects` 卡内搜索框 `(950,156)` 点进去再键盘打 `1001` —— **无变化**（`probe5.py`）。
   - `files` 卡头 `全部方向` chip `(288,112)`、卡头导出图标 `(965,115)` —— **无变化**（`probe5.py`）。
   - `files` 表单行 `列目录 (857,149)` / `下载 (924,149)` —— **无变化**，等 0.6s 与等 3s 都一样（`probe_files.py`：`0-base` vs `2-list-3s` vs `3-download-3s` 差 0 px，除时标）。
   - 命中自检：点 `objects` 右栏 `保存为点表 (1230,186)` 有变化，但变的是按钮自身那一带（160–220pt，1417+27575+9958 px）——**是焦点/悬停外观，不是导出动作**（导出提示行在 250pt 一带，未出现）。也就是「能 hover，不能激活」。
4. **Tester 里同一个行是通的**：`go test ./ui -run TestObjectInspectorForces -count=1` → `ok`（1.1s）；该测试按 `MyGo` 的 `Tester.Click`（`ui/tester.go:591`，走 `hit()`/`pressTarget()` 真命中测试）点 `点位 1001`，随后断言右侧出现 `强制… / 取消强制` 与 `选中 1001 · `。
   → 控件树对、命中对、handler 对，**只有真机（WKWebView）点不动**。

**影响**：4-6 的选中帧做不出来（本轮第三次尝试）；6-6 的失败传输帧也做不出来（见 2.2）；更深的影响是**工作区四屏的正文控件在真机上按不动**（点表行、卡内搜索、文件卡头与表单行按钮、文件卡内导出图标），这是比「缺一帧证据」严重得多的行为缺陷。

**判定人**：`developer`（渲染/事件命中层，`ui/panels.go:922` 的 `OnClick` 在测试里生效、真机不生效）。夹具坐标不改，`OBJECTS_ROW (600,241)` 是对的。建议下一位先看 `u.ScrollView()` / 卡内子树的命中与 `pointer-events`，或看 mygo web 渲染层对 pane 正文容器的处理；`capture.py` 的 `--only` 已够用，不需要动坐标。

### 2.2 【高】`files-failed` 帧是空的（6-6 失败态无证据）

- `files-failed.png`（回环轮，RTU-1 已连、顶部是 `断开`）：结果表 **0 行**（`共 0 个文件 · 完成 0 · 失败 0`），`当前失败` 卡只有 `重试该段` 按钮，无失败描述。
- 而 `capture.json` 的 `notes` 写着 `{"kind":"file-transfer","step":"refused","records":2}` —— **记录数与画面矛盾**，这条 note 不能当证据。
- 根因与 2.1 同源：`列目录` / `下载` 的点击没有生效（`probe_files.py` 证明点击前后像素零差）。即便点击生效，站端无 FileProvider 的否定确认也应当落一条结果行 —— 但**没有证据**就只能是 fail（规矩 35）。

**判定人**：先 `developer`（同 2.1），复跑后再看 `operator` 的夹具是否要补更多记录。

---

## 3. 上一轮中 / 低项仍未收敛（逐条带证据）

| # | 项 | 画板 | 真机 | 判定 |
| --- | --- | --- | --- | --- |
| 0-4 / 2-5 | 描边角色互换 | 卡片描边 `#6a757b`（`Files-A.png:96`、`Overview-A.png:165`） | 卡片描边 `#dce3e7`（`files.png:96.0pt`、`overview.png:161.5pt`） | **不符合**（`--line` vs `--hairline` 角色未定 → designer + developer） |
| 0-5 / 1-14 | 五块板缺 `list.assets`（资产库入口） | `Instances-A / Overview-A / Telegrams-A / Objects-A / Files-A` 里 `资产库`/`list.assets` 命中数 **全 0**（grep -c），本轮画布未改 | 真机每屏左下都有 `资产库`（`objects.png` / `files.png` 左下） | **不符合**（画板过期 → designer） |
| 7-4 残 | `.navitem.on` 无 CSS 规则 | `ui.css` 里 grep `navitem.on` = **0 命中**，画板选中项仍是普通 `--text` | 真机主色文字 + 主色图标 | **不符合**（画板缺规则 → designer） |
| 6-3 残 | 卡头右侧按钮形态 | 画板 `导出` / `清空` 两个**文字钮**（`Files-A.png` 卡头右） | 真机两个**图标钮**（下载图标 + 垃圾桶图标，`files.png` 卡头右 955 / 990） | **不符合**（designer vs developer 二选一） |
| 6-6 残 | 「共 N 个文件 …」汇总行的位置 | 画板在**卡片底部**（`Files-A.png` y≈833，与 `共 8 个文件 · 完成 5 · 传输中 1 · 排队 1 · 失败 1（可续传）` 同处） | 真机贴在**表头下面**（`files.png` y≈276 `共 0 个文件 · 完成 0 · 失败 0`），卡片底部是空的 | **不符合** |
| 7-6 残 | 步进器形态 | 画板单个描边步进器 `[− 16 +] + 个` | 真机 `[16] [−] [+]` 三个分开的框 + `个` + `↑ 1–64` | **不符合**（designer 定形态 / developer 落） |
| 2-2 | 工具条页签轨道宽 | `boards/Overview-A.png` row@51 `#eef2f5` run = **300–508 = 209pt** | `overview.png` row@102（2x）run = **639–1175px → 268pt** | **不符合**（差 ~59pt；契约 `segMinWidth 64` 画板未落 → designer） |
| 4-1 / 4-2 / 4-3 / 4-4 / 4-5 / 4-7 | 对象屏：类别行无图标、名称截断、`0.9799798…`、类型全名、表内组头、状态行 | 画板有图标 / 全名 / 2 位小数 / `NA_1` 短后缀 / 组头在 chip / 无状态行 | `objects.png` 全部与画板相反（本轮照片上肉眼可核：`断路器合…1001`、`0.9799798…`、`M_SP_NA_1`、表内 `M_SP_NA_1 1001–1006` 组头、表上方 `尚未应答总召`） | **不符合**（同上一轮，未修） |
| 1-1..1-13 / 2-3 / 2-6 / 2-10 / 3-3..3-8 / 5-1..5-5 | 上一轮 §2.2 的其余文案 / 结构差 | — | **本轮未复核**（步数有限，只复核了高阻塞与四个有画的屏） | 继承上一轮**不符合**（规矩 35：缺证据即 fail，不能当已修） |

---

## 4. 夹具缺口（不计实现缺陷，本轮部分已补）

- 已补：objects 未选中 / 选中两帧（选中仍空，见 2.1）、files-failed 帧（仍空，见 2.2）、`pixel_size` 字段、`--only`。
- 仍缺：8 条主站连接、AO/DO 进模拟器、点表 3 块 2 规则、3 个未在点表的 IOA、总召后的时标/品质/COT/更新、101 串口 pty、8 条文件传输 + 失败段、实例列表 5 行 5 态 + 到顶、连续流量数值、设置四页逐页抓图、实例目录名用实例名。
- 工具侧新增一条：`tools/realapp/README.md:66` 写着「⚠ 本轮按下没生效，见「限制」第一条」，但 §「限制与没做到的」第一条是「主站工具条之外的按钮没点」，**指向对不上**；另外 `capture.json` 的 `scale` 字段与 `pixel_size` 自相矛盾（见 §0）。

---

## 5. 第 1 层结论

**fail。**

- 8 条高阻塞：**2-4 / 6-1 / 6-2 / 6-5 / 3-1 / 7-10 / 7-6 / 7-5 / 1-15 已符合**（逐条证据在 §1），**4-6 仍不符合**。
- 新发现两条高：**§2.1 工作区面板正文控件在真机上按不动**（不是夹具坐标问题；Tester 能过、真机不能）、**§2.2 files-failed 帧空 + capture.json 的 records=2 与画面矛盾**。
- 中项仍有 8 条未收敛（§3），另有上一轮 §2.2 的 30 余条本轮未复核，按规矩 35 一律计入不符合。
- 按规矩 36：「已排下一批」不是放行理由；本轮 `docs/design/decisions/2026-12-26-batch-2-finalization.md` 是设计侧定稿、不是用户原话特例文件，4-6 / 6-6 也不能据此豁免。

第 2 层（Tester 帧）与第 3 层（单元测试 / 机器门禁）因第 1 层不通过 **不进入**；参考信息见 `docs/verification/07-evidence.md` 第 3 轮小节。

---

## 6. 下一步建议

1. **`developer`（最高优先）**：定位 §2.1 —— 真机工作区面板正文里的点击不激活（点表行 `ui/panels.go:922`、文件卡头 `ui/files.go:138-158`、表单行 `ui/files.go:161-196`、卡内搜索框）。判据：修好后 `objects-selected.png` 与 `objects.png` 的差异必须出现在右栏（`选中 1001 · ` + 值/来源/品质/COT/更新 + 强制…/取消强制），`files-failed.png` 必须出现结果行与「当前失败」描述。
2. **`operator`**：修 `capture.json` 的 `scale` 字段与 `capture.py` docstring（按 `pixel_size` 写实际比例）；修 README 那句对不上的指引；复跑 `capture.py` 后把 `notes` 里的 `records` 与实际画面一致（现在是 2 vs 0）。
3. **`designer`**：0-5/1-14（五块板补 `list.assets`）、7-4 残（`ui.css` 补 `.navitem.on`）、0-4/2-5（`--line` / `--hairline` 角色定死）、2-2（`segMinWidth` 落到画板）、6-3 残（卡头两个按钮：文字还是图标）、6-6 残（汇总行位置）、7-6 残（步进器形态）。
4. **`product-manager`**：上一轮 §2.2 的 30 余条（1-x / 2-x / 3-x / 5-x）需要一轮专项收口；本轮只复核了高阻塞与有画的四屏，其余一律按未修计。
5. 修完按 FLOW 24 顺序重跑三层；07 填 `done` 前按规矩 35 逐条回查。
