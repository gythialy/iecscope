# 数据竞争分析（2026-12-08）

`go test -race ./ui/` 报 150 处。本文是根因分析，不是逐条清单。

## 一句话结论

**瓶颈不在「哪一行没加锁」，而在用了一个自制的、可选注入的 `SetUpdater` 队列代替框架自己的 `ui.Post`。**
27 个测试文件里只有 2 个设置了它，其余 25 个窗口的 `a.update` 是 nil，于是 goroutine 里的 `redraw()` 直接走到 `bump()` → 写 signal → 与 painter 的 `Get()` 竞争。

## mygo v1 的线程模型（来自官方文档）

`docs/ui/data.md` 的定义是权威：

| 位置 | 能读 signal | 能写 signal |
|---|---|---|
| view body / painter | ✅（只读一次） | ❌ `mygo vet` 报告 |
| `Watch.compute` | ✅ tracked | ❌ 只读 |
| `Watch.apply` | ✅ untracked | ✅ **这是写 signal 的正规位置** |
| `Effect` | ✅ | ❌ 明确「may not write signals」 |
| handler（OnClick 等） | ✅ | ✅ |
| **goroutine** | ❌ | ❌ 必须 `c.Post` |

> `Views read signals on the main thread, where work must stay fast`

所以 goroutine 里唯一合法的路径是：**读到主线程 → 用 `ui.Current().Post(fn)` 把写带回去**。

## 我的实现错在哪

`ui/view.go`：

```go
func (a *App) SetUpdater(fn func(func())) { a.update.Store(&fn) }

func (a *App) redraw() {
    if fn := a.update.Load(); fn != nil {
        (*fn)(a.redrawOnMain)   // 有队列：正确
        return
    }
    a.redrawOnMain()            // 没队列：goroutine 直接写 signal ← 竞争源
}
```

而 `SetUpdater` 的使用者：

```
ui/lang_test.go     ← 只有这两个设置了
ui/panels_test.go
```

27 个测试文件里 25 个没设置。生产窗口（`shell.go`）也没有设置 —— 也就是说**真实运行时这条路径同样不安全**，只是肉眼看不出来。

## 为什么「运行时没问题」是错觉

`redrawOnMain()` 里的 `bump()` 写的是 `*u.Signal`。框架的 signal 内部有 tracker 状态（`reactive.track`），goroutine 写它时：

1. 改 tracker 指针 → 与主线程 `Get()` 的 track 竞争
2. 触发 effect drain → 在 goroutine 上跑整条 effect 链
3. 那条链里读的每个 signal 都在改 tracker

这就是 `-race` 报出上百条的原因：**一次错误的写会污染整条链**。

## 实测：改对之后的效果

我试过用「线程归属 + park」绕过（等价于判定 `onMain`），race 从 150 降到 13。但这个方案破坏了 v1 的 frame 语义（`Tester.Frame()` 只增量重绘，不重跑 view），导致 pane 测试失败，所以撤回了。

**这证明方向对，只是不该自己发明机制 —— 框架已经有 `Post`。**

## 正确的修法

### 1. 删掉 `SetUpdater` / `a.update`

改用框架的 `u.Current().Post`。它在 `Tester` 里也完全可用（已实测）：

```go
// ui/tester.go:110
func (h *testHost) post(fn func()) {
    h.mu.Lock()
    h.posted = append(h.posted, fn)
    h.mu.Unlock()
}
```

`frameAt` 会在测试主线程上 `takePosted()` 并执行 —— 与真实窗口同一条路径。

### 2. `redraw()` 只需要一条路

```go
func (a *App) redraw() {
    c := a.ctx          // 挂载时存下，不在 goroutine 里取
    c.Post(func() {
        a.mu.Lock()
        defer a.mu.Unlock()
        a.bump()
    })
}
```

`Post` 是无条件排队的，由 frame 消费 —— 不需要判断「现在是不是主线程」。

### 3. 所有 goroutine 里的直接写都要过 `Post`

已定位的位置：

| 文件 | 行 | 内容 |
|---|---|---|
| `ui/view.go` | 461, 473 | `redraw` / `redrawOnMain` 的 `update` 路径 |
| `ui/cells.go` | 249 | `postRedraw` 的 fallback |
| `ui/redundancy.go` | 262 | `postSetRedMsg` 的 fallback |
| `ui/simulation.go` | 348, 416 | `endSim` / patrol addr 的 fallback |

这 6 处 `if fn := a.update.Load(); fn == nil` 的 fallback 分支全是竞争源，去掉 fallback、只走 `Post`。

### 4. 只读的跨线程字段用专用锁

已经改好并保留的（这部分是对的）：

| 字段 | 锁 | 说明 |
|---|---|---|
| `busy` | `busyMu` | 读操作从 goroutine 清它 |
| `cmd.selected` | `cmdMu` | 执行完在 goroutine 写 |
| `station` | `stationMu` | station 事件在自己的 goroutine |
| `pending` | `pendMu` | 两个窗口共用一个 App |

这类「数据本身跨线程」的字段，锁是必要的；而 signal 的写不该用锁，该用 `Post`。

## 结论

| 项 | 数 |
|---|---|
| 现状 race | 150 |
| 根因 | 25/27 测试窗口的 `a.update == nil`，`redraw` 在 goroutine 里直接写 signal |
| 修法 | 删 `SetUpdater`，统一走 `u.Current().Post` |
| 预计影响的文件 | 6 处 fallback + `shell.go` 的挂载点 |

**这不是「加锁能解决」的问题**，是把「跨线程写」这条路径从自制队列换成框架队列的问题。改完之后 `-race` 才有机会清零。
