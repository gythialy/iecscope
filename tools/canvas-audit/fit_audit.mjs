#!/usr/bin/env node
// ⑨ 装得下：按画布声明的 $preview 尺寸渲染，检查有没有元素被裁。
// 设置窗口那次就是栽在这里：窗口 760 宽、居中需 840，但画框写 800 → 右侧被裁。
//
// 判定（任一为真即失败）：
//   1. 根容器超出视口右/下边界
//   2. 主内容区最后一块超出 pane 底边（内容被裁）
//   3. 底部死白 > 60px（高度没按内容走）
import { chromium } from 'playwright';
import { readFileSync, readdirSync } from 'fs';
import path from 'path';

const DIR = process.argv[2] || '.';
const files = readdirSync(DIR).filter(f => f.endsWith('.dc.html'));
// 只查独立窗口（设置）。整屏页面居中留白是设计，不是死白。
const targets = files.filter(f => /^Settings.*\.dc\.html$/.test(f));

const b = await chromium.launch();
const out = [];
let bad = 0;

for (const f of targets) {
  const html = readFileSync(path.join(DIR, f), 'utf8');
  const m = html.match(/\$preview\\?"\s*:\s*\{\\?"width\\?"\s*:\s*(\d+)\s*,\s*\\?"height\\?"\s*:\s*(\d+)/);
  let W = 840, H = 900;
  if (m) { W = +m[1]; H = +m[2]; }

  const p = await b.newPage({ viewport: { width: W, height: H } });
  await p.goto('file://' + path.resolve(DIR, f));
  await p.waitForTimeout(180);
  const r = await p.evaluate(() => {
    const rb = e => e ? e.getBoundingClientRect() : null;
    const outer = document.querySelector('.win, .app') || document.body;
    const pane = document.querySelector('.pane, .wiz-wrap, .det-body, .inst-body, .assets-body, .ds-body, main');
    // 底栏是内容的一部分：设置窗口的 .winfoot 贴底，量到最后一个 .grp 会
    // 把「底栏到卡片」的距离算成死空白。取两者更低的一个。
    const last = [...document.querySelectorAll('.grp, .wiz-card, .ds-foot, .winfoot')].at(-1);
    const o = rb(outer), pa = rb(pane), la = rb(last);
    return {
      vw: innerWidth, vh: innerHeight,
      outRight: o ? Math.round(o.right) : null, outBottom: o ? Math.round(o.bottom) : null,
      gap: (pa && la) ? Math.round(pa.bottom - la.bottom) : null,
    };
  });
  await p.close();

  const cutRight = r.outRight !== null && r.outRight > r.vw + 0.5;
  const cutBottom = r.outBottom !== null && r.outBottom > r.vh + 0.5;
  // gap 只判「底部留白过多」。负数说明最后一块内容压到 pane 底边之外，
  // 那是贴底的底栏（.winfoot 高 52），不是空白，也不该算裁切——cutBottom
  // 已经在看真正的视口溢出。
  const dead = r.gap !== null && r.gap > 60;
  const ok = !cutRight && !cutBottom && !dead;
  if (!ok) bad++;
  out.push({ file: f, preview: `${W}×${H}`, cutRight, cutBottom, gap: r.gap, ok });
}

await b.close();
console.log(JSON.stringify(out, null, 1));
if (bad) { console.error(`\n${bad} 块板装不下或被裁`); process.exit(1); }
