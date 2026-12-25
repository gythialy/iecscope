# realapp — 真机截图（打包的 .app）

给「真机实现 vs 设计稿」验收准备的一套样例数据，以及驱动真机抓关键屏的脚本。
抓的是 `make app` 出来的 `build/darwin-arm64/iecscope.app` 的**真实窗口**
（`screencapture -l <window id>`），不是渲染器的帧。

```
tools/realapp/
  sample/fixture.py   生成样例数据根（settings / instances / datasets / inst-N）
  capture.py          用临时 HOME 启动 .app，鼠标点击走屏，逐屏抓图
  verify.py           既有的最小验证：开窗并抓一张（未改动）
  probe/controls_activate.py  控件激活探针：点行/按钮/输入框/chip，断言像素变化
```

## 控件激活探针（2.1 命中层）

```sh
python3 tools/realapp/probe/controls_activate.py                 # 产物在 build/real-app/probe/controls/
python3 tools/realapp/probe/controls_activate.py --out DIR
```

四类控件各点一次，比较点击前后同尺寸的窗口截图（排除底部时钟所在的 y ≥ 875 带），
有像素变化判 pass，四类全 pass 退出 0：

| 类 | 控件 | 命中点（1440×900 窗口的 pt） |
| --- | --- | --- |
| input | 对象屏表卡内的「搜 IOA」输入框，点进去键入 1001 | (945, 157) |
| row | 对象屏「点位 1001」行，点后抽屉展开 | (600, 240) |
| button | 文件屏表单行的「列目录」 | (857, 147) |
| chip | 文件屏卡头的「全部方向」方向筛选 | (363, 116) |

顺序有约束：行按下会打开抽屉，整列正文下移 42pt，所以输入框与行按上表顺序点。
窗口是 ConsumeActivationClick，探针先把 app 拉成前台应用再点；残留的探针实例
（HOME 在 `sample-home` 下）会先被结束，操作者自己开的 iecscope 不会被杀，
探针会报出来并退出 1。

## 重新生成

```sh
make app                                   # 先有 build/darwin-*/iecscope.app
python3 tools/realapp/sample/fixture.py    # 只生成夹具
python3 tools/realapp/capture.py           # 夹具 + 两轮抓图 + capture.json
```

产物都在 `build/real-app/`：`*.png`、`capture.json`、`app.log`、`app-live.log`，
夹具根在 `build/real-app/sample-home/Library/Application Support/iecscope`。

可选参数：

| 参数 | 作用 |
| --- | --- |
| `--only overview,objects` | 只抓点名的几张 |
| `--no-settings` | 跳过设置窗口（那一屏是最容易失败的） |
| `--no-live` | 跳过回环轮（只抓画板对齐的那一轮） |
| `--keep-fixture` | 不重建夹具根（保留上一次实例状态） |
| `--out DIR` / `--home DIR` | 换输出目录 / 换临时 HOME |

## 夹具内容

`HOME` 指到临时目录，所以 `os.UserConfigDir()`（`internal/config/settings.go`
的 `AppDir`）落到 `<home>/Library/Application Support/iecscope`，真实数据根完全没被碰。
四行实例就是画板侧栏的样本（`artifacts/iecscope-mvp-桌面界面/project/Workspace-A.dc.html`、
`Instances-A.dc.html`）：

| id | 名称 | 角色 · 协议 | 端点 | 点表 |
| --- | --- | --- | --- | --- |
| inst-1 | RTU-2 | 104 从站 | `0.0.0.0:2404` | 装置 A（4 块 15 点，`demoDataset()`） |
| inst-2 | RTU-3 | 104 从站 | `0.0.0.0:2405` | — |
| inst-3 | RTU-1 | 104 主站 | `192.168.5.10:2404` | — |
| inst-4 | SITE-A | 101 主站 | `/dev/ttyUSB0` 19200 8N1 | — |

- **点表**：`tools/screenshots/main.go` 的 `demoDataset()` 逐字抄来 —— AI 5 点
  (`M_ME_NA_1` 2001–2005)、AO 2 点 (`C_SE_NA_1` 2501–2502)、DI 6 点
  (`M_SP_NA_1` 1001–1006)、DO 2 点 (`C_SC_NA_1` 5001–5002)，无规则。
  写成 `instances.json` 里的 `spec.blocks`（`instance.Import` 的产物形状）。
- **datasets.json**：同一个「装置 A」放进库，`assets` / 数据集编辑屏有东西可列。
- **settings.json**：`language: zh`、`theme: light`，与画板一致；`lastOpen: inst-1`。

## 截图清单与画板对应

`build/real-app/capture.json` 里每张图都带 `screen` / `surface` / `pane` / `board` / `pixel_size`。

| png | 屏 | 画板 |
| --- | --- | --- |
| `instances.png` | 实例列表（冷启动默认屏），四条样例 + 右侧「选中 RTU-2」详情卡 | `Instances-A.dc.html` |
| `overview.png` | 概览 · RTU-2 104 从站（进 workspace 即 listening） | `Overview-A.dc.html` |
| `telegrams.png` | 报文 · 空账本空态（此时没有链路） | `Telegrams-A.dc.html` / `Workspace-A.dc.html` |
| `objects.png` | 对象 · 装置 A 的点表（类别 / 块 / 行）；**未选中行**，右栏只有导出卡（保存为点表 / 导出 CSV） | `Objects-A.dc.html` |
| `objects-selected.png` | 对象 · **点一行之后**（4-6）：右栏检查器 值 / 来源 / 品质 / COT / 更新 + 强制… / 取消强制。⚠ 本轮按下没生效，见「限制」第一条 | `Objects-A.dc.html` |
| `commands.png` | 命令 · 过程命令面板（单点/双点/设定值/总召/读） | `SendStates.dc.html` / `Workspace-A.dc.html` |
| `files.png` | 文件 · 文件传输 + 回放 | `Files-A.dc.html` |
| `settings.png` | 设置窗口（独立 760×700，「设置 · 网络」页） | `Settings-A.dc.html`（另有 `SettingsData`/`SettingsAppearance`/`SettingsRecords`/`SettingsAgent` 四页未逐页抓） |
| `overview-live.png` | 概览 · RTU-1 已连 127.0.0.1:2404（回环轮） | `Overview-A.dc.html` |
| `telegrams-live.png` | 报文 · **有帧**：STARTDT act/con、C_IC_NA_1、M_EI_NA_1、M_SP_NA_1×6、M_ME_NA_1×5，右侧逐字段解析 | `Telegrams-A.dc.html` / `Workspace-A.dc.html` |
| `overview-live-station.png` | 概览 · RTU-2 从站「1 个主站已连接」 | `Overview-A.dc.html` |

画布文件名清单（`artifacts/iecscope-mvp-桌面界面/project/`）里与本套截图相关的还有
`Detail-A.dc.html`、`Assets-A.dc.html`、`DatasetEditor-A.dc.html`、`InstanceSettings-A.dc.html`、
`SidebarMenus-A.dc.html`、`Wizard*-A.dc.html`、`OverviewEdit-A.dc.html`、
`Workspace101-A.dc.html`、`Telegrams-Narrow-A.dc.html`、`Workspace-Min-1080-A.dc.html`
—— 这些屏（向导、设置抽屉、资产库、101 工作区、窄屏）本轮**没抓**，见下面的限制。

## 活数据（第二轮：回环）

第一轮是「画板对齐」的夹具：没有主站去拨 RTU-2，所以账本空的、从站 0 个主站。
第二轮 `capture.py` 另起一个临时 HOME（`build/real-app/sample-home-loopback`），
**只把 RTU-1 的 host 从 `192.168.5.10` 改成 `127.0.0.1`**（名称/角色/端口不变），
然后全靠点击驱动同一个 .app 把链路接起来：

1. 点实例卡 `RTU-2` → 进 workspace，`openInstance` 顺手 `Start`，2404 开始 listening；
2. 点侧栏 `RTU-1` 行 → 切到主站 workspace，主站 `Start` 先拨一次 127.0.0.1:2404；
3. 点工具条 `连接` → 会话真的连上（`ui/view.go connect`），按钮变成 `断开`；
4. 点 `总召` → `C_IC_NA_1`，从站回答 11 个对象 → 账本 15 帧；
5. 切 `报文`、再点侧栏 `RTU-2` 看从站的「1 个主站已连接」。

这就是「用应用自身可做到的最小方案」：没有伪造任何截图，也没有改代码。
画板上 RTU-2 有 **8 个连接主站**、侧栏展开 主站-1/2/3 + 「展开其余 5 个连接…」——
真机要 8 条真实主站连接才画得出来（8 个实例各自 `连接`，受 104 从站主站上限 16 约束），
本轮只连了 1 个；从站侧栏在这张图里也还没展开「主站-N」子树。

## 坐标是怎么定的

窗口是 `shell.go` 的 `windowMode`：1440×900 内容区、`TitleBarHidden`。
标题栏隐藏是这里的**关键前提** —— 窗口 bounds 原点就是内容原点，所以
`bounds.X + dx` / `bounds.Y + dy` 就是 `CGEvent` 要的屏幕点。
本机（屏幕比 900 矮）实际拿到 1436×859，宽度够，布局不变。

坐标写在 `capture.py` 顶部（`CARD_NAME` / `VIEWS` / `SIDEBAR_ROWS` / `STRIP` /
`MASTER_STRIP` / `OBJECTS_ROW` / `FILE_STRIP` / `TOPBAR_SETTINGS`），单位是
「窗口左上角起的**点**」，不是像素。量法：

```sh
screencapture -x -o -l <window id> out.png   # -o 去掉阴影
sips -g pixelWidth -g pixelHeight out.png    # 先看这张到底多少 px
sips -c 90 1100 --cropOffset 90 460 out.png --out strip.png   # 放大看工具条
```

**比例不是固定的，别照着某个数硬除**：`screencapture -l` 抓的是窗口在**当前
显示配置**下的像素。实测两次同一台机器（内建 3024×1964 Retina，点空间 1512×982）：

| 那次 | 窗口 bounds（点） | PNG（px） | 比例 | 点怎么算 |
| --- | --- | --- | --- | --- |
| 2026-12-25（Evaluator 那批） | 1414×884 | **1440×900** | **1x** | 点 = px |
| 2026-12-26（本轮） | 1412×845 | **2880×1722** | **2x** | 点 = px / 2（= 1440×861） |

所以「度量按 1x」只有在 PNG 正好是 1x 时才对；本轮实际拿到的是 2x，两边指到
同一批**点**（1440×861 内容区），`capture.json` 里每张图都写了 `pixel_size`，
顶层的 `scale` 字段写了这句话 —— 用哪次抓的图，就按那次的 `pixel_size` 换算。
`kCGWindowBounds` 的 width/height 比实际窗口小 20 多 px（1412×845 对 1440×861），
所以脚本只拿它当**原点**，不用它缩放点击点。

改过 `ui/` 里框架布局（侧栏宽度、工具条顺序、按钮增减）后要重新对一次。
**主站与从站的工具条右侧不是同一组坐标**：从站那一栏带「从站实例不发起连接」的说明，
四个按钮整体左移（`STRIP` 给从站，`MASTER_STRIP` 给主站）。

## 限制与没做到的

- **主站工具条之外的按钮没点**：`时钟同步`、`录制` 未驱动，对应画板/流程步没有真机证据。
- **设置窗口只抓了「网络」页**；另外四页（数据与时标 / 录制 / 外观与语言 / Agent 访问）
  要再点侧栏才到，未抓。
- **向导（Wizard1/2/3）、InstanceSettings 抽屉、Assets 资产库、DatasetEditor、
  101 工作区（Workspace101）、窄屏（Telegrams-Narrow / Workspace-Min-1080）** 未抓。
- **101 实例（SITE-A）没启动过**：`/dev/ttyUSB0` 本机不存在，`Start` 会失败，
  所以 101 只出现在侧栏与实例列表。
- **AO/DO 两类点不在运行中的从站点表里**：概览/对象显示「11 点」（AI 5 + DI 6），
  夹具写了 15 点。这是模拟器只承载它认的类，不是夹具丢数据 —— 对比画板时别当成缺行。
- **`SITE-A` 的端点**：画板侧栏写 `ttyUSB0`，实例列表详情写 `/dev/tty.usbserial-1420`；
  夹具用 `/dev/ttyUSB0`，于是侧栏显示 `/dev/ttyUSB0`（`ui/tree.go treeDetail` 印完整节点）。
- **`instances.png` 的 RTU-2 卡片**显示 `0.0.0.0:2404`（从站监听地址），
  画板卡片写的是「104 从站 · 2 个主站已连接」—— 主站数是活的，没连就是「无主站」。
