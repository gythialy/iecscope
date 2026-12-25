#!/usr/bin/env node
// chrome-parity: hold the four shared regions against the artboard that draws them.
//
// field_parity compares a screen's rows. This one compares the frame around
// them — 顶栏 / 工具栏 / 侧栏 / 状态栏 — because the frame is where the drift is
// structural rather than cosmetic: the implementation carried a connection chip,
// a session tab and a second breadcrumb in the topbar that the board does not
// draw, and no gate could see it. The board's topbar is brand + breadcrumb +
// three icon buttons; the window's had six more things in it.
//
// What it compares is membership, not pixels: which named entries a region has
// in the board, which the window renders in that region. Geometry is
// parity.mjs's `geometry`; this is the set.
//
// Usage:
//   node tools/canvas-audit/chrome_parity.mjs
//   node tools/canvas-audit/chrome_parity.mjs --json
//   node tools/canvas-audit/chrome_parity.mjs --region topbar
//
// Files only: no browser, no build. The window's side comes from
// build/canvas/structure.json (write it with `go test ./ui -run TestDumpStructure`).

import { readFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, '..', '..');
const canvasDir = join(repo, 'artifacts', 'iecscope-mvp-桌面界面', 'project');
const structurePath = join(repo, 'build', 'canvas', 'structure.json');

// The board that draws the frame: Workspace-A is the command view, which is the
// window's default, and it carries all four regions.
const FRAME_BOARD = 'Workspace-A.dc.html';
const SCREEN_BOARD = 'overviewa'; // the structure dump's panel key for that window

// REGIONS says where each region sits in the board's HTML and which entries it is
// declared to own (contract chrome[].owns). `selectors` are the board's own
// markup; `label` is how the entry reads.
const REGIONS = [
  {
    id: 'topbar',
    name: 'A 顶栏',
    start: '<header class="headrow"',
    end: '</header>',
    // The board's topbar: breadcrumb and the three icon buttons. The brand is
    // NOT here — the board draws it in the sidebar's own top strip, beside the
    // traffic lights, which is a real difference from the window and belongs in
    // the sidebar's row, not this one.
    expect: ['breadcrumb', 'theme', 'help', 'settings'],
  },
  {
    id: 'toolbar',
    name: 'B 工具栏',
    start: '<div class="toolbar"',
    end: '<main class="workspace"',
    // The view switch and the connection's own actions.
    expect: ['view.switch', 'interrogate', 'clockSync', 'record', 'disconnect'],
  },
  {
    id: 'sidebar',
    name: 'C 侧栏',
    // The sidebar runs to the workspace, not to the first </nav>: the instance
    // list is its content and the board nests lists inside it.
    start: '<nav class="sidebar"',
    end: '<main class="workspace"',
    // The brand sits here too: the board draws iecscope on the sidebar's top
    // strip, beside the traffic lights.
    expect: ['brand', 'list.root', 'list.new', 'list.instance', 'list.connection'],
  },
  {
    id: 'statusbar',
    name: 'D 状态栏',
    start: '<footer class="status"',
    end: '</footer>',
    // The status bar is read-only and its entries are counters, which are data.
    expect: [],
  },
];

const strip = (s) =>
  s.replace(/<[^>]*>/g, '').replace(/&nbsp;/g, ' ').replace(/\s+/g, ' ').trim();

// boardRegion returns the region's markup, or null when the board has no such
// element (which is itself a finding: a declared region the board does not draw).
function boardRegion(html, r) {
  const i = html.indexOf(r.start);
  if (i < 0) return null;
  const j = html.indexOf(r.end, i + r.start.length);
  return j < 0 ? html.slice(i) : html.slice(i, j + r.end.length);
}

// boardEntries counts the controls a region's markup carries, by a marker the
// board writes: a button, a link, or an aria-label.
function boardEntries(html, r) {
  const blk = boardRegion(html, r);
  if (blk === null) return null;
  const found = new Set();
  for (const m of blk.matchAll(/aria-label="([^"]+)"/g)) found.add(m[1]);
  for (const m of blk.matchAll(/class="([^"]*)"/g)) found.add(`class:${m[1].trim()}`);
  // A button's words can sit after its icon, so the whole element is read and
  // its tags dropped: `<button class="act"><svg…></svg>总召</button>`.
  for (const m of blk.matchAll(/<button[^>]*>([\s\S]*?)<\/button>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 20) found.add(t);
  }
  for (const m of blk.matchAll(/<a [^>]*>([\s\S]*?)<\/a>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 20) found.add(t);
  }
  // The region's own text, in one string: a row's words can be several spans
  // deep (dot + name + time) and no per-element rule reaches them all. Matching
  // against this whole string is how a prefix like 主站- finds its rows.
  found.add(strip(blk));
  return found;
}

// Words an entry is called, in each of the two places. They are not the same:
// the board labels the theme button "切换主题" (an action) while the window's
// tooltip says 深色/浅色 (the state). Comparing the action's word with the
// state's word is how a present entry reports as absent.
const ENTRY_WORDS = {
  brand: { board: ['iecscope'], window: ['iecscope'] },
  // The window's breadcrumb reads "RTU-2 / 主站 1" — the open instance, a
  // separator, the connection. It used to be matched against 工作区, a word the
  // window does not draw there, so a breadcrumb that was present reported absent.
  breadcrumb: { board: ['主站-1', 'RTU-2'], window: ['主站 ', 'RTU-'] },
  theme: { board: ['切换主题'], window: ['深色', '浅色'] },
  help: { board: ['帮助'], window: ['帮助'] },
  settings: { board: ['设置'], window: ['设置'] },
  'view.switch': { board: ['概览', '报文', '对象', '命令', '文件'], window: ['概览', '报文', '对象', '命令', '文件'] },
  interrogate: { board: ['总召'], window: ['总召'] },
  clockSync: { board: ['时钟同步'], window: ['时钟同步'] },
  record: { board: ['录制'], window: ['录制'] },
  // The frame board draws a station, whose strip offers a disabled 连接 and no
  // 断开 at all: a station answers masters and has no link to dial. The entry's
  // id is still `action.disconnect`, and what the window draws in its place on a
  // station is that disabled 连接.
  disconnect: { board: ['连接', '断开'], window: ['连接', '断开'] },
  'list.root': { board: ['实例'], window: ['实例'] },
  'list.new': { board: ['新建实例'], window: ['新建实例'] },
  'list.instance': { board: ['RTU-2'], window: ['RTU-1', 'RTU-2'] },
  // The board writes 主站-1 and the window writes 主站 1 — the same entry with a
  // different separator. 主站 alone is the entry; the separator is styling.
  'list.connection': { board: ['主站'], window: ['主站 '] },
};

// EXTRA catches the other direction: things the window draws in a region that the
// board does not. `owns` is a list of what a region must have; it cannot say what
// it must not — so the window's topbar carried a connection chip (未连接), a
// session tab and a second 更多 menu for weeks with every gate green. Each word
// here is one the board does not draw in that region.
const EXTRA = {
  topbar: ['未连接', '已连接', '更多', '0.0.0.0'],
  toolbar: [],
  sidebar: [],
  statusbar: [],
};

function main() {
  const argv = process.argv.slice(2);
  const asJson = argv.includes('--json');
  const onlyIdx = argv.indexOf('--region');
  const only = onlyIdx >= 0 ? argv[onlyIdx + 1] : null;

  if (!existsSync(structurePath)) {
    console.error(
      `✗ chrome parity: ${structurePath} missing — run \`go test ./ui -run TestDumpStructure\` first.\n` +
        '  Not verified is not passed.',
    );
    process.exit(1);
  }
  const dump = JSON.parse(readFileSync(structurePath, 'utf8'));
  const screens = Array.isArray(dump) ? dump : dump.screens || [];
  const screen = screens.find((s) => s.panel === SCREEN_BOARD);
  // Per region. Reading the whole window's text list here is what made three
  // entries the board never draws in the topbar — 未连接, 更多, an address — read
  // as extra topbar controls: all three render in the status bar or the toolbar.
  // The dump splits by the box each element actually lands in, so a region now
  // means the region.
  const regionTexts = (r) => new Set((screen?.regions?.[r] || []).map((t) => t.trim()));

  const path = join(canvasDir, FRAME_BOARD);
  if (!existsSync(path)) {
    console.error(`✗ chrome parity: ${FRAME_BOARD} missing`);
    process.exit(1);
  }
  const html = readFileSync(path, 'utf8');

  const report = [];
  let failed = 0;

  for (const r of REGIONS) {
    if (only && r.id !== only) continue;
    const entries = boardEntries(html, r);
    if (!entries) {
      report.push({ region: r.id, name: r.name, error: `板没有画这个区域（${r.start}）` });
      failed++;
      continue;
    }

    const texts = regionTexts(r.id);

    // Which of the declared entries the board draws, and which the window renders.
    const inBoard = r.expect.filter((e) => (ENTRY_WORDS[e]?.board || []).some((w) => [...entries].some((x) => x.includes(w))));
    // A prefix is enough on this side too: the window draws 主站-1, and the entry
    // is named 主站-.
    const inWindow = r.expect.filter((e) =>
      (ENTRY_WORDS[e]?.window || []).some((w) => [...texts].some((t) => t === w || t.startsWith(w))),
    );

    const missingInWindow = r.expect.filter((e) => inBoard.includes(e) && !inWindow.includes(e));
    const extraInWindow = r.expect.filter((e) => !inBoard.includes(e) && inWindow.includes(e));

    // The board's own entry count against what the window says it owns. The
    // contract declares these in chrome[].owns, and every one of them was
    // undefined in the code — so the count is the honest measure of "the frame
    // is the one that was designed".
    const boardCount = [...entries].filter((e) => e.trim()).length;

    // A declared entry the board does not draw is a finding too: the frame was
    // designed with it and the board lost it.
    const missingInBoard = r.expect.filter((e) => !inBoard.includes(e));
    // And the reverse: what the window draws in this region that the board does
    // not. EXTRA is still hand-maintained — it cannot discover a new stray word —
    // but it is now measured against the region rather than the window, which is
    // what lets each word in it be a real finding.
    const extraInRegion = (EXTRA[r.id] || []).filter((w) => [...texts].some((t) => t.includes(w)));
    if (missingInWindow.length || extraInWindow.length || missingInBoard.length || extraInRegion.length) failed++;
    report.push({
      region: r.id,
      name: r.name,
      declared: r.expect.length,
      boardEntries: boardCount,
      inBoard,
      inWindow,
      missingInBoard,
      missingInWindow,
      extraInWindow,
      extraInRegion,
    });
  }

  if (asJson) {
    console.log(JSON.stringify(report, null, 2));
  } else {
    for (const r of report) {
      if (r.error) {
        console.log(`✗ ${r.region.padEnd(10)} ${r.name}: ${r.error}`);
        continue;
      }
      if (
        !r.missingInWindow.length &&
        !r.extraInWindow.length &&
        !r.missingInBoard.length &&
        !r.extraInRegion.length
      ) {
        console.log(`✓ ${r.region.padEnd(10)} ${r.name} — ${r.inBoard.length}/${r.declared} 条目一致`);
        continue;
      }
      console.log(`✗ ${r.region.padEnd(10)} ${r.name} — 声明 ${r.declared}，板画 ${r.boardEntries} 个控件`);
      if (r.missingInBoard.length) {
        console.log(`    声明有、板无 (${r.missingInBoard.length}): ${r.missingInBoard.join(' · ')}`);
      }
      if (r.missingInWindow.length) {
        console.log(`    板有、窗口无 (${r.missingInWindow.length}): ${r.missingInWindow.join(' · ')}`);
      }
      if (r.extraInWindow.length) {
        console.log(`    窗口有、板无 (${r.extraInWindow.length}): ${r.extraInWindow.join(' · ')}`);
      }
      if (r.extraInRegion.length) {
        console.log(`    区域里多出 (${r.extraInRegion.length}): ${r.extraInRegion.join(' · ')}`);
      }
    }
    console.log(
      failed === 0
        ? `\nchrome parity: ${report.length} region(s) agree with the board`
        : `\nchrome parity: ${failed} of ${report.length} region(s) disagree with the board`,
    );
  }
  process.exit(failed === 0 ? 0 : 1);
}

main();
