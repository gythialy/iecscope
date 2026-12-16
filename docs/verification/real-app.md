---
verify: make app && python3 tools/realapp/verify.py
date: 2026-12-16
---

# 真机验证 · iecscope

验证命令会构建 `make app`，启动打包后的 `.app`，等待 `iecscope` 主窗口出现，检查窗口不小于契约 `window.min`（1080×720），并抓取窗口帧到 `build/real-app/workspace.png`、窗口元数据到 `build/real-app/window.json`。

最近一次运行：窗口 `1438×859`（契约内容期望 `1440×900`；受屏幕可用区域约束），截图 `build/real-app/workspace.png` 已生成。

07 视觉验收需在真机帧基础上按板补形态/结构/层级/节奏分类。
