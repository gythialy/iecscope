#!/usr/bin/env node
// rules-audit: validate the machine-readable rule list (docs/rules.json)
// against rule 57 v4 — two tiers, two checks.
//
//   tier A (automatic gate): runner ubuntu, fail-sample required and must
//     actually exit non-zero — a check that passes on the bad state proves
//     nothing.
//   tier B (review gate): runner macos, fail-sample must be explicitly null
//     (a missing key is not the same claim), unblock carries the three
//     elements needed to turn it into tier A, and every B rule hangs on a slice.
//
// Usage:
//   node tools/rules-audit/rules-audit.mjs                    # audit docs/rules.json
//   node tools/rules-audit/rules-audit.mjs --rules <file>     # audit another set
//   node tools/rules-audit/rules-audit.mjs --json             # machine-readable
//
// It reads files and runs the fail-sample commands; no browser, no server.

import { readFileSync, existsSync } from 'node:fs';
import { spawnSync } from 'node:child_process';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
export const repo = join(here, '..', '..');

const TIERS = new Set(['A', 'B']);
const RUNNERS = new Set(['ubuntu', 'macos']);
const UNBLOCK_KEYS = ['channel', 'owner', 'to-a'];

// runFailSample runs a tier-A fail-sample from the repo root. A command that
// cannot start counts as failing-to-fail, never as passing the audit.
function runFailSample(command) {
  const res = spawnSync(command, { cwd: repo, shell: true, encoding: 'utf8', timeout: 120_000 });
  if (res.error) return { exit: null, error: String(res.error.message || res.error) };
  return { exit: res.status, error: null };
}

// validateRules returns one result per rule: status is 'ok', 'fail' or
// 'not-run' (a macos-only rule on a non-macos host is explicitly skipped, not
// counted as passed).
export function validateRules(rules) {
  const results = [];
  const isMacos = process.platform === 'darwin';

  for (const [index, r] of rules.entries()) {
    const id = r && r.id !== undefined ? r.id : `#${index}`;
    const reasons = [];
    const push = (code, detail) => reasons.push(detail ? `${code}: ${detail}` : code);

    if (!r || typeof r !== 'object') {
      results.push({ id, tier: null, status: 'fail', reasons: ['rule-not-object'] });
      continue;
    }
    const tier = r.tier;
    if (!TIERS.has(tier)) push('tier-invalid', `tier=${JSON.stringify(tier)}`);

    if (!('runner' in r) || r.runner === undefined || r.runner === '') {
      push('runner-missing');
    } else if (!RUNNERS.has(r.runner)) {
      push('runner-invalid', `runner=${JSON.stringify(r.runner)}`);
    }

    if (tier === 'A') {
      if (r.runner && r.runner !== 'ubuntu') push('tier-runner-mismatch', `A must be ubuntu, got ${r.runner}`);
      if (!('fail-sample' in r) || r['fail-sample'] === null || r['fail-sample'] === undefined || r['fail-sample'] === '') {
        push('fail-sample-absent', 'tier A needs a runnable fail-sample');
      } else if (typeof r['fail-sample'] !== 'string') {
        push('fail-sample-invalid', 'fail-sample must be a command string');
      } else {
        const { exit, error } = runFailSample(r['fail-sample']);
        if (error) push('fail-sample-error', error);
        else if (exit === 0) push('fail-sample-not-failing', `\`${r['fail-sample']}\` exited 0`);
      }
    }

    if (tier === 'B') {
      if (r.runner && r.runner !== 'macos') push('tier-runner-mismatch', `B must be macos, got ${r.runner}`);
      if (!('fail-sample' in r)) {
        push('fail-sample-absent', 'tier B must write fail-sample: null explicitly');
      } else if (r['fail-sample'] !== null) {
        push('fail-sample-not-null', `tier B fail-sample must be null, got ${JSON.stringify(r['fail-sample'])}`);
      }
      const u = r.unblock;
      const missing = UNBLOCK_KEYS.filter((k) => !u || typeof u[k] !== 'string' || !u[k].trim());
      if (missing.length) push('unblock-incomplete', `missing ${missing.join(', ')}`);
      if (typeof r.slice !== 'string' || !r.slice.trim()) push('slice-missing');
    }

    // On a non-macos host a valid tier-B rule is verified structurally; there is
    // nothing macos-only to execute here, and calling it passed would be false.
    const status = reasons.length ? 'fail' : tier === 'B' && !isMacos ? 'not-run' : 'ok';
    results.push({
      id,
      tier,
      runner: r.runner ?? null,
      status,
      reasons,
      note: status === 'not-run' ? 'not-run (macos-only)' : undefined,
    });
  }
  return results;
}

function main() {
  const argv = process.argv.slice(2);
  const asJson = argv.includes('--json');
  const idx = argv.indexOf('--rules');
  const path = idx >= 0 ? argv[idx + 1] : join(repo, 'docs', 'rules.json');

  if (!existsSync(path)) {
    console.error(`✗ rules-audit: ${path} missing`);
    process.exit(1);
  }
  const raw = JSON.parse(readFileSync(path, 'utf8'));
  const rules = Array.isArray(raw) ? raw : raw.rules || [];
  const results = validateRules(rules);
  const failed = results.filter((r) => r.status === 'fail');
  const skipped = results.filter((r) => r.status === 'not-run');

  if (asJson) {
    console.log(JSON.stringify({ path, results, failed: failed.length, notRun: skipped.length }, null, 2));
  } else {
    for (const r of results) {
      const mark = r.status === 'fail' ? '✗' : r.status === 'not-run' ? '·' : '✓';
      const tail = r.status === 'fail' ? ` — ${r.reasons.join('; ')}` : r.status === 'not-run' ? ' — not-run (macos-only)' : '';
      console.log(`${mark} rule ${r.id} (tier ${r.tier ?? '?'})${tail}`);
    }
    console.log(
      `\nrules-audit: ${results.length - failed.length - skipped.length} ok, ${failed.length} fail, ${skipped.length} not-run (macos-only)`,
    );
  }
  process.exit(failed.length ? 1 : 0);
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) main();
