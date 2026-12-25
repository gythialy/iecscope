# S2 视觉方向探索 · slice-01（2026-12-25）

状态：`selected` — owner 选定 **A 仪表台（现状延续）**（原话「A」，2026-12-25 17:34 Asia/Shanghai）。结果落在 `docs/design/decisions/2026-12-25-style-direction.md` 与 `contract.json#reference`；`baseline` 改为 `iecscope-instrument`。

探索稿不进契约、不作实现依据。确定方向后，token 初稿进入 03 契约，正式画板在 04 由契约重新生成。

## 1. 范围

- 代表屏：对象读值（objects），1440×900 内容区，整屏一张。
- 内容取自画板 `Objects-A.dc.html`：RTU-2 / 主站-1、AI 类别 14 行、选中 2004 无功功率、检查器、未在点表提示、状态栏。
- 三个方向共用同一骨架（`docs/design/skeleton.md`）：侧栏 240、顶栏 44、工具栏 40、状态栏 28、表格行 30、检查器 388。差异只在视觉语言：色板、圆角、分隔、字阶、选中与状态表达。
- 每个方向体积都在 mygo 原生渲染能力内：纯色填充、1px 描边、系统字体与等宽字体，没有模糊、渐变与投影依赖。

## 2. 三个方向

| 方向 | 文件 | 一句话 | 主色 / 圆角 / 主题 |
| --- | --- | --- | --- |
| A 仪表台（现状延续） | `a-instrument.html` / `a-instrument.png` | 冷灰工作台加白色圆角卡片，密度的现状基线 | `#00658e`，12/8/6，浅色为主 |
| B 暗房控制台 | `b-nightbench.html` / `b-nightbench.png` | 石墨底、青色强调、窄圆角、细线分栏 | `#58c8ea`，5/4/3，深色为主 |
| C 图纸（Engineering Sheet） | `c-sheet.html` / `c-sheet.png` | 暖纸底、墨线分栏、直角、下划线页签 | `#a83a18`，0，浅暖色 |

三个方向共同的可读性读数（WCAG 对比度，正文级文字均要求 ≥ 4.5）：

| 组合 | A | B | C |
| --- | --- | --- | --- |
| 正文 on 面板 | 18.4 | 15.1 | 16.8 |
| 次要文字 on 面板 | 8.0 | 6.8 | 6.9 |
| 主色 on 面板 | 6.5 | 9.3 | 6.1 |
| 主色 on 选中行 | 5.4 | 7.6 | 5.0 |
| 状态色 on 状态底 | 5.6 | 7.9 | 5.1 |

## 3. 固定维度评估

| 维度 | A 仪表台 | B 暗房控制台 | C 图纸 |
| --- | --- | --- | --- |
| 产品定位匹配 | 桌面工程工具的常规观感，浅色默认接近系统原生 | 长时间盯点表与报文的低眩光环境，数值与状态在暗底上对比最强 | 记录与核对场景成立，暖纸底与朱红强调偏文档工具气质 |
| 可读性与对比度 | 全部达标；浅底上等宽数值的层次靠明度差 | 全部达标且余量最大（主色 9.3、选中 7.6） | 全部达标但余量最小（选中行 5.0），深浅色状态位需再调 |
| token 化可行性 | 与现有 27 色 + 尺寸 token 一一对应，半径三档沿用 | 需要一套新的暗色角色与三档半径；亮色作为配套主题另算 | 颜色角色少而硬（纸、墨、朱红、状态三色），规则描边并入几何 |
| 技术栈可实现性 | 已实现，零迁移风险 | mygo 纯色 + 1px 描边即可，无投影依赖；需要同步方角控件与分段控件 | 0 圆角与下划线页签均可用现有组件属性表达；等宽标签已具备 |
| 状态扩展 | 空态、错态、强制态都有现成底色（warn/err 容器） | 暗底上 warn/err 需要提亮，状态色与中性色分离度更高 | 纸底对 warn 黄与 err 红的区分空间比 A 小，需要补一组更深的告警底 |

## 4. 建议

推荐 **B 暗房控制台**。

- 主工作面是 14 行以上的点表与报文账本，深底上青色数值与选中行对比余量最大，长时间值守的眩光更低。
- 骨架不变，迁移集中在 token 值与圆角档，03 契约可一次落定；现有暗色取值已有基础，改动面可控。
- 亮色主题保留为配套，按同一角色映射生成。

次选 **A 仪表台**：改动量最小，今天就能进 S3；代价是视觉语言维持原样，S2 的参照系问题没有实质改善。

**C 图纸** 在有记录与导出需求时成立，选中行对比余量偏小，状态扩展需要额外一轮调色，排第三。

选定结果：owner 原话「A」（2026-12-25 17:34 Asia/Shanghai），采用 A 仪表台；B、C 留在本目录作对照，不进入契约。

## 5. 选定后要做的事

1. owner 原话写入 `docs/design/decisions/2026-12-25-style-direction.md`（方向、选定理由、未选原因）。
2. `docs/design/contract.json` 增加 `reference` 段：选定方向 + 渲染图路径 + 同类真实产品参照（窗口 62）。
3. `baseline` 按选定结果填写，`baseline != none`（窗口 62 的退出门）。
4. 03 契约按选定方向的 token 初稿更新并发 `contract.mjs emit`；04 画板由契约重新生成。

第 1–3 项已于 2026-12-25 17:40 完成；第 4 项随 S3 / S4 进行（方向 A 沿用现有 token，契约无需改值）。

## 6. 复现

```bash
CH=~/Library/Caches/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-mac-arm64/chrome-headless-shell
cd docs/design/directions/2026-12-25-s2
for f in a-instrument b-nightbench c-sheet; do
  "$CH" --headless --disable-gpu --hide-scrollbars --window-size=1440,900 \
    --screenshot="$PWD/$f.png" "file://$PWD/$f.html"
done
"$CH" --headless --disable-gpu --hide-scrollbars --window-size=2108,592 \
  --screenshot="$PWD/compare.png" "file://$PWD/index.html"
```
