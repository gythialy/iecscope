# 设计与实现的缺口清单 · 2026-12-07

> **已被 2026-12-09 的台账取代**：`docs/product/flow.md` 的「2026-12-09 状态」与
> 「仍红的两屏」两节是当前结论。本文保留作 12-07 当时的盘点记录，其中设置页重写、
> 概览视图、S14 交互、报文对比、数据集块编辑等条目此后都已落地，不再代表现状。
>
> 目的：把「设计已完成、代码没跟上」的地方全部列出来，按严重度排序。
> 方法：契约 `artboards[].features` / `flows[].steps[].observable` 逐项对照代码符号与 i18n 文案。
> 判据不是「我觉得」，是：**契约点名了 observable 或功能，代码里能否找到对应实现**。

## 判据说明

| 符号 | 含义 |
|---|---|
| ✅ 已实现 | 有渲染函数 + observable 被引用 |
| ⚠️ 部分 | 后端有、UI 片段有，但设计要的形态不同 |
| ❌ 未实现 | 契约要求，代码零命中 |

核对命令（可重跑）：

```bash
# step 级
python3 /tmp/gapcheck/fids.py      # 每 flow 的 observable 落地率
# 功能级
python3 /tmp/gapcheck/keys.py      # MVP/P1 功能的 i18n 文案是否存在
```

---

## 一、整片未实现（最严重）

### 1.1 `flows.S14` · 侧栏与工具栏动态交互 —— 1/17 步

| 组 | 步 | 状态 | 缺失内容 |
|---|---|---|---|
| 侧栏悬停浮出动作 | S14.1–4 | ❌ | 行内动作按钮 `opacity 0→1`；副标题让位 |
| 右键菜单 + 删除确认 | S14.5–6 | ❌ | 行右键菜单；删除二次确认 |
| 脉冲指示 | S14.7–9 | ❌ | 活动连接脉冲；3s 无报文转灰；`prefers-reduced-motion` 降级 |
| 视图切换 | S14.10 | ✅ | 2026-12-07 已接回 |
| 悬停点「停止」 | S14.11 | ❌ | 依赖侧栏悬停先落地 |
| 拖拽分隔 | S14.12–13 | ❌ | 右缘 4px 热区；双击复位 240 |
| 工具栏溢出 | S14.14 | ❌ | 宽 <1180 收 4 个操作进 `Toolbar.Overflow` |
| 发送四态 | S14.15–17 | ❌ | sending / done(1.2s) / retry |

**代码证据**：8 个 observable id 在 `ui/observables.go` 里**连常量都没有定义**，
`grep -rn "SidebarRow.Hover" --include=*.go` 零命中，只在 `contract.json` 出现。

---

## 二、形态不一致（设计了新形态，代码还是旧形态）

### 2.1 设置页 —— 结构完全不同 ⚠️ 最严重的一处

| | 设计 | 代码 `ui/settings.go` |
|---|---|---|
| 窗口 | 独立窗口 760 宽，5 页 | 主框架内的面板 |
| 导航 | 单组「通用」下 5 项：网络 / 数据与时标 / 录制 / 外观与语言 / Agent 访问 | 无导航 |
| 布局 | 分组卡 `.grp`（每组一个框） | 单卡片内 7 段连续行 |
| 分段 | `protocolRows` / `windowRows` / `instancesRows` / `setsRow` / `agentSection` / `languageRow` / `applyRow` | — |
| 底栏 | 取消 + 保存 | 只有 `applyRow`（应用并连接），无取消 |

**要做的**：整体重写 `settingsPane`，按设计的 5 页拆分，加 Draft 层（取消要能丢弃）。

### 2.2 概览视图 —— 缺整屏

契约 `overviewa` 挂 `F1.6 / F5.2 / F9.2`，设计是「只读档案卡 8 行 + 修改入口」。
代码里 `panelOverview` 枚举刚加，但**没有 `overviewPanel` 渲染函数**——切过去是空白。

### 2.3 通信状态栏（D 区）—— 内容不符

设计：`ready · TX 12 480 · RX 9 214 · 错误 0 · 账本 4 812 · 丢弃 0`
代码：有状态栏，但字段与设计的六个计数不完全对应（`收发 3 / 3` 合并了 TX/RX）。

---

## 三、单点缺失

| # | 功能 | F-ID | 优先级 | 状态 | 证据 |
|---|---|---|---|---|---|
| 3.1 | 报文对比（最多 4 窗，同路径标差异） | F3.4 | P1 | ❌ | `ui/detail.go` 仅 137 行，无 compare |
| 3.2 | 对象页「强制…／取消强制」按钮 | F5.4 | MVP | ⚠️ | `station.go:245` 有 `Force`、`:230` 有 `Release`，但 i18n 只找到「强制」，按钮文案未成对 |
| 3.3 | 数据集编辑器的「初值 / 改块 / 块内批量套规则」 | F13.1/13.2 | MVP | ⚠️ | `datasets.go` 有 28 个函数，缺这三个控件 |
| 3.4 | 文件页「备注 / 进度 / 重试该段」 | F6.2 | P1 | ⚠️ | 上传有，分段进度与重试没有 |
| 3.5 | 实例设置「删除此实例…」 | F9.1 | MVP | ⚠️ | 抽屉有 13 个函数，缺删除入口 |
| 3.6 | 设置「重置令牌」 | F11.13 | MVP | ⚠️ | 令牌有显示，重置按钮缺 |
| 3.7 | 向导第 3 步「选择…」（数据目录） | F12.4 | MVP | ⚠️ | 文本框有，目录选择器缺 |

---

## 四、无对应渲染函数的 observable

`ui/observables.go` 定义了 52 个 id，其中 **9 个在渲染代码里零引用**：

| id | 常量 | 所属 |
|---|---|---|
| `CommandDrawer.Result` | `ObsCommandDrawerResult` | 命令抽屉 |
| `InstanceRow.Masters` | `ObsInstanceRowMasters` | 实例行 |
| `InstanceRow.RTU2.State` | `ObsInstanceRTU2State` | 实例行 |
| `InstanceRow.RTU3.Endpoint` | `ObsInstanceRTU3Endpoint` | 实例行 |
| `Points.DI1.Forced` | `ObsPointsDI1Forced` | 对象页 |
| `Points.ForceLabel` | `ObsPointsForceLabel` | 对象页 |
| `Points.Source` | `ObsPointsSource` | 对象页 |
| `Points.Source` | `ObsPointsSourceMaster` | 对象页（与上重复） |
| `Points.UnknownGroup` | `ObsPointsUnknownGroup` | 对象页 |

`Points.*` 那 5 个与 3.2 是同一件事——对象页的强制与来源列没画完。

---

## 五、已确认实现的（不再列入）

核过并且没问题的：

- F5.3 CSV 导出（有 `导出` + `CSV` 文案）
- F6.1 目录读取、F6.2 上传
- F2.9 录制回放
- F13.1/13.2 数据集（类别、类型块、规则都在）
- F11.12 Agent 访问
- F12.4 新建实例向导
- F2.3 暂停
- 资产库 `assetsScreen`
- 报文详情 `detailPanel`（除了 F3.4 对比）
- 实例设置抽屉（除了删除）

---

## 六、建议的批次划分

按依赖排序，每批可独立验证：

| 批 | 内容 | 依赖 | 估量 |
|---|---|---|---|
| A | 设置页按设计重写（5 页 + 导航 + 取消/保存） | 无 | 大 |
| B | 概览视图 `overviewPanel` | 无 | 中 |
| C | 对象页强制三件套（强制/取消强制/来源/未在点表） | 无 | 中 |
| D | S14 侧栏悬停 + 右键 + 删除确认 | 无 | 中 |
| E | S14 拖拽分隔 + 工具栏溢出 | D | 小 |
| F | S14 脉冲指示 | D | 小 |
| G | 发送四态 | 无 | 小 |
| H | 报文对比（F3.4） | 无 | 中 |
| I | 零散补完（重置令牌 / 目录选择 / 删除实例 / 初值改块 / 上传进度） | 各自 | 小 |

每批完成后 G3 的 `flow tests` 覆盖率会上升，最终到 63/63。
