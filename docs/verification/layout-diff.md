# 布局比对 · 2026-12-07

> 05 的逐板比对。每板一行四栏 + 并排图。
> 生成时间：2026-12-07 17:22 (UTC+8)　命令：`tools/canvas-audit/measure.mjs`

## 1. 骨架几何（契约 `chrome` 的实测值）

主框架所有屏一致，这批数字是从渲染实测来的，不是抄的：

| 区 | 值 | 出现在 |
|---|---|---|
| 顶栏 `.headrow` | 1200×44 | 20 块板全部 |
| 工具栏 `.toolbar` | 1200×40 | 15 块板（无视图条的 5 块除外） |
| 侧栏 `.sidebar` | 240×816 | 20 块板全部 |
| 状态栏 `.status` | 1440×28 | 20 块板全部 |
| 工作区 `.main` | 1200×732 | 15 块板（有工具栏的） |
| 工作区 `.main` | 1200×772 | 5 块板（无工具栏：实例列表/向导×3/资产库） |

独立窗口 5 块一致：

| 区 | 值 |
|---|---|
| 窗口 `.win` | 760 × 内容高 |
| 标题栏 `.winbar` | 758×38 |
| 底栏 `.winfoot` | 758×52 |

## 2. 逐板四栏

| 板 | 结构 | 层级 | 形态 | 间距 | 并排图 |
|---|---|---|---|---|---|
| Overview-A | 主框架 · 5 视图 · 无表 | 顶栏/工具栏/侧栏/工作区/状态栏 | 档案卡 8 行 + 编辑态入口 | 卡片 12 / 行 0（hairline） | `shots/Overview-A.png` |
| OverviewEdit-A | 同上 | 同上 | 可编辑行 + 只读标记 | 同上 | `shots/OverviewEdit-A.png` |
| Workspace-A | 主框架 + 命令表单 + 常驻报文表（18 行） | 表单卡 / 预览 / 报文 | 分段控件 ×2 + 十六进制预览 | 表单 14 / 表行 24 | `shots/Workspace-A.png` |
| Objects-A | 主框架 + 点表（14 行）+ 右侧详情 | 类别页签 / 类型块 / 表 / 详情条 | 复选列 + 品质位胶囊 + 规则列 | 表行 24 / 块头 32 | `shots/Objects-A.png` |
| Telegrams-A | 主框架 + 账本（18 行） | 过滤条 / 表 / 详情抽屉 | 方向徽章 + COT 码 | 表行 24 | `shots/Telegrams-A.png` |
| Files-A | 主框架 + 目录（8 行） | 路径条 / 表 | 大小/时间右对齐 | 表行 24 | `shots/Files-A.png` |
| InstanceSettings-A | **主框架 + 抽屉（main 收窄到 780）** | 抽屉 420 / 主区 780 | 表单行 + 数据集规则块 | 抽屉行 12 | `shots/InstanceSettings-A.png` |
| SidebarMenus-A | 主框架 + 菜单浮层 | 菜单在侧栏上方 | 13 项 + 分隔 + 危险项置底 | 项高 30 | `shots/SidebarMenus-A.png` |
| Instances-A | 主框架 · 无工具栏 | 列表 / 右侧详情 320 | 行卡 + 状态胶囊 + 行内动作 | 行卡 8 / 卡内 10 | `shots/Instances-A.png` |
| Wizard1-A | 主框架 · 无工具栏 · 居中卡 640 | 步骤条 / 内容 / 底栏 | 卡片选择 ×2 组 | 卡 10 / 组 16 | `shots/Wizard1-A.png` |
| Wizard2-A | 同上 | 同上 | 两列字段 + 分段 | 同上 | `shots/Wizard2-A.png` |
| Wizard3-A | 同上 | 同上 | 选择 + 摘要块 | 同上 | `shots/Wizard3-A.png` |
| Assets-A | 主框架 · 无工具栏 | 列表 / 详情 320 | 4 列行卡 + 徽章 | 行卡 8 | `shots/Assets-A.png` |
| DatasetEditor-A | 主框架 · 无工具栏 · 类别栏 184 | 类别 / 块头 / 表 ×2 / 错误条 / 底栏 | 表行 24 + 规则胶囊 | 块头 32 / 底栏 52 | `shots/DatasetEditor-A.png` |
| Detail-A | 主框架 + 逐字节树 + 右栏 380 | APCI / ASDU 头 / 信息对象 | 等宽树 + 品质位逐位 | 行 19.25 | `shots/Detail-A.png` |
| Settings-A | **独立窗口** | winbar / 导航 176 / 内容 / 底栏 | 分组卡 + 步进器 + 分段 | 行 12 / 组 16 | `shots/Settings-A.png` |
| SettingsAppearance-A | 独立窗口 | 同上 | 分段 ×2 | 同上 | `shots/SettingsAppearance-A.png` |
| SettingsData-A | 独立窗口 | 同上 | 分段 + 数值 + 路径选择 | 同上 | `shots/SettingsData-A.png` |
| SettingsRecords-A | 独立窗口 | 同上 | 分段 + 数值 | 同上 | `shots/SettingsRecords-A.png` |
| SettingsAgent-A | 独立窗口 | 同上 | 分段 + 端点 + 令牌 + 按钮 | 同上 | `shots/SettingsAgent-A.png` |

## 3. 跨屏一致性（这一批最容易出问题）

| 项 | 结论 |
|---|---|
| 侧栏宽度 | 20 块板全 240，无分叉 |
| 顶栏 / 状态栏 | 全 44 / 28 |
| 表格行高 | 5 张表全 24px |
| 按钮高度 | 3 档：30 / 26 / 24 |
| 胶囊高度 | 2 档：18 / 20 |
| 设置窗口宽 | 全 760 |

## 4. 与代码的差异（G4 红的原因）

**代码侧 `rail()` 被删，视图切换条没有渲染任何地方。** 设计里 5 个视图都在，代码里 0 个。9 个 ui 测试因此失败：

```
[FAIL] TestPointsGroupedByTypeBlock      s8_test.go:69: no element shows "对象"
[FAIL] TestInterrogateAckThenObjects
[FAIL] TestInterrogateTerminalSummary
[FAIL] TestReadPointFallsBackToSent
[FAIL] TestCommandDrawerPrefills
[FAIL] TestSelectThenExecuteGated
[FAIL] TestExecutePositiveConfirm
[FAIL] TestDrawerClosesKeepingValue
[FAIL] TestPointTableSavedFromInterrogation
```

验证方式：`git stash` 收起本轮 ui 改动后，这 9 个测试全部通过 → 差异由本轮未提交改动引入，不是基线问题。

**这说明 05 尚未完成**：设计改了（撤模拟、加概览、侧栏换成实例列表），代码只做了一半——侧栏换了，视图切换没接回来。

## 5. 未做

- 并排图是渲染截图路径，不是逐像素 diff（`tools/verify/shot-compare.mjs` 可以做，但设计侧没有基线图）
- 亮暗双主题没有分别截图（本轮统一一板单主题，暗色由 CSS 变量切换，未逐板验）
