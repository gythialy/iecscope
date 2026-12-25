#!/usr/bin/env node
// Fixture self-test: one entry per kind plus the field errors, each with an
// expected verdict, keyed by the join key stepId#id.
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';
import { evaluateContract, checkFields, pickScope, joinKey } from './eval.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const contract = JSON.parse(readFileSync(join(here, 'fixtures/contract.json'), 'utf8'));
const evidence = JSON.parse(readFileSync(join(here, 'fixtures/evidence.json'), 'utf8'));
const expected = JSON.parse(readFileSync(join(here, 'fixtures/expect.json'), 'utf8'));

const { results, summary, extra } = evaluateContract(contract, evidence);
const got = new Map(results.map((r) => [r.key, r.verdict]));
const reason = (k) => results.find((r) => r.key === k)?.reason;

let bad = 0;
for (const [key, want] of Object.entries(expected)) {
  const have = got.get(key);
  if (have !== want) {
    console.error(`  ✗ ${key}: want ${want}, got ${have} (${reason(key)})`);
    bad++;
  }
}
if (got.size !== Object.keys(expected).length) {
  console.error(`  ✗ entry count: contract has ${got.size}, expect.json has ${Object.keys(expected).length}`);
  bad++;
}
if (extra.length !== 0) {
  console.error(`  ✗ no scope given, yet ${extra.length} entry(ies) fell out of scope`);
  bad++;
}

// Two steps sharing one observable id must be judged separately, and a bare-id
// measurement key must not be accepted as the join key.
if (expected['FX.21#Settings.Foot'] === got.get('FX.22#Settings.Foot'))
  console.error('  ✗ dual id: both steps got the same verdict, the join key collapsed them'), bad++;
if (!/bare id/.test(reason('FX.23#Fix.Err.BareKey') ?? ''))
  console.error(`  ✗ bare measurement key was not rejected (${reason('FX.23#Fix.Err.BareKey')})`), bad++;

// unverified may only carry no-source / measure-method-missing.
for (const r of results)
  if (r.verdict === 'unverified' && !/^(no-source|measure-method-missing)/.test(r.reason ?? ''))
    console.error(`  ✗ ${r.key}: unverified without a reason from the allowed set (${r.reason})`), bad++;

if (summary.fail === 0) {
  console.error('  ✗ fixture set produced no fail; the evaluator is not judging');
  bad++;
}
if (summary.diagnostic !== 1) {
  console.error(`  ✗ implTree must land in diagnostic (got ${summary.diagnostic})`);
  bad++;
}
if (summary.testDouble !== 1) {
  console.error(`  ✗ testDouble should be listed separately (got ${summary.testDouble})`);
  bad++;
}
if (summary.unverified !== 1) {
  console.error(`  ✗ a missing measurement must be unverified (got ${summary.unverified})`);
  bad++;
}

// A scope entry without the join key form is a fail, and the out-of-scope
// entries go to extra, never into the verdict list.
const scoped = evaluateContract(contract, evidence, { scope: ['FX.21#Settings.Foot'] });
const scopeFails = scoped.results.filter((r) => r.verdict === 'fail');
if (scopeFails.length !== 0) console.error(`  ✗ scoped run failed ${scopeFails.length} entry(ies): ${scopeFails.map((r) => r.key).join(', ')}`), bad++;
if (scoped.extra.length !== results.length - 1)
  console.error(`  ✗ scoped run put ${scoped.extra.length} entries in extra, expected ${results.length - 1}`), bad++;
if (!scoped.extra.every((e) => e.verdict === 'out-of-scope'))
  console.error('  ✗ extra must hold only out-of-scope entries'), bad++;

const bareScope = evaluateContract(contract, evidence, { scope: ['Fix.Metric.Contrast'] });
if (!bareScope.results.some((r) => r.verdict === 'fail' && /no join key form/.test(r.reason)))
  console.error('  ✗ a bare-id scope entry was not rejected'), bad++;

// Empty inputs fail closed with their own reason (A2).
const emptyEv = evaluateContract(contract, { captures: {}, measurements: {} });
if (!emptyEv.results.some((r) => r.verdict === 'fail' && /^empty-evidence/.test(r.reason ?? '')))
  console.error('  ✗ empty evidence did not fail with reason empty-evidence'), bad++;
const emptyScope = evaluateContract(contract, evidence, { scope: [] });
if (!emptyScope.results.some((r) => r.verdict === 'fail' && /^empty-scope/.test(r.reason ?? '')))
  console.error('  ✗ empty scope did not fail with reason empty-scope'), bad++;
const draftScope = evaluateContract(contract, evidence, { scope: ['FX.21#Settings.Foot'], scopeState: 'draft' });
if (!draftScope.results.some((r) => r.verdict === 'fail' && /^scope-unfrozen/.test(r.reason ?? '')))
  console.error('  ✗ unfrozen scope did not fail with reason scope-unfrozen'), bad++;
const frozenScope = evaluateContract(contract, evidence, { scope: ['FX.21#Settings.Foot'], scopeState: 'frozen' });
if (frozenScope.results.some((r) => /^scope-unfrozen/.test(r.reason ?? '')))
  console.error('  ✗ frozen scope was reported as unfrozen'), bad++;

// A frozen scope whose entries match no judged observable must fail closed:
// zero judged entries is not a pass, it is nothing judged.
const noEval = evaluateContract(contract, evidence, { scope: ['S9.9#No.Such.Observable'], scopeState: 'frozen' });
if (!noEval.results.some((r) => r.verdict === 'fail' && /^no-evaluable/.test(r.reason ?? '')))
  console.error(`  ✗ zero judged entries did not fail with reason no-evaluable (${noEval.results[0]?.reason})`), bad++;
if (noEval.summary.pass !== 0 || noEval.summary.fail !== 1)
  console.error(`  ✗ no-evaluable summary should be 0 pass / 1 fail (got ${noEval.summary.pass}/${noEval.summary.fail})`), bad++;

// A scope file whose denominator is still empty must fall back to the fixed
// key list (scopeSteps), not read as empty-scope.
const scopePick = pickScope({ state: 'frozen', denominator: { count: 0, entries: [] }, scopeSteps: ['S1.5#a', 'S2.1#b'] });
if (scopePick.length !== 2 || !scopePick.every((k) => k.includes('#')))
  console.error(`  ✗ pickScope did not fall back to scopeSteps (got ${JSON.stringify(scopePick)})`), bad++;
const scopeStepRun = evaluateContract(contract, evidence, { scope: scopePick, scopeState: 'frozen' });
if (!scopeStepRun.results.some((r) => /^no-evaluable/.test(r.reason ?? '')))
  console.error(`  ✗ scopeSteps fallback must reach no-evaluable, got ${scopeStepRun.results[0]?.reason}`), bad++;

// Field check must flag the entry without measuredAt.
const fieldProblems = checkFields(contract);
if (!fieldProblems.some((p) => p.includes('Fix.Err.NoMeasuredAt'))) {
  console.error('  ✗ checkFields did not flag Fix.Err.NoMeasuredAt');
  bad++;
}

// Positive case: the frozen slice-01 denominator (11 judged entries) with
// passing evidence must read green and exit 0, so the fail-closed branches
// above cannot be the only path this tool takes.
const repo = join(here, '../..');
const pick = (obj, path) => path.split('.').reduce((v, k) => (v != null && k in Object(v) ? v[k] : undefined), obj);
const passingMetric = (op, threshold) => {
  switch (op) {
    case '>=': case '<=': case '==': return threshold;
    case '>': case '!=': return threshold + 1;
    case '<': return threshold - 1;
    default: return NaN;
  }
};
const positiveContract = JSON.parse(readFileSync(join(repo, 'docs/design/contract.json'), 'utf8'));
const positiveScopeRaw = JSON.parse(readFileSync(join(repo, 'docs/slices/slice-01/scope.json'), 'utf8'));
const positiveScope = pickScope(positiveScopeRaw);
const byKey = new Map((positiveContract.observables ?? []).map((o) => [joinKey('catalog', o.id), o]));
const captures = {};
const measurements = {};
const artboardValues = {};
for (const key of positiveScope) {
  const o = byKey.get(key);
  if (!o) {
    console.error(`  ✗ positive: scope key ${key} is not a judged observable in contract.json`);
    bad++;
    continue;
  }
  const cap = /^cap-(\d+)x(\d+)-(\d+)x$/.exec(o.capture ?? '');
  if (cap)
    captures[o.capture] = {
      viewport: `${cap[1]}x${cap[2]}`,
      scale: Number(cap[3]),
      png: { width: Number(cap[1]) * Number(cap[3]), height: Number(cap[2]) * Number(cap[3]) },
    };
  if (o.kind === 'metric') {
    measurements[key] = { value: passingMetric(o.expect.op, o.expect.threshold), source: o.measuredAt };
  } else if (o.kind === 'compare') {
    if (o.authority === 'design' && o.compareTo.startsWith('contract://')) {
      measurements[key] = { value: pick(positiveContract, o.compareTo.slice('contract://'.length)), source: o.measuredAt };
    } else {
      const [board, anchor] = o.authority === 'implementation'
        ? [o.followup.artboard, o.followup.anchor]
        : o.compareTo.slice('artboard://'.length).split('#');
      artboardValues[board] = { ...(artboardValues[board] ?? {}), [anchor]: 100 };
      measurements[key] = { value: 100, source: o.measuredAt };
    }
  } else if (o.kind === 'derived') {
    const n = Math.max(1, Math.ceil(o.expect.threshold) || 1);
    measurements[key] = { values: Array.from({ length: n }, (_, i) => i + 1), source: o.measuredAt };
  }
}
const positiveEvidence = { captures, measurements, artboardValues };
const positiveReport = evaluateContract(positiveContract, positiveEvidence, {
  scope: positiveScope,
  scopeState: positiveScopeRaw.state,
});
if (positiveReport.summary.fail !== 0 || positiveReport.summary.unverified !== 0) {
  console.error(`  ✗ positive: ${positiveScope.length} passing entries produced fail ${positiveReport.summary.fail} / unverified ${positiveReport.summary.unverified}`);
  bad++;
} else if (positiveReport.summary.pass !== positiveScope.length) {
  console.error(`  ✗ positive: ${positiveReport.summary.pass} pass of ${positiveScope.length} scope entries`);
  bad++;
} else {
  const tmp = mkdtempSync(join(tmpdir(), 'contract-eval-positive-'));
  try {
    const evPath = join(tmp, 'evidence.json');
    writeFileSync(evPath, JSON.stringify(positiveEvidence));
    execFileSync(process.execPath, [
      join(here, 'run.mjs'),
      '--contract', join(repo, 'docs/design/contract.json'),
      '--evidence', evPath,
      '--scope', join(repo, 'docs/slices/slice-01/scope.json'),
    ], { stdio: 'pipe' });
  } catch (e) {
    console.error(`  ✗ positive: run.mjs did not exit 0 on all-pass evidence (status ${e.status})`);
    bad++;
  } finally {
    rmSync(tmp, { recursive: true, force: true });
  }
}

// Static positive fixture: the eleven frozen slice-01 entries carrying the values
// the A-direction tokens yield (docs/slices/slice-01/s3-recheck.md). All eleven
// must pass and run.mjs must exit 0, so a threshold the direction cannot meet
// turns this fixture red instead of surfacing at S6.
const aEvidence = JSON.parse(readFileSync(join(here, 'fixtures/slice01-positive.json'), 'utf8'));
const aReport = evaluateContract(positiveContract, aEvidence, {
  scope: positiveScope,
  scopeState: positiveScopeRaw.state,
});
if (aReport.summary.pass !== positiveScope.length || aReport.summary.fail !== 0 || aReport.summary.unverified !== 0) {
  console.error(`  ✗ a-token positive: pass ${aReport.summary.pass} / fail ${aReport.summary.fail} / unverified ${aReport.summary.unverified} of ${positiveScope.length}`);
  bad++;
} else {
  const aTmp = mkdtempSync(join(tmpdir(), 'contract-eval-a-token-'));
  try {
    const evPath = join(aTmp, 'evidence.json');
    writeFileSync(evPath, JSON.stringify(aEvidence));
    execFileSync(process.execPath, [
      join(here, 'run.mjs'),
      '--contract', join(repo, 'docs/design/contract.json'),
      '--evidence', evPath,
      '--scope', join(repo, 'docs/slices/slice-01/scope.json'),
    ], { stdio: 'pipe' });
  } catch (e) {
    console.error(`  ✗ a-token positive: run.mjs did not exit 0 on the A-token fixture (status ${e.status})`);
    bad++;
  } finally {
    rmSync(aTmp, { recursive: true, force: true });
  }
}

if (bad) {
  console.error(`contract-eval selftest: ${bad} problem(s)`);
  process.exit(1);
}
console.log(`contract-eval selftest: ${results.length} fixtures pass (${summary.pass} pass / ${summary.fail} fail / ${summary.unverified} unverified / ${summary.diagnostic} diagnostic / ${summary.testDouble} testDouble)`);
