#!/usr/bin/env node
// contract-eval: judge contract observables against measured evidence.
//   node tools/contract-eval/run.mjs --evidence <file> [--contract <file>] [--scope <file>]
//   node tools/contract-eval/run.mjs --check-fields <contract.json>
import { readFileSync } from 'node:fs';
import { evaluateContract, checkFields, pickScope } from './eval.mjs';

const args = process.argv.slice(2);
const flag = (name) => {
  const i = args.indexOf(name);
  return i >= 0 ? args[i + 1] : undefined;
};
const has = (name) => args.includes(name);

const readJson = (p) => JSON.parse(readFileSync(p, 'utf8'));

if (has('--check-fields')) {
  const contract = readJson(flag('--check-fields') ?? 'docs/design/contract.json');
  const problems = checkFields(contract);
  if (problems.length) {
    console.error(`contract-eval fields: ${problems.length} problem(s)`);
    for (const p of problems) console.error(`  ✗ ${p}`);
    process.exit(1);
  }
  console.log('contract-eval fields: all observables carry measuredAt');
  process.exit(0);
}

const contractPath = flag('--contract') ?? 'docs/design/contract.json';
const evidencePath = flag('--evidence') ?? 'build/realapp/evidence.json';
const scopePath = flag('--scope');

let contract, evidence, scope;
try {
  contract = readJson(contractPath);
  evidence = readJson(evidencePath);
} catch (e) {
  console.error(`contract-eval: cannot read input: ${e.message}`);
  process.exit(2);
}
let scopeState;
if (scopePath) {
  const raw = readJson(scopePath);
  scopeState = raw.state ?? null;
  scope = pickScope(raw);
}

const report = evaluateContract(contract, evidence, { scope, scopeState });
const text = JSON.stringify(report, null, 2);
if (flag('--out')) {
  const { writeFileSync } = await import('node:fs');
  writeFileSync(flag('--out'), text + '\n');
}
if (has('--json')) console.log(text);
else {
  for (const r of report.results)
    console.log(`${r.verdict.padEnd(11)} ${r.key}${r.verdict === 'pass' || r.verdict === 'fail' || r.verdict === 'unverified' ? ` — ${r.reason}` : ''}`);
}

const s = report.summary;
console.error(
  `contract-eval: pass ${s.pass} / fail ${s.fail} / unverified ${s.unverified} / diagnostic ${s.diagnostic} / testDouble ${s.testDouble} ` +
  `(only realappPixel pass counts; unverified stays in the denominator) / out-of-scope ${s.outOfScope}`,
);
process.exit(s.fail > 0 || s.unverified > 0 ? 1 : 0);
