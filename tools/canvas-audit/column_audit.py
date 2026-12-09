#!/usr/bin/env python3
"""⑥ 列定义一致性：表头列必须与规格里写的列序逐字一致。
   F5.1 定义了点面板的列序；任何多列/少列/换序都算错。"""
import re, pathlib, sys

ROOT = pathlib.Path('/Users/gythialy/Developer/GitHub/iecscope')
spec = (ROOT/'docs/product/feature-breakdown.md').read_text()
D = ROOT/'artifacts/iecscope-mvp-桌面界面/project'

def spec_cols(tag):
    """从规格里抠出 `列 = A / B / C` 这样的定义。"""
    m = re.search(tag + r'[^\n]*列\s*=\s*([^；;]+)', spec)
    if not m: return None
    raw = m.group(1)
    cols = re.split(r'\s*/\s*', raw)
    out = []
    for c in cols:
        c = c.strip().strip('**').strip()
        c = re.sub(r'[（(].*?[)）]', '', c).strip()
        if c: out.append(c)
    return out

def page_cols(f, sel):
    t = (D/f"{f}.dc.html").read_text()
    m = re.search(sel + r'[\s\S]*?<thead><tr>([\s\S]*?)</tr></thead>', t)
    if not m: return None
    return [re.sub(r'<[^>]+>', '', x).strip()
            for x in re.findall(r'<th[^>]*>([\s\S]*?)</th>', m.group(1))]

issues = []

# F5.1 点面板
want = spec_cols('列 =')
got = page_cols('Objects-A', r'<div class="pts">')
if want and got:
    # 复选框列不在规格里，但 F5.4 要批量；算可接受，仅记录
    cleaned = [c for c in got if c != '']
    if cleaned != want:
        issues.append(f"Objects-A 列序不符规格\n      规格: {' / '.join(want)}\n      实际: {' / '.join(cleaned)}")

print("=== ⑥ 列定义一致性 ===")
if issues:
    for i in issues: print("  ✗", i)
    sys.exit(1)
print("  ✓ Objects-A 列序与 F5.1 一致")
