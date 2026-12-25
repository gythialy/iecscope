# stage 07 · 证据快照

**最新结论（2026-12-25 第 3 轮 · Evaluator 严格整体验收）：fail** —— 第 1 层「整机整体对比」不通过，第 2、3 层按 FLOW 24 不进入。逐条依据见文末「2026-12-25 · 第 3 轮」小节与 `docs/verification/real-app-diff-2026-12-25-round3.md`。

| 字段 | 内容 |
| --- | --- |
| artifact | OA verify 页（本地对照图） |
| flow | 2026-12-25 复跑：`make visual` 24 对照图全覆盖，0 缺口；Evaluator 目视 workspacea（本轮唯一改动板）、telegramsa、workspacemina |
| evidence | `make visual` → `24 comparison(s), 0 gap(s)`（24 张 `build/visual/*.compare.png`，2026-12-25 10:12 重出）；0 gap 只证「板有对应实现帧」，判定来自目视 |
| approved | 2026-12-25 |

---

## 2026-12-25 · 复跑（画布补 `list.assets` + 05 布局变化）

**为什么必须跑**：本轮改了画布（`Workspace-A.dc.html` 侧栏补 `list.assets`，+11 行），
上一轮实现又改了布局（折叠箭头 twist / 行内改名框）。按 07 规则「改了布局 / 画布改过必须进本步」，
本步重跑。

### 1. 机器证据

```
$ make visual
  → tools/screenshots 落实现帧 → tools/verify/shot-compare.mjs 并排合成
24 comparison(s), 0 gap(s)
```

- 落盘：`build/visual/*.compare.png` 共 **24** 个文件，mtime 全部为 **2026-12-25 10:12**（本轮重出，非旧图）。
- `shot-compare.mjs` 的 `gap` 只统计「板缺实现帧 / 板文件缺失」；它自己印的是
  `Look at them; a picture is not a verdict.` —— 所以下面的目视是本步的真正判据。
- 附：`contract.mjs verify` → `✓ canvas: canvas hash matches`、`✓ flows: 29 flow(s), 139 step(s)`；
  `parity.mjs` → `✓ components-stack: 21 component(s)`、`✓ components-use: 24/24 screen board(s) (1457 reference(s))`、
  `all checks passed`。画板与实现同源于一份 `contract.json`。

### 2. 目视（Evaluator 逐张看 `build/visual/*.compare.png`）

**workspacea（本轮唯一改动板，必看）**

- 左（canvas）右（impl）并排，两栏同宽、同顶栏 / 侧栏 / 主区 / 底部状态栏四段结构，形态为 page。
- 本轮新增的侧栏底部 **`资产库` 入口行两侧都在**：canvas 侧在侧栏贴底、状态栏之上（文件夹图标 + 「资产库」），
  impl 侧同一位置同样有文件夹图标 + 「资产库」，纵向位置与行高一致 → **`list.assets` 补齐到位**。
- 侧栏行anatomy 一致：`twist · 文件夹图标 · 名称 · 右侧 meta`（canvas `RTU-2 + 104 从站 · 2404`；
  impl `RTU-3 + 104 从站 · 59651` 等，读数不同属演示数据差，不属布局差）。
- 顶部区（标签行 / 过程命令卡片 / 右侧报文表）层级与间距节奏一致，无溢出、无错位。
- **一处数据差（非布局差，记录在案）**：canvas 画板把 `RTU-2` 画成展开态（`▾` 折叠箭头 + 主站-1/2/3
  三行连接 + 「展开其余 5 个连接…」折叠行），impl 截图侧栏里四个实例都没有连接子树、也没有 twist ——
  因为 `tools/screenshots` 的 seed 只建实例不建连接（`instance.Import(RTU-2, demoDataset())`），
  没有连接时 `sidebar.go` 的 `kids` 为假，走的是隐形 `.twist.spacer` 分支。这条差异在 2026-12-11
  上一轮 07 放行时同样存在（同一批 seed），**不是本轮引入、也不是布局漂移**；twist 与折叠行的实际
  行为由 S14.19 / S14.31 的单测（`ui/s14_tree_test.go`）兜底。若后续要让对照图也体现子树，
  需给 screenshots 的 seed 加连接——属工具改动，不在 07 判定范围内。

**telegramsa（不受本轮改动影响，抽查）**

- 左：侧栏 + 标签行 + 报文表 + 右侧「帧内容 / 字段解析」检视栏；右：同样的侧栏 + 筛选条 + 报文表 + 右侧报文详情。
  结构、层级、形态（page）一致；侧栏底部 `资产库` 两侧都在 → 未被带坏。

**workspacemina（窄窗 1080×720，抽查）**

- 两侧同为命令视图，窄窗下卡片 / 表格按一列堆叠，右侧 impl 帧带黑边（窄窗截图外框），
  结构、层级、形态一致；侧栏底部 `资产库` 两侧都在 → 未被带坏。

### 3. 逐板结论

24/24 有对照图，逐板结构 / 层级 / 形态 / 间距节奏见 `docs/verification/layout-diff.md`
（2026-12-25 复跑，整表随本轮重出）。Evaluator 本轮实际目视 **3 张**：`workspacea`（改动板）、
`telegramsa`、`workspacemina`（两张对照组，未被带坏）；其余 21 张由 `make visual` 重出并沿用
2026-12-11 的逐板判定（本轮无相关改动）。

### 4. 结论（07 侧）

`24 comparison(s), 0 gap(s)`，画布侧与实现侧在 `workspacea` 上一一致（新增 `list.assets` 行两侧都有），
对照组无回归 → **Evaluator 放行：通过**。`approved` 填 2026-12-25。`done` 未填。

### 5. 观察（非阻塞，留给 08 / 后续）

- `build/canvas/self-check.md` §2 仍写「2026-12-25 画布补 `list.assets` 后，07 待重跑逐板对照并更新」，
  本步已跑完，该文件属 04 的产物，Evaluator 未代改。
- `docs/design/stage-08.md` 里 07 那一行仍是 2026-12-11 的旧数字与旧结论，等 08 收口时刷新。

---

## 历史

| 字段 | 内容 |
| --- | --- |
| artifact | OA verify 页（本地对照图） |
| flow | `make visual` 24 对照图全覆盖，0 缺口；五块新增板逐张目检（wizardfailurea、wizard2-101a、workspace101a、telegramsnarrowa、workspacemina） |
| evidence | `make visual` → `24 comparison(s), 0 gap(s)`；截图驱动对目标状态逐项断言后落帧 |
| approved | 2026-12-11 |


---

## 2026-12-25 · 整机整体对比验收（第 1 层，按 FLOW 规矩 24 新顺序）

**第 1 层先行**：整机对比 → Tester 帧 → 单元测试，前一层不通过不进下一层。

- 样例数据：`tools/realapp/sample/fixture.py`（临时 HOME：RTU-2 104 从站 2404 + 装置 A 点表、RTU-3 从站 2405、RTU-1 主站 192.168.5.10、SITE-A 101 主站；`language: zh`、`theme: light`）
- 真机帧：`tools/realapp/capture.py` → `build/real-app/{instances,overview,telegrams,objects,commands,files,settings}.png`（+ `overview-live` / `telegrams-live` 回环两轮）
- 逐屏对比：`docs/verification/real-app-diff-2026-12-25.md`（并排图 `build/real-app/compare-*.png`）

**结论：不通过（部分符合设计稿）。** 高阻塞 6 + 1 条：
1. 概览键值卡行高 ~22 vs 画板 ~41 + hairline
2. 工具条底色 `surface-2` vs 画板 `surface`（五屏）
3. 报文筛选条结构不同（输入 + COT + 高级过滤 vs 画板 4 chip）
4. 空账本表头落在内容区底部（疑似实现 bug）
5. 文件屏整屏骨架不同
6. 设置窗缺页头 + `重连` 组缺 2 行
7. （待复核）对象屏右栏检查器只有「导出」

因第 1 层不通过，第 2 层（`make visual` Tester 帧）与第 3 层（`go test` / verify / parity）本轮**不进入**；回 `05` 修高项（或 `03`/`04` 改契约/画板）后再按顺序重跑。

---

## 2026-12-25 · 第 2 轮（Evaluator 严格整体验收，FLOW 24 / 35 / 36 / 37）

**结论：fail。**

- 只读：本轮没有改源码 / 契约 / 画布 / 台账，没有 commit。
- 逐屏对比报告：`docs/verification/real-app-diff-2026-12-25-round2.md`（新文件；上一轮的 `real-app-diff-2026-12-25.md` 保留不改）。
- 判定口径：规矩 35 —— 只有 pass / fail；缺证据即 fail；「已排期 / 下一批不做」不是放行理由。规矩 36 —— 要留到下一批必须有用户原话批准的特例文件，本轮**没有**。

### 第 1 层（整机整体对比）— 进入，**fail**

命令与产物（可复跑）：

```
make app                                      → build/darwin-arm64/iecscope.app（13:50:14 签名）
python3 tools/realapp/sample/fixture.py       → build/real-app/sample-home
python3 tools/realapp/capture.py              → 10 张真机帧 + capture.json（13:50:43–13:51:04）
node build/real-app/render-boards.mjs <7 板>   → build/real-app/boards/*.png（13:51:33–13:51:37 重出）
node build/real-app/compare.mjs side …        → build/real-app/compare-*.png（13:51:44–13:51:51 重出）
```

**证据新鲜度（本轮先修的一件事）**：上一轮引用的 `build/real-app/boards/*.png`（11:17）与 `compare-*.png`（11:20）**早于**画布 12:25 / 13:49 的改动，不同源。本轮全部重出后才开始比对。另：本轮 `capture.py` 落的是 **1x**（1440×900），不是上一轮的 2x（2880×1800），所以 `measure.mjs` 用 `scale=1`（顶栏 0–44 + 工具条 44–84 实测与契约 44/40 对齐，原点无偏移）。

#### 本轮已修（**符合**）

| 项 | 证据 |
| --- | --- |
| 2-1 工具条底色 | `overview/telegrams/objects/commands/files.png` col@x=1000：y 0–84 全 `#ffffff`；`boards/Overview-A.png` row@64 轨道 `#eef2f5` 可见 |
| 3-2 空账本表头 | `telegrams.png` 表头在 y≈91–99，紧跟筛选条下（`compare-telegrams.png`） |
| 7-1 设置页标题 + 副标题 | `settings.png`：`网络` + `全局设置。「保存」后生效，不需要重启；「取消」放弃本次改动。`；`ui/settings_window.go:336-350` |
| 7-2 `重连` 组两行 | `settings.png`：掉线后自动重连（开/关）+ 退避上限 30 秒 + 重连后重放初始化（重放/跳过）；`ui/settings_window.go:431-486` |
| 7-3 组卡方向 | `zoom-settings-conn.png`：描边卡 + 组标题分隔线（`surfaceCard` + `BorderWidth(0,0,1,0)`）；底色/描边色仍差（§2.2） |
| 7-4 导航选中态去底块 | `zoom-settings-nav.png`：主色文字 + 主色图标，无填底；**但画板 `.navitem.on` 无规则**（`ui.css:463`），选中态在画板上看不出来 → 画板缺规则 |
| 1-4 侧栏 `+` 描边框 | `zoom-instances-side.png` 两侧一致 |
| 2-7 状态栏时标值 | `zoom-overview-clock.png` `时标 UTC 05:50:44`、`zoom-instances-clock.png` `时标 UTC 05:50:43` |
| typography 八档 | `contract.json typography` = 17/15/14/14/12/12.5/11/11 ≡ `ui/type.go:12-21` |

#### 仍不符合（**fail 依据**，按严重度）

**高**

1. **2-4 概览键值卡行高** —— `Overview-A.png` col@700：卡内 hairline `#ccd0d2` 在 208/251/291/331/374/417/457/500 → **≈41pt/行 + 分隔线**；`overview.png` col@1100：卡 162–360 = **198pt / 8 行 = 24.75pt，0 条分隔线**。契约 `geometry.kvRowHeight = 40`（无 `go` 字段，note 写「由 Developer 补」）。**判定人 designer**；PM 列「下一批不做」不构成放行。
2. **6-1 文件屏整屏骨架** —— `files.png` col@1000：84–872 之间**无任何卡片描边**；`Files-A.png` col@700 有 `#6a757b` 卡描边在 y=96（`Files-A.dc.html:12 .fmain`）。+ **6-5** 传输参数在画板右栏卡、真机在中间栏底部；**6-3** 画板分卡头 chip + 表单行三钮、真机一行 6 个平铺。**判定人 designer + PM**。
3. **3-1 报文筛选条结构** —— 画板 4 chip + 命中/账本 + 3 图标钮；真机 2 文本输入 + COT 七段 + 高级过滤 + 2 文字钮（`compare-telegrams.png`）。**判定人 designer + PM**。
4. **4-6 对象屏右栏检查器：既未实现也无证据** —— `objects.png` 右栏只有「导出」卡；`a.inspector` 只被 `ui/view.go:1506`（报文视图）调用，对象视图无检查器；`capture.json` 10 张帧无 objects 选中帧。**判定人 PM（功能缺口）+ developer（补选中帧工具）**。
5. **7-10（新）设置窗高三个值** —— 画板 `.detail-win{height:622px}`（`Settings-A.dc.html:47`）/ 真机 732（`settings.png` 760×732）/ 契约 `geometry.settingsWindowH = 700`。违反规矩 29「同一尺度只存一处」。**判定人 designer**。
6. **7-6 描述文案本轮丢失（回归）** —— 画板标签下有 `.why`「1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。」；真机 `settingsRow(p, i18n.SettingsMasterCeiling, "", …)`（`ui/settings_window.go:397`）传空串，**标签下没有描述行**（上一轮还有）。步进器仍是 `[16] [−] [+]` 三框 vs 画板单个 `[− 16 +]`。**判定人 developer（描述）+ designer（形态）**。
7. **7-5 导航字号违反契约** —— 画板 `.navitem{font-size:var(--fs)}` = 14，契约 `typography.name` 明写「`.navitem` 14」；真机 `typeData` = 12（`ui/settings_window.go settingsNav`）。**判定人 developer**。

**中**

8. **2-2 工具条轨道宽 256 vs 331** —— `runsof row@51 #eef2f5`：画板 253–509、真机 257–588（**差 +75pt**）。真机按契约 `geometry.segMinWidth 64`，画板没有这条 → 契约↔画板不一致。**designer**。
9. **0-4/2-5 描边角色两侧互换** —— 卡片描边：画板 `#ccd0d2`/`#6a757b`、真机 `#dbe3e8`；侧栏右边框：画板 `#dbe3e8`(239)、真机 `#6a757b`(240)。`--line` vs `--hairline` 角色映射未定。**designer + developer**。
10. **0-5/1-14 画板缺 `list.assets`** —— Instances-A / Overview-A / Telegrams-A / Objects-A / Files-A 五块都没有，真机每屏都有（`compare-*.png` 左下）。**designer**。
11. **1-15（新）侧栏实例图标自相矛盾** —— 画板 RTU-2（104 从站）文件夹、RTU-3（**同为** 104 从站）机架、RTU-1（主站）文件夹、SITE-A（主站）文件夹；真机按角色统一。**designer**（证据 `zoom-instances-side.png`）。
12. **1-3 页头带** 画板无带 vs 真机 40pt `#eef2f5` 带（`instances.png` col@700 44–84）；**1-5** 侧栏行字号画板 12.5/10.5 vs 契约 name 14 + 真机 14/11（契约与画板相反）；**1-9** 详情卡 7 行 + 上限提示 vs 9 行无提示；**1-10** `收发（窗口总/量）` 折行；**1-11** 值截断 `装置 A · AI 5 · AO 2 · DI…`；**1-13** 画板画的是工作区状态栏（画板错）。**designer**。
13. **1-1 / 1-2 / 1-6 / 1-12 / 2-3 / 2-6 / 2-10** 文案与计数差（`实例列表` vs `实例`、`实例 5 / 10` vs `实例 4`、`192.168.5.10` vs `2404`、`inst-2` vs `inst-1`、`主站-1` vs `主站 1`、`CA 1` vs `公共地址 CA 1`、`4 812 / 50 000` vs `50000`、`UTC 10:26:04` vs `时标 UTC 05:50:44`）。**designer + PM**（文案语义）。
14. **3-3 空态同句重复两次**、**3-4 右栏多两块**、**3-5 kv 排版（两行 vs 一行）**、**3-6 十六进制（字节网格 vs 单行串）**、**3-7 类型 pill**、**3-8 提示行**。**designer**。
15. **4-1 类别栏无图标/计数紧贴**、**4-2 名称截断无列间距**、**4-3 `0.9799798…` 溢出 + 浮点未格式化**、**4-4 类型全名 vs 短后缀**、**4-5 表内组头双份**、**4-7 状态行**。**designer（4-2/4-3 兼 developer：浮点格式化）**。
16. **5-1 卡副标题**、**5-2「读」vs「读点位」**、**5-3 hex 无空格 +「选择」vs「选中」**、**5-4 右栏无筛选条**、**5-5 结果行 `发送到 —` + 无名圆点钮**。**designer + developer（5-3 hex 拼串）**。
17. **6-6「当前失败」卡缺失**（实现无失败展示位 + 夹具无失败传输）。**developer + operator**。

**低 / 夹具（不计实现缺陷）**：上一轮 §10 的 12 条夹具缺口本轮**一条未补**（8 条主站连接、AO/DO 进模拟器、3 块 2 规则、3 个未在点表的点、总召后时标/品质、101 串口 pty、8 条文件传输、5 行 5 态实例 + 到顶、Objects 选中帧、设置四页）。

### 第 2 层（Tester 帧）— **不进入**

第 1 层判 fail，按 FLOW 24「不进入下一层」。**参考信息（不作判定）**：`make visual` 可跑，`VISUAL_EXIT=0`，输出 `24 comparison(s), 0 gap(s). Look at them; a picture is not a verdict.`（14s，`build/visual/*.compare.png` 重出）。逐帧目视本轮**没有做**，因为第 1 层未过。

### 第 3 层（单元测试 / 机器门禁）— **不进入**

同上。**参考信息（不作判定，开发者声称全绿，实测确实全绿）**：

```
go test ./... -count=1                                              → exit 0（19 个包 ok，ui 37.245s）
gofmt -l .                                                          → 无输出（exit 0）
node …/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json
  → exit 0：✓ canvas: canvas hash matches · ✓ flows: 31 flow(s), 167 step(s)
            ✓ features: 74 · ✓ stories: 17 · ✓ stateMatrix: 50 · ✓ components: 25 · all checks passed
node …/06-check-parity/scripts/parity.mjs --contract docs/design/contract.json
  → exit 0：all checks passed（含 style leak / button geometry / components-use 24/24）
```

⚠️ 门禁全绿**不改变**本轮结论：机器门只能证明「契约 ↔ 画布 ↔ 代码」自洽，证明不了「画板画的东西真跑出来就是那样」。第 1 层量到的 2-4 / 6-1 / 3-1 / 7-10 / 7-5 / 7-6 全部落在门禁看不见的那一层（画板解析出的像素与真机窗口的像素）。**这本身就说明契约里 `kvRowHeight` / `settingsWindowH` / `segMinWidth` 这类量没有门在看**（规矩 29 / 33）。

### 建议下一步

1. **回 `03` / `04`（designer + PM）先定稿 3 条结构级分歧**：2-4 键值卡行高（契约 40 已有，画板 41 实测，实现 24.75）、6-1 文件屏骨架（画板是卡片式、真机是表单式）、3-1 报文筛选条（chip 版 vs 输入+COT 段选版）。定稿后画板与契约同源，再回 `05`。
2. **回 `05`（developer）**：4-6 对象检查器要么补实现、要么走 01 范围变更；7-6 描述文案接回 `SettingsMasterCeilingWhy`；7-5 导航字号按契约 14；7-10 设置窗高以契约为准并由画板引用；1-15 图标映射统一。
3. **`operator`**：`capture.py` 补一张 objects 选中帧 + 一节 `--only` 参数；`tools/realapp/README.md` 里的 2x 说法与本轮实际 1x 不符，需要修正（否则下一轮量法又错）。
4. **用户（规矩 36）**：PM 把 2-4 与 6-1/6-2 列为「下一批不做」属**特例**，须落 `docs/product/decisions/<日期>-<slug>.md`（设计侧 `docs/design/decisions/`）带用户原话与截止日期；没有这份文件，这两条一直是 fail 项。
5. 修完按 FLOW 24 顺序重跑三层；07 填 `done` 前先按规矩 35 复查本文件的每一条。


---

## 2026-12-25 · 第 3 轮（Evaluator 严格整体验收，FLOW 24 / 35 / 36 / 37）

**结论：fail。**

- 只读：本轮没有改源码 / 契约 / 画布 / 台账，没有 commit（只写 `docs/verification/` 两份文件）。
- 逐屏对比报告：`docs/verification/real-app-diff-2026-12-25-round3.md`（新文件；round1 / round2 保留不改）。
- 判定口径：规矩 35（只有 pass / fail，缺证据即 fail，「已排下一批」不是放行理由）；规矩 36（特例要有用户原话文件，本轮 `docs/design/decisions/2026-12-26-batch-2-finalization.md` 是设计侧定稿，不是用户原话特例）。

### 第 1 层（整机整体对比）— 进入，**fail**

命令与产物（可复跑）：

```
make app                                     → build/darwin-arm64/iecscope.app（14:39:36 签名）
python3 tools/realapp/sample/fixture.py      → build/real-app/sample-home
python3 tools/realapp/capture.py             → 12 张真机帧 + capture.json（generated_at 06:40:40Z）
node build/real-app/render-boards.mjs <7 板>  → build/real-app/boards/*.png（14:47 重出）
node build/real-app/compare.mjs side …        → build/real-app/compare-*.png（14:48 重出）
```

**量法**：本轮 `pixel_size` = **2880×1722（2x）**，PNG 实际是 1440×861 点 → **点 = px / 2**，`measure.mjs scale=2`。顶栏 0–44 + 工具条 44–84 与契约 `topbarHeight 44 / stripHeight 40` 对齐，原点无偏移。
**工具侧新发现**：`capture.json` 的 `scale` 字段仍硬编码 `1x`（与同文件 `shots[].pixel_size 2880x1722` 自相矛盾），`tools/realapp/capture.py:22-32,589` 的 docstring 同样写 1x → `operator`。

#### 上一轮 8 条高阻塞：**7 条已消除，4-6 未消除**

| 项 | 本轮实测（证据） | 判定 |
| --- | --- | --- |
| 2-4 概览键值卡行高 | `overview.png` col@2200（2x）hairline 在 161.5 / 201.5 / 241.5 / 281.5 / 321.5 / 361.5 / 401.5 / 441.5 / 481.5 → **40pt/行 + 1px `#dce3e7`**；画板 col@1100 = ≈41pt（契约 note 已写明取整差）；`ui/type.go:34-35` = 40/150，`TestContractGeometry` 断言 | **符合** |
| 6-1 文件屏卡片壳 | `files.png` col@2000：**96.0pt `#dce3e7` 卡描边**；`boards/Files-A.png` col@1000：96.0pt `#6a757b` | **结构符合**（描边色角色仍差） |
| 6-2 表单行 | `files.png`：`IOA [1] 目录 […] 文件 […] 列目录 下载 上传` 在卡片内、卡头之下 | **符合** |
| 6-5 右栏三卡 | `files.png` 右栏三卡（传输参数 / 当前失败 / 回放）= 画板 | **符合** |
| 3-1 报文筛选条 | `Telegrams-A.dc.html:108,112,115,117` 已改成 CA/IOA + COT 七段 + `高级过滤 · 0` + `命中 4 812 / 50 000`，与实现同构 | **符合**（S19.7 也已补 step + test） |
| 7-10 设置窗高 | `Settings-A.dc.html:42` `height:700px`；真机 `settings.png` 760×732 = 700 内容 + 32 标题栏；契约 700 | **符合** |
| 7-6 上限描述 | `ui/settings_window.go:399` 传 `SettingsMasterCeilingWhy`；`settings.png` 标签下可见「1–64，默认 16。超过上限的新主站被拒绝并说明；已连的不受影响。」 | **符合**（步进器形态残） |
| 7-5 导航字号 | `ui/settings_window.go:302` `typeBody`（14）= 画板 `.navitem` 14 = 契约 `typography.name 14` | **符合** |
| 1-15 侧栏图标 | 真机四行统一文件夹 glyph；画布 `iconClient` 命中 0 | **符合** |
| **4-6 检查器选中帧** | `objects-selected.png` vs `objects.png`：**差异仅 5137 px，全在 y 1686–1707px 的状态栏时标带**（`build/real-app/diff2.mjs`）→ 行没选中 | **不符合（高）** |

#### 本轮新发现（高）— 4-6 的真根因：**不是夹具坐标，是真机面板正文的点击不激活**

1. **坐标是对的**：`probe_ax.py`（`AXUIElementCopyElementAtPosition`）在本轮同一次启动里给出
   `(600,241) → AXButton '点位 1001'`、`(600,271) → AXButton '点位 1002'`、`(1230,186) → AXButton '保存为点表'`；
   像素侧 `measure.mjs col@1800` 得第一段行区 225–405pt（6×30），241pt 正落在第一行。
2. **工具条 / 侧栏 / 视图页签的点击有效**（本轮走屏全靠它们；回环轮 `连接`/`总召` 也在工具条上）。
3. **面板正文里的控件一律无效**（每次点击后 1.2s 截图逐像素比对，只有时标变）：
   - 点表行 **12 个候选点全部无变化**（`probe_objects.py`：`(600,241) (500,241) (700,241) (800,241) (600,230) (600,236) (600,246) (600,252) (600,271) (600,211) (600,201) (600,261)`）；
   - 点表卡内搜索框 `(950,156)` 点击 + 键盘打 `1001` → 无变化（`probe5.py`）；
   - 文件卡头 `全部方向` chip `(288,112)`、卡头导出图标 `(965,115)` → 无变化（`probe5.py`）；
   - 文件表单行 `列目录 (857,149)` / `下载 (924,149)` → 无变化，0.6s 与 3s 都一样（`probe_files.py`）；
   - 自检：`保存为点表 (1230,186)` 只有按钮自身 160–220pt 一带变化（焦点/悬停外观），**导出提示行没出现** → 能 hover 不能激活。
4. **Tester 里同一个行是通的**：`go test ./ui -run TestObjectInspectorForces -count=1` → ok（1.1s，`MyGo Tester.Click` 走真命中 `hit()`/`pressTarget()`，`ui/tester.go:591`）。
   → 控件树、命中、handler 都对，**只有真机（WKWebView）点不动**。判定人 `developer`。

#### 本轮新发现（高）— `files-failed` 帧是空的（与 capture.json 的 `records=2` 矛盾）

- `files-failed.png`（回环轮，顶部是 `断开`）：结果表 **0 行**（`共 0 个文件 · 完成 0 · 失败 0`），`当前失败` 卡只有 `重试该段` 无描述。
- `capture.json` `notes` 却写 `{"kind":"file-transfer","step":"refused","records":2}` → **记录数与画面矛盾**，该 note 不能当证据。
- 根因与上一条同源（`列目录`/`下载` 点击无效，`probe_files.py` 像素零差）。判定人 `developer`，复跑后 `operator` 再看夹具。

#### 仍不符合（中）— 逐条证据

| # | 画板 | 真机 | 判定人 |
| --- | --- | --- | --- |
| 0-4 / 2-5 描边角色互换 | 卡片描边 `#6a757b`（`Files-A.png:96`、`Overview-A.png:165`） | `#dce3e7`（`files.png:96.0pt`、`overview.png:161.5pt`） | designer + developer |
| 0-5 / 1-14 五块板缺 `资产库` | `grep -c "资产库\|list.assets"` 在 Instances-A / Overview-A / Telegrams-A / Objects-A / Files-A **全 0** | 每屏左下都有 | designer |
| 7-4 残 `.navitem.on` | `ui.css` grep `navitem.on` = **0** | 主色文字 + 主色图标 | designer |
| 6-3 残 卡头按钮形态 | 画板 `导出` / `清空` 文字钮 | 真机两个图标钮 | designer / developer 二选一 |
| 6-6 残 汇总行位置 | 画板在卡片底部（y≈833） | 真机贴表头下（y≈276） | designer |
| 7-6 残 步进器 | 画板 `[− 16 +]` 单控件 + 个 | 真机 `[16] [−] [+]` + 个 + `↑ 1–64` | designer |
| 2-2 页签轨道宽 | 画板 row@51 `#eef2f5` 300–508 = **209pt** | 真机 row@102(2x) 639–1175 = **268pt** | designer |
| 4-1/4-2/4-3/4-4/4-5/4-7 对象屏 | 画板有图标 / 全名 / 2 位小数 / 短后缀 / 组头在 chip / 无状态行 | `objects.png` 全部相反（`断路器合…1001`、`0.9799798…`、`M_SP_NA_1`、表内组头、`尚未应答总召`） | designer / developer（浮点格式化） |
| 1-1..1-13 / 2-3 / 2-6 / 2-10 / 3-3..3-8 / 5-1..5-5 | — | **本轮未复核**（步数有限，只复核高阻塞 + 有画的四屏） | 继承上一轮**不符合**（规矩 35：缺证据即 fail） |

#### 夹具 / 工具

- 已补：objects 两帧、files-failed 帧、`pixel_size`、`--only`。
- 仍缺：8 条主站连接、AO/DO 进模拟器、3 块 2 规则、3 个未在点表的 IOA、总召后时标/品质/COT/更新、101 串口 pty、8 条传输 + 失败段、实例 5 行 5 态 + 到顶、连续流量数值、设置四页、实例目录名。
- 工具瑕疵：`tools/realapp/README.md:66` 的「⚠ 本轮按下没生效，见「限制」第一条」指向对不上（限制第一条是「主站工具条之外的按钮没点」）；`capture.json` 的 `scale` 字段与 `pixel_size` 自相矛盾。

### 第 2 层（Tester 帧）— **不进入**

第 1 层判 fail，按 FLOW 24 不进下一层。**参考信息（不作判定）**：`make visual` → `VISUAL_EXIT=0`，`24 comparison(s), 0 gap(s). Look at them; a picture is not a verdict.`（`build/visual/*.compare.png` 本轮重出）。逐帧目视本轮**没有做**。

### 第 3 层（单元测试 / 机器门禁）— **不进入**

同上。**参考信息（不作判定）**：

```
go test ./... -count=1                                   → exit 0（17 个包 ok，ui 37.041s，tools/screenshots 无测试文件）
gofmt -l .                                               → 无输出（exit 0）
contract.mjs verify --contract docs/design/contract.json → all checks passed
  ✓ canvas: canvas hash matches · ✓ artboards: 60 board(s) · ✓ flows: 31 flow(s), 168 step(s)
  ✓ stateMatrix: 50 · ✓ components: 25 · ✓ features: 74 · ✓ stories: 17
parity.mjs --contract docs/design/contract.json          → all checks passed
  ✓ structure: 26 control id(s) · ✓ components-use: 24/24 screen board(s) (1458 refs)
  ✓ style leak: no component geometry outside impl files · ✓ button geometry
```

⚠️ 门禁全绿**不改变**本轮结论：它证明「契约 ↔ 画布 ↔ 代码」自洽，证明不了「真机上点得动、画得对」。本轮 4-6 / 6-6 两条正是门禁看不见的那一层（点击是否送达 + 面板正文的命中）。

### 建议下一步

1. **`developer`（最高优先）**：修「工作区面板正文的点击不激活」（点表行 `ui/panels.go:922`、文件卡头 `ui/files.go:138-158`、表单行 `ui/files.go:161-196`、卡内搜索框）。判据：`objects-selected.png` 与 `objects.png` 的差异出现在右栏（`选中 1001 · ` + 五项读数 + `强制…`/`取消强制`）；`files-failed.png` 出现结果行与「当前失败」描述。
2. **`operator`**：`capture.json` `scale` 与 `capture.py` docstring 按 `pixel_size` 写实际比例；修 README 对不上的指引；复跑后让 `notes.records` 与画面一致（现在 2 vs 0）。
3. **`designer`**：0-5/1-14、7-4 残、0-4/2-5 角色、2-2、6-3 残、6-6 残、7-6 残。
4. **`product-manager`**：上一轮 §2.2 的 30 余条（1-x / 2-x / 3-x / 5-x）需要一轮专项收口；本轮未复核的一律按未修计。
5. 修完按 FLOW 24 顺序重跑三层；07 填 `done` 前按规矩 35 逐条回查。
