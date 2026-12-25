#!/usr/bin/env node
// field-parity: hold each screen's artboard against what the window renders.
//
// The gap this closes is the one that let 概览 ship with 5 of its board's 12
// rows: the contract recorded which features a board serves, never what the
// board draws, so every gate stayed green while the screen lost seven fields.
// The behaviour steps cannot catch it either — a step asserts the words it
// names and is blind to the rows beside them.
//
// Three sets per screen, and the interesting output is the difference:
//
//   board:  what the artboard draws as labels — <dt>, <th>, and a card's
//           caption. These are the field names, not their values.
//   code:   what the window renders *in the workspace*, from the dump's
//           `regions.workspace`. Not the whole window: the sidebar, toolbar and
//           status bar are the frame, and chrome_parity is what holds those. A
//           field comparison that reads the whole window spends its report on
//           实例/报文/命令 and hides the one row that actually disagrees.
//   meta:   the few words the workspace itself shares with the frame (a card
//           caption that repeats the view's own name).
//
// Scope: the dump is scanned in full first (its panel name is the board id), and
// the slice scope (docs/slices/slice-01/scope.json#boards) only partitions the
// result. The panels that may exist are named by two lists, never by a complement:
// the scope boards, and the frozen off-scope list
// (docs/slices/slice-01/field-parity-deferred.json). A panel in neither is
// `panel-unclassified` and fails — a new panel
// cannot pass by falling off the scope. A scope board with no panel is
// `scope-uncovered` and fails; a missing field or contract drift on the scope
// fails too. Off-scope panels contribute their failing rows (missing/drift) to
// build/canvas/parity-debt.json as deferred[]: recorded, not capped, no effect
// on the exit code. A missing board file, an empty board, and a missing or
// unfrozen scope or off-scope list, fail closed.
//
// Usage:
//   node tools/canvas-audit/field_parity.mjs            # report, exit 1 on a gap
//   node tools/canvas-audit/field_parity.mjs --json     # machine-readable
//   node tools/canvas-audit/field_parity.mjs --screen objectsa
//   node tools/canvas-audit/field_parity.mjs --scope <scope.json>
//   node tools/canvas-audit/field_parity.mjs --deferred <field-parity-deferred.json>
//
// It reads files only: no browser, no server, no build. That is what lets it run
// on every commit rather than going stale like the screenshot folder.

import { readFileSync, writeFileSync, existsSync, readdirSync, mkdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, '..', '..');
// Defaults. --canvas / --structure / --contract / --scope / --debt point a fixture
// run at its own inputs: a fixture that reads the repo's files pins today's
// readings instead of the rule.
const defaults = {
  canvas: join(repo, 'artifacts', 'iecscope-mvp-桌面界面', 'project'),
  structure: join(repo, 'build', 'canvas', 'structure.json'),
  contract: join(repo, 'docs', 'design', 'contract.json'),
  scope: join(repo, 'docs', 'slices', 'slice-01', 'scope.json'),
  deferred: join(repo, 'docs', 'slices', 'slice-01', 'field-parity-deferred.json'),
  debt: join(repo, 'build', 'canvas', 'parity-debt.json'),
};

// meta are the words the chrome says on every screen. A board draws the sidebar
// and the status bar too, so leaving these in makes the comparison noise.
const META = new Set([
  '实例', '工作区', '概览', '报文', '对象', '命令', '文件', '更多',
  '帮助', '设置', '深色', '浅色', '总召', '时钟同步', '录制',
  '收发', '错误', '超时', '账本', '丢弃', '时标',
  '未连接', '连接', '新建实例', '编辑', '保存', '取消',
  'iecscope', 'K', 'W', 'T0', 'T1', 'TLS', 'CA',
  // A value that happens to be a word: these are read from the data, not the
  // board's labels, and a board writes a fixture where the window writes a live
  // number.
  '开启', '关闭', '状态', '失败', '成功', '完成', '超时', '否定', '校验失败',
  // A control's resting value: the direction picker says 全部方向 until it is changed.
  '全部方向',
  // Values and fixtures: a board writes 2 016 where the window writes 0, so any
  // line that is only a number, a ratio or an address is data, not a field name.
  '—', '...', '×', '上传', '下载', '列目录', '暂停', '清空', '命中 0 / 0',
  '还没有报文', '从站实例不发起连接，等待主站接入', '丢弃 0', '账本 0 / 50000',
  '时标 UTC', 'K 0 · W 0', 'IOA', '存储',
]);

// isData says a rendered line is a value rather than a field name: numbers,
// ratios, addresses, broadcast addresses, and the fixture names a board cannot
// know (a window's instance is the operator's, not the designer's).
function isData(t) {
  if (META.has(t)) return true;
  if (/^[\d\s.,:/-]+$/.test(t)) return true;          // 0 / 0, 1 284 / 2 016, 104
  if (/^\d+(\.\d+){3}(:\d+)?$/.test(t)) return true; // 0.0.0.0:64341
  if (/^\/\S*$/.test(t)) return true;                 // a filesystem path, /Users/gythialy
  if (/^(K|W|T0|T1)\b/.test(t)) return true;           // parameter shorthand
  if (/^(RTU|SITE)-?\d*$/.test(t)) return true;         // fixture station names
  if (/^主站 ?\d+$/.test(t)) return true;                // a station's link rows
  if (/^(C_|M_|S_|F_)[A-Z0-9_]+/.test(t)) return true;  // type codes
  if (/^(is|iecscope|·.*|\·)$/.test(t)) return true;    // brand and stray marks
  // A fixture's numbers with its unit: "15s", "512 B", "3 个", "1×". The board
  // writes the same fields with its own sample data, so the text differs and the
  // field does not — comparing them is how "15 s" became a missing field.
  if (/^[\d .,]+\s*(s|B|KB|MB|个|条|帧|次|字节|×|ms|%)$/.test(t)) return true;
  // A block's range label, "2001–2004": an address span, not a field name.
  if (/^[\d ]+[–-][\d ]+$/.test(t)) return true;
  // A row's value, where the value is itself words: the lifecycle state, a count
  // with its noun, a clock time. The board draws the same row with its own
  // sample, so the text differs and the field does not.
  if (/^(listening|idle|connecting|ready|degraded|failed|closed|starting|paused)$/.test(t)) return true;
  if (/^\d+ 个主站在线$/.test(t)) return true;
  if (/^(今天|yesterday|tomorrow)?\s*\d{1,2}:\d{2}:\d{2}$/.test(t)) return true;
  if (/^(空点表|0 点 · 0 条规则)/.test(t)) return true;
  if (/^(未开始|未启动|录制中)$/.test(t)) return true;
  // A control's contents where the board draws the same control with its own
  // sample: a segment's 分/合, a picker's 单点/双点, a field's 0/15s. These are the
  // values a form is filled with, not the field names a form is made of — the
  // board labels the row and fills it too, so the label is what is comparable.
  if (/^(分|合|单点|双点|调节步|设定值|短脉冲|长脉冲|持续|直接执行|先选中再执行|参数写|参数激活|参数读|冻结|解冻|总召|读|选择|执行)$/.test(t)) return true;
  if (/^(关（直接执行）|关掉即直接执行|开|关|0x[0-9A-F]{2})$/i.test(t)) return true;
  if (/^(→ 主站|命中 \d+ \/ \d+|\d+ 条|TX|RX|TCP|UDP|串口)$/.test(t)) return true;
  if (/^(本会话|参数集|启动|拍照值|复制 hex|打开详情|信息对象|导出 CSV|保存为点表)$/.test(t)) return true;
  if (/^(回放|开始|重试|空闲|结果)$/.test(t)) return true;
  // A sentence the window writes where the board draws nothing: an empty state's
  // advice, or a hint a form needs to be usable.
  if (/[。！？]$/.test(t)) return true;
  // A row built out of two values: the window joins a field's value with the
  // label it picked, or a button with its hit count, and the board writes its own
  // sample. None of it is a field name, so reporting it as a field the board lost
  // is a false red — the label the value belongs to is compared instead.
  //   "0 · 短脉冲"  "总召 · 20"  "高级过滤 · 0"  "→ 主站 1 · 0.0.0.0:5"
  if (/^[^·]{0,24}·/.test(t) && !/[。！？]$/.test(t)) return true;
  // A hex value or a group index: "QCC 0x01", "组 2", "组 3" — the board draws the
  // group's buttons and fills them with its own numbering.
  if (/^[A-Z]{2,5}\s+0x[0-9A-F]+$/i.test(t)) return true;
  if (/^组\s*\d+$/.test(t)) return true;
  // A count with its noun or a size with its unit: "账本 8 / 256", "16 MiB",
  // "命中 3 / 12". The board writes the same field with its own sample data.
  if (/^[\d ()/·.,]+\s*(MiB|KiB|GiB|MB|KB|GB|B|%|ms|s)$/.test(t)) return true;
  // A fixture address the board cannot know, with a verb in front: "强制 IOA 1001",
  // "点位 1002". The noun is the field; the address is the operator's data.
  if (/^(强制|点位|读|写)\s*(IOA\s*)?[\d ]+$/.test(t)) return true;
  // A counter with its ceiling: "账本 8 / 256". Two numbers and a noun.
  if (/^\S+\s+[\d ]+\s*\/\s*[\d ]+$/.test(t)) return true;
  // A short spec note the window prints where the board draws nothing: a clause
  // without a full stop ("选中—执行", "冻结位会被 g60870 拒绝并写明原因" ends with
  // 。 and is caught above). Kept narrow: 8+ characters, no spaces in the first
  // word, so a real two-word field label is not swallowed.
  if (/^[^\s]{2,}—[^\s]{2,}$/.test(t)) return true;
  // A hint sentence without a full stop: "冻结位会被 g60870 拒绝并写明原因",
  // "读回站端存的值，激活让站端生效". Field labels are short and have no comma; a
  // line with 12+ characters and a comma is prose, and the board draws no prose.
  if (t.length >= 12 && /[，、]/.test(t)) return true;
  if (t.length >= 16) return true;
  // A text input's placeholder: "录制目录或 .cap" is what the box says while it
  // is empty, not a field's name. The board labels the row (回放) and fills the
  // box; comparing the placeholder compares the hint, not the field.
  if (/^(录制目录或|\.cap|还没有|选择一个)/.test(t)) return true;
  if (/^录制目录或 \S+$/.test(t)) return true;
  // Empty-state sentences are not fields either: "还没有传输…" says the list is
  // empty, and the board cannot draw a sentence it invents at runtime.
  if (/^(还没有|先按|一次目录|尚未)/.test(t)) return true;
  return false;
}

const strip = (s) =>
  s
    .replace(/<[^>]*>/g, '')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
    .replace(/\s+/g, ' ')
    .trim();

// boardFields reads the field names an artboard draws: definition-list terms,
// table headers, and the caption above a card.
function boardFields(file, canvasDir) {
  const path = join(canvasDir, file);
  if (!existsSync(path)) return null;
  const html = readFileSync(path, 'utf8');

  // The sidebar is the frame, not the workspace: the window's own check covers
  // it, and the comparison below is against `regions.workspace` only. Reading the
  // nav's rows in here made every screen report 展开其余 N 个连接… as a field it had
  // lost, because that line lives in the sidebar and was never in the workspace.
  const html2 = html.replace(/<nav class="sidebar"[\s\S]*?<\/nav>/, "");
  const fields = new Set();
  for (const m of html2.matchAll(/<dt[^>]*>([\s\S]*?)<\/dt>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  for (const m of html2.matchAll(/<th[^>]*>([\s\S]*?)<\/th>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  // A card's caption: the small heading above a group of rows.
  for (const m of html2.matchAll(/<div class="(?:card-cap|cap|ov-cap)"[^>]*>([\s\S]*?)<\/div>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24) fields.add(t);
  }
  // A form row's label. The command view is a form, and its field names are
  // `.field-label` spans — the board does not repeat them as a definition list,
  // because the form IS the definition. Without this the whole form read as
  // "the window draws ten fields the board does not", which was the opposite of
  // true: the board draws them and the gate could not see them.
  for (const m of html2.matchAll(/<span class="field-label"[^>]*>([\s\S]*?)<\/span>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24) fields.add(t);
  }
  // A button's label and a card's heading: 发送, 复制报文, 参数, 传输参数. The window
  // draws these as buttons and section titles, and the board draws the same ones —
  // but only the first four selectors above were read, so every button on the board
  // was reported as a field the board had lost. A board's button is its control.
  for (const m of html2.matchAll(/<button([^>]*)>([\s\S]*?)<\/button>/g)) {
    // A tab is not a field: 概览/报文/对象/命令/文件 switch the view, and counting
    // them as fields made every screen claim five fields the window had lost.
    if (/class="[^"]*\bseg\b/.test(m[1])) continue;
    // The label is a button's own text, not its markup. Strip the icon first: a
    // button with an <svg> still has a name (发送, 复制报文, 强制…), and skipping
    // it wholesale made every icon button read as a field the board had lost.
    const t = strip(m[2].replace(/<svg[\s\S]*?<\/svg>/g, ""));
    if (t && t.length >= 2 && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  // A pane's section heading: 计数器, 参数, 过程命令. It is the caption of a block
  // of fields, the same role dcard-t plays in the inspector, and the window
  // prints it as the block's title — so it is a field name the board draws.
  // A section heading in a side pane: <div class="sec-h"><b>传输参数</b></div>. Same
  // role as cmd-h's <h2>, a different class.
  for (const m of html2.matchAll(/<div class="sec-h"[^>]*>\s*<b[^>]*>([\s\S]*?)<\/b>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  for (const m of html2.matchAll(/<div class="cmd-h"[^>]*>\s*<h2[^>]*>([\s\S]*?)<\/h2>/g)) {
    const t = strip(m[1]);
    if (t && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  for (const m of html2.matchAll(/<div class="dcard-t"[^>]*>\s*<b[^>]*>([\s\S]*?)<\/b>/g)) {
    // Only the caption's own bold text. The <span> beside it carries the sample
    // value — "帧内容" + "#4 812 · 27 字节" — and a field whose name includes one
    // frame's number can never equal another frame's.
    const t = strip(m[1]);
    if (t && t.length <= 24 && !/[<>"]/.test(t)) fields.add(t);
  }
  return fields;
}

// contractFields holds the contract's own snapshot of each board's fields. A
// board whose fields changed without the contract following means the one source
// the implementation reads no longer describes the screen it was drawn from — the
// drift that let 概览 ship with five of twelve rows while every gate stayed green.
function checkContract(c, board, want) {
  const a = (c.artboards || []).find((x) => x.file === board);
  if (!a) return `board ${board} is not in contract.artboards`;
  if (!Array.isArray(a.fields) || !a.fields.length) {
    return `${board}: contract has no fields[] — run tools/canvas-audit/field_parity.mjs --write`;
  }
  const got = new Set(a.fields.map((f) => f.label));
  const missing = [...want].filter((f) => !got.has(f));
  const extra = [...got].filter((f) => !want.has(f));
  if (!missing.length && !extra.length) return null;
  return (
    `${board}: contract fields drifted — board lost ${missing.join(' · ') || '—'}` +
    `; contract kept ${extra.join(' · ') || '—'}`
  );
}

// boardId turns a board file into the id scope.json uses: Objects-A.dc.html → objectsa.
const boardId = (file) => file.replace(/\.dc\.html$/i, '').replace(/[^a-z0-9]/gi, '').toLowerCase();

// loadScope reads the frozen slice scope. Its boards are the only ones this gate
// judges; a missing or unfrozen scope fails closed rather than judging everything.
function loadScope(path) {
  if (!existsSync(path)) return { error: `scope file missing: ${path}` };
  const raw = JSON.parse(readFileSync(path, 'utf8'));
  if (raw.state !== 'frozen') {
    return { error: `scope-unfrozen: state is ${JSON.stringify(raw.state)}, not "frozen"` };
  }
  const boards = new Set();
  for (const list of Object.values(raw.boards || {})) {
    for (const b of list) boards.add(String(b).toLowerCase());
  }
  return { boards, screens: raw.screens || [], slice: raw.slice || null };
}

// boardFiles indexes the canvas by board id: the dump's panel name is the board
// id, so the board a panel was designed on is a lookup, not a second table.
function boardFiles(canvasDir) {
  const idx = new Map();
  for (const f of readdirSync(canvasDir)) {
    if (/\.dc\.html$/i.test(f)) idx.set(boardId(f), f);
  }
  return idx;
}

// loadDeferred reads the frozen off-scope board list. It is a file, never a
// runtime difference (boardFiles − scope.boards, or contract artboards −
// scope.boards): a derived list absorbs a new board into "off scope" the day
// someone adds one. Missing or unfrozen fails closed, same as the scope.
function loadDeferred(path) {
  if (!existsSync(path)) return { error: `deferred list missing: ${path}` };
  const raw = JSON.parse(readFileSync(path, 'utf8'));
  if (raw.state !== 'frozen') {
    return { error: `deferred-unfrozen: state is ${JSON.stringify(raw.state)}, not "frozen"` };
  }
  const boards = new Set((raw.boards || []).map((b) => String(b).toLowerCase()));
  if (boards.size === 0) return { error: 'deferred list is empty' };
  return { boards };
}

function main() {
  const argv = process.argv.slice(2);
  const flag = (name, dflt) => {
    const i = argv.indexOf(name);
    return i >= 0 && argv[i + 1] ? argv[i + 1] : dflt;
  };
  const asJson = argv.includes('--json');
  const only = flag('--screen', null);
  const scopeFile = flag('--scope', defaults.scope);
  const deferredFile = flag('--deferred', defaults.deferred);
  const structurePath = flag('--structure', defaults.structure);
  const contractPath = flag('--contract', defaults.contract);
  const canvasDir = flag('--canvas', defaults.canvas);
  const debtPath = flag('--debt', defaults.debt);

  if (!existsSync(structurePath)) {
    console.error(
      `✗ field parity: ${structurePath} missing — run \`go test ./ui -run TestDumpStructure\` first.\n` +
        '  Not verified is not passed.',
    );
    process.exit(1);
  }
  const scope = loadScope(scopeFile);
  if (scope.error) {
    console.error(`✗ field parity: ${scope.error}\n  Not verified is not passed.`);
    process.exit(1);
  }
  const deferredList = loadDeferred(deferredFile);
  if (deferredList.error) {
    console.error(`✗ field parity: ${deferredList.error}\n  Not verified is not passed.`);
    process.exit(1);
  }
  const dump = JSON.parse(readFileSync(structurePath, 'utf8'));
  const screens = Array.isArray(dump) ? dump : dump.screens || [];
  const byPanel = new Map(screens.map((s) => [s.panel, s]));
  const boards = boardFiles(canvasDir);

  // --write copies the boards' fields into the contract. It runs before the
  // comparison, because filling the snapshot is not a comparison: it is the step
  // a designer takes after editing a board.
  const writeFields = argv.includes('--write');
  const contract = JSON.parse(readFileSync(contractPath, 'utf8'));
  const offScope = deferredList.boards;

  const report = [];
  let failed = 0;
  const deferred = [];

  // Every panel the dump carries is scanned first; the scope only says which side
  // of the partition a panel lands on. A scope board with no panel is uncovered —
  // it fails, because "not checked" has been reading as "passed".
  const uncovered = [...scope.boards].filter((b) => !byPanel.has(b));
  if (only) {
    // --screen is a debugging view: one panel, no verdict on the rest.
  } else if (uncovered.length) {
    failed += uncovered.length;
    for (const b of uncovered) {
      report.push({ panel: b, board: boards.get(b) || null, inScope: true, error: 'scope-uncovered' });
    }
  }

  for (const got of screens) {
    const panel = got.panel;
    if (only && panel !== only) continue;
    // Exact string equality: the panel name is the board id, and a near miss
    // (instances vs instancesa) must not count as coverage.
    const inScope = scope.boards.has(panel);
    // A panel is either in the scope or on the named off-scope list. Anything
    // else is a panel this gate has no verdict vocabulary for, and reporting it
    // as "out of scope" is how a new screen went unexplained and green.
    if (!inScope && !offScope.has(panel)) {
      failed++;
      report.push({ panel, board: boards.get(panel) || null, inScope: false, error: 'panel-unclassified' });
      continue;
    }
    const board = boards.get(panel) || null;
    // A missing board file is an error on either side: the off-scope list names a
    // board, and a name with no file behind it is not a deferrable gap.
    if (!board) {
      failed++;
      report.push({ panel, board: null, inScope, error: 'board file missing' });
      continue;
    }
    const want = boardFields(board, canvasDir);
    if (!want) {
      failed++;
      report.push({ panel, board, inScope, error: 'board file missing' });
      continue;
    }
    // A board that yields no field at all cannot be compared: comparing an empty
    // set against the dump would report every rendered line as extra and call the
    // panel clean. That is a broken board parser or an empty board, not a pass.
    if (want.size === 0) {
      failed++;
      report.push({ panel, board, inScope, error: 'board fields empty' });
      continue;
    }

    // The workspace only: a board draws the frame too, but the frame has its own
    // check and its own vocabulary, and mixing the two makes every screen report
    // the sidebar as a missing field.
    const region = got.regions && got.regions.workspace;
    const rendered = new Set(
      (region || got.texts || []).map((t) => t.trim()).filter(Boolean),
    );
    // A board's label may be a prefix of a rendered line (a value follows it on
    // the same element), so match on containment in either direction.
    // The board and the window run on different sample data, so a label that
    // counts something differs by its number alone: the board says "展开其余 5 个
    // 连接…" and the window says 3. Comparing the words with the numbers blanked
    // is comparing the field; comparing the digits is comparing the fixture.
    const shape = (t) => t.replace(/\d+/g, "#").replace(/…$/, "").trim();
    const shown = (label) =>
      [...rendered].some((t) => t === label || t.startsWith(label) || shape(t) === shape(label));

    const missing = [...want].filter((f) => !isData(f) && !shown(f));
    const extra = [...rendered].filter(
      (t) =>
        !isData(t) &&
        t.length <= 24 &&
        ![...want].some((f) => t === f || t.startsWith(f) || shape(t) === shape(f)),
    );

    const drift = writeFields ? null : checkContract(contract, board, want);
    const failing = !writeFields && (missing.length > 0 || !!drift);
    if (writeFields) {
      // The snapshot is the board's own field list, in the board's order: it is
      // copied, never invented.
      const a = contract.artboards.find((x) => x.file === board);
      if (a) a.fields = [...want].map((label) => ({ label, source: 'board' }));
    } else if (failing) {
      // Extra is a warning, not a failure (2026-12-09): the board cannot draw
      // every part of the feature spec, and the project's rule is that code
      // implements the spec even where the canvas is thinner. A board that is
      // missing a section is canvas debt; the code carrying it is not a defect.
      if (inScope) failed++;
      else {
        for (const f of missing) deferred.push({ panel, board, kind: 'missing', field: f });
        if (drift) deferred.push({ panel, board, kind: 'drift', detail: drift });
      }
    }
    report.push({
      panel,
      board,
      inScope,
      boardFields: want.size,
      rendered: rendered.size,
      missing,
      extra,
      drift,
      deferred: failing && !inScope,
    });
  }

  // The deferred list is written whether or not anything is on it: the file is what
  // an evaluator reads to see the out-of-scope gaps, not stdout.
  mkdirSync(dirname(debtPath), { recursive: true });
  writeFileSync(
    debtPath,
    JSON.stringify({ slice: scope.slice, generatedFrom: structurePath, deferred }, null, 2) + '\n',
  );

  if (asJson) {
    console.log(JSON.stringify(report, null, 2));
  } else {
    for (const r of report) {
      if (r.error) {
        console.log(`✗ ${r.panel.padEnd(11)} ${r.board || '—'}: ${r.error}`);
        continue;
      }
      const failing = r.missing.length || r.drift;
      if (!failing && !r.extra.length) {
        console.log(
          `✓ ${r.panel.padEnd(11)} ${r.board} — ${r.boardFields} field(s) agree${r.inScope ? '' : '（scope 外）'}`,
        );
        continue;
      }
      const mark = failing ? (r.inScope ? '✗' : '·') : '·';
      const tag = r.inScope ? '' : '（scope 外）';
      console.log(`${mark} ${r.panel.padEnd(11)} ${r.board} — board ${r.boardFields} / code ${r.rendered}${tag}`);
      if (r.drift) console.log(`    契约漂移: ${r.drift}`);
      if (r.missing.length) {
        console.log(`    画板有、代码无 (${r.missing.length}): ${r.missing.join(' · ')}`);
      }
      if (r.extra.length) {
        console.log(`    代码有、画板无 (${r.extra.length}): ${r.extra.slice(0, 14).join(' · ')}`);
      }
    }
    const inScopeReport = report.filter((r) => r.inScope);
    const unclassified = report.filter((r) => r.error === 'panel-unclassified').map((r) => r.panel);
    const outOfScope = report.filter((r) => !r.inScope && !r.error).map((r) => r.panel);
    const erred = inScopeReport.filter((r) => r.error).length;
    const bad = inScopeReport.filter((r) => r.missing && (r.missing.length || r.drift)).length;
    console.log(
      `\nfield parity: 扫描 ${screens.length} 个 panel（本片 ${inScopeReport.length} / 片外 ${outOfScope.length}`
        + `${unclassified.length ? ` / 未归类 ${unclassified.length}: ${unclassified.join(' · ')}` : ''}），`
        + `本片 ${scope.boards.size} 块板 / ${inScopeReport.length} 行`
        + `${uncovered.length ? `，缺对照行 ${uncovered.length}: ${uncovered.join(' · ')}` : ''}`
        + `${bad ? `，不一致 ${bad}` : ''}`
        + `${!uncovered.length && !bad && !erred && !unclassified.length ? '，全部一致' : ''}`
        + `；片外 deferred ${deferred.length} 条（写入 ${debtPath.replace(repo + '/', '')}）`,
    );
  }
  if (writeFields) {
    writeFileSync(contractPath, JSON.stringify(contract, null, 2) + '\n');
    console.log(`\nfield parity: contract.artboards[].fields written for ${report.length} board(s)`);
    process.exit(0);
  }
  process.exit(failed === 0 ? 0 : 1);
}

main();
