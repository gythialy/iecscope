// The single place that turns a contract observable and a measurement into a
// verdict. 07 calls this; it does not compare on its own.
import { existsSync } from 'node:fs';

export const JUDGED_KINDS = new Set(['metric', 'compare', 'derived']);
// Only the packaged app's pixels are release evidence (2.1: an in-process
// frame export can pass while the real click does nothing).
export const MEASURED_AT = new Set(['realappPixel', 'implTree', 'testDouble']);
export const DIAGNOSTIC_ONLY = new Set(['implTree']);
const OPS = new Set(['>=', '>', '<=', '<', '==', '!=']);
const AGGS = new Set(['distinct', 'count', 'sum', 'min', 'max']);
const AUTHORITIES = new Set(['design', 'implementation']);
const COLOR_PROPS = /(color|colour|contrast|outline|stroke|hairline)/i;
const COLOR_METRICS = new Set(['deltaE76', 'deltaE2000', 'contrastRatio']);

// Join key is `stepId#id` (catalog entries: `catalog#id`): the 168 step
// observables carry only 131 distinct ids, so a bare id cannot be joined.
export const joinKey = (step, id) => `${step ?? 'catalog'}#${id}`;
export const keyId = (key) => {
  const i = key.indexOf('#');
  return i < 0 ? key : key.slice(i + 1);
};

const out = (key, kind, measuredAt, designValue, implValue, verdict, reason) => ({
  key,
  id: keyId(key),
  kind: kind ?? null,
  measuredAt: measuredAt ?? null,
  designValue: designValue ?? null,
  implValue: implValue ?? null,
  verdict,
  reason,
});

const holds = (impl, op, threshold) => {
  switch (op) {
    case '>=': return impl >= threshold;
    case '>': return impl > threshold;
    case '<=': return impl <= threshold;
    case '<': return impl < threshold;
    case '==': return impl === threshold;
    case '!=': return impl !== threshold;
    default: return false;
  }
};

const getPath = (root, path) =>
  path.split('.').reduce((v, k) => (v != null && k in Object(v) ? v[k] : undefined), root);

const resolveCompareTo = (compareTo, contract, evidence) => {
  if (typeof compareTo !== 'string') return { error: `compareTo is not a string` };
  if (compareTo.startsWith('contract://')) {
    const v = getPath(contract, compareTo.slice('contract://'.length));
    if (typeof v !== 'number') return { error: `compareTo ${compareTo} does not resolve to a number` };
    return { value: v };
  }
  if (compareTo.startsWith('artboard://')) {
    const [board, anchor] = compareTo.slice('artboard://'.length).split('#');
    const v = evidence.artboardValues?.[board]?.[anchor];
    if (typeof v !== 'number') return { error: `compareTo ${compareTo} has no measured artboard value` };
    return { value: v };
  }
  return { error: `compareTo ${compareTo} has no contract:// or artboard:// scheme` };
};

const checkCapture = (capId, measuredAt, evidence) => {
  if (!capId) {
    if (measuredAt === 'realappPixel') return 'shape: realappPixel entry carries no capture';
    return null;
  }
  const cap = evidence.captures?.[capId];
  if (!cap) return `capture ${capId} is not in evidence`;
  const m = /^(\d+)x(\d+)$/.exec(cap.viewport ?? '');
  if (!m) return `capture ${capId}: viewport ${JSON.stringify(cap.viewport)} is not WxH`;
  if (typeof cap.scale !== 'number') return `capture ${capId}: scale missing`;
  const expectW = Number(m[1]) * cap.scale;
  const expectH = Number(m[2]) * cap.scale;
  if (cap.png?.width !== expectW || cap.png?.height !== expectH)
    return `capture ${capId}: png ${cap.png?.width}x${cap.png?.height} != viewport ${cap.viewport} @${cap.scale}x (${expectW}x${expectH})`;
  return null;
};

const shapeProblem = (o) => {
  const ex = o.expect;
  if (o.kind === 'metric') {
    if (!ex || typeof ex !== 'object') return 'metric: expect missing';
    if (!OPS.has(ex.op)) return `metric: expect.op ${JSON.stringify(ex.op)} not in ${[...OPS].join('/')}`;
    if (typeof ex.threshold !== 'number') return `metric: expect.threshold is ${typeof ex.threshold}, not a number`;
    if (typeof ex.unit !== 'string' || ex.unit === '') return 'metric: expect.unit missing';
    if (COLOR_PROPS.test(o.prop ?? '') || /deltaE|contrast/i.test(ex.unit)) {
      if (!COLOR_METRICS.has(o.metric)) return `metric: colour/contrast needs metric in ${[...COLOR_METRICS].join('/')}`;
    }
    return null;
  }
  if (o.kind === 'compare') {
    if (typeof o.compareTo !== 'string' || !/^(contract|artboard):\/\//.test(o.compareTo))
      return `compare: compareTo ${JSON.stringify(o.compareTo)} missing or without scheme`;
    if (!AUTHORITIES.has(o.authority)) return `compare: authority ${JSON.stringify(o.authority)} not in ${[...AUTHORITIES].join('/')}`;
    if (!ex || typeof ex !== 'object') return 'compare: expect missing';
    if (typeof ex.tolerance !== 'number' || ex.tolerance < 0) return `compare: expect.tolerance ${JSON.stringify(ex.tolerance)} is not a number >= 0`;
    if (typeof ex.unit !== 'string' || ex.unit === '') return 'compare: expect.unit missing';
    if (o.authority === 'implementation') {
      const f = o.followup;
      if (!f || typeof f.artboard !== 'string' || typeof f.anchor !== 'string')
        return 'compare: authority=implementation without followup {artboard, anchor}';
      if (typeof f.ownerQuote !== 'string' || f.ownerQuote.trim() === '')
        return 'compare: followup.ownerQuote empty (artboard change needs the owner\'s words)';
    }
    return null;
  }
  if (o.kind === 'derived') {
    if (!Array.isArray(o.selectors) || o.selectors.length < 2)
      return `derived: selectors has ${Array.isArray(o.selectors) ? o.selectors.length : 'no'} entries (need >= 2)`;
    if (!AGGS.has(o.agg)) return `derived: agg ${JSON.stringify(o.agg)} not in ${[...AGGS].join('/')}`;
    if (!ex || typeof ex !== 'object') return 'derived: expect missing';
    if (!OPS.has(ex.op)) return `derived: expect.op ${JSON.stringify(ex.op)} not in ${[...OPS].join('/')}`;
    if (typeof ex.threshold !== 'number') return `derived: expect.threshold is ${typeof ex.threshold}, not a number`;
    return null;
  }
  return null;
};

const aggregate = (agg, values) => {
  switch (agg) {
    case 'distinct': return new Set(values.map((v) => Math.round(v * 100) / 100)).size;
    case 'count': return values.length;
    case 'sum': return values.reduce((a, b) => a + b, 0);
    case 'min': return Math.min(...values);
    case 'max': return Math.max(...values);
    default: return NaN;
  }
};

function judgeEntry(key, o, ctx) {
  const { contract, evidence } = ctx;
  const kind = o.kind;
  const measuredAt = o.measuredAt;
  const id = keyId(key);

  if (measuredAt == null) return out(key, kind, measuredAt, null, null, 'fail', 'shape: measuredAt missing');
  if (!MEASURED_AT.has(measuredAt))
    return out(key, kind, measuredAt, null, null, 'fail', `shape: measuredAt ${measuredAt} not in ${[...MEASURED_AT].join('/')}`);
  if (measuredAt === 'testDouble')
    return out(key, kind, measuredAt, null, null, 'testDouble', 'testDouble evidence is not release evidence');
  const bad = shapeProblem(o);
  if (bad) return out(key, kind, measuredAt, null, null, 'fail', `shape: ${bad}`);

  const capProblem = checkCapture(o.capture, measuredAt, evidence);
  if (capProblem) return out(key, kind, measuredAt, null, null, 'fail', capProblem);

  const m = evidence.measurements?.[key];
  if (!m) {
    if (evidence.measurements?.[id])
      return out(key, kind, measuredAt, null, null, 'fail',
        `evidence: measurement keyed by bare id ${id}, join key is ${key}`);
    return out(key, kind, measuredAt, null, null, 'unverified', 'no-source');
  }
  if (m.hits === 0) return out(key, kind, measuredAt, null, null, 'fail', `locator hit 0 nodes for ${key}`);
  if (m.source && m.source !== measuredAt)
    return out(key, kind, measuredAt, null, null, 'fail', `evidence source ${m.source} != measuredAt ${measuredAt}`);
  if (evidence.methods && o.prop && !(o.prop in evidence.methods))
    return out(key, kind, measuredAt, null, null, 'unverified', `measure-method-missing: no method for ${o.prop}`);

  if (kind === 'metric') {
    const { op, threshold, unit } = o.expect;
    if (typeof m.value !== 'number')
      return out(key, kind, measuredAt, threshold, m.value ?? null, 'fail', 'metric: measured value is not a number');
    const ok = holds(m.value, op, threshold);
    return out(key, kind, measuredAt, threshold, m.value, ok ? 'pass' : 'fail',
      `${o.metric ? o.metric + ': ' : ''}impl ${m.value} ${unit} ${op} ${threshold} ${unit} ${ok ? 'holds' : 'does not hold'}`);
  }

  if (kind === 'compare') {
    if (typeof m.value !== 'number')
      return out(key, kind, measuredAt, null, m.value ?? null, 'fail', 'compare: measured value is not a number');
    if (o.authority === 'design') {
      const r = resolveCompareTo(o.compareTo, contract, evidence);
      if (r.error) return out(key, kind, measuredAt, null, m.value, 'fail', r.error);
      const diff = Math.abs(m.value - r.value);
      const ok = diff <= o.expect.tolerance;
      return out(key, kind, measuredAt, r.value, m.value, ok ? 'pass' : 'fail',
        `|impl ${m.value} - design ${r.value}| = ${diff} ${ok ? '<=' : '>'} tolerance ${o.expect.tolerance}${o.expect.unit}`);
    }
    // authority=implementation: the artboard must be brought to the impl value.
    const f = o.followup;
    const art = evidence.artboardValues?.[f.artboard]?.[f.anchor];
    if (typeof art !== 'number')
      return out(key, kind, measuredAt, null, m.value, 'fail', `followup: artboard ${f.artboard}#${f.anchor} has no measured value`);
    const ok = Math.abs(art - m.value) <= 0.5;
    return out(key, kind, measuredAt, art, m.value, ok ? 'pass' : 'fail',
      ok
        ? `authority=implementation: artboard ${f.artboard}#${f.anchor} follows impl ${m.value}`
        : `authority=implementation: artboard ${f.artboard}#${f.anchor} still ${art}, impl ${m.value}`);
  }

  if (kind === 'derived') {
    const values = Array.isArray(m.values) ? m.values : Array.isArray(m.value) ? m.value : null;
    if (!values || values.length === 0)
      return out(key, kind, measuredAt, o.expect.threshold, null, 'fail', 'derived: evidence has no values array');
    const got = aggregate(o.agg, values);
    const ok = holds(got, o.expect.op, o.expect.threshold);
    return out(key, kind, measuredAt, o.expect.threshold, got, ok ? 'pass' : 'fail',
      `${o.agg}(${values.length} values) = ${got} ${o.expect.op} ${o.expect.threshold} ${ok ? 'holds' : 'does not hold'}`);
  }

  return out(key, kind, measuredAt, null, null, 'fail', `unknown kind ${kind}`);
}

export function evaluateEntry(key, o, ctx) {
  const r = judgeEntry(key, o, ctx);
  if (DIAGNOSTIC_ONLY.has(r.measuredAt) && (r.verdict === 'pass' || r.verdict === 'fail'))
    return { ...r, verdict: 'diagnostic', reason: `${r.measuredAt} is diagnostic-only, not release evidence: ${r.reason}` };
  return r;
}

export function collectObservables(contract) {
  const entries = [];
  for (const [i, o] of (contract.observables ?? []).entries()) {
    const id = o.id ?? `observables[${i}]`;
    entries.push({ key: joinKey('catalog', id), id, o, from: 'top' });
  }
  for (const f of contract.flows ?? [])
    for (const step of f.steps ?? [])
      if (step.observable) {
        const id = step.observable.id ?? step.id;
        entries.push({ key: joinKey(step.id, id), id, o: step.observable, from: 'step', step: step.id });
      }
  return entries;
}

// The key set of a frozen scope: denominator.entries once it is frozen, else
// the fixed footer key list (scopeSteps) slice-01 carries before S3.
export function pickScope(raw) {
  if (Array.isArray(raw)) return raw;
  return [raw?.denominator?.entries, raw?.scopeSteps, raw?.entries, raw?.ids]
    .find((a) => Array.isArray(a) && a.length > 0) ?? [];
}

// An empty input must never read as green: no evidence, or a scope with no
// entries, fails closed with its own reason instead of judging nothing.
export function evaluateEmpty(evidence, scope, scopeState = null) {
  if (scopeState && scopeState !== 'frozen')
    return `scope-unfrozen: scope state is ${JSON.stringify(scopeState)}, not "frozen"`;
  if (!evidence || !evidence.measurements || Object.keys(evidence.measurements).length === 0)
    return 'empty-evidence: evidence carries no measurements';
  if (Array.isArray(scope) && scope.length === 0) return 'empty-scope: scope carries no entries';
  return null;
}

export function evaluateContract(contract, evidence, { scope, scopeState = null } = {}) {
  const results = [];
  const extra = [];
  const scopeEntries = scope ? [...scope] : null;
  const empty = evaluateEmpty(evidence, scopeEntries, scopeState);
  if (empty) {
    const reason = empty;
    return {
      summary: { pass: 0, fail: 1, unverified: 0, diagnostic: 0, testDouble: 0, outOfScope: 0 },
      results: [{ key: '-', id: null, kind: null, measuredAt: null, designValue: null, implValue: null, verdict: 'fail', reason }],
      extra: [],
    };
  }
  const ctx = { contract, evidence };
  for (const entry of scopeEntries ?? [])
    if (typeof entry !== 'string' || !entry.includes('#'))
      results.push({
        key: entry, id: entry, kind: null, measuredAt: null, designValue: null, implValue: null,
        verdict: 'fail', reason: `scope entry ${JSON.stringify(entry)} has no join key form stepId#id`,
      });
  const scopeSet = scopeEntries ? new Set(scopeEntries) : null;

  for (const { key, o, from, step } of collectObservables(contract)) {
    if (!JUDGED_KINDS.has(o.kind)) continue;
    if (scopeSet && !scopeSet.has(key)) {
      extra.push({ key, id: o.id ?? null, prop: o.prop ?? null, verdict: 'out-of-scope' });
      continue;
    }
    const r = evaluateEntry(key, o, ctx);
    results.push({ ...r, prop: o.prop ?? null, from, step: step ?? null });
  }

  if (results.length === 0) {
    const reason = scopeSet
      ? `no-evaluable: scope carries ${scopeEntries.length} entries, none matched a metric/compare/derived observable`
      : 'no-evaluable: contract carries no metric/compare/derived observable';
    return {
      summary: { pass: 0, fail: 1, unverified: 0, diagnostic: 0, testDouble: 0, outOfScope: extra.length },
      results: [{ key: '-', id: null, kind: null, measuredAt: null, designValue: null, implValue: null, verdict: 'fail', reason }],
      extra,
    };
  }

  const summary = { pass: 0, fail: 0, unverified: 0, diagnostic: 0, testDouble: 0, outOfScope: extra.length };
  for (const r of results) {
    if (r.verdict === 'pass') summary.pass++;
    else if (r.verdict === 'fail') summary.fail++;
    else if (r.verdict === 'unverified') summary.unverified++;
    else if (r.verdict === 'diagnostic') summary.diagnostic++;
    else if (r.verdict === 'testDouble') summary.testDouble++;
  }
  return { summary, results, extra };
}

// Contract-side field check: every observable must say where it is measured.
export function checkFields(contract) {
  const problems = [];
  for (const { key, o, from } of collectObservables(contract)) {
    if (!o.measuredAt) problems.push(`${key}: measuredAt missing [${from}]`);
    else if (!MEASURED_AT.has(o.measuredAt))
      problems.push(`${key}: measuredAt ${o.measuredAt} not in ${[...MEASURED_AT].join('/')}`);
    if (JUDGED_KINDS.has(o.kind)) {
      const bad = shapeProblem(o);
      if (bad) problems.push(`${key}: ${bad}`);
    }
  }
  return problems;
}
