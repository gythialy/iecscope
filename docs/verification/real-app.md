---
verify: make app && python3 tools/realapp/verify.py
date: 2026-12-25
---

# 真机验证 · iecscope

验证命令会构建 `make app`，启动打包后的 `.app`，等待 `iecscope` 主窗口出现，检查窗口不小于契约 `window.min`（1080×720），并抓取窗口帧到 `build/real-app/workspace.png`、窗口元数据到 `build/real-app/window.json`。

最近一次运行（2026-12-25，mygo v1.0.0-beta.16 升级 + 侧栏缺口补齐后）：

```
$ make clean app            → Built iecscope 0.1.0 (build/darwin-arm64/iecscope.app 19.6 MB)
$ python3 tools/realapp/verify.py
  → real-app: window 1442x863 (design content 1440x900); captured build/real-app/workspace.png
```

窗口不小于 `window.min`（1080×720）✓；`build/real-app/window.json` 记录 bounds 1442×863。
截图里侧栏显示 `Instances` 标题、RTU-2 / RTU-3 两行、底部 `Assets` 入口（本轮补的 `list.assets`）；右侧「Selected RTU-2」检查器与状态栏（2 instances · TX/RX · Ledger 0 / 50000）正常。上一轮运行（2026-12-16）：窗口 `1438×859`。

07 视觉验收需在真机帧基础上按板补形态/结构/层级/节奏分类。
