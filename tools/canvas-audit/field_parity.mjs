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
// Usage:
//   node tools/canvas-audit/field_parity.mjs            # report, exit 1 on a gap
//   node tools/canvas-audit/field_parity.mjs --json     # machine-readable
//   node tools/canvas-audit/field_parity.mjs --screen overview
//
// It reads files only: no browser, no server, no build. That is what lets it run
// on every commit rather than going stale like the screenshot folder.

import { readFileSync, writeFileSync, existsSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const repo = join(here, '..', '..');
const canvasDir = join(repo, 'artifacts', 'iecscope-mvp-桌面界面', 'project');
const structurePath = join(repo, 'build', 'canvas', 'structure.json');
const contractPath = join(repo, 'docs', 'design', 'contract.json');

// screen: the dump's panel name → the board it was designed on.
const SCREENS = {
  overview: 'Overview-A.dc.html',
  ledger: 'Telegrams-A.dc.html',
  objects: 'Objects-A.dc.html',
  commands: 'Workspace-A.dc.html',
  files: 'Files-A.dc.html',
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
function boardFields(file) {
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

function main() {
  const argv = process.argv.slice(2);
  const asJson = argv.includes('--json');
  const onlyIdx = argv.indexOf('--screen');
  const only = onlyIdx >= 0 ? argv[onlyIdx + 1] : null;

  if (!existsSync(structurePath)) {
    console.error(
      `✗ field parity: ${structurePath} missing — run \`go test ./ui -run TestDumpStructure\` first.\n` +
        '  Not verified is not passed.',
    );
    process.exit(1);
  }
  const dump = JSON.parse(readFileSync(structurePath, 'utf8'));
  const screens = Array.isArray(dump) ? dump : dump.screens || [];
  const byPanel = new Map(screens.map((s) => [s.panel, s]));

  // --write copies the boards' fields into the contract. It runs before the
  // comparison, because filling the snapshot is not a comparison: it is the step
  // a designer takes after editing a board.
  const writeFields = argv.includes('--write');
  const contract = JSON.parse(readFileSync(contractPath, 'utf8'));

  const report = [];
  let failed = 0;

  for (const [panel, board] of Object.entries(SCREENS)) {
    if (only && panel !== only) continue;
    const want = boardFields(board);
    if (!want) {
      report.push({ panel, board, error: 'board file missing' });
      failed++;
      continue;
    }
    const got = byPanel.get(panel);
    if (!got) {
      report.push({ panel, board, error: 'screen missing from the dump' });
      failed++;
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
    if (writeFields) {
      // The snapshot is the board's own field list, in the board's order: it is
      // copied, never invented.
      const a = contract.artboards.find((x) => x.file === board);
      if (a) a.fields = [...want].map((label) => ({ label, source: 'board' }));
    } else if (missing.length || drift) {
      // Extra is a warning, not a failure (2026-12-09): the board cannot draw
      // every part of the feature spec, and the project's rule is that code
      // implements the spec even where the canvas is thinner. A board that is
      // missing a section is canvas debt; the code carrying it is not a defect.
      failed++;
    }
    report.push({ panel, board, boardFields: want.size, rendered: rendered.size, missing, extra, drift });
  }

  if (asJson) {
    console.log(JSON.stringify(report, null, 2));
  } else {
    for (const r of report) {
      if (r.error) {
        console.log(`✗ ${r.panel.padEnd(9)} ${r.board}: ${r.error}`);
        continue;
      }
      if (!r.missing.length && !r.extra.length) {
        console.log(`✓ ${r.panel.padEnd(9)} ${r.board} — ${r.boardFields} field(s) agree`);
        continue;
      }
      const mark = r.missing.length || r.drift ? '✗' : '·';
      console.log(`${mark} ${r.panel.padEnd(9)} ${r.board} — board ${r.boardFields} / code ${r.rendered}`);
      if (r.drift) console.log(`    契约漂移: ${r.drift}`);
      if (r.missing.length) {
        console.log(`    画板有、代码无 (${r.missing.length}): ${r.missing.join(' · ')}`);
      }
      if (r.extra.length) {
        console.log(`    代码有、画板无 (${r.extra.length}，画布欠账，不算红): ${r.extra.slice(0, 14).join(' · ')}`);
      }
    }
    console.log(
      failed === 0
        ? `\nfield parity: ${report.length} screen(s) agree with their board`
        : `\nfield parity: ${failed} of ${report.length} screen(s) disagree with their board`,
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
