# 复审 · 2026-12-07 新增 S15/S16

## 结论
**2 处阻塞**（S15.2 的 observable 在真实帧上不可达；`CheckValue` 按类别而非按类型判值域，S16.2 的「装不下的值就地拒绝」只覆盖了非数字垃圾）。其余一致：6 个 `observable.id` 都在 `ui/` 源码里有引用点，6 个 `test` 名都在仓库里真实存在且跑绿，`flow.md` 的 69 步与 `debt.mjs` 实际输出逐项相符。

核对方式：只读 + 脚本（`debt.mjs` / `contract.mjs verify` / `gates.mjs` / `go test` / `grep`）。**未跑 playwright 画布审计。**

## 核对

| # | 项 | 结果 | 证据 |
|---|---|---|---|
| 1 | 契约 S15/S16 共 6 步，`observable.id` 是否真的出现在 `ui/` 源码里 | **6/6 有引用点，但其中 1 个是死分支** | `Compare.Summary` → `ui/compare.go:244`；`Compare.Field.TimeTag` → `ui/compare.go:290`；`Compare.AtLimit` → `ui/compare.go:127`→`ui/detail.go:53`；`DatasetEditor.BlockRange` → `ui/datasets.go:282`；`DatasetEditor.Initial` → `ui/datasets.go:327`；`DatasetEditor.BlockRule` → `ui/datasets.go:310`。常量定义集中在 `ui/observables.go:154,298-307` |
| 2 | 6 个 `test` 名字是否真实存在于仓库 | 一致（6/6） | `ui/compare_test.go:197` `TestComparePanelRendersTheColumns`；`:23` `TestCompareMarksOnlyTheFieldThatDiffers`；`:130` `TestCompareLimitIsFour`；`ui/dataset_batch_test.go:55` `TestRetypeBlockKeepsTheNamesItStillCovers`；`:97` `TestInitialValueRefusedInPlace`；`:24` `TestBlockRuleTouchesOnlyItsOwnBlock`。`go test ./ui -run 'TestCompare\|TestBlockRule\|TestRetypeBlock\|TestInitialValue\|TestCheckValueRange'` → **14 passed** |
| 3 | `docs/product/flow.md` 的 69 步与 `debt.mjs` 实际输出 | 一致 | `debt.mjs` 实跑：`69 step(s) · test 69 (100%) · id 69 (100%) · shape 9 (13%) · text-observable 19`，16 条 flow，S15 与 S16 各 `3 steps / 3 test / 3 id / 1 text / shape 0`。flow.md 第 13 行逐字抄了同一串；第 8 行「16 场景 / 69 步」与 `contract.mjs verify` 的 `16 flow(s), 69 step(s)` 相符 |
| 4 | `compareFrames` 边界：空输入 / 单帧 / 字段数不同 / 重复字段 | 空输入、单帧、重复字段正确；**「后面的帧多出的字段」被静默丢弃**（见阻塞项外的告警 A1） | `ui/compare.go:60` 空输入返 nil；`:66` 只以 `frames[0]` 建行；`:86-97` 后帧按 `(layer,name,occurrence)` 命中才填，未命中直接跳过；`:104-121` 只对 `Present` 的列比差异；`compareCell` `:143` 有越界与缺席保护。重复字段按 `nextKey`/`occurrence` 正确配对（`TestComparePairsRepeatingFieldsByOccurrence` 覆盖） |
| 5 | `internal/dataset/model.go` 的 `CheckValue` 四类值域是否与类型定义一致 | **不一致（阻塞）** | 见阻塞项 B2 |
| 6 | 契约 `flows.S15.why` / `S16.why` 引用的步号是否指向对的事 | 不一致（非阻塞，文案缺陷） | S15.why 写「S13.2 is the acceptance F3.4 writes」，但 `flows.S13` 只有 `S13.1`（进工作区）；S16.why 写「S14.1's names survive a widening」，而 S14.1–S14.3 是侧栏悬停/连接悬停/连接行动作，与块范围无关。两处 `why` 是照抄邻条 flow 的句式 |
| 7 | `compareLimit = 4` 与 UI 的实际准入是否自洽 | 数值一致，准入口径有一处不一致（非阻塞） | `ui/compare.go:25` `compareLimit = 4`；但 `pinCompare` 允许 pin 到 4（`:185`），`ui/detail.go:53` 在 `len(a.cmp)+1 >= 4`（即已 pin 3 帧）时就把按钮换成了提示。从 UI 走最多 pin 3 + 当前帧 = 4 列，与文案「最多同时对比 4 帧」自洽；`pinCompare` 的 4 上限只被测试直接调用 |
| 8 | 本轮新增代码是否被门禁看得见 | 一致 | `gates.mjs`：G1/G3/G4/G5/G7 **全绿**；G9 红（`02/03: goldfish report is older than what it reviewed: docs/design/contract.json changed after the newest report`）——即本份报告正是它要的重跑。`debt.mjs` 归零：`test 69 (100%)`、`id 69 (100%)` |
| 9 | S15/S16 的断言能否看见版面 | 不能（与全体一致，非本轮新增问题） | `debt.mjs` `shape` 列 S15 `0/3`、S16 `0/3`，并列入 `assertions cannot see layout`。S15.1 的 `expect: "对比 2 帧"`、S16.1 的 `expect: "12 points"` 是散文式期望，`TestComparePanelRendersTheColumns` 只查 `#1/#2` 存在，`TestRetypeBlockKeepsTheNamesItStillCovers` 只查 `Len()==12` |
| 10 | `flow.md` 其它行的数字 | 第 13 行准确；第 3 行（stage 03）证据已过期（非阻塞） | flow.md 写 `✓ artboards: 59 board(s)` / `stateMatrix 51 pair(s)`，今日 `contract.mjs verify` → `32 board(s)` / `44 screen/state pair(s)`；这行是 12-05 留下的旧产出，不是本轮改动 |

## 阻塞项

### B1 · `Compare.Field.TimeTag` 在真实报文上永远不会渲染（S15.2 的 observable 不可达）

`ui/compare.go:289-291` 只在 `r.Key.Name == "Time tag"` 时挂 `ObsCompareTimeTag`，但 `trace` 包从不产出名为 `Time tag` 的字段：`g60870@v0.2.1/trace/trace.go` 的全部字段名是 `start` / `length` / `control` / `address` / `checksum` / `end` / `single` / `length repeat` / `start repeat` / `type` / `count` / `cause` / `originator` / `common address` / `payload` / `information object address` / `information element`（无 `Time tag`；时标字节是 `information element` 的十六进制值的一部分）。全仓 `grep "Time tag"` 只命中 `ui/compare.go` 与 `ui/compare_test.go`。

后果：S15.2 的大门读数是靠 `observables.go` 里的字符串常量 + 一条永假分支通过 `debt.mjs` 的 `id 69 (100%)`；`TestCompareMarksOnlyTheFieldThatDiffers` 之所以绿，是因为它自己造了一个 `field(trace.LayerASDU, "Time tag", …)`（`ui/compare_test.go:28,34`），真实两帧「只差时标」时被标记的行叫 `information element`。F3.4 声称的可观察点（只有时标那一行被标）在应用里观察不到。

修法二选一：把 id 挂在会真的出现的那一行上（`information element` / 或按 `Offset` 认时标字节），或让 `trace` 侧把 CP56Time2a 拆成具名字段（这是上游包，需另开）。

### B2 · `CheckValue` 判的是「类别」不是「类型」，S16.2 的「装不下的值就地拒绝」对 AI/AO 不成立

`internal/dataset/model.go:324-363` 用 `CategoryOf(t)` 分四支判值域，同一类别下的类型差异被抹平；而 `allowed`（`:230-235`）里 AI 有 4 个类型、AO/DI/DO 各 2–3 个，值域并不相同：

| 类型（类别） | 该类型的实际值域 | `CheckValue` 实际接受 | 后果 |
|---|---|---|---|
| `M_SP_NA_1`（DI，单点） | 0/1 | 还接受 `"2"`、`"3"`（`:341-343` 按双点放行） | `sim.Value` 的 `KindSingle`（`internal/sim/outstation.go:120-126`）拒绝 → `stationPoints` 里 `continue`（`internal/instance/station.go:142-145`）→ **该点从站里静默消失** |
| `M_DP_NA_1`（DI，双点） | 0..3 | 还接受 `合/分/on/off/true/false` | 同上：`KindDouble` 只收 `Atoi` 的 0..3，`合` → 拒绝 → 点静默消失 |
| `M_ME_NA_1` / `C_SE_NA_1`（归一化） | −1..1 | 任意有限浮点（`12.48` 也放行，`TestCheckValueRange` 还把它写成期望） | `KindNormalized` 静默**钳位**到 ±1（`outstation.go:148-160`）→ 初值 `12.48` 上线变 1.0，界面不报错 |
| `M_ME_NB_1`（标度化，int16） | −32768..32767 | 任意有限浮点（`1e9`、`12.5` 都放行） | `KindScaled` 拒绝 → 点静默消失 |
| `C_DC_NA_1`（DO，双点） | 0..3 | 只接受 0/1（`:346-351` 只列 0/1 词表） | 合法的 `2`/`3` 被拒 |

`Validate` 完全不看 `Point.Value`（`internal/dataset/validate.go` 内无任何 `.Value` 引用），所以 `CheckValue` 是初值唯一的关口。于是 S16.2「在点行初值里输入类型装不下的值 → 就地拒绝、原值不变」只对**非数字垃圾**成立：`TestInitialValueRefusedInPlace` 用的是 `"not a number"`，`TestInitialValueAcceptsTheWordsADigitalPointHas` 用的是 `"大概"`。真正的「装不下」——归一化越界、标度化越界、单点填 2/3——既不在编辑器被拒，也不在站里报错，只在某个 `continue` 里少一个点。

修法：`CheckValue` 改按 `TypeID` 分派，值域与 `sim.Value` 的 kind 表对齐（`station.KindNormalized` −1..1、`KindScaled` int16、`KindSingle` 0/1、`KindDouble` 0..3），并让 `TestCheckValueRange` 的 `M_ME_NA_1 "12.48"` 一行从 `ok: true` 改为 `false`。

## 告警（不阻塞，但会被下一次复审翻出来）

- **A1 · 后帧多出的字段被静默丢弃**：`compareFrames` 只以 `frames[0]` 建行（`ui/compare.go:66`），后帧有而首帧没有的字段命中不到 `index`（`:92`）就跳过，既不建行也不计入 `Differ`。两个字段数不同、且**首帧较短**时，`compareSummary` 会读成「0 处不同」——正是 `compareSummary` 注释里说它要防的那件事（`:132-134`）。契约 `S15.why` 只写了反方向的规则（「a frame does not have it → em dash」），没覆盖这一侧。建议补一行：未被首帧收录的键追加为尾行，值为空。
- **A2 · 首列失效时整张对比表塌成 0 行**：`compareBody` 把 `rows` 里找不到的 pinned 帧填 `nil`（`ui/compare.go:216-220`），注释说「its column is empty rather than dropped」，但 `compareFrames` 用 `frames[0]` 定行——若第一个 pin 的帧被过滤掉或滚出账本（`a.Rows.Snapshot()` 只给可见行，账本默认 50 000 行），`rows` 直接为空，其余列全部消失，摘要变成「N 帧 · 0 个字段」。触发条件是 pin 之后改筛选条件，不算罕见。
- **A3 · 「首列是操作员打开的那一帧」的注释与代码不符**：`pinCompare` 把帧**追加**到 `a.cmp` 末尾（`:186`），`compareBody` 又把当前帧追加到最后（`:208-210`），所以首列是最早 pin 的那一帧，不是「正在读的那一帧」，与 `compare.go:191-195` 与 `:204-206` 两处注释相反。行为本身可接受，注释要改。
- **A4 · `compareFrame` 的 pin 上限两处不同**（见核对 #7）：`pinCompare` 允许 4，UI 在 3 就拦。建议把 `pinCompare` 的上限改成 `compareLimit-1`，让两处口径一致。
- **A5 · `flow.md` 的旧证据过期**：第 3 行（stage 03）的 `59 board(s)` / `stateMatrix 51` 与今日 `32` / `44` 不符；第 24 行「**12 条 flow 全部完成**」与契约 16 条不符（S13/S14/S15/S16 未计入），`docs/product/feature-breakdown.md` 的场景表也仍只有 12 行（无 S13–S16）。台账是 06 的输入，留着会在下一次 G7 前误导人。

## 一致的部分（复述一遍，避免被当成没查）

- 契约 S15/S16 六步齐全，每步都有 `observable` + `test` + `board`（`contract.mjs verify` → `16 flow(s), 69 step(s) with observable + test + board`，`all checks passed`）。
- 6 个测试名全部真实存在，`go test ./ui` 相关 14 个测试全绿。
- `debt.mjs` 的 69 / 100% / 100% / 9 / 19 与 `flow.md` 第 13 行逐字一致。
- `compareFrames` 的空输入、单帧、重复字段按 `(layer, name, occurrence)` 配对、缺席画破折号而非标差异，四处都正确且有测试覆盖。
- `setBlockRule` 逐点写回各自 IOA 的规则（`ui/datasets.go:452-456`），`retypeBlock` 按地址搬运 name/value/quality/rule（`:476-490`），与 S16.1/S16.3 的验收文字相符。
