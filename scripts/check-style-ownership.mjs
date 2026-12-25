// Ownership rule: base component styles live in ui.css, board-specific
// annotation/layout in board.css. board.css loads before ui.css, so a simple
// class rule it repeats is dead weight at best and a silent override at worst.
// .dark/.light are the deliberate exception (forced dark board, theme pin).
import { readFileSync } from 'node:fs';

const dir = process.argv[2] ?? 'artifacts/iecscope-mvp-桌面界面/project';
const read = (f) => readFileSync(`${dir}/${f}`, 'utf8');
const strip = (s) => s.replace(/\/\*[\s\S]*?\*\//g, '');

const ui = strip(read('ui.css'));
const board = strip(read('board.css'));
const uiClasses = new Set([...ui.matchAll(/\.([A-Za-z][\w-]*)/g)].map((m) => m[1]));

const EXEMPT = new Set(['dark', 'light']);
const problems = [];
for (const m of board.matchAll(/(^|\n)\s*(\.([A-Za-z][\w-]*))\s*\{/g)) {
  const name = m[3];
  if (EXEMPT.has(name)) continue;
  if (uiClasses.has(name)) problems.push(`${m[2]}: board.css repeats a ui.css class`);
}

if (problems.length) {
  console.error(`style ownership: ${problems.length} problem(s)`);
  for (const p of problems) console.error(`  ✗ ${p}`);
  process.exit(1);
}
console.log('style ownership: board.css owns no class ui.css already defines');
