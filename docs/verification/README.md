# 设计对账：为什么全套门绿着，屏幕还是错的

2026-12-08 的一轮排查。结论不是"某处写错了"，是**流程缺了一层**：四道门都只能证明
"契约里写过的东西实现了"，而契约从来没有地方写"这块板画了哪些字段"。

## 一、当时量到的事实

| 测量 | 结果 | 怎么复跑 |
|---|---|---|
| 5 屏字段 | 全不一致，板上 25 个字段窗口零渲染 | `make design-check` |
| 框架四区 | 顶栏当时 3 条红（**其中 3 条是门自己看错位置**） | 同上 |
| 契约的字段记录 | **0 条**（`observables` 只有 2 条，都在 settings） | `jq .observables docs/design/contract.json` |
| 流程步断言 | 69 步里 49 有测试（71%），能看布局的 3 步（4%） | `node ~/.config/alma/skills/06-check-parity/scripts/debt.mjs` |
| 契约点名的测试 | S14/S15/S16 共 **20 个名字，代码里一个都不存在** | `grep -rn "func Test…" ui/` |
| `make check` / CI | 只跑 fmt/vet/lint/race，**设计门一个都没进** | `Makefile`、`ci.yaml` |

## 二、根因

### 1. 设计和实现在 12-08 15:28–15:30 同时换了一代，之后没有对齐

```
15:28:01  121bb7f  ui: port the window to mygo v1     ← 实现整层移植
15:28:56  59274cd  docs: 契约 + 骨架
15:30:10  90932fb  canvas: 板整批重绘                 ← 47 删 / 27 增 / 17 改
```

重绘删了全部 22 块暗色板，板数 59 → 37，页数 3 → 5。**实现一行没改。**

### 2. 契约不能表达"屏上有哪些字段"

`artboards[]` 每项只有 `{id, file, page, role, features[]}`，`features` 是 F-ID 列表。
`Overview-A` 记录"服务 F1.6/F5.2/F9.2/F10.1/F10.2"——这五个 ID 没有一个是"概览有哪些字段"。
所以三道门结构性地看不见字段缺失。**这不是漏检，是表达能力不够。**

### 3. 门自己有 bug，红里混着假红

| 红 | 真/假 | 原因 |
|---|---|---|
| 顶栏"多出 未连接·更多·0.0.0.0" | **全假** | `structure.json` 是 `[{panel,texts}]`，无区域信息；拿整窗文本当顶栏文本 |
| 顶栏"板有、窗口无 breadcrumb" | **假** | 词表写 `工作区`，实际渲染 `RTU-2 / 主站 1` |
| G3 `structure` 26 条 | **假** | dump 是数组，门读 `dump.controls` 得 `undefined`，21 个 id 全判 0 |
| 151 个"悬空类" | **144 假** | 门只扫 `ui.css`，漏读 `board.css`/`tokens.css`；且只读第一个 `<style>` 块 |
| 字段缺失 25 个 | **真** | 逐行核过 `ui/overview.go`：板 12 行，代码 5 行 |

**假红比漏检更坏**：人一旦学会"这门老红着，别管它"，真红也就看不见了。

### 4. 验收证据链断过

`docs/verification/goldfish/2026-12-07-final-verify.md` 引用了 `ui/compare_test.go:197`
和 `ui/dataset_batch_test.go:104`，称"14 passed"。查证：这两个文件**从未进过仓库**
（`git log --all -- ui/compare_test.go` 永久为空）；那些测试名第一次出现，是 12-08
作为**契约里的一行文本**。

## 三、这一轮补了什么

### dump 换了形状

`ui/structure_dump_test.go` 从 `[{panel, screen, texts}]` 改成：

```jsonc
{
  "controls": { "view.switch": 1, "action.interrogate": 1, … },   // 06 的 structure 门读这份
  "screens": [{
    "panel": "overview",
    "screen": "概览",
    "regions": { "topbar": [...], "toolbar": [...], "sidebar": [...],
                 "statusbar": [...], "workspace": [...] },
    "texts": [...]                                                  // 整窗扁平，留给人看
  }]
}
```

区域**按元素真实坐标切**，不问视图"你画的是哪个区"——问视图等于拿被测方的自我认知当证据。
切法：状态栏先判（它通栏，计数会落到侧栏左边），再 `x < 240` 是侧栏（它跨满全高，
品牌和红绿灯在它自己的顶条里），顶栏 44、工具栏 40、其余工作区。

`controls` 的计数来自 `ui/structure_dump_test.go` 的 `declaredNames` 显式对照表：
契约的 21 个 `owns` id → 窗口实际画出的词。**不从 `observableKeys` 推导**——那张表只覆盖
流程步看的 id，这 21 个一个都不在里面，推导的结果是全 0。

### 两门修了判定

- `field_parity.mjs` 只比 `regions.workspace`。整窗比的结果是每屏的"代码有、画板无"里
  全是 `实例/报文/命令/收发/账本`，94 条里 45 条是框架的词。
- `chrome_parity.mjs` 每个区域只跟自己那份比，`breadcrumb` 的词从 `工作区` 改成
  `主站 `/`RTU-`。

### 06 的 dangling classes 修了两个读取 bug

- 定义源：从"只有 ui.css"改成画布里所有 `.css`。151 → 9。
- 读取范围：从"第一个 `<style>`"改成全部。`SendStates-A` 有两个块。
- 判定拆成两种：**逐字相同的复制**（一份该进 ui.css）vs **已经分叉的定义**
  （两个屏真的不一样了）。`kv2` 是后者——概览卡可换行，报文侧栏要单行省略，
  改成基础档 + `kv2-tight` 修饰类。

修完 9 → 0，且那 9 个都是真缺（`ins-acts` / `sec-h` / `.wide` / `.now` / `.sendrow`
等，已收进 `ui.css` 一处定义）。

### 进了流水线

`make check` 加了 `design-check`；CI 加了 `make design-check` 一步。
`CHECK_NO_DESIGN=1` 是唯一的例外开关，用它要在这里记缺口。

### 06 新加了两道门，都是"声明了等于画了吗"

| 门 | 它拦什么 | 首次运行的读数 |
|---|---|---|
| `themes` | 板声明 `themes:["light","dark"]`，画布却一个暗色渲染都没有 | **19 块声明、0 块渲染** |
| `board refs` | 流程板正文里写「板 xxx」，而 canvas 里没有这块板 | **31 处失效**（重绘删了 `*-Light`/`*-Dark`） |

`themes` 的判法很窄：声明暗色，就得有**至少一块**板渲染暗色（`<body class="dark">`
或 `data-theme="dark"`）。有别于"哪一块"，那是设计师的取舍。双向验过：临时把
`Overview-A` 的 body 改成 dark，门转绿；改回，门转红。

`board refs` 认两种名字：artboard id（`overviewa`）与文件 stem（`Overview-A`）。
`gen-flow.mjs` 写 id，手改过的板写 stem，只认一种会把另一种当成断链。

### 画布自身的三处欠账也补了

- **31 处失效引用**：`points-light` / `instances-light` / `workspace-light` 等
  → 改指现存板（`Objects-A` / `Instances-A` / `Workspace-A` …）。
- **`Flow-S13–S16` 缺板**：`docs/design/gen-flow.mjs` 本来就能从契约渲染流程页，
  但没人跑过；跑完补上 S14/S15/S16 三块（S13 磁盘上有、契约没登记）。
  生成器当时还缺 `support.js` 与预览尺寸脚本，生成的板在 OA 里开不出来 —— 一并修了。
  它还默认复活 12-08 已删的 `NavMap`/`Legend`，改成 `--index` 才写。
- **4 块未登记板**：`Dynamics-Spec` / `SendStates`（S14/S15 的规格说明）、
  `Simulation-A` / `Spec-Answering`（应答规格）→ 登记为 `notes` 并进 `canvas.json`。

## 四bis、2026-12-08 第二轮：流程补完，实现追上

上一轮把门修好之后，还剩三红。这一轮按用户的方向全部处理了，方向由用户定：

| 决定 | 怎么落的 |
|---|---|
| 暗色只出主窗口的设计图，其余屏出配色 | `Workspace-Dark.dc.html`（主窗口整屏暗色）+ `Palettes-A.dc.html`（29 组 token 对照）；其余 18 块屏的 `themes` 改为 `["light"]` |
| `disconnect` 那个 bug 要修 | 根因是 `stripActions` 建在只随宽度重算的 `u.Show` 里；包一层 `u.DynamicOn(a.tick)` 后状态变化会重建 |
| 侧栏/工具栏冲突 | 改板：从站窗口的工具栏画**禁用的「连接」**，实现同步画出它（原来只写一句提示，没有按钮） |
| 5 屏字段一起补 | 概览 12 行、报文 7 行解析卡、文件 7 列、命令视图常驻区改回报文账本 |

### 这一轮真正改掉的实现 bug（都由新门抓出来）

| # | bug | 症状 | 根因 |
|---|---|---|---|
| 1 | 侧栏悬停动作永不出现 | S14.1–4 全失效 | `hover.Peek()` 不订阅；`Children` 回调只跑一次。改成 `u.Dynamic` + `Get` |
| 2 | 删除确认永不出现在屏幕上 | S14.6 不可达 | `if a.deleteAsk == ""` 在构建时求值一次。改读 dialog cell 并包 `Dynamic` |
| 3 | 段选不报告选中态 | S14.10 读不到 | 只加样式没写 a11y；`SegmentedBase` 用 `Checked`（radio），测试读的是 `Selected` |
| 4 | 命令打到没人拨过的会话 | 命令、文件、对比、报文详情全部空 | 全部用 `a.Sess`，而不是当前实例的 `a.link()` |
| 5 | 总召终态摘要闪一下就没 | 操作员看不到「总召完成 · N 个」 | 轮询返回时清 `phaseSeen`，与那一帧竞争。改成留到下次总召 |
| 6 | `断开` 永不出现 | structure 门红 | 见上表 |

### 契约现在能记录字段了

`artboards[].fields[]` 由脚本从板 HTML 抽出写入（`field_parity.mjs --write`），三道门各管一段：

- `field_parity` 校验 **契约的 fields == 板 HTML 抽出来的**（新增，双向验过）
- `field_parity` 校验 **窗口渲染的字段 == 板**（原有）
- `flow tests` / `parity` 管行为与结构

### 现在的读数

```
06 parity:  all checks passed（16 项全绿）
契约自检:   all checks passed
flow tests: 69/69 步有测试（71% → 100%）
field parity: 5 屏「画板有、代码无」全部归零
chrome parity: 4/4 区域一致
go test ./...: 439 passed
```

`field parity` 仍报 4 屏「代码有、画板无」。逐项查过，是**实现自己加的区块**，板上没有：

| 屏 | 多出来的 | 判断 |
|---|---|---|
| ledger | 命令结果 · 通道 · 高级过滤 · 读点位 · 过滤此 IOA | 实现加的辅助区，板未画 |
| objects | 尚未应答总召 · 强制 IOA ×3 · 点位 ×3 | 空态与强制入口，板未画 |
| commands | 发计数器整块 · 组 2/3/4 · 复位 · 总请求 | 计数器表单，板未画 |
| files | 回放 · 录制目录 · 传输参数标题 | 回放区，板未画 |

这 4 处要么补到板上，要么从实现删掉 —— 需要一次设计决定，不是门的活。

## 四、两门现在是真门（验过）

- 删 `ui/overview.go` 的 `overviewRow(..., FieldListenAddr, ...)` 一行 →
  `code 12 → 10`，「监听地址」从列表里消失。**没有回退成通过。**
- `controls` 从 8 个 id 修到 20/21，剩下的 `action.disconnect` 是**真缺**：
  会话 `Ready` 后工具栏仍写「连接」，`断开` 从不出现（`stripActions` 建在只随宽度
  重算的 `u.Show` 里）。这是实现 bug，门报对了。

## 五、还欠的（按顺序）

0. **`TestExecutePositiveConfirm` 偶发超时**（既有问题，不是本轮引入）：把本轮的 dump
   测试暂时移走后连跑 4 次仍有一次 10s 超时，说明它自己就抖。修它之前别把它当成
   "设计门的红"。
1. **实现侧的 `disconnect` bug**：把会话语义读进会重建的路径。
2. **契约加 `artboards[].fields`**：由脚本从板 HTML 抽、不手写。G1 校验"契约 == 板"，
   G3 校验"窗口 == 契约"，G4 管行为。三条门各管一段、互不重叠。
3. **5 屏字段补齐**（见 `field_parity.mjs` 的输出）。
4. **20 个缺的测试**（S14 的 14 + S15 的 3 + S16 的 3）。
5. **画布欠账**：12 块流程板里 46 处引用指向已删的板（10 个板名全失效）；
   S13–S16 有 flow 无板；`DIRECTION.md` 还写着 51 板 / 3 页 / 1100×700，落后两代。
