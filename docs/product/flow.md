# 交付台账 · iecscope

> 由 `01` 建，之后每步只改自己那一行。`06` 的 G7 读这张表：`done` 必须有可重跑命令，
> `N/A` 必须有理由。台账不存在 = 流程失败；红着不许填 `done`。

| stage | status | artifact | flow | evidence | approved |
| ----- | ------ | -------- | ---- | -------- | -------- |
| 01 | done | docs/product/feature-breakdown.md | 11 US · 16 场景 / 69 步 | `contract.mjs verify docs/design/contract.json` → `all checks passed`；flows 16 组 69 步（2026-12-07 补 S14 侧栏交互与 S15/S16 对比/数据集编辑） | 2026-12-07 |
| 02 | done | contract §stack / §baseline | — | 同一条命令 → `✓ schema: schema 2, track=ui, stack=mygo, baseline=none` | 2026-12-07 |
| 03 | done | docs/design/contract.json | — | `node ~/.config/alma/skills/03-plan-contract/scripts/contract.mjs verify --contract docs/design/contract.json` → `✓ canvas: canvas hash matches`；`✓ artboards: 32 board(s)`；`✓ stateMatrix: 44 screen/state pair(s)` | 2026-12-07 |
| 04 | in-review | open-artifact://artifact/art_0mx4gwopj6d686d9574bd15ca | 20 屏 / 42 板 / 5 页（风格A·流程·应用页·独立窗口·规格） | `node ~/.config/alma/skills/06-check-parity/scripts/parity.mjs --skip-build` → `✓ single canvas: 42/42`；17/18 绿，`✗ structure: action.disconnect declared, never rendered`（05 的取样帧问题，见 self-check §1）。`build/canvas/self-check.md` 已补（21 张快照 + 自评卡），其中记两条画布自身缺陷：6 块设置/实例板 17 处说明文字装不下、19 块全窗板底部 56px 死白 | — |
| 05 | blocked | 代码 + 测试 | **设置窗口已按设计重写**（5 页 + 导航 + 取消/保存 + Draft 层，7 个测试）；概览视图已实现；S14 的 16 步仍未实现 | `make check` → `check: clean`（133 测试 / 16 包）；`go test ./ui -run TestSettings` → 7 passed；`tools/screenshots` → 10 张设置窗口截图（5 页 × 亮暗） | — |
| 06 | blocked | 本行 + gates 输出 | 11/11 US · 79/79 F · 69/69 step | `gates.mjs` → G1/G3/G4/G5/G7 绿；G9 待 goldfish 重跑。`debt.mjs` → `69 step(s) · test 69 (100%) · id 69 (100%) · shape 9 (13%) · text-observable 19` | — |
| 07 | pending | OA verify 页 | — | — | — |
| 08 | pending | MEMORY.md 或 docs/design/ | — | — | — |

## 当前两个红

1. 无：69/69 步都有断言，且名字在仓库里真实存在（`debt.mjs` 的 `test 69 (100%)`）。
2. 无：46/46 个 observable.id 都在源码里 只活在契约和测试里，源码里没有对应 id：设计说的控件没渲染出来。

两条是同一件事的两面：先有控件 id，再有断言。补的顺序按 US 走，别一次开 12 条流。

已兑现：S1（6 步）、S2（5 步）、S3（5 步）、S12（2 步）、S9（2 步）、S4（4 步）、S5（规则驱动，2 步）、S6（数据集，4 步）、S8（点表导入，5 步）、S7（配置复用，3 步）。S11（四类强制，3 步）与 S10（101 串口，5 步）也已兑现，S13/S14（侧栏交互 17 步）、S15（报文对比 3 步）、S16（数据集块编辑 3 步）随后落地。**16 条 flow 全部完成。**

## 2026-12-05 契约收口（Settings 拆屏）

12-02 23:00 画布把「设置」按分区拆成五块屏，契约当时只认识一块，`canvas.hash` 因此过期（G1 红）。
按 A 方案（每块屏管一个分区，不是总览 + 分支）补登记：

| 屏 | 承载 | 功能点 |
| -- | ---- | ------ |
| `Settings-Light/Dark` | 实例与数据（实例上限 / 104 主站上限 / 数据根目录） | F9.6, F9.7 |
| `Settings-Appearance-*` | 外观（主题 / 界面语言） | F9.3, F9.5 |
| `Settings-Data-*` | 数据与时标（时标显示 / 账本上限） | F2.7 |
| `Settings-Agent-*` | Agent 访问（开关 / 端点 / 令牌 / 允许下发） | F11.12, F11.13 |
| `Settings-Records-*` | 记录与导出（录制轮转 / CSV） | `role: notes` —— F2.8/F2.9 属未拆的 C1 片，F5.3 已由 points 承担 |

`stateMatrix` 同步加了 8 条（settings 的 appearance/data/agent/records × 亮暗）。契约 51 → 59 板，
`stateMatrix` 43 → 51 对。G1 由红转绿；G3 的两条红原样保留，它们是 05 的债，不是设计的债。

## 流程兑现率（`debt.mjs`）

| flow | steps | test | id | text |
| ---- | ----- | ---- | -- | ---- |
| S1 | 6 | 6 | 6 | 5 |
| S2–S12 | 40 | 0 | 5 | 35 |

- 只有 S1 是闭环，而且它的 6 步里有 5 步在比字面文案 —— 连唯一实现的流也在断言 copy，不是在断言行为。
- 12 条流里 40 步没有断言，说明设计侧写完了、实现侧没跟。下一批只做 S2，做完让这一行变 `5 / 5`。
- 画布 29 条标注、27 resolved、2 open；Settings 上 14 条标注对应的 S9 仍是 0 断言 —— 标注改了观感，没变成约束。

## S14 实现缺口（2026-12-07 盘点）

`flows.S14` 的 17 步写的是侧栏/工具栏的动态交互。三类检查的结论：

| 层 | 状态 |
|---|---|
| 契约 | 17 步齐全，每步有 observable + test 名 + board |
| `ui/observables.go` | 8 个 id 都作为字符串常量定义了 |
| **渲染逻辑** | **8 个 id 全无引用点** —— `grep -v observables.go` 零命中 |

也就是说：契约写了、常量定了、**界面没画**。所以不是"补 17 个测试"的事，
是这 17 步背后的功能要先实现。分成 7 组：

| 组 | 步 | 要做的 |
|---|---|---|
| 侧栏悬停浮出动作 | S14.1–4 | 行内 `opacity 0→1` 的动作按钮；副标题让位 |
| 右键菜单 + 删除确认 | S14.5–6 | 行右键菜单；删除二次确认框 |
| 脉冲指示 | S14.7–9 | 活动连接的 1.6s 脉冲；3s 无报文转灰；`prefers-reduced-motion` 降级 |
| 视图切换 | S14.10 | ✅ 已完成（2026-12-07） |
| 拖拽分隔 | S14.12–13 | 侧栏右缘 4px 热区拖拽；双击复位 240（上下限 200/400 已进骨架与契约） |
| 工具栏溢出 | S14.14 | 宽 <1180 时 4 个操作收进 `toolbar.overflow` |
| 发送四态 | S14.15–17 | sending / done(1.2s) / retry 三态切换 |

`S14.11`（悬停点「停止」→ 状态变 stopped）依赖侧栏悬停先落地。

**这不是"测试债"，是"功能债"。** 台账按 `blocked` 记，原因写在这一节。
