// 对每块风格 A 板做真实渲染 + 几何审计。
// 用 Playwright 直接打开 file://，在 1440×900 里量。

import { chromium } from 'playwright';
import path from 'node:path';
import fs from 'node:fs';

const DIR = '/Users/gythialy/Developer/GitHub/iecscope/artifacts/iecscope-mvp-桌面界面/project';
const BOARD_W = 1440, BOARD_H = 900;

const files = process.argv.slice(2);
if (!files.length) {
  console.error('用法: node audit_all.mjs <file...>');
  process.exit(2);
}

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: BOARD_W, height: BOARD_H } });

const report = [];

for (const f of files) {
  const url = 'file://' + encodeURI(path.join(DIR, f));
  await page.goto(url, { waitUntil: 'load' });
  await page.waitForTimeout(350);

  const res = await page.evaluate(([W, H]) => {
    const problems = [];
    const add = (kind, detail) => problems.push({ kind, ...detail });

    const root = document.body;
    const vis = (el) => {
      const s = getComputedStyle(el);
      if (s.display === 'none' || s.visibility === 'hidden' || s.opacity === '0') return false;
      const b = el.getBoundingClientRect();
      return b.width > 0.5 && b.height > 0.5;
    };
    const rect = (el) => el.getBoundingClientRect();
    const label = (el) => {
      const c = (el.className || '').toString().split(/\s+/)[0];
      const t = (el.textContent || '').trim().slice(0, 18);
      return `<${el.tagName.toLowerCase()}${c ? '.' + c : ''}>${t ? ' "' + t + '"' : ''}`;
    };

    // --- 1. 越出板边界 ---
    for (const el of document.querySelectorAll('body *')) {
      if (!vis(el)) continue;
      const b = rect(el);
      if (b.right > W + 1.5) add('溢出右侧', { el: label(el), right: +b.right.toFixed(1), over: +(b.right - W).toFixed(1) });
      if (b.bottom > H + 1.5) add('溢出底部', { el: label(el), bottom: +b.bottom.toFixed(1), over: +(b.bottom - H).toFixed(1) });
      if (b.left < -1.5) add('溢出左侧', { el: label(el), left: +b.left.toFixed(1) });
      if (b.top < -1.5) add('溢出顶部', { el: label(el), top: +b.top.toFixed(1) });
    }

    // --- 2. 交互元素重叠（按钮/输入/可选行互相压） ---
    const interactive = [...document.querySelectorAll('button, input, select, textarea, [role=option], [role=button]')]
      .filter(vis);
    for (let i = 0; i < interactive.length; i++) {
      for (let j = i + 1; j < interactive.length; j++) {
        const a = interactive[i], b = interactive[j];
        if (a.contains(b) || b.contains(a)) continue;
        const ra = rect(a), rb = rect(b);
        const ox = Math.min(ra.right, rb.right) - Math.max(ra.left, rb.left);
        const oy = Math.min(ra.bottom, rb.bottom) - Math.max(ra.top, rb.top);
        if (ox > 2 && oy > 2) {
          add('可点元素重叠', { a: label(a), b: label(b), ox: +ox.toFixed(1), oy: +oy.toFixed(1) });
        }
      }
    }

    // --- 3. 文字被裁剪（有省略号的算正常） ---
    for (const el of document.querySelectorAll('body *')) {
      if (!vis(el)) continue;
      if (el.children.length) continue;               // 只看叶子
      const t = (el.textContent || '').trim();
      if (!t) continue;
      const s = getComputedStyle(el);
      const clipX = el.scrollWidth - el.clientWidth;
      const clipY = el.scrollHeight - el.clientHeight;
      const ell = s.textOverflow === 'ellipsis';
      if (clipX > 2 && !ell) add('文字横向被裁', { el: label(el), clipX, w: +rect(el).width.toFixed(0) });
      if (clipY > 2 && s.overflow === 'visible') add('文字纵向被裁', { el: label(el), clipY });
    }

    // --- 4. 内容溢出容器（可滚动的容器不算） ---
    for (const el of document.querySelectorAll('body *')) {
      if (!vis(el)) continue;
      const s = getComputedStyle(el);
      const scrollable = /auto|scroll/.test(s.overflowY);
      if (scrollable) continue;
      if (s.overflow === 'hidden') continue;          // 明确裁剪的容器，另有 3 检查
      const over = el.scrollHeight - el.clientHeight;
      if (over > 4 && el.clientHeight > 0) {
        add('容器内容溢出', { el: label(el), overY: over });
      }
    }

    // --- 5. 想显示却量出 0 尺寸 ---
    for (const el of document.querySelectorAll('body *')) {
      const s = getComputedStyle(el);
      if (s.display === 'none') continue;
      if (s.visibility === 'hidden') continue;
      const b = rect(el);
      const hasText = (el.textContent || '').trim().length > 0;
      const isSvg = el.tagName.toLowerCase() === 'svg';
      if (b.width < 0.5 && b.height < 0.5 && (hasText || isSvg)) {
        add('可见元素零尺寸', { el: label(el) });
      }
    }

    // --- 6. 行内元素垂直错位（只查单行行；多行内容的行中线天然不同）---
    const rows = document.querySelectorAll('.side-item, .kv, .rulerow, .row');
    for (const r of rows) {
      if (!vis(r)) continue;
      const kids = [...r.children].filter(vis);
      if (kids.length < 2) continue;
      // 任何一个子元素自身是两行以上 → 跳过，这不是错位
      // lineHeight 为 normal 时按 fontSize*1.4 估
      const cs = getComputedStyle(r);
      let lineH = parseFloat(cs.lineHeight);
      if (!lineH || isNaN(lineH)) lineH = (parseFloat(cs.fontSize) || 11) * 1.4;
      const tallest = Math.max(...kids.map(k => k.getBoundingClientRect().height));
      if (tallest > lineH * 1.5) continue;   // 有子元素占两行以上 → 不是错位
      const mid = kids.map(k => {
        const b = rect(k);
        return (b.top + b.bottom) / 2;
      });
      const spread = Math.max(...mid) - Math.min(...mid);
      if (spread > 4) add('行内元素未对齐', { el: label(r), spread: +spread.toFixed(1) });
    }

    return problems;
  }, [BOARD_W, BOARD_H]);

  report.push({ file: f, count: res.length, problems: res.slice(0, 14) });
}

await browser.close();
console.log(JSON.stringify(report, null, 1));
