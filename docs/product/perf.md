# 性能与数字证据 · iecscope

> 规则：没有 `limiter` 和 `runs` 的数字不许进 PR、文档或验收结论。
> 本文由 `06` 的 G5 校验：只有标了 `metric:` 的段落会被当成"数字主张"。

## 尚无基线
- status: no-baseline
- why: 这个仓库没有 `Benchmark` 函数，协议层的吞吐/延迟归 g60870，它那边有自己的 bench。
  本仓库里值得测的三类数还没测过，见下。

## 待建基线（按价值排序）

1. **10k 点导入耗时** —— 数据集导入是最长的同步路径，用户会等。驱动：`go test -bench BenchmarkImport -benchmem ./internal/...`（bench 还没写）。
2. **UI 布局断言耗时** —— `ui.NewTester` 全量 51 屏断言跑一次的时间，决定 `make check` 能不能进 pre-commit。
3. **帧时间** —— `tt.FramePending()` 为 false 前的帧数，用虚拟时钟 `tt.Advance` 量，不用 `Sleep`。

## 样板

照抄，替换尖括号。留在代码块里不算数字主张；粘到外面就会被 G5 校验。

```text
## 10k 点导入耗时
- metric: 导入 10k 点耗时，ms，越小越好
- date: 2026-12-05
- commit: abc1234
- 方法: 冷启动，单次导入，取 7 次
- limiter: 单核解析 + 结构体分配，不是 IO
- runs: 7 · 412ms · 388–451ms
- verdict: faster
- repro: `go test -bench BenchmarkImport -benchmem ./internal/...`
```
