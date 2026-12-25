#!/usr/bin/env python3
"""⑤ 样式缺口：HTML 里用到的 class，在 ui.css 或板内 <style> 里必须有定义。
   缺一个就会被浏览器默认样式接管——.cat 消失那次就是这样：行高从 30px 变成 121px。"""
import re, pathlib, sys

D = pathlib.Path('/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project')
ui = (D/'ui.css').read_text()
FILES = ['Overview-A','OverviewEdit-A','Workspace-A','Objects-A',
         'Telegrams-A','Files-A','InstanceSettings-A','SidebarMenus-A',
         'Instances-A','Wizard1-A','Wizard2-A','Wizard3-A',
         'Settings-A','SettingsAppearance-A','SettingsData-A',
         'SettingsRecords-A','SettingsAgent-A','Assets-A',
         'DatasetEditor-A','Detail-A']

# 只查我们自己定义的语义类（原生标签与工具类不管）
CHECK = ['cat','catpane','tree-row','stats','st','pill','btn','act','seg','icon',
         'add','more','field','card','kv2','chip','ro-tag','ed-tag','stt','linkbtn',
         'segbtn','segs-pair','hint-line','okdot','side-item','sidebar','toolbar',
         'headrow','status','note','log','log-table','cmd','workspace','main','shell']

issues = []
for f in FILES:
    t = (D/f"{f}.dc.html").read_text()
    local = re.search(r'<style>([\s\S]*?)</style>', t)
    local = local.group(1) if local else ''
    for cls in CHECK:
        used = re.search(r'class="[^"]*\b' + re.escape(cls) + r'\b', t)
        if not used:
            continue
        defined = ('.'+cls) in ui or ('.'+cls) in local
        if not defined:
            issues.append(f"{f}: class .{cls} 被使用但无样式定义")

print("=== ⑤ 样式缺口 ===")
if issues:
    for i in issues: print("  ✗", i)
    sys.exit(1)
print(f"  ✓ {len(FILES)} 块板：所有语义 class 都有样式定义")
