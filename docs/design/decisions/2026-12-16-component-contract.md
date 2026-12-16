# 2026-12-16 组件契约补齐与画布组件标注

- 原话（2026-12-16 流程复盘）：设计稿与技术栈之间的映射存在缺口；mygo 组件未能复用。
- 结论：`contract.components[]` 补齐 `stack / states / impl / tests`（12 条：5 条映射到 MyGo 控件，7 条登记为自造件并写 `why` 与 `reconcile`）；24 块屏板加 `data-component` 标注并导出 `build/canvas/components.json`。
- 影响：`docs/design/contract.json`（components、canvas.hash）；24 块屏板 HTML；`ui/*.go` 的组件几何调用收敛到 `ui/parts.go` 的组件层入口；`verify` 新增组件检查。
- 后续：页面级组件调用与几何继续收敛（P1），`shape` 断言由 23/124 继续补齐。
