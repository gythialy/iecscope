#!/usr/bin/env python3
"""⑩ 控件形态：数字必须是输入框，枚举才是下拉，布尔才是开关。

这条来自一次真实返工：设置页把「账本上限 50 000」画成了带 ▾ 的下拉框，
用户问「这是下拉框？」—— 规格 F2.7 写的是 configurable ceiling (default
50 000)，是任意数字，不是几档固定值。

判据（对着规格的措辞）：
  1. field-enum  规格写 "a set of / one of / choose" → 用 ▾ 下拉
  2. field-number 规格写 "default N / 1–N / configurable" → 用宽固定的数值框
  3. switch      规格写 "switch ... on/off" → 用分段控件（segs-pair/segbtn）
  4. 数值框不许出现 ▾；下拉必须有 ▾
"""
import re, sys, pathlib

# key(标签关键词) → 形态。标签取自界面文字，不是 F-ID。
SHAPE = {
    # 明确是数值
    '账本上限': 'number',
    '单文件上限': 'number',
    '保留份数': 'number',
    '实例上限': 'number',
    '主站上限': 'number',
    'K · 未确认帧上限': 'number',
    'W · 确认窗口': 'number',
    'T0 · 建链': 'number',
    'T1 · 发送或测试': 'number',
    '监听端口': 'number',
    '公共地址 CA': 'number',
    # 明确是枚举
    'CSV 时标格式': 'enum',
    'CSV 编码': 'enum',
    '显示时区': 'enum',
    'CP56Time2a 时标': 'enum',
    '数据集': 'enum',
    '协议': 'enum',
    '角色': 'enum',
    # 明确是布尔
    '自动录制': 'switch',
    '记住窗口与面板尺寸': 'switch',
    '允许 agent 连接': 'switch',
    '允许下发命令': 'switch',
    '暂停时继续收帧': 'switch',
}


# 规格里是「固定行为」的项 —— 写进设置页就是错的（用户 2026-12-07 明确要求）
NOT_CONFIGURABLE = [
    ('固定 1',                '「固定 1」这种不可改的值不该占设置项'),
    ('固定开启',               '「固定开启」不该占设置项'),
    ('不可修改',               '不可修改的值不该占设置项'),
]


def check_foot(html: str, name: str) -> list[str]:
    """设置页必须有「取消 + 保存」底栏（F1.4 applied on commit）。"""
    if not name.startswith('Settings'):
        return []
    errs = []
    if 'class="winfoot"' not in html:
        errs.append('设置页缺底栏 —— 改动需提交（F1.4 applied on commit）')
    else:
        if '>取消<' not in html:
            errs.append('底栏没有「取消」—— 有 commit 就必须能丢弃草稿')
        if '>保存<' not in html:
            errs.append('底栏没有「保存」')
    # 有保存按钮时，文案不能说「立即生效」
    if '立即生效' in html:
        errs.append('副标题写「立即生效」但底栏是「保存」—— 自相矛盾')
    return errs


def check_fixed(html: str) -> list[str]:
    errs = []
    for token, why in NOT_CONFIGURABLE:
        if token in html:
            errs.append(why)
    return errs


def blocks(html: str):
    """按 .fld 切块，返回 (标签文字, 该块的 HTML)。"""
    for m in re.finditer(r'<div class="fld">(.*?)</div>\s*(?=<div class="fld">|<div class="grp-h"|</div>)',
                         html, re.S):
        blk = m.group(1)
        lab = re.search(r'class="lbl"[^>]*>(.*?)(?:<span|</span>)', blk, re.S)
        label = re.sub(r'<[^>]+>', '', lab.group(1)).strip() if lab else ''
        # 向导第 2 步用 .f 不是 .fld
        yield label, blk
    for m in re.finditer(r'<div class="f">(.*?)</div>\s*(?=<div class="f">|</div>)', html, re.S):
        blk = m.group(1)
        lab = re.search(r'class="field-label"[^>]*>(.*?)<', blk, re.S)
        label = lab.group(1).strip() if lab else ''
        yield label, blk


def audit(path: pathlib.Path) -> list[str]:
    html = path.read_text()
    errs = []
    for label, blk in blocks(html):
        want = None
        for k, v in SHAPE.items():
            if k in label:
                want = v
                break
        if not want:
            continue

        has_chev = 'class="chev"' in blk
        has_stepper = 'class="stepper"' in blk
        has_seg = ('segbtn' in blk or 'segs-pair' in blk)

        if want == 'number':
            if has_chev:
                errs.append(f'「{label}」是数值，却画成了下拉框（有 ▾）')
            if not (has_stepper or 'class="field"' in blk):
                errs.append(f'「{label}」是数值，但没有数值输入框')
        elif want == 'enum':
            if not (has_chev or has_seg):
                errs.append(f'「{label}」是枚举，但没有下拉（▾）或分段控件')
        elif want == 'switch':
            if not has_seg:
                errs.append(f'「{label}」是开关，但不是分段控件')
    return errs


def main():
    if len(sys.argv) < 2:
        sys.exit('用法: control_audit.py <board.dc.html> ...')
    bad = 0
    for arg in sys.argv[1:]:
        p = pathlib.Path(arg)
        if not p.exists():
            continue
        errs = audit(p) + check_fixed(p.read_text()) + check_foot(p.read_text(), p.name)
        if errs:
            bad += 1
            print(f'  {p.name}')
            for e in errs:
                print(f'    - {e}')
    if bad:
        sys.exit(1)
    print(f'  {len(sys.argv) - 1} 块板控件形态与规格一致')


if __name__ == '__main__':
    main()
