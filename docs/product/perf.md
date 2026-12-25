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
4. **24 h 巡检内存（NFR10）** —— status: target, not measured。负载钉死：1 个主站实例连 1 个模拟从站，1 帧/秒，账本默认 50 000 行，不跑文件传输，MCP 关闭（NFR1 的 100 000 行是压力目标，不是巡检负载）。每 60 s 采 RSS 与 Go heap，预热 60 min 后最小二乘算斜率，并记录最大单次跳变（台阶不许被斜率摊薄）。目标：RSS 峰值 ≤ 250 MB、斜率 ≤ 100 KB/h（≈ 2.4 MB/24 h，< 1% 峰值）。limiter：有界账本与每帧净分配为零，不是串口/网络 IO。runs：3 次取最差，同 commit、同配置；硬件基线 macOS Apple Silicon 8 核/16 GB，另在 4 vCPU/8 GB Linux 复跑一次。
5. **每连接内存（NFR11）** —— status: target, not measured。pprof `inuse_heap`，采样前 `runtime.GC()`、空闲 60 s，以 N=0 为基线，N=1/16/64 求差值 ÷ N，只计入站方向。目标：每连接 ≤ 256 KB（16 连接 ≤ 4 MB，64 连接 ≤ 16 MB）。满载定义：64 个主站连接、每个 1 s 轮询、账本满，运行 5 分钟后进程 RSS ≤ 400 MB（这是独立的上限：每连接预算只占它的 4%，两者都要满足）。limiter：每连接 k/w 窗口、ASDU 反序列化缓冲与 socket 缓冲，不是 IO 带宽。runs：3 次取中位数，同一二进制 / 配置 / CA 集。

两者都等 E10.2 的 bench：`repro: go test -bench 'Benchmark(Patrol24h|ConnHeap)' -benchmem ./internal/...`（bench 尚未写，写了才把 status 改成实测）。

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
