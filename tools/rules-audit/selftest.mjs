#!/usr/bin/env node
// Fixture self-test for rules-audit: 8 cases — six bad rules (one per failure
// mode) and two compliant rules (tier A, tier B). A run that only carries the
// bad cases would pass by failing everything, so both sides must be present.
import { readFileSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { validateRules } from './rules-audit.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const dir = join(here, 'fixtures');
const files = readdirSync(dir).filter((f) => f.endsWith('.json')).sort();

let bad = 0;
let pass = 0;
for (const file of files) {
  const fx = JSON.parse(readFileSync(join(dir, file), 'utf8'));
  const { expect } = fx;
  const results = validateRules(fx.rules);
  const failed = results.filter((r) => r.status === 'fail');
  const exit = failed.length ? 1 : 0;
  const hit = results.find((r) => r.id === expect.ruleId);
  const problems = [];

  if (exit !== expect.exit) problems.push(`exit want ${expect.exit}, got ${exit}`);
  if (!hit) problems.push(`rule ${expect.ruleId} not in results`);
  else {
    if (expect.exit === 0 && hit.status === 'fail') problems.push(`expected ok, got fail: ${hit.reasons.join('; ')}`);
    if (expect.exit !== 0 && hit.status !== 'fail') problems.push(`expected fail, got ${hit.status}`);
    if (expect.reason && !hit.reasons.some((r) => r.startsWith(expect.reason)))
      problems.push(`reason want ${expect.reason}, got ${hit.reasons.join('; ') || '(none)'}`);
    if (!expect.reason && expect.exit !== 0 && hit.reasons.length === 0) problems.push('no reason recorded for a fail');
  }

  if (problems.length) {
    console.error(`  ✗ ${file}: ${fx.name} — ${problems.join('; ')}`);
    bad++;
  } else {
    pass++;
  }
}

if (files.length !== 8) {
  console.error(`  ✗ fixture count: want 8, got ${files.length}`);
  bad++;
}
console.log(`rules-audit selftest: ${pass}/${files.length} fixtures ok, ${bad} problem(s)`);
process.exit(bad ? 1 : 0);
