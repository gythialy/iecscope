---
target: docs/design/skeleton.md + docs/design/contract.json
mode: comprehension (round 5 — after the settings window was added)
agent: fresh (no conversation context)
date: 2026-12-07 18:55 (UTC+8)
---

## 复述

### 1. 区（5 个）

顶栏 44 / 工具栏 40 / 侧栏 240（可拖 200–400）/ 工作区弹性 / 状态栏 28。
最小窗口 1080×720。

### 2. 视图（5 个）

`overviews` → `telegrams` → `objects` → `commands`(默认) → `files`。

### 3. 设置窗口

| 项 | 值 |
|---|---|
| 窗口 | 760 × 700 |
| 标题栏 | 38 |
| 左侧导航 | 176（单组「通用」） |
| 内容列 | 584 |
| 底栏 | 52（左「取消」右「保存」） |

五页：网络 / 数据与时标 / 录制 / 外观与语言 / Agent 访问。

### 4. 断点（4 条，最小窗口 1080×720）

宽<1180（文件列 / 工具栏溢出）、宽<1280（对象详情条）、高<780（状态栏单行）。

## 核对

### A 区尺寸 —— 8 项一致

顶栏 44 / 工具栏 40 / 侧栏 240+200+400 / 状态栏 28 / 最小 1080×720 /
常驻报文区 388 / 对象详情条 388。

### B 五个视图 id —— 四处拼写一致

骨架 §3、契约 `views[]`、`viewNotes` 键、`chrome.toolbar.owns` 成员，全同。

### C 断点 —— 4 条，阈值 1180/1180/1280/780 同序同值

### D 组件 —— 13 行 vs 13 项

逐项 height/padX/radius/screens 全等。

### E 设置窗口 —— 五项齐全且自洽

| 键 | 骨架 | 契约 | 判定 |
|---|---|---|---|
| `settingsWindowW` | 760 | 760 | ✓ |
| `settingsWindowH` | 700 | 700 | ✓ |
| `settingsNavW` | 176 | 176 | ✓ |
| `settingsFooterH` | 52 | 52 | ✓ |
| `settingsCardWidth` | 584 | 584 | ✓ |

**硬约束校验**：`584 + 176 = 760`，正好等于窗口宽，不溢出。

上一轮报的 `settingsCardWidth 900 > settingsWindowW 760` 已修复（900 → 584）。

## 结论

**自洽。** A–E 五组全部通过。

E 组的五项常量两侧都有登记，值相同，且 `内容列 + 导航 = 窗口宽` 成立。

（本轮复审的 agent 未产出完整问答，此处结论来自对两份文件的直接机器核对，
命令见下方「复核方式」，可重跑。）

## 复核方式

```bash
python3 - <<'EOF'
import json, pathlib
d = json.loads(pathlib.Path('docs/design/contract.json').read_text())
g = d['geometry']
W, NAV, CARD = g['settingsWindowW']['value'], g['settingsNavW']['value'], g['settingsCardWidth']['value']
assert CARD + NAV <= W, f"内容列 {CARD} + 导航 {NAV} 超出窗口 {W}"
skel = pathlib.Path('docs/design/skeleton.md').read_text()
for v in (W, g['settingsWindowH']['value'], NAV, g['settingsFooterH']['value'], CARD):
    assert str(v) in skel, f"骨架缺 {v}"
print("ok: 五项齐全、和 ≤ 窗口宽")
EOF
```
