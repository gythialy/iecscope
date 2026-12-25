# probe — S0 底座门（真机 smoke）

四类控件在**打包后的 .app 真窗口**上按下去必须有可观察结果：

| 类 | 控件 | 屏 | 动作 | 断言区域 |
| --- | --- | --- | --- | --- |
| 行 | 对象点表「点位 1001」行 | 对象 | 单击 | 右栏检查器 + 表上方命令抽屉条 |
| 按钮 | 工具栏 `连接 / 断开` | 连接（主站工作区） | 连点两次（连接→断开→连接） | 按钮自身文字区 |
| 输入框 | 卡头「搜 IOA」 | 对象 | 点入并键入 `1001` 再退格清空 | 点表表体（标题带以下） |
| chip | 卡头「全部方向」 | 文件 | 连点两次（全部方向→下载→上传） | chip 自身标签区 |

```sh
make gate-real
# 等价于：make app && python3 tools/realapp/probe/probe.py
```

- 产物：`build/gate/<sha>/smoke.json` 与 `build/gate/<sha>/probe/*.png`（试跑用 `--out` 改目录）。
- 退出码：四类全过 0，否则 1；缺 app、缺 Accessibility 权限、进程未启动为 2（`smoke.json` 的 `error` 写明原因）。
- 只在 macOS 上跑：点击是 `CGEventPost`，抓帧是 `screencapture -l <window id>`。

## 判据

**hover 不算证据。** 每个探针先 `MouseMoved` 把指针停在控件上、等 0.5s 抓一帧（hover 帧），再按下、
抓按下后的帧，要求断言区域内的变化像素（按点计，单通道差 > 16）≥ 120 点。

- 控件自身在断言区域外（行、输入框）：焦点环 / 悬停底色变化在控件那一带，不在断言区域，无法冒充激活；
  - 「行」看的是选中后的右栏检查器与命令抽屉条；「输入框」看的是表体过滤后的行变化。
- 控件自身就是状态（按钮、chip）：要求**两次**按压各产生一次区域变化（`press` 与 `cycle` 都过），
  一次焦点/悬停变化无法连续改变两次；chip 的 `cycle` 是两个字标签互换（约 140 点），阈值取 60。

同一窗口里两个控件共用一次启动：回环夹具（RTU-2 从站监听 2404，RTU-1 主站拨 `127.0.0.1`），
先 `连接` 再 `总召`，对象表有 11 行可点。每次点击前重新激活本进程窗口——共享桌面上另一个
iecscope 或浏览器（画布渲染）会把焦点抢走；窗口按 `kCGWindowOwnerPID` 绑定到本次启动的进程。
指针移动 / 键盘事件同样依赖 Accessibility：`AXIsProcessTrusted()` 为假时直接报错，不会拿
未变化的帧当通过。

## 坐标

单位是「窗口左上角起的点」，窗口 1440×900、标题栏隐藏（`shell.go windowMode`），所以截图是
1440×900（1x）或 2880×1800（2x）；`pngdiff.scale_of` 按宽度算 scale，框按点乘 scale。
坐标写在 `probe.py` 顶部，改过侧栏/工具条/卡头布局后重测：

```sh
screencapture -x -o -l <window id> frame.png
sips -g pixelWidth -g pixelHeight frame.png
```

## 像素比对（`pngdiff.py`）

`sips -s format bmp` 把 PNG 转成未压缩 32 位 BMP，纯 Python 逐行切片比对，不依赖 Pillow/numpy；
只读需要的区域。产物 `.bmp` 在跑完后删除。

## CI

`.github/workflows/ci.yaml` 的 `gate-real` job：`runs-on: macos-latest` → `make app` → `make gate-real`。
需要已登录的桌面会话且授过 Accessibility；没有该权限时会以 `not trusted for Accessibility` 失败，
不会变绿。
