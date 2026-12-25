# Stage 08 · 沉淀记录（iecscope，2026-12-11）

本文件是 Stage 08 的唯一沉淀件。它记录已经发生且可复查的结论；数字一律以
`docs/product/flow.md` 台账与 `docs/design/contract.json` 为准，本文件只保留指针。
本文件不授权 push、打标签或发版；这些动作仍须用户逐项明确授权。

## 1. 终态基线

- 分支：`stack/03-flow-tests`
- 终态 HEAD：以 `git log --oneline -1` 复核（本文落盘时为 Stage 07/08 收口提交）。
- 画布：58 块板（29 流程板 + 29 屏板/规格板），24 块 screen 板。
- 契约：29 flows / 124 步，74 个 F-ID（F9.4 为编号空缺，不是漏行）。
- 画布 hash（`contract.json` 记录值）：`sha256:5c9da4be9151035629088489c23269fef96658b5ad9b1324b19b26fd7ed7767d`
- 活树复算命令：

  ```bash
  node --input-type=module -e "…hashCanvas 同口径…"
  ```

  口径为相对路径 + `\0` + 文件内容 + `\0` 顺序哈希，跳过 `.artifact*`、`_agent/`、`history/`、`.sharing.json`、日志与 `.DS_Store`，与 03 skill 的 `hashCanvas` 一致。

## 2. 本轮已落地的决策（带提交指针）

以下提交均已进入 `ddd00b1` 之后的栈，按提交顺序列出；复查时用
`git show --stat <sha>` 读取，不要凭本文改写。

| 提交 | 事项 |
| --- | --- |
| `ddd00b1` | 全量 squash：flow 测试 S17–S30 与对应板、`btn()`/`primaryBtn()` 全量统一、命令门与结果行统一、状态带、窄窗底部展开条、文件面板竞态修复、回放收尾入窗口队列、124 步契约、孤板正式引用、新板补齐，删除校验历史与 `AGENTS.md`。 |
| `a964e94` | 账本清空改为先确认（复用删除确认对话框模式，S19.2 与 S19.5 同句）；台账计数更正为 29 场景 / 124 步 / 58 板；任务分解补 E8.7（F9.9）行并记录 F9.4 缺号。 |
| `f81d9fe` | S25/S27 步骤保持挂 `overviewa` 屏板，flow 级 `prototypeBoard` 指向交互流程板 `flow-s25`/`flow-s27`；Files 板移除错挂的 F7.1 特征；`states` 状态矩阵行登记「由对象页与 SendStates 说明板覆盖」。 |
| `7672645` | observable 接线扫零：`Points.Source.*` 五个 id 按来源接线到来源列，`InstanceRow.Masters` 接到实例行主站数列，`DatasetEditor.Rules` 接到规则汇总首行；`PlanRun.FailedStep` 与 `Sidebar.Split` 在契约步骤 `why` 中登记为报告行/信号值口径（无窗口标签面）。新增回归测试 `TestPointsSourceIDsCarryProvenance`。 |
| `526abf6` | OA 线程关闭存档：三条已回复未关闭线程（`c_9341ae0047`、`c_980b9581a0`、`c_9ca65fb346`）逐条留可追溯理由后关闭；本地 `comments.json` 核对为 98 resolved + 3 本次关闭，无 open。 |
| Stage 07 收口提交 | 截图工具补齐五块板的实现帧驱动：101 向导（选 101 与主站并填入设备）、向导失败（填入 RTU-2 已占端口并断言占用行）、SITE-A 串口工作区（从侧栏打开 SITE-A）、窄窗账本（1180 宽并展开底部检查器）、最小窗口（1080×720）。比对映射同步补齐五项。 |

## 3. Entity gaps 的最终处置口径

逐项结论以实现与契约文件为准（`ui/redundancy.go`、`ui/simulation.go`、
`internal/plan/`、`ui/clock.go`、`docs/design/contract.json`）：

- **F7.1 双网冗余**：实现为独立「冗余」面板（`panelRedundancy`）。画布不另设屏板；
  由流程板 `flow-s25` 承载，flow 级 `prototypeBoard` 正式引用，步骤保持挂
  `overviewa`（总览屏板是该 flow 的界面宿主）。不在 Files 板重复登记特征。
- **F10.2 无人值守巡检**：实现为模拟面板内的巡检区（`patrolPanel`）。画布不另设
  屏板；由流程板 `flow-s27` 承载，flow 级 `prototypeBoard` 正式引用，步骤保持挂
  `overviewa`。
- **F8 计划**：执行面是 CLI（`internal/plan/`），需求本身要求「必须能在无显示环境
  运行、永不要求 GUI」（F8.2），因此不补 GUI 面。步骤挂 `flow-s26`（F8.1 两步
  于 P4 阶段自 `objectsa` 改挂至此）。
- **F4.3 时钟同步**：实现为时钟抽屉（`ui/clock.go`，骨架 §2 的抽屉形态），
  步骤挂流程板 `flow-s20`，不另设屏板。
- **States**：状态矩阵三行（default/listening/failed）挂 `objectsa` 屏板，
  并在契约中登记覆盖理由；`SendStates` 是 notes 板，不冒充屏板。

## 4. Stage 06 / 07 收口证据（可重跑）

在仓库根目录逐条执行，均应退出 0：

```bash
make check
tools/canvas-audit/run.sh
make visual
```

预期（终态数据，2026-12-11 实测）：

- `make check` → `check: clean`（fmt、vet、vet-mygo、lint 0 问题、race、
  design-check 的 field/chrome parity、stack-check 全过）。
- `tools/canvas-audit/run.sh` → ①结构 ②几何 ③一致性 ⑧空白 ⑨装得下
  ④规格 ⑤样式缺口 ⑥列定义 ⑦标注隔离 ⑩控件形态 ⑪类型块连续 ⑫接线 全通过。
- `make visual` → `24 comparison(s), 0 gap(s)`，输出在 `build/visual/`。
  五块新增比对图已逐张目检，状态均对位：占用端口拒绝行、101 串口参数向导、
  SITE-A 串口命令工作区、窄窗底部展开的账本检查器、1080×720 最小窗口；
  图中动态端口、时钟与计数与画板静态样例不同，属预期数据差异，不构成缺口。

台账 `06`/`07` 两行已据此标 `done`（见 `docs/product/flow.md`）。

## 5. 未决与环境遗留（只登记，不排期）

以下事项本文只作登记，不进入本轮排期，也不构成完成声明：

- `MYGO_WINDOWS_CERTIFICATE_PASSWORD`：完成情况未见证据，登记保留。
- `MYGO_UPDATER_PRIVATE_KEY`：完成情况未见证据，登记保留。
- `mygo-drawing` / `mygo-motion` 缺 stackSkills：当前 `make stack-check` 为绿
  （契约 3 skills agree），此项仅登记为环境观察项，不在本文件销账。
- 本机 `github.io` 的 SFM 路由：已知坏在本机 sing-box 规则，修法为把该规则改回
  可用节点或直连；仓库内无对应改动，登记保留。

## 6. 授权边界

- push、打标签、发版：未经用户逐项明确授权，不执行。
- 后续任何改动：先在工作区形成可 review 的变更；
  `format` + `lint`（以 `make check` 为准）全绿后才可提交；不使用 `--no-verify`。
- 本地提交栈自底向上；合并方式以下达任务时的指令为准，未下达时停在
  「可合」状态，不自行合并，不自行点仓库的 auto-merge 之外的合并动作。
