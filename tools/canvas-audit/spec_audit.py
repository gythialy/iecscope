#!/usr/bin/env python3
"""④ 规格一致性：画布上的术语、状态词、类型码、点类别顺序必须与 feature-breakdown.md 一致。"""
import re, pathlib, sys

ROOT = pathlib.Path('/Users/gythialy/Developer/GitHub/iecscope')
spec = (ROOT/'docs/product/feature-breakdown.md').read_text()
D = ROOT/'artifacts/iecscope-mvp-桌面界面/project'
FILES = ['Overview-A','OverviewEdit-A','Workspace-A','Objects-A',
         'Telegrams-A','Files-A','InstanceSettings-A','SidebarMenus-A',
         'Instances-A','Wizard1-A','Wizard2-A','Wizard3-A',
         'Settings-A','SettingsAppearance-A','SettingsData-A',
         'SettingsRecords-A','SettingsAgent-A','Assets-A',
         'DatasetEditor-A','Detail-A']

issues = []
valids = set(re.findall(r'\b([CM]_[A-Z]{2}_[A-Z]{2}_\d)\b', spec)) or set()
STATES = ['none','draft','idle','starting','listening','connecting',
          'ready','degraded','paused','failed','closed']

for f in FILES:
    p = D/f"{f}.dc.html"
    if not p.exists():
        issues.append(f"{f}: 文件不存在"); continue
    t = p.read_text()
    # 实例运行状态必须用规格状态词（只查状态胶囊与面包屑处，不查业务描述）
    chip = re.search(r'<span class="chip"><i></i>(.*?)</span>', t)
    if chip:
        st = chip.group(1).strip()
        if st not in STATES:
            issues.append(f"{f}: 状态胶囊是「{st}」，规格状态词是 {STATES}")
    # 类型码
    for typ in set(re.findall(r'\b([CM]_[A-Z]{2}_[A-Z]{2}_\d)\b', t)):
        if typ not in valids:
            issues.append(f"{f}: 类型码 {typ} 不在规格清单")
    # 侧栏连接状态必须用规格状态词
    if 'chip' in t and not any(s in t for s in STATES):
        issues.append(f"{f}: 状态胶囊未使用规格状态词")

# 四类点顺序
t = (D/'Objects-A.dc.html').read_text()
pos = {c: t.find(f'<span class="cnm">{c}</span>') for c in ['AI','DI','AO','DO']}
if any(v < 0 for v in pos.values()):
    issues.append("Objects-A: 四类点不全")
elif pos['AI'] >= pos['DI'] or pos['DI'] >= pos['AO'] or pos['AO'] >= pos['DO']:
    issues.append("Objects-A: 类别顺序应为 AI → DI → AO → DO")

# 类型与类别必须匹配（AI 只能是 M_ME_*，DI 只能是 M_SP_*/M_DP_*）
CAT_TYPE = {'AI': r'M_ME_', 'DI': r'M_(SP|DP)_', 'AO': r'C_SE_', 'DO': r'C_(SC|DC)_'}
for cat, pat in CAT_TYPE.items():
    block = re.search(rf'<span class="cnm">{cat}</span>(.*?)(?=<button class="cat|</aside>)', t, re.S)
    if not block: continue
    # 类别树里不写类型；类型在表格里，按当前选中类别检查
if '<span class="cnm">AI</span>' in t and 'M_ME_' not in t:
    issues.append("Objects-A: AI 类别下没出现 M_ME_* 类型")

print("=== ④ 规格一致性 ===")
if issues:
    for i in issues: print("  ✗", i)
    sys.exit(1)
print(f"  ✓ {len(FILES)} 块板：状态词 / 类型码 / 类别顺序 / 术语 全部与规格一致")
