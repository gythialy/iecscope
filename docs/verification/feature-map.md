---
verify: go test ./ui -run 'TestWizard|TestConnect|TestInterrogate|TestReadPoint|TestCommandDrawer|TestSelectThenExecute|TestExecutePositive|TestDrawerCloses|TestInstanceDirChanged|TestRestartRestoresIdle|TestCeilingRaised|TestCeilingLowered|TestOutstationTracks|TestMasterDisconnectKeeps|TestOutstationAnswersPerTypeBlock|TestMasterWritePinsPoint|TestStartRunsRules|TestRuleTicksEmitSpontaneous|TestDatasetEditorAddsBlock|TestDatasetRuleBatch|TestDatasetSavedToLibrary|TestDatasetCopyNotFollowed|TestPointsGroupedByTypeBlock|TestPointTableSavedFrom|TestWizardImportsPointTable|TestPointsMarkUnknownIOA|TestCsvImportRejectsBadType|TestProfileAppliedToInstance|TestPortConflictRejectedInline|TestProfileAppliedAfterPortFix|TestForcePinsValue|TestForceDiBoolean|TestForceReleased|TestWizardShowsSerialFields|TestSerialDeviceSelected|TestSerialSummary|TestSerialSessionReady|TestSerialInterrogation' -count=1
drive: make app
---
# 验证地图 · iecscope

客户端（master）↔ 服务端（outstation）都跑在本机进程里，`127.0.0.1:2404`，不依赖外部设备。
界面证据走 `ui.NewTester` 的布局断言，不用截图。

`verify:` 覆盖 12 条 flow、46/46 步：每步都有断言与 `observable.id`。完整的重跑清单与
未验证项见 `docs/verification/review-2026-12-06.md`。

## 界面流程

| F-ID 范围 | 用户入口 | 驱动方式 | 证据（可重跑） | 状态 |
| --------- | -------- | -------- | -------------- | ---- |
| S1 / US1 | 实例列表 → 点「新建实例」 | `tt` 布局断言 + 向导状态机 | `go test ./ui -run 'TestWizard' -count=1` → ok | pass |
| S2 / US2 | 选中实例 → 点「连接」→ 点「总召」 | 进程内 outstation（`ui/s2_test.go` 自建，端口 0）+ 连接条与点面板断言 | `go test ./ui -run 'TestConnect|TestInterrogate' -count=1 -race` → 5 PASS | pass |
| S3 / US2 | 点行 → 命令面板「选择」→「执行」 | 进程内 outstation + 来源列与抽屉断言 | `go test ./ui -run 'TestReadPoint\|TestCommandDrawer\|TestSelectThenExecute\|TestExecutePositive\|TestDrawerCloses' -count=1 -race` → 5 PASS | pass |
| S4 / US3 | 两个外部主站先后连上 | 两个 master 客户端打同一 outstation | `go test ./ui -run 'TestOutstationTracks\|TestOutstationAnswers\|TestMasterWrite\|TestMasterDisconnect' -count=1 -race` → 4 PASS | pass |
| S5 / US4 | 点「启动」运行规则 | 规则引擎（`sim.Due` 虚拟时钟）+ 来源列断言 | `go test ./ui -run 'TestStartRunsRules\|TestRuleTicks' -count=1 -race` → 2 PASS | pass |
| S6 / US6 | 数据集编辑器加 AI 块 0–5 | 编辑器交互 + 脏标记 + 库存储 + 拷贝语义 | `go test ./ui -run 'TestDatasetEditor\|TestDatasetRule\|TestDatasetSaved\|TestDatasetCopy\|TestWizardCopies' -count=1 -race` → 5 PASS | pass |
| S7 / US7 | 实例设置 →「应用配置…」 | `Manager.ApplyProfile` 冲突检测 + 抽屉断言 | `go test ./ui -run 'TestProfileApplied\|TestPortConflict' -count=1 -race` → 3 PASS | pass |
| S8 / US8 | 连上被测站并总召 | 类型块分组 + 保存点表 + 向导导入 + CSV | `go test ./ui -run 'TestPointsGrouped\|TestPointTableSaved\|TestWizardImports\|TestPointsMarkUnknown\|TestCsvImport' -count=1 -race` → 5 PASS | pass |
| S9 / US10 | 设置 → 实例 → 上限改 12 | 设置页步进 + 新建按钮禁用断言 | `go test ./ui -run 'TestCeilingRaised\|TestCeilingLowered' -count=1 -race` → 2 PASS | pass |
| S10 / US11 | 新建实例，选 101 + 主站 | pty 上的真实 FT1.2 从站 + 向导断言 | `go test ./ui -run 'TestWizardShowsSerial\|TestSerialDevice\|TestSerialSummary\|TestSerialSession\|TestSerialInterrogation' -count=1 -race` → 5 PASS | pass |
| S11 / US5 | AI-1 行 → 点「强制」填 12.5 | 强制标记 + 规则让位 + 来源列 | `go test ./ui -run 'TestForce' -count=1 -race` → 3 PASS | pass |
| S12 / US9 | 实例设置改数据目录 | 目录切换 + 重开实例断言 | `go test ./ui -run 'TestInstanceDirChanged\|TestRestartRestoresIdle' -count=1 -race` → 2 PASS | pass |

## 不经过界面的入口

契约里 `noDesign` 的 13 个 F-ID（MCP 工具、CLI 退出码、后台任务）在 `docs/product/feature-breakdown.md`
的 `### 3.1 No design` 有理由，但**仍要在这里有驱动证据**：`noDesign` 说的是不需要设计稿，不是不需要验证。

| F-ID | 入口 | 驱动方式 | 证据 | 状态 |
| ---- | ---- | -------- | ---- | ---- |
| F11.* | MCP 工具 | 进程内 MCP 握手 + `tools/list` | 契约无 test，待补 | todo |

## 怎么补

按 US 走，一条流一条流来。每步补三样：源码里的 `observable.id`、名字等于 `step.test` 的断言、
以及把本表对应行改成 `pass` + 实际命令输出。顺序建议 S2 → S3 → S11（同一套连接与点表，复用最多）。
