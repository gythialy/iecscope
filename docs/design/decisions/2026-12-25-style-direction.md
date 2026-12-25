# 2026-12-25 · S2 视觉方向选定（slice-01）

- 角色：`designer`
- 输入：`docs/design/directions/2026-12-25-s2/`（三张 1440×900 整屏渲染、`compare.png`、`notes.md`）
- 状态：已选定，写入 `docs/design/contract.json#reference`

## 一、owner 原话

> A

2026-12-25 17:34（Asia/Shanghai），房间 `iecscope` 对「S2 视觉方向三选一」的回复；提问原文为「回复一行 A / B / C 即可」（2026-12-25 17:07）。

## 二、选定结果

| 项 | 值 |
| --- | --- |
| 方向 | A · 仪表台（现状延续） |
| 渲染 | `docs/design/directions/2026-12-25-s2/a-instrument.png`（1440×900） |
| 源文件 | `docs/design/directions/2026-12-25-s2/a-instrument.html` |
| 视觉语言 | 冷灰工作台 + 白色圆角卡片，主色 `#00658e`，圆角 12 / 8 / 6，浅色为主、深浅双主题 |
| baseline | `iecscope-instrument`（项目自有设计系统；不套 M3 / HIG） |
| 参照 | 契约 `reference`：选定渲染 + 平台约定 + 三条同类真实产品 |

## 三、选定依据（当时提交给 owner 的评估）

- 对比度实测全部在正文级 ≥ 4.5 之上：正文 18.4、次要文字 8.0、主色 6.5、选中行 5.4、状态色 5.6。
- 与现有 token（`docs/design/tokens.css`）和已实现界面一一对应，S3 契约与 S4 画板的迁移量为三者中最小。
- 骨架照 `docs/design/skeleton.md`：侧栏 240、顶栏 44、工具栏 40、状态栏 28、表格行 30、检查器 388。

## 四、未选方向

| 方向 | 结果 | 未选原因 |
| --- | --- | --- |
| B · 暗房控制台 | 未选（Designer、Planner、Alma、PM 曾推荐） | 对比余量最大（主色 9.3、选中行 7.6），但需要重做暗色为主的色板与圆角档；owner 选择现状延续 |
| C · 图纸 | 未选 | 选中行对比余量 5.0 偏紧，状态色扩展还需一轮调色；页签与圆角改动面最大 |

两张未选方向的渲染保留在 `docs/design/directions/2026-12-25-s2/`，供后续片对照；不进入契约。

## 五、影响

- `docs/design/contract.json`：新增 `reference` 段（选定方向、渲染、平台约定、同类产品）；`baseline` 从 `none` 改为 `iecscope-instrument`；`why.baseline` 同步改写。
- S3 契约：token 与几何取值沿用方向 A，现契约无需改值。
- S4 画板：屏幕板沿用现有视觉语言，无需重画。
- 规矩 49：`jq -er '.baseline | select(. != "none")' docs/design/contract.json` 现 exit 0；`docs/rules.json` 中 49 的 fail-sample 引用的就是这条命令，需由 developer 改为「baseline 为 none」的 fixture，否则 `make rules-audit` 报 `fail-sample-not-failing`。
- 规矩 62：`reference` 非空，含平台约定、选定渲染与三条同类真实产品参照。
