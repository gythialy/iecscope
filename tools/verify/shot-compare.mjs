#!/usr/bin/env node
// Side-by-side evidence for one board: the canvas's HTML next to the real
// rendered frame. Not a gate — a picture a person (or an agent) can look at and
// say "these do not match" or "these agree".
//
//   node tools/verify/shot-compare.mjs --board workspace-light
//   node tools/verify/shot-compare.mjs --board workspace-light --impl /tmp/shots/workspace-light.png
//   node tools/verify/shot-compare.mjs --all --impl-dir /tmp/shots
//
// Writes <out>/<board>.compare.png. Exit: 0 wrote the picture, 2 usage/tooling
// (a missing canvas file or a missing implementation frame is a result, not a
// crash: the picture is still written, with the gap marked).
//
// Why this exists: the 46-step flow suite asserts behaviour ("pressing 总召
// states that the answer has not arrived"). It never asserts that the thing on
// screen looks like the thing that was drawn. That gap is what made a five-item
// panel nav pass as complete while the code shipped zero of them.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const argv = process.argv.slice(2);
const opt = (name, fallback = null) => {
  const i = argv.indexOf('--' + name);
  return i >= 0 ? argv[i + 1] : fallback;
};
const flag = (name) => argv.includes('--' + name);

const contractPath = path.resolve(root, opt('contract', 'docs/design/contract.json'));
const contract = JSON.parse(fs.readFileSync(contractPath, 'utf8'));
const canvasDir = path.resolve(root, contract.canvas?.dir || '');
const outDir = path.resolve(root, opt('out', 'build/visual'));
const implDir = opt('impl-dir');
const onlyBoard = opt('board');
const scale = Number(opt('scale', '1'));

if (!onlyBoard && !flag('all')) {
  console.error('usage: node shot-compare.mjs --board <id> | --all, [--impl <png> | --impl-dir <dir>] [--out <dir>]');
  process.exit(2);
}

let chromium;
try {
  ({ chromium } = await import('playwright'));
} catch {
  const dir = process.env.PLAYWRIGHT_DIR;
  if (!dir) {
    console.error(
      'playwright not found. Install it outside the repo and point at it:\n' +
        '  mkdir -p ~/.cache/pw && cd ~/.cache/pw && npm i playwright\n' +
        '  PLAYWRIGHT_DIR=~/.cache/pw node tools/verify/shot-compare.mjs --board workspace-light',
    );
    process.exit(2);
  }
  ({ chromium } = await import(new URL('node_modules/playwright/index.mjs', 'file://' + dir + '/')));
}

const boards = (contract.artboards || []).filter((b) => {
  if (onlyBoard) return b.id === onlyBoard;
  // Only boards that claim to be a screen: notes/flow/cover boards are not
  // implementations, so pairing them with a frame would be comparing a diagram
  // to an app.
  return b.role === 'screen';
});
if (!boards.length) {
  console.error(onlyBoard ? `no board "${onlyBoard}" in ${path.relative(root, contractPath)}` : 'no screen boards in the contract');
  process.exit(2);
}

fs.mkdirSync(outDir, { recursive: true });
const browser = await chromium.launch();
const width = Number(opt('width', '1440'));
const height = Number(opt('height', '900'));

/** Render one board HTML to a PNG buffer at the given viewport. */
async function renderBoard(file) {
  const abs = path.join(canvasDir, file);
  if (!fs.existsSync(abs)) return null;
  const page = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: 1 });
  // A board is a static document; the canvas support.js only wires interactions
  // that are irrelevant to the picture.
  await page.goto('file://' + encodeURI(abs), { waitUntil: 'load' });
  await page.waitForTimeout(250); // board fonts/webfont fallbacks settle
  const buf = await page.screenshot({ type: 'png' });
  await page.close();
  return buf;
}

/**
 * Compose the two frames with a labelled gutter. Deliberately not a diff: the
 * point is to read both at once, and a pixel diff of an HTML mock against a
 * GPU-rendered app is noise (fonts, hinting, shadows) long before it is signal.
 */
async function compose(boardLabel, left, right, rightLabel) {
  const page = await browser.newPage({ viewport: { width: width * 2 + 40, height: height + 48 } });
  await page.setContent(`<!doctype html><html><body style="margin:0;font:12px/1.4 -apple-system,BlinkMacSystemFont,'Segoe UI',sans-serif;background:#1a1c1e;color:#e6e6e6">
    <div style="display:flex;height:${height + 48}px">
      <div style="flex:1;display:flex;flex-direction:column">
        <div style="padding:8px 12px;letter-spacing:.04em;opacity:.75">${escapeHtml(boardLabel)}</div>
        <div style="flex:1;background:#000;display:flex;align-items:flex-start;justify-content:center;overflow:hidden">
          ${left ? `<img src="data:image/png;base64,${left.toString('base64')}" style="max-width:100%;max-height:${height}px">` : '<div style="padding:40px;opacity:.5">canvas file missing</div>'}
        </div>
      </div>
      <div style="width:1px;background:#3a3d41"></div>
      <div style="flex:1;display:flex;flex-direction:column">
        <div style="padding:8px 12px;letter-spacing:.04em;opacity:.75">${escapeHtml(rightLabel)}</div>
        <div style="flex:1;background:#000;display:flex;align-items:flex-start;justify-content:center;overflow:hidden">
          ${right ? `<img src="data:image/png;base64,${right.toString('base64')}" style="max-width:100%;max-height:${height}px">` : '<div style="padding:40px;opacity:.5">no implementation frame</div>'}
        </div>
      </div>
    </div>
  </body></html>`);
  const buf = await page.screenshot({ type: 'png', fullPage: false });
  await page.close();
  return buf;
}

function escapeHtml(s) {
  return String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
}

/**
 * Where a board's implementation frame should live.
 *
 * The screenshots tool names its output after the entry point it drove
 * (`wizard-1-light` for step one), while the contract names the board after the
 * design (`wizard-step1-light`). Rather than rename either side, map explicitly:
 * a guess list would silently pair the wrong picture with the wrong board, which
 * is worse than reporting the gap.
 */
function implCandidates(board) {
  const id = board.id;
  const cands = [id + '.png'];
  const m = id.match(/^wizard-step(\d+)(exp|failure)?-(light|dark)$/);
  if (m) {
    const [, step, variant, theme] = m;
    if (variant === 'exp') cands.push(`wizard-2${step}-${theme}.png`);
    cands.push(`wizard-${step}-${theme}.png`);
  }
  // The contract draws 点表 as `points-*`; the app calls the same surface the
  // objects pane (`PaneObjects`), so the two names ship in different nouns.
  // Mapped here rather than renamed on either side: the board name is what the
  // design review refers to, the pane name is what the code calls it.
  if (id.startsWith('points-')) cands.push('objects-' + id.slice('points-'.length) + '.png');
  // The five workspace surfaces: the contract names the board, the screenshot
  // tool names the rail entry it drove. Explicit for the reason above.
  const surfaces = {
    overviewa: 'overview.png',
    overviewedita: 'overview-edit.png',
    instancesettingsa: 'instance-settings.png',
    sidebarmenusa: 'sidebar-menus.png',
    workspacea: 'commands.png',
    telegramsa: 'telegrams.png',
    telegramsnarrowa: 'telegrams-narrow.png',
    workspacemina: 'workspace-min.png',
    wizardfailurea: 'wizard-failure.png',
    'wizard2-101a': 'wizard2-101.png',
    workspace101a: 'workspace101.png',
    objectsa: 'objects.png',
    filesa: 'files.png',
    // The remaining screens: the board is named after the design, the frame
    // after the surface the screenshot tool drove. Explicit, for the reason
    // above.
    instancesa: 'instances-light.png',
    wizard2a: 'wizard-2-light.png',
    wizard3a: 'wizard-3-light.png',
    settingsa: 'settings-network-light.png',
    settingsappearancea: 'settings-appearance-light.png',
    settingsdataa: 'settings-data-light.png',
    settingsrecordsa: 'settings-records-light.png',
    settingsagenta: 'settings-agent-light.png',
    assetsa: 'assets.png',
    dataseteditora: 'dataset-editor.png',
    detaila: 'detail.png',
  };
  if (surfaces[id]) cands.push(surfaces[id]);
  return cands;
}

/** The frame for a board: --impl for one board, --impl-dir for a batch. */
function implFor(board) {
  const explicit = opt('impl');
  if (explicit) return fs.existsSync(path.resolve(root, explicit)) ? fs.readFileSync(path.resolve(root, explicit)) : null;
  if (!implDir) return null;
  for (const name of implCandidates(board)) {
    const p = path.resolve(root, implDir, name);
    if (fs.existsSync(p)) return fs.readFileSync(p);
  }
  return null;
}

const written = [];
const missing = [];
for (const board of boards) {
  const left = await renderBoard(board.file);
  if (!left) missing.push(`${board.id}: canvas file ${board.file} not found`);
  const right = implFor(board);
  if (!right) missing.push(`${board.id}: no implementation frame for ${board.id}.png`);
  const out = path.join(outDir, board.id + '.compare.png');
  fs.writeFileSync(out, await compose(`canvas · ${board.id}`, left, right, `implementation · ${board.id}`));
  written.push(path.relative(root, out));
}

await browser.close();

for (const m of missing) console.error('missing  ' + m);
for (const w of written) console.log('wrote    ' + w);
console.log(`\n${written.length} comparison(s), ${missing.length} gap(s). Look at them; a picture is not a verdict.`);
process.exit(missing.length && flag('strict') ? 1 : 0);
