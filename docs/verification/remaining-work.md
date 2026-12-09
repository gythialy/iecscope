# 剩余工作 · 2026-12-07 22:05 更新

## 本轮完成

| 项 | 之前 | 现在 |
|---|---|---|
| flows 步数 | 63 | **69**（16 组） |
| 有真实测试 | 63/63 | **69/69（100%）** |
| observable id 在代码里 | 63/63 | **69/69（100%）** |
| text observable | 17/63（27%） | 19/69（28%） |
| shape 断言 | 9/63（14%） | 9/69（13%） |
| G1/G3/G4/G5/G7/G9 | 绿 | 绿 |
| `make check` | clean | clean |
| 画布 12 道审计 | 绿 | 绿 |

## 本轮新增的三组功能

### F3.4 报文对比（S15，3 步）

`ui/compare.go`：最多 4 帧并排，同一字段标差异。

- 键是 `(layer, name, occurrence)`：一个帧里 IOA 会重复出现，只按名字配对会把第三个 IOA 和第一个比
- 缺席画 `—` 不算差异：短帧不是不同的值
- 差异行用 `p.ErrBG` 底 + `p.Danger` 字
- 上限 4 帧，第 5 个的拒绝**在按钮旁就说**，不是按了才说

### F13.1 / F13.2 数据集块编辑（S16，3 步）

- `retypeBlock`：改块范围，**名字跟着地址走**（不是平移）。从 1–10 改成 1–12，1、2 号点的名字还在
- `setInitialValue`：初值就地校验，装不下就拒绝且原值不变
- `setBlockRule`：只给这一块的点套规则，同类别另一块不动；每条规则的 IOA 是自己的点

### F6.2 / F6.3 文件传输

原本以为缺，查下去发现**已经完整**：`Progress{Phase, Bytes, Total, Path}` 早就在画，校验和失败 + `retryFile` 也在。是我上一版清单判断错了。

## 两轮复审抓到的真问题

| # | 问题 | 怎么发现的 |
|---|---|---|
| 1 | `Compare.Field.TimeTag` 永远不会渲染——`trace` 产出的字段名是 `information element`，没有 `Time tag` | 复审要求用真实解码器验证；我的测试自造字段名所以假通过 |
| 2 | `CheckValue` 只按类别判，不按类型：归一化 `M_ME_NA_1` 收 12.48，编码器却钳到 1.0 | 复审对比 `sim.Value` 后指出 |
| 3 | 后一帧多出的字段被静默丢弃 | 复审 A1 |
| 4 | 首列不是「正在读的那一帧」（与注释相反） | 复审 A3 |
| 5 | `pinCompare` 允许 4 帧但 UI 3 帧就拦 | 复审 A4 |
| 6 | `flow.md` 记着 59 板 / 12 条 flow，实际 32 / 16 | 复审 A5 |

修法：`CheckValue` 改成调 `sim.Value`（同一个校验器，不写第二份）；对比测试新增 `TestCompareUsesTheDecodersOwnFieldNames` 走真实 `trace.Frame`。

## 仍待处理

| # | 项 | 状态 |
|---|---|---|
| 1 | shape 断言 13%（9/69） | 多数仍只看「元素存在」 |
| 2 | 目录选择器（F12.4） | MyGo 0.11 无此 API，用只读文本 |
| 3 | `ui.css` 里 `.side-item.child .dot` 的 `position:relative` 冗余 | 值相同、零视觉后果 |
| 4 | `mygo-*` skill 元数据写 0.10.0 | 等版本决定 |
| 5 | 待提交 | 按你的要求：全部完成后统一提交 |

## 复核

```bash
cd /Users/gythialy/Developer/GitHub/iecscope
make check
node ~/.config/alma/skills/06-check-parity/scripts/gates.mjs
node ~/.config/alma/skills/06-check-parity/scripts/debt.mjs
./tools/canvas-audit/run.sh
```

## 本轮新增文件

```
ui/compare.go              报文对比（S15）：字段配对、差异标记
ui/compare_test.go         8 个测试，含一个走真实 trace.Frame 的
ui/dataset_batch_test.go   6 个测试，含一个验证与 sim.Value 一致
```

## 本轮改动

```
internal/dataset/model.go  CheckValue 改为调用 sim.Value
ui/datasets.go             setBlockRule / retypeBlock / setInitialValue + 块行 UI
ui/detail.go               「对比…」入口
ui/observables.go          5 个新 id
docs/design/contract.json  S15/S16 两组 flow
docs/product/flow.md       台账数字更新
```
