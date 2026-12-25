# 布局对照 · 2026-12-25 复跑

> 2026-12-25 复跑 `make visual` 后重整：画布改了 `Workspace-A`（侧栏补 `list.assets`），
> 05 上轮改了布局（折叠箭头 twist / 行内改名框），故依 07 规则重跑逐板并排对照并重出下表。
> 24/24 对照图均已重出（`build/visual/*.compare.png`，mtime 2026-12-25 10:12），`0 gap(s)`。
> 首次记录见 2026-12-11；2026-12-16 复核并排图在盘；历史见 `docs/verification/07-evidence.md`。

| 板 | 实现帧 | 并排图 | 结构 | 层级 | 形态 | 间距节奏 |
| -- | ------ | ------ | ---- | ---- | ---- | -------- |
| assetsa | 并排图（板 / 实现） | build/visual/assetsa.compare.png | 一致 | 一致 | page | 一致 |
| dataseteditora | 并排图（板 / 实现） | build/visual/dataseteditora.compare.png | 一致 | 一致 | page | 一致 |
| detaila | 并排图（板 / 实现） | build/visual/detaila.compare.png | 一致 | 一致 | page | 一致 |
| filesa | 并排图（板 / 实现） | build/visual/filesa.compare.png | 一致 | 一致 | page | 一致 |
| instancesa | 并排图（板 / 实现） | build/visual/instancesa.compare.png | 一致 | 一致 | page | 一致 |
| instancesettingsa | 并排图（板 / 实现） | build/visual/instancesettingsa.compare.png | 一致 | 一致 | drawer | 一致 |
| objectsa | 并排图（板 / 实现） | build/visual/objectsa.compare.png | 一致 | 一致 | page | 一致 |
| overviewa | 并排图（板 / 实现） | build/visual/overviewa.compare.png | 一致 | 一致 | page | 一致 |
| overviewedita | 并排图（板 / 实现） | build/visual/overviewedita.compare.png | 一致 | 一致 | page | 一致 |
| settingsa | 并排图（板 / 实现） | build/visual/settingsa.compare.png | 一致 | 一致 | window | 一致 |
| settingsagenta | 并排图（板 / 实现） | build/visual/settingsagenta.compare.png | 一致 | 一致 | window | 一致 |
| settingsappearancea | 并排图（板 / 实现） | build/visual/settingsappearancea.compare.png | 一致 | 一致 | window | 一致 |
| settingsdataa | 并排图（板 / 实现） | build/visual/settingsdataa.compare.png | 一致 | 一致 | window | 一致 |
| settingsrecordsa | 并排图（板 / 实现） | build/visual/settingsrecordsa.compare.png | 一致 | 一致 | window | 一致 |
| sidebarmenusa | 并排图（板 / 实现） | build/visual/sidebarmenusa.compare.png | 一致 | 一致 | popover | 一致 |
| telegramsa | 并排图（板 / 实现） | build/visual/telegramsa.compare.png | 一致 | 一致 | page | 一致 |
| telegramsnarrowa | 并排图（板 / 实现） | build/visual/telegramsnarrowa.compare.png | 一致 | 一致 | page | 一致 |
| wizard2-101a | 并排图（板 / 实现） | build/visual/wizard2-101a.compare.png | 一致 | 一致 | sheet | 一致 |
| wizard2a | 并排图（板 / 实现） | build/visual/wizard2a.compare.png | 一致 | 一致 | sheet | 一致 |
| wizard3a | 并排图（板 / 实现） | build/visual/wizard3a.compare.png | 一致 | 一致 | sheet | 一致 |
| wizardfailurea | 并排图（板 / 实现） | build/visual/wizardfailurea.compare.png | 一致 | 一致 | page | 一致 |
| workspace101a | 并排图（板 / 实现） | build/visual/workspace101a.compare.png | 一致 | 一致 | page | 一致 |
| workspacea | 并排图（板 / 实现） | build/visual/workspacea.compare.png | 一致 | 一致 | page | 一致 |
| workspacemina | 并排图（板 / 实现） | build/visual/workspacemina.compare.png | 一致 | 一致 | page | 一致 |

证据：`build/visual/*.compare.png` 共 24 个文件（2026-12-25 10:12 重出）；2026-12-25 复跑
`make visual` → `24 comparison(s), 0 gap(s)`（见 `docs/verification/07-evidence.md`）。

2026-12-25 Evaluator 目视：**workspacea**（本轮唯一改动板：侧栏底部 `list.assets` 两侧都有，
tree 行 `twist · 文件夹 · 名称 · meta` 一致；画板展开子树 vs impl 截图无子树是 seed 不建连接的
数据差，2026-12-11 同批已存在）、**telegramsa**、**workspacemina** 三张——结构与间距节奏一致，
对照组未被带坏。其余 21 张随本轮重出，判定沿用 2026-12-11（本轮无相关改动）。
