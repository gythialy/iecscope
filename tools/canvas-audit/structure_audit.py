#!/usr/bin/env python3
"""① 结构审计：板文件本身的结构正确性。

每一条都对应一次真实故障：

  1. <button> 里嵌 <button> —— 浏览器提前闭合外层，DOM 当场错乱，整块侧栏崩
  2. .side-item 用 button —— 同上，行内要放动作按钮，行必须是 div[role=option]
  3. 图标按钮缺 padding:0 —— 浏览器默认 1px 6px 把 22px 盒子压成 10px，图标歪
  4. width:100% 与 margin-left 同现 —— 整行超宽，右侧内容被推出边界
  5. 控件类 flex 缺 justify-content —— 按钮文字贴左，看着"没居中"
  6. 危险色在非 hover 规则里生效 —— 整行常挂红色，抢状态色的注意力
  7. 缺 <x-dc> 模板包裹 —— 画布报 "No <x-dc> template found"
  8. 标签配平
  9. 板内重定义设计系统类 —— 风格漂移的源头，必须只用 ui.css
 10. 残留未替换占位符 —— __XXX__ / ```xxx``` / {ICON[ 直接露在界面上
 11. 用到的语义 class 无样式定义 —— 被浏览器默认值接管（.cat 那次行高 121px）
 12. 板内出现标注 —— 标注只能进画布 note 层
"""

import re
import sys
import pathlib

VOID = {
    'br', 'img', 'meta', 'link', 'input', 'hr', 'path', 'circle', 'use', 'source',
    'rect', 'line', 'polygon', 'polyline', 'ellipse', 'col', 'g', 'tspan', 'stop',
    'defs', 'clippath', 'lineargradient', 'radialgradient', 'filter', 'area', 'base',
    'embed', 'param', 'track', 'wbr', 'image', 'feblend', 'femerge', 'femergenode',
    'feoffset', 'fegaussianblur',
}

# 设计系统拥有的类：板内不许重定义
OWNED = [
    'table', 'th', 'td', '.btn', '.act', '.seg', '.icon', '.add', '.more', '.pill',
    '.ra', '.field', '.card', '.chip', '.ro-tag', '.ed-tag', '.stt', '.linkbtn',
    '.toolbar', '.headrow', '.sidebar', '.status', '.segbtn', '.cat', '.tree-row',
    '.hint-line', '.log-table', '.stats', '.st', '.kv2',
]

# 控件类：内容必须居中
CTRL = {'btn', 'act', 'seg', 'icon', 'add', 'more', 'tb', 'ra', 'pill', 'linkbtn'}

# 必须在 ui.css 或板内有一处定义
SEMANTIC = [
    'cat', 'catpane', 'tree-row', 'stats', 'st', 'pill', 'btn', 'act', 'seg', 'icon',
    'add', 'more', 'field', 'card', 'kv2', 'chip', 'ro-tag', 'ed-tag', 'stt', 'linkbtn',
    'segbtn', 'segs-pair', 'hint-line', 'okdot', 'side-item', 'sidebar', 'toolbar',
    'headrow', 'status', 'log', 'log-table', 'cmd', 'workspace', 'shell', 'rtag', 'cb',
]

# 板内禁止的标注痕迹
ANNOTATION = [
    (r'class="note"', '标注块 class=note'),
    (r'design-note', '标注块 class=design-note'),
    (r'设计标注', '「设计标注」字样'),
    (r'不入\s*UI', '「不入 UI」字样'),
    (r'\bF\d+\.\d+\b', '规格编号 F*.*'),
    (r'\bUS\d+\b', '故事编号 US*'),
]


def audit(path: pathlib.Path, ui_css: str) -> list[str]:
    t = path.read_text()
    errs: list[str] = []

    # 剥掉 style / script：CSS 注释里的编号不是界面文字
    def strip(txt):
        txt = re.sub(r'<style[\s\S]*?</style>', '', txt)
        return re.sub(r'<script[\s\S]*?</script>', '', txt)

    body = strip(t)

    # 1 button 嵌套
    for m in re.finditer(r'<button[^>]*>(.*?)</button>', body, re.S):
        if '<button' in m.group(1):
            errs.append('button 里嵌 button —— 浏览器会提前闭合外层')
            break

    # 2 行元素是 button
    if re.search(r'<button[^>]*class="side-item', body):
        errs.append('.side-item 用了 button —— 应为 div[role=option]')

    # 3 图标按钮 padding
    for cls in ('add', 'icon', 'more', 'act', 'tb'):
        m = re.search(r'\.' + cls + r'\{([^}]*)\}', t)
        if m and 'padding' not in m.group(1):
            errs.append(f'.{cls} 缺 padding —— 默认 1px 6px 会把图标挤偏')

    # 4 width:100% + margin-left
    for m in re.finditer(r'\.([a-z-]+)\{([^}]*)\}', t):
        blk = m.group(2)
        if 'width:100%' in blk and 'margin-left' in blk and 'calc(' not in blk:
            errs.append(f'.{m.group(1)} 同时有 width:100% 与 margin-left —— 会溢出')

    # 5 控件居中
    for m in re.finditer(r'\.([a-z-]+)\{([^}]*)\}', t):
        cls, blk = m.group(1), m.group(2)
        if cls not in CTRL:
            continue
        if ('display:flex' in blk or 'display:inline-flex' in blk) and 'justify-content' not in blk:
            errs.append(f'.{cls} 是控件但无 justify-content —— 文字会贴左')

    # 6 危险色只在 hover
    for m in re.finditer(r'(?m)(?:^|[}\n])\s*([.#][^{]*\.danger[^{]*)\{([^}]*)\}', t):
        sel, blk = m.group(1), m.group(2)
        # .btn.err / .mi.danger are always-red by design (code dangerAction /
        # menu danger items); the hover-only rule applies to other .danger.
        if '.btn.err' in sel or '.mi.danger' in sel or '.ra.danger' in sel:
            continue
        if ':hover' not in sel and 'color:var(--danger)' in blk.replace(' ', ''):
            errs.append('danger 非悬停态就上危险色')

    # 6b Telegrams 底部详情带已删、右侧检查器在位（防回归）；窄窗走底部展开条
    if path.name.startswith('Telegrams-A'):
        if 'class="detail"' in t:
            errs.append('Telegrams 底部 .detail 带复活 —— 详情应收进右侧检查器')
        if 'class="loginspector"' not in t:
            errs.append('Telegrams 缺右侧 .inspector 检查器')
    if path.name.startswith('Telegrams-Narrow'):
        if 'class="detail"' in t:
            errs.append('Telegrams 窄窗底部 .detail 带复活 —— 详情应收进底部展开条')
        if 'class="loginspector"' not in t:
            errs.append('Telegrams 窄窗缺检查器内容')
        if 'class="narrow-strip"' not in t:
            errs.append('Telegrams 窄窗缺底部 .narrow-strip 展开条')
        if 'class="logfull"' in t:
            errs.append('Telegrams 窄窗仍用宽窗 .logfull —— 1280 下右侧列放不下')

    # 7 x-dc 包裹
    if '<x-dc>' not in t or '</x-dc>' not in t:
        errs.append('缺 <x-dc> 模板包裹 —— 画布会报 No <x-dc> template found')

    # 8 标签配平
    stack = []
    for m in re.finditer(r'<(/?)([a-zA-Z][a-zA-Z0-9-]*)([^>]*?)(/?)>', body):
        close, tag, _attrs, selfclose = m.groups()
        tag = tag.lower()
        if tag in VOID or selfclose == '/' or tag.startswith('!'):
            continue
        if close:
            if stack and stack[-1] == tag:
                stack.pop()
            else:
                errs.append(f'标签不配平 </{tag}>，期望 </{stack[-1] if stack else "空"}>')
                break
        else:
            stack.append(tag)
    if stack:
        errs.append('未闭合: ' + ','.join(stack[:4]))

    # 9 板内重定义设计系统类
    style = re.search(r'<style>([\s\S]*?)</style>', t)
    if style:
        css = style.group(1)
        for sel in OWNED:
            m = re.search(r'(^|\n|,)\s*' + re.escape(sel) + r'\s*\{', css)
            if m:
                line = css[:m.start()].count('\n') + 1
                errs.append(f'板内重定义 {sel}（第 {line} 行）—— 应只用 ui.css')
                break

    # 10 占位符
    for pat in (r'__[A-Z_]+__', r'```[a-zA-Z_]+```', r'\{ICON\[', r'\{0\}'):
        if re.search(pat, body):
            errs.append(f'残留未替换占位符 {pat}')
            break

    # 11 class 无样式
    local = style.group(1) if style else ''
    for cls in SEMANTIC:
        if not re.search(r'class="[^"]*\b' + re.escape(cls) + r'\b', body):
            continue
        if ('.' + cls) not in ui_css and ('.' + cls) not in local:
            errs.append(f'.{cls} 被使用但无样式定义 —— 会被浏览器默认值接管')
            break

    # 13 设置页是独立窗口：不许带主框架的侧栏/工具栏/状态栏
    if path.name.startswith('Settings'):
        for pat, why in [
            (r'class="sidebar"', '带了主框架侧栏'),
            (r'class="toolbar"', '带了工作区视图工具条'),
            (r'class="status"', '带了连接状态栏'),
        ]:
            if re.search(pat, body):
                errs.append(f'设置页{why} —— 设置是独立窗口，不在主框架内')
        if 'class="winbar"' not in body:
            errs.append('设置页缺独立窗口标题栏（class="winbar"）')

    # 14 ui.css 同一选择器重复定义 —— .btn 曾有两份，字重和圆角互相覆盖
    seen = {}
    for m in re.finditer(r'^\s*([^{\n@/][^{]*?)\s*\{', ui_css, re.M):
        sel = ' '.join(m.group(1).split())
        if not sel or sel.startswith('/*'):
            continue
        seen[sel] = seen.get(sel, 0) + 1
    dup = {k: v for k, v in seen.items() if v > 1 and not k.startswith('@')}
    if dup:
        worst = sorted(dup.items(), key=lambda kv: -kv[1])[:3]
        errs.append('ui.css 选择器重复定义: ' + ', '.join(f'{k}×{v}' for k, v in worst))

    # 12 标注隔离
    for pat, why in ANNOTATION:
        if re.search(pat, body):
            errs.append(f'{why} —— 标注只能进画布 note 层')
            break

    return errs


def main():
    if len(sys.argv) < 2:
        sys.exit('用法: structure_audit.py <board.dc.html> ...')

    here = pathlib.Path(__file__).resolve().parent
    # ui.css 在画布目录里；从第一个板的位置推
    first = pathlib.Path(sys.argv[1])
    ui_path = first.parent / 'ui.css'
    ui_css = ui_path.read_text() if ui_path.exists() else ''

    bad = 0
    for arg in sys.argv[1:]:
        p = pathlib.Path(arg)
        if not p.exists():
            print(f'  {p.name}: 文件不存在')
            bad += 1
            continue
        errs = audit(p, ui_css)
        if errs:
            bad += 1
            print(f'  {p.name}')
            for e in errs:
                print(f'    - {e}')

    if bad:
        sys.exit(1)
    print(f'  {len(sys.argv) - 1} 块板结构全部通过')


if __name__ == '__main__':
    main()
