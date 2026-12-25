#!/usr/bin/env python3
"""⑪ 类型块连续：一个类别内同一 ASDU 类型只能出现一次（F13.6）。

这条错误犯过两次，两次审计都没抓到：
  第一次：点表 2001–2002 NA / 2003–2004 NC / 2005–2008 NB / 2009–2010 NC …
  第二次：换成 2001–2004 NA / 2005–2006 NC / 2007–2010 NB / 2011–2014 NC
两次都是 NC 出现两段，看起来「区间连续」了，其实类型还是断的。

代码里的约束（internal/dataset/validate.go:10）：
  within one category, one type must be contiguous, because a station answers
  one ASDU per type block and two blocks of the same type in one category would
  be two answers for one type — which no master expects.
"""
import re, sys, pathlib

# IEC 类型码：M_ME_NA_1 / M_SP_NA_1 / C_SC_NA_1 —— 三段 + 序号
TYPECODE = re.compile(r'\b([A-Z]{1,2}_[A-Z]{2,4}_[A-Z]{1,2}_?\d)\b')


def audit(path: pathlib.Path) -> list[str]:
    t = path.read_text()
    # 只看类型块清单：dt/dd 成对，dd 里带类型码
    pairs = re.findall(r'<dt>([^<]+)</dt>\s*<dd[^>]*>([^<]+)</dd>', t)
    typ = []
    for rng, val in pairs:
        m = TYPECODE.search(val)
        if m:
            typ.append((rng.strip(), m.group(1)))
    if not typ:
        return []

    errs = []
    # 相邻同类型合并成一段
    seg = []
    for rng, code in typ:
        if not seg or seg[-1][0] != code:
            seg.append((code, rng))
    seen = [c for c, _ in seg]
    dups = []
    for i, c in enumerate(seen):
        if c in seen[:i]:
            dups.append(c)
    if dups:
        errs.append('同一类型被切成多段: ' + ', '.join(sorted(set(dups))) +
                    f'（序列 { " → ".join(seen) }）')
    return errs


def main():
    if len(sys.argv) < 2:
        sys.exit('用法: block_audit.py <board.dc.html> ...')
    bad = 0
    for arg in sys.argv[1:]:
        p = pathlib.Path(arg)
        if not p.exists():
            continue
        errs = audit(p)
        if errs:
            bad += 1
            print(f'  {p.name}')
            for e in errs:
                print(f'    - {e}')
    if bad:
        sys.exit(1)
    print(f'  {len(sys.argv) - 1} 块板类型块连续')


if __name__ == '__main__':
    main()
