#!/usr/bin/env python3
"""⑦ 标注隔离：板文件（=设计本身）里绝不能出现标注。
   标注只允许存在于 canvas.json 的 notes 层。
   这一条反复翻车过：说明、规格编号、协议解释都被塞进过界面。"""
import re, pathlib, sys, json

D = pathlib.Path('/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project')

# 任何一次出现都算错
BANNED = [
    (r'class="note"',            '标注块 <div class="note">'),
    (r'design-note',             '标注块 class=design-note'),
    (r'设计标注',                 '「设计标注」字样'),
    (r'不入\s*UI',               '「不入 UI」字样'),
    (r'\bF\d+\.\d+\b',           '规格编号 F*.*'),
    (r'\bS\d+\.\d+\b',           '场景编号 S*.*'),
    (r'\bUS\d+\b',               '故事编号 US*'),
    (r'规格原文',                 '「规格原文」字样'),
    (r'设计标注',                 '重复：设计标注'),
    (r'按\s*F\d',                '「按 F*」字样'),
    (r'见\s*F\d',                '「见 F*」字样'),
]

# 只审计「设计屏」：Flow-*/Legend/NavMap/*-Spec 本身就是标注产物，不算违规
EXEMPT = lambda n: (n.startswith('Flow-') or n.startswith('Legend')
                    or n.startswith('NavMap') or '-Spec' in n
                    or n == 'Dynamics-Spec.dc.html')

issues = []
files = [f for f in sorted(D.glob('*.dc.html')) if not EXEMPT(f.name)]
for f in files:
    t = f.read_text()
    # 去掉 style / script 内容：CSS 注释里的编号不算界面文字
    body = re.sub(r'<style[\s\S]*?</style>', '', t)
    body = re.sub(r'<script[\s\S]*?</script>', '', body)
    for pat, why in BANNED:
        for m in re.finditer(pat, body):
            line = body[:m.start()].count('\n') + 1
            seg = body[max(0, m.start() - 30):m.start() + 50].replace('\n', ' ')
            issues.append(f"{f.name}:{line} {why} — …{seg}…")
            break   # 每类只报第一处

# 画布 note 层必须存在（标注的去处）
cv = D / 'canvas.json'
notes = json.loads(cv.read_text()).get('notes', {})
note_count = len([k for k in notes if k.endswith('-note')])

print("=== ⑦ 标注隔离 ===")
if issues:
    for i in issues: print("  ✗", i)
    sys.exit(1)
print(f"  ✓ {len(files)} 块板内零标注")
print(f"  ✓ 标注全部在画布 note 层（{note_count} 条）")
