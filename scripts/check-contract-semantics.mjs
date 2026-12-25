// Semantic checks the structural verifier cannot make: an expect must be a
// literal the UI renders, not a template or a predicate in disguise.
import { readFileSync } from 'node:fs';

const path = process.argv[2] ?? 'docs/design/contract.json';
const c = JSON.parse(readFileSync(path, 'utf8'));
const problems = [];

for (const f of c.flows ?? []) {
  for (const s of f.steps ?? []) {
    const o = s.observable ?? {};
    const ex = o.expect;
    if (typeof ex === 'string' && /\{[a-zA-Z_][a-zA-Z0-9_.]*\}/.test(ex))
      problems.push(`${s.id}: bare placeholder in expect ${JSON.stringify(ex)}`);
    if (typeof ex === 'string' && /==/.test(ex))
      problems.push(`${s.id}: predicate-shaped expect ${JSON.stringify(ex)} (UI never renders a predicate)`);
    // A prose expect is only judgeable when it says how to compare it.
    const PROSE = /≤|≥|\bmatches?\b|\bends with\b|\bonly\b|最多|至少|不超过|以内/;
    const KINDS = new Set(['equals', 'range', 'suffix', 'regex', 'lte', 'gte', 'count']);
    if (typeof ex === 'string' && PROSE.test(ex)) {
      const cmp = o.comparator;
      if (!cmp || !KINDS.has(cmp.kind))
        problems.push(`${s.id}: prose expect ${JSON.stringify(ex)} without a comparator (one of ${[...KINDS].join('/')})`);
    }
    if (o.comparator && !KINDS.has(o.comparator.kind))
      problems.push(`${s.id}: unknown comparator ${JSON.stringify(o.comparator.kind)}`);
    if (o.kind === 'widget' && o.prop === 'text' && typeof ex !== 'string')
      problems.push(`${s.id}: prop=text but expect is ${typeof ex} (type mismatch)`);
    if (/\b(Within|Budget)\b/.test(s.test ?? '') && !/\d+\s*(ms|s)\b/.test(JSON.stringify(o)))
      problems.push(`${s.id}: test name ${s.test} promises a time bound the observable does not carry`);
    // The failure branch is the half an implementation drops first: the spec
    // step table writes it, so the contract must carry it and the board render it.
    if (typeof s.failure !== 'string' || s.failure.trim() === '')
      problems.push(`${s.id}: no failure branch (spec step table has one)`);
  }
}


// Every screen board is reached by a step, a prototypeBoard, or stateMatrix —
// or says why not (why field). Flow boards link back via flowBoard.
{
  const refs = new Set();
  for (const f of c.flows ?? []) {
    for (const s of f.steps ?? []) if (s.board) refs.add(s.board);
    if (f.prototypeBoard) refs.add(f.prototypeBoard);
    if (f.flowBoard) refs.add(f.flowBoard);
  }
  for (const r of c.stateMatrix ?? []) if (r.board) refs.add(r.board);
  const byId = new Map((c.artboards ?? []).map((b) => [b.id, b]));
  for (const b of c.artboards ?? []) {
    if (b.role === 'screen' && !refs.has(b.id) && !(typeof b.why === 'string' && b.why.trim()))
      problems.push(`screen board ${b.id} is unreferenced and carries no why`);
  }
  for (const f of c.flows ?? []) {
    if (!f.flowBoard) problems.push(`${f.id}: no flowBoard link to its flow board`);
    else if (!byId.has(f.flowBoard)) problems.push(`${f.id}: flowBoard ${f.flowBoard} is not an artboard`);
  }
}

if (problems.length) {
  console.error(`contract semantics: ${problems.length} problem(s)`);
  for (const p of problems) console.error(`  ✗ ${p}`);
  process.exit(1);
}
console.log('contract semantics: all checks passed');
