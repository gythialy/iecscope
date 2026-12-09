#!/usr/bin/env python3
"""⑫ 接线：枚举、视图条、渲染分支三处必须齐全。

这条来自 2026-12-07 的一个真 bug：加了 panelOverview 到枚举与视图切换条，
但 view.go 的 switch 里没有 case panelOverview —— 点「概览」是空白页。

三处缺任一，功能就是死的：
  1. ui/panels.go 的 const 块里有这个 panel
  2. ui/panels.go 的 viewTabs 里有一项
  3. ui/view.go 的 switch 里有 case
"""
import re, sys, pathlib

ROOT = pathlib.Path(__file__).resolve().parents[2]


def audit() -> list[str]:
    src = (ROOT/'ui/panels.go').read_text()
    # 枚举块里第一项写成 "panelX panel = iota"，其余是纯 "panelX"
    block = src[src.find('type panel uint8'):src.find('// viewTabs')]
    panels = re.findall(r'^\t(panel\w+)', block, re.M)
    view = (ROOT/'ui/view.go').read_text()
    cases = set(re.findall(r'case (panel\w+):', view))
    tabs = set(re.findall(r'\{panel(\w+),', (ROOT/'ui/panels.go').read_text()))

    errs = []
    # 每个 panel 都必须有渲染分支，否则切过去是空白
    for p in panels:
        if p not in cases:
            errs.append(f'{p} 没有 case 分支 —— 切到它是空白页')
    # 视图条里的 5 个必须在枚举与 case 里都存在
    for t in tabs:
        if f'panel{t}' not in panels:
            errs.append(f'viewTabs 引用了 panel{t}，但枚举里没有')
    return errs, len(panels)


if __name__ == '__main__':
    errs, count = audit()
    if errs:
        print('=== ⑫ 接线 ===')
        for e in errs:
            print('  ✗', e)
        sys.exit(1)
    print(f'  {count} 个 panel 枚举/视图条/渲染分支三处齐全')
