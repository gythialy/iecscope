# slice-01 · S3 契约复核（2026-12-25）

- 角色：`designer`
- 输入：`docs/design/contract.json`（`reference.selected = a-instrument`、`baseline = iecscope-instrument`）、`docs/slices/slice-01/scope.json`（分母 11 条，`state: frozen`）、方向 A 的 token（`docs/design/tokens.css`、`contract.json#tokens / #geometry / #typography`）与实现常量（`ui/type.go`）
- 结论：11 条按 A 的 token 逐条算出实得值，**11 条全部可达**；其中 4 条在原写法下会判 fail 或量不出来，已在契约里就地改写，不留到 S6。

## 1. 11 条逐条计算（1440×900，浅色为默认，括号内为暗色）

| # | 条目 | kind | A 实得值 | 门槛 | 结果 | 余量 |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | `Slice01.Metric.Contrast.Text` | metric | 最差 6.47:1（on-surface-var #aeb9be on select #143543）；亮色最差 6.59:1（#475258 on warn-container #ffe6b5） | ≥ 4.5 | pass | 1.97 |
| 2 | `Slice01.Metric.DeltaE.StrokeRole` | metric | ΔE76 6.95（token：#c6d0d5 vs #dbe3e8）/ 7.06（截图像素：#c6d0d5 vs #dce3e7）；暗色 6.70（#3a444a vs #2b353b） | ≥ 6 | pass | 0.70 |
| 3 | `Slice01.Metric.PointerTarget.Control` | metric | 工具条最小 28（段控 segHeight 28；文字/图标按钮 btnHeight 30） | ≥ 28 | pass | 0 |
| 4 | `Slice01.Metric.PointerTarget.Row` | metric | 30（rowHeight，`ui/comp_row.go#selectRow`） | ≥ 24 | pass | 6 |
| 5 | `Slice01.Compare.TopbarHeight` | compare | |44 − 44| = 0 | tolerance 1 | pass | 1 |
| 6 | `Slice01.Compare.BtnHeight` | compare | |30 − 30| = 0（不含段控） | tolerance 1 | pass | 1 |
| 7 | `Slice01.Compare.TableRowHeight` | compare | |30 − 30| = 0（原比 tableRowHeight 24 → 6，超容差） | tolerance 1 | pass | 1 |
| 8 | `Slice01.Derived.TypeSteps` | derived | distinct {12, 11} = 2 | ≤ 4 | pass | 2 |
| 9 | `Slice01.Derived.SpacingSteps` | derived | distinct {0, 8} = 2 | ≤ 5 | pass | 3 |
| 10 | `Slice01.Derived.AlignLines` | derived | distinct {≈464, ≈1040} = 2 | ≤ 3 | pass | 1 |
| 11 | `Slice01.Metric.Registry.RowAndType` | metric | offRegistry = 0（盒高 30 / 36 / 40 / 28 / 26 / 18 与字号 12 / 11 / 12.5 全在登记集合内） | == 0 | pass | — |

取值来源：

- 对比度：`tokens` 的 light / dark 值按 WCAG 相对亮度算；对象屏实际出现的组合（surface / surface-2 / bg / select / warn-container）全算过，最差 6.47。
- ΔE76：#c6d0d5 vs #dbe3e8 按 CIELAB（D65）算 6.95；截图里 hair 落在 #dce3e7 是 `screencapture` 色偏，同一配对算 7.06，与契约原记的实测值一致。
- 盒高 / 字号：`ui/type.go` 的常量（rowHeight 30、headerHeight 28、paneTitleHeight 36、stripHeight 40、segHeight 28、btnHeight 30、iconBtnHeight 26、badgeHeight 18、typeData 12、typeCaption 12.5、typeHint 11、typeLabel 11），与 `contract.json#geometry / #typography` 同源。
- 左对齐线：1440 宽下 sidebar 240 + pageRow 内距 12 + 类别树 200 + 列距 12 → 点表列与卡片头 x≈464（卡边 1px 计入时 465）；检查器列 1440 − 12 − 388 = 1040（卡边计入时 1041）。两列，去重 2 条。

## 2. 契约就地改写（4 条）

| 条目 | 原写法 | 改成 | 原因 |
| --- | --- | --- | --- |
| `Slice01.Compare.TableRowHeight` | `compareTo: contract://geometry.tableRowHeight.value`（24） | `contract://geometry.rowHeight.value`（30） | 对象点表行按列表行档 30 绘制（`ui/panels.go#objectRow` → `selectRow`，token-mapping §1.2「实例行 / 点表行 rowHeight 30」），原写法 |30 − 24| = 6 超 tolerance 1，S6 必 fail。`tableRowHeight` 24 是账本 / 目录 / 数据集等 `table.row` 的档 |
| `Slice01.Metric.Registry.RowAndType` | 登记集合只列 4 个行高（30 / 24 / 28 / 40），selector 含 `objects.detail.rows` | 登记集合改为 geometry 高度取值去重 18 / 22 / 24 / 26 / 28 / 30 / 36 / 38 / 40 / 42 / 44 / 52；selector 改为 `objects.points.row|objects.card.header|objects.toolbar|objects.detail.labels` | 对象屏卡片头是 `paneTitleBand` 36（原集合没有 36，也不在 geometry 里）；详情读数行高度随字号自适应，不是固定行高档。不改则 offRegistry 恒 ≥ 1，S6 必 fail |
| `Slice01.Metric.DeltaE.StrokeRole` | desc 只写「实测 7.06」 | desc 写清 token 值 6.95 / 截图 7.06 / 暗色 6.70，门槛 6 不变 | 7.06 是截图像素值（hair 色偏到 #dce3e7），token 值是 6.95，两者都 ≥ 6 |
| `Slice01.Derived.AlignLines` | desc 写「左/右对齐线 ≤3」，prop 只有 `leftEdge` | desc 改为只判左对齐线（元素盒左边 x，不含内距） | 一条 observable 只测一个聚合量；左右同时判无法回写到单个 measured 值 |

同时改写的还有 4 条 desc（阈值不变，只把值写准）：`PointerTarget.Control`（去掉「四屏同为 24–30pt」——geometry 档为 22 / 26 / 28 / 30，工具条最小 28 正好在门槛上）、`PointerTarget.Row`（点表行 30，24 只是下限）、`Contrast.Text`（补最差值）、`Compare.BtnHeight`（写明不含 `seg.view` 28）。`Derived.TypeSteps / SpacingSteps` 的 desc 补上 A 下的实得档数。

新增 geometry 一条：

```json
"paneTitleHeight": { "value": 36, "go": "paneTitleHeight",
  "note": "面板标题带高度（对象屏卡片头：类别 / 范围 / 块 / 搜索 一行）；画板 Objects-A .pthead 36，实现 ui/comp_surface.go#paneTitleBand；登记集合与对象屏盒高抽样用" }
```

`contract.mjs emit` 已重出 `ui/contract_gen_test.go`（`{"paneTitleHeight", paneTitleHeight, 36}`），`contract.mjs verify` all checks passed，`go test ./ui -run TestContractGeometry` 通过。

## 3. 正例 fixture

- `tools/contract-eval/fixtures/slice01-positive.json`：11 条按上表实得值写的正例（capture `cap-1440x900-2x`，viewport 1440×900、scale 2、png 2880×1800）。它是契约侧的达标值集合，不是真机测量记录。
- `tools/contract-eval/selftest.mjs` 读该 fixture，对 `docs/design/contract.json` + `docs/slices/slice-01/scope.json` 求值：要求 pass 11 / fail 0 / unverified 0，并调用 `run.mjs` 断言 exit 0。任一条门槛被改到 A 达不到，这条正例立刻转红。
- 实跑：`node tools/contract-eval/run.mjs --evidence tools/contract-eval/fixtures/slice01-positive.json --scope docs/slices/slice-01/scope.json` → `pass 11 / fail 0 / unverified 0`，exit 0；`make contract-eval`（selftest）exit 0。

## 4. 留给后续片 / S6 的事项

1. `Objects-A.dc.html` 的点表单元格标了 `data-component="table.row"`（契约 24），实现与 A 方向渲染都是 30（`rowHeight`）。S4 画板侧应改标 `row.list`；本文件不改画板与 canvas hash。
2. 方向 A 的 S2 渲染稿 `a-instrument.html` 把卡片头带画成 42、搜索框 28，实现与画板是 36 / 26。S2 渲染是方向稿不是测量基准，契约按实现与画板登记。
3. `objects.detail.labels` 抽的是详情标签文字（11），详情读数行本身的高度不抽；`objects.card.header` 内的搜索输入框字号随 MyGo 默认，未进登记抽样。
4. 像素测量方法（行高 / 盒高如何从截图取两条边、1px 反走样容差）仍按 `contract-spec.md` §5 是 slice-01 待交付件（D2），本文件只冻结取值。
