# S0 底座门 · 真机 smoke（gate-real）

- **命令**：`make gate-real`（= `make app` → `python3 tools/realapp/probe/probe.py`）
- **探针**：`tools/realapp/probe/probe.py`、`tools/realapp/probe/pngdiff.py`，说明见 `tools/realapp/probe/README.md`
- **产物**：`build/gate/<sha>/smoke.json` + `build/gate/<sha>/probe/*.png`
- **CI**：`.github/workflows/ci.yaml` 的 `gate-real` job（`runs-on: macos-latest`，`make app` → `make gate-real`）

## 判据

四类控件在打包后的 `.app` 真窗口上按下去，断言区域内（按点计、单通道差 > 16）变化像素
≥ 120 点。每类先 `MouseMoved` 抓一帧 hover 帧再按，hover 状态已在按下前的帧里，故 hover
反应不能冒充激活。控件自身就是状态的两类（按钮、chip）要求连按两次各产生一次变化
（`press` 与 `cycle` 都过）。

| 类 | 控件 | 屏 | 动作 | 断言区域 | 实测（2026-12-25，1x） |
| --- | --- | --- | --- | --- | --- |
| 输入框 | 卡头「搜 IOA」 | 对象 | 点入键入 `1001` | 点表表体 `[256,178,1016,690]` | 22894 点，清空后退格恢复（`restored: true`） |
| 行 | 点表「点位 1001」行 | 对象 | 单击 | 右栏检查器 `[1040,96,1432,700]` + 命令抽屉条 `[256,84,1016,178]` | 41426 点（24058 + 17368） |
| chip | 卡头「全部方向」 | 文件 | 连点两次（全部方向→下载→上传） | chip 标签区 `[330,94,420,134]` | press 653 点 / cycle 143 点（阈值 60） |
| 按钮 | 工具栏 `连接 / 断开` | 连接（主站） | 连点两次（连接→断开→连接） | 按钮文字区 `[1352,44,1432,84]` | press 716 点 / toggle 716 点 |

夹具为回环样例：RTU-2 从站监听 2404，RTU-1 主站拨 `127.0.0.1`；先 `连接` 再 `总召`，
对象表 11 行；四类共用一次启动。

## 2026-12-25 运行

```
$ make gate-real
gate-real: input  pass (22894.0 points changed)
gate-real: row    pass (41426.0 points changed)
gate-real: chip   pass (press 653.0, cycle 143.0 points)
gate-real: button pass (press 716.0, toggle 716.0 points)
gate-real: PASS 4/4 -> build/gate/<sha>/smoke.json
```

`smoke.json` 的 `generated_at`、窗口 bounds、每类请求的 box 计数与差异 bbox 均在文件里。

## 工具侧三条口径

- 窗口按 `kCGWindowOwnerPID` 绑定到本次启动的进程：只按 `kCGWindowOwnerName == iecscope`
  会在另一个实例（画布审计、上一轮探针）也开着时抓到别人的窗口，帧与点击全错位。
- 每次点击前重新激活本进程窗口并用 AX 抬升，再确认 `isActive()` 且点位最上层窗口的
  `kCGWindowOwnerPID` 是它（`capture.App.activate` 的点击回退会递归，探针自己走 AppKit）：
  Quartz 鼠标事件落在点位最上层的窗口，共享桌面上浏览器 / 另一个实例会盖住它或抢走激活，
  否则读到未变化的帧（实测出现过 press=0 / cycle=0 的假 fail）。
- `AXIsProcessTrusted()` 为假（未授 Accessibility）时直接以 `error` 失败，不把点不动的帧当通过。

## 限制

- 仅在 macOS 有桌面会话时跑（`CGEventPost` + `screencapture -l`）；无桌面会话的 CI runner
  会在预检或首启窗口处失败并写明原因。
- 坐标为点，测自 1440×900 内容区（标题栏隐藏）。改过侧栏 / 工具条 / 卡头布局后需按 README 重测；
  2x 抓帧按宽度换算 scale。
