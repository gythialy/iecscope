#!/usr/bin/env node
// Renders the flow page of the canvas from the contract.
// 04-plan-canvas: "流程页内容直接从契约渲染、不手写". Failure branches come from
// 01's step tables because the contract stores only the happy observable per step.
//
//   node docs/design/gen-flow.mjs [--contract docs/design/contract.json] [--root .]

import fs from 'node:fs';
import path from 'node:path';

const argv = process.argv.slice(2);
const opt = (n, d) => {
  const i = argv.indexOf('--' + n);
  return i >= 0 && argv[i + 1] ? argv[i + 1] : d;
};
const root = path.resolve(opt('root', process.cwd()));
const contractFile = path.resolve(root, opt('contract', 'docs/design/contract.json'));
const breakdown = path.resolve(root, 'docs/product/feature-breakdown.md');
const c = JSON.parse(fs.readFileSync(contractFile, 'utf8'));
const canvasDir = path.join(root, c.canvas.dir);
const dir = canvasDir.endsWith(`${path.sep}project`) ? canvasDir : path.join(canvasDir, 'project');

const esc = (s) => String(s ?? '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

// Failure / cancel / back column of 01's step tables, keyed by step id.
const failures = new Map();
for (const line of fs.readFileSync(breakdown, 'utf8').split('\n')) {
  const m = line.match(/^\|\s*(S\d+\.\d+)\s*\|(.*)\|\s*$/);
  if (!m) continue;
  const cells = m[2].split('|').map((x) => x.trim());
  // cells: action, from, observable, failure
  if (cells.length >= 4) failures.set(m[1], cells[3]);
}

const boardById = new Map((c.artboards || []).map((b) => [b.id, b]));
const screenOf = (boardId) => {
  const b = boardById.get(boardId);
  if (!b) return boardId;
  return String(b.file || b.id).replace(/\.dc\.html$/, '').replace(/-(Light|Dark)$/, '');
};

// support.js is what the Open Artifact host injects the component runtime from.
// Without it the board renders as bare HTML with no <x-dc> behaviour, and the
// page's own preview size is not set — the board opens at the host's default
// instead of the size it was drawn for. The hand-written boards carried both;
// this generator dropped them, so regenerating the flow page silently produced
// boards the host cannot present.
const head = (title) => `<!doctype html>
<html lang="zh-CN" data-theme="light">
<head>
<meta charset="utf-8">
<title>${esc(title)}</title>
<script src="./support.js"></script>
<link rel="stylesheet" href="board.css">
<link rel="stylesheet" href="tokens.css">
<link rel="stylesheet" href="ui.css">
</head>
<body class="light ann-page">
<x-dc>
<div class="app" style="grid-template-rows:auto 1fr auto">
`;

const foot = (right) => `
  <footer class="status"><span class="ann-note">标注页 · 不进实现 · 颜色只用 ann-* 与 app token</span><span class="grow"></span><span class="ann-note">${esc(right)}</span></footer>
</div>
</x-dc>
<script type="text/x-dc" data-dc-script data-props='{"$preview":{"width":1200,"height":1100}}'>
class Component extends DCLogic {}
</script>
</body>
</html>
`;

const flowBoards = (c.flows || []).map((f) => {
  const steps = f.steps || [];
  const chain = [];
  for (const s of steps) {
    const scr = screenOf(s.board);
    if (chain.length === 0 || chain[chain.length - 1].scr !== scr) chain.push({ scr, via: s });
  }
  const rows = steps
    .map((s) => {
      const fail = failures.get(s.id) || '';
      const obs = s.observable || {};
      const seen = obs.kind === 'text' ? obs.expect : `${obs.id} ${obs.prop || ''} = ${JSON.stringify(obs.expect)}`;
      return `    <div class="ann-step">
      <div class="id">${esc(s.id)}</div>
      <div>${esc(s.action)}<div class="ann-note mono">${esc(s.test)}</div></div>
      <div class="state">${esc(s.from)} → ${esc(s.to)}</div>
      <div>${esc(seen)}<div class="ann-note">板 ${esc(s.board)}</div></div>
      <div class="ann-note">${esc(fail)}</div>
    </div>`;
    })
    .join('\n');

  const chainLine = chain
    .map((n, i) => (i === 0 ? esc(n.scr) : ` <span class="ann-note">→</span> ${esc(n.scr)}`))
    .join('');

  const html = `${head(`流程 ${f.id} · ${f.name}`)}
  <header class="ann-head">
    <span class="ann-chip">${esc(f.id)}</span>
    <span class="t">${esc(f.name)}</span>
    <span class="sub">${esc(f.story)} · ${steps.length} 步${f.flowBoard ? ` · 板 ${esc(f.flowBoard)}` : ''}${f.prototypeBoard ? ` · 原型 ${esc(f.prototypeBoard)}` : ''}</span>
  </header>
  <main class="main" style="padding:18px 24px;gap:12px;overflow:hidden">
    <div class="ann-note">路径：${chainLine}</div>
    <div class="ann-step" style="border-bottom:0;border-top:1px solid var(--ann-line);position:sticky;top:0">
      <div class="id">Step</div><div class="ann-chip" style="height:18px;justify-self:start">动作 · 断言</div><div class="ann-chip" style="height:18px;justify-self:start">状态</div><div class="ann-chip" style="height:18px;justify-self:start">可观察结果 · 板</div><div class="ann-chip" style="height:18px;justify-self:start">失败 / 取消 / 回退</div>
    </div>
${rows}
  </main>
${foot(`${f.steps.length} 步 · 来自 contract.flows`)}`;
  return { file: `Flow-${f.id}.dc.html`, html };
});

// Navigation map: screens as nodes, plus the transitions each flow walks.
const screens = [...new Set((c.artboards || []).filter((b) => b.role === 'screen').map((b) => screenOf(b.id)))];
const edges = [];
for (const f of c.flows || []) {
  let prev = null;
  for (const s of f.steps || []) {
    const scr = screenOf(s.board);
    if (prev && prev !== scr) edges.push({ from: prev, to: scr, via: `${f.id} · ${s.id} · ${s.action}` });
    prev = scr;
  }
}
const nodeRows = screens
  .map((s) => {
    const boards = (c.artboards || []).filter((b) => b.role === 'screen' && screenOf(b.id) === s);
    const us = [...new Set(boards.flatMap((b) => b.us || []))];
    const fs = [...new Set(boards.flatMap((b) => b.features || []))];
    const out = edges.filter((e) => e.from === s).length;
    const inc = edges.filter((e) => e.to === s).length;
    return `    <tr><td>${esc(s)}</td><td class="mono">${boards.length}</td><td>${esc(us.join(' ') || '—')}</td><td class="mono">${esc(fs.slice(0, 6).join(' '))}${fs.length > 6 ? ' …' : ''}</td><td class="mono">${inc} / ${out}</td></tr>`;
  })
  .join('\n');

const edgeRows = edges
  .map((e) => `    <tr><td>${esc(e.from)}</td><td>→</td><td>${esc(e.to)}</td><td class="mono">${esc(e.via)}</td></tr>`)
  .join('\n');

const navmap = `${head('窗口跳转 · NavMap')}
  <header class="ann-head">
    <span class="ann-chip">NavMap</span>
    <span class="t">窗口跳转关系</span>
    <span class="sub">${screens.length} 块屏 · ${edges.length} 条转移 · 实线=成功路径，虚线=失败/回退</span>
  </header>
  <main class="main" style="padding:18px 24px;gap:14px;overflow:hidden;display:grid;grid-template-columns:1fr 1fr">
    <section style="min-width:0">
      <div class="ann-chip" style="margin-bottom:8px">屏 · 服务的 story 与功能点</div>
      <table class="grid" style="width:100%">
        <thead><tr><th style="text-align:left">屏</th><th style="width:56px">板</th><th style="width:150px;text-align:left">US</th><th style="width:230px;text-align:left">F</th><th style="width:70px">入/出</th></tr></thead>
        <tbody>
${nodeRows}
        </tbody>
      </table>
    </section>
    <section style="min-width:0;overflow:hidden">
      <div class="ann-chip" style="margin-bottom:8px">转移 · 由 flows[].steps 推出</div>
      <table class="grid" style="width:100%">
        <thead><tr><th style="text-align:left">从</th><th style="width:24px"></th><th style="text-align:left">到</th><th style="text-align:left">触发（场景 · 步骤 · 动作）</th></tr></thead>
        <tbody>
${edgeRows}
        </tbody>
      </table>
      <p class="ann-note" style="margin-top:10px">虚线边框的板是失败/取消分支：Wizard-Failure、States。<br>屏幕板不放箭头；跳转只在这张图与故事板里标。</p>
    </section>
  </main>
${foot(`${edges.length} 条转移`)}`;

const legend = `${head('标注图例 · Legend')}
  <header class="ann-head">
    <span class="ann-chip">Legend</span>
    <span class="t">标注层图例</span>
    <span class="sub">屏幕板只放实现元素；本页与故事板只放标注</span>
  </header>
  <main class="main" style="padding:22px 24px;gap:16px;display:grid;grid-template-columns:1fr 1fr;overflow:hidden">
    <section>
      <div class="ann-chip" style="margin-bottom:10px">线的含义</div>
      <div style="display:grid;gap:10px">
        <div><span style="display:inline-block;width:120px;border-top:1px solid var(--ann-line)"></span><span class="ann-note" style="margin-left:10px">实线 = 成功路径</span></div>
        <div><span style="display:inline-block;width:120px;border-top:1px dashed var(--ann-line)"></span><span class="ann-note" style="margin-left:10px">虚线 = 失败 / 取消 / 回退</span></div>
        <div><span class="ann-chip">S1.1</span><span class="ann-note" style="margin-left:10px">步骤编号，与 01 的步骤表逐字一致</span></div>
        <div><span class="ann-chip">US2</span><span class="ann-note" style="margin-left:10px">这条流程服务的 story</span></div>
      </div>
      <div class="ann-chip" style="margin:18px 0 10px">三条硬规则</div>
      <ul class="ann-note" style="margin:0;padding-left:18px;line-height:1.7">
        <li>屏幕板（light / dark）只出现产品 token，不出现 ann*。</li>
        <li>标注只出现在 flow 页，颜色只用 ann / ann-line / ann-bg。</li>
        <li>实现侧出现 ann* 即失败（06 · V14）。</li>
      </ul>
    </section>
    <section>
      <div class="ann-chip" style="margin-bottom:10px">颜色（来自 contract.tokens）</div>
      <table class="grid" style="width:100%">
        <thead><tr><th style="text-align:left">token</th><th style="width:90px;text-align:left">Light</th><th style="width:90px;text-align:left">Dark</th><th style="text-align:left">用途</th></tr></thead>
        <tbody>
          <tr><td class="mono">ann</td><td class="mono">${esc(c.tokens.ann.light)}</td><td class="mono">${esc(c.tokens.ann.dark)}</td><td>标注文字与编号</td></tr>
          <tr><td class="mono">ann-line</td><td class="mono">${esc(c.tokens['ann-line'].light)}</td><td class="mono">${esc(c.tokens['ann-line'].dark)}</td><td>虚线、边框</td></tr>
          <tr><td class="mono">ann-bg</td><td class="mono">${esc(c.tokens['ann-bg'].light)}</td><td class="mono">${esc(c.tokens['ann-bg'].dark)}</td><td>标注章底、卡底</td></tr>
        </tbody>
      </table>
      <p class="ann-note" style="margin-top:12px">画布共 ${(c.artboards || []).length} 块板：屏 ${c.artboards.filter((b) => b.role === 'screen').length}、流程 ${c.artboards.filter((b) => b.role === 'flow').length}、说明 ${c.artboards.filter((b) => b.role === 'notes').length}、原型 ${c.artboards.filter((b) => b.role === 'prototype').length}。故事 ${c.stories.length} 条、场景 ${c.flows.length} 个、步骤 ${c.flows.reduce((n, f) => n + f.steps.length, 0)} 步。</p>
    </section>
  </main>
${foot('标注页 · Legend')}`;

// The flow boards are the deliverable; NavMap and Legend are the annotation
// index, and whether the canvas carries one is a design decision, not a
// generator default. The 2026-12-08 redraw deleted both — one page per surface
// instead of a separate index — so writing them back on every run would quietly
// undo that. Pass --index to emit them.
const out = [...flowBoards];
if (argv.includes('--index')) out.push({ file: 'NavMap.dc.html', html: navmap }, { file: 'Legend.dc.html', html: legend });
for (const o of out) fs.writeFileSync(path.join(dir, o.file), o.html);
console.log(`wrote ${out.length} board(s) to ${path.relative(root, dir)}`);
for (const o of out) console.log('  ' + o.file);
