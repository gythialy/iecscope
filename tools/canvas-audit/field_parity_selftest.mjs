#!/usr/bin/env node
// Fixture self-test for field-parity: each case builds its own canvas, dump,
// contract and scope in a temp dir and runs the gate end to end. The real repo is
// never read — a case that read today's files would pin today's readings instead
// of the rule, and would pass while the rule is unimplemented.
//
// The rules that separate "scanned and judged" from "never looked": a panel must
// be named by the scope or by the literal off-scope list (panel-unclassified), a
// scope board must have a panel (scope-uncovered), a scope gap fails while an
// off-scope gap is deferred, a missing board file or an empty board fails on
// either side, and an off-scope panel with only extra is not a debt row.
import { readFileSync, writeFileSync, mkdirSync, mkdtempSync, rmSync, existsSync } from 'node:fs';
import { spawnSync } from 'node:child_process';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const tool = join(here, 'field_parity.mjs');
const fixtureFile = join(here, 'fixtures', 'field_parity.json');

const fixtures = JSON.parse(readFileSync(fixtureFile, 'utf8')).fixtures;

let bad = 0;
let pass = 0;

for (const fx of fixtures) {
  const dir = mkdtempSync(join(tmpdir(), 'field-parity-fx-'));
  try {
    const canvasDir = join(dir, 'canvas');
    mkdirSync(canvasDir);
    for (const b of fx.boards) {
      if (b.omitFile) continue;
      const labels = b.fields.map((f) => `<dt>${f}</dt>`).join('');
      writeFileSync(join(canvasDir, b.file), `<html><body><dl>${labels}</dl></body></html>`);
    }
    const structurePath = join(dir, 'structure.json');
    writeFileSync(
      structurePath,
      JSON.stringify({
        screens: fx.panels.map((p) => ({
          panel: p.panel,
          regions: { workspace: p.workspace },
        })),
      }),
    );
    const contractPath = join(dir, 'contract.json');
    writeFileSync(
      contractPath,
      JSON.stringify({
        artboards: fx.boards.map((b) => ({
          file: b.file,
          role: b.role,
          fields: (b.contractFields || b.fields).map((label) => ({ label, source: 'board' })),
        })),
      }),
    );
    const scopePath = join(dir, 'scope.json');
    writeFileSync(
      scopePath,
      JSON.stringify({ state: 'frozen', slice: 'fx', boards: { fixture: fx.scope } }),
    );
    const deferredPath = join(dir, 'field-parity-deferred.json');
    const deferredSpec = fx.deferred || {};
    if (!deferredSpec.omit) {
      writeFileSync(
        deferredPath,
        JSON.stringify({
          state: deferredSpec.state || 'frozen',
          slice: 'fx',
          boards: deferredSpec.boards || ['overviewa', 'telegramsa', 'filesa'],
        }),
      );
    }
    const debtPath = join(dir, 'parity-debt.json');

    const run = spawnSync(
      process.execPath,
      [
        tool,
        '--structure', structurePath,
        '--contract', contractPath,
        '--canvas', canvasDir,
        '--scope', scopePath,
        '--deferred', deferredPath,
        '--debt', debtPath,
        '--json',
      ],
      { encoding: 'utf8' },
    );

    const problems = [];
    const want = fx.expect;
    if (run.status !== want.exit) {
      problems.push(`exit want ${want.exit}, got ${run.status}${run.stderr ? ` (${run.stderr.trim()})` : ''}`);
    }
    // A fail-closed list (scope or off-scope list missing/unfrozen) refuses
    // before any comparison: there is no report and no debt file to check.
    if (want.stderrContains && !run.stderr.includes(want.stderrContains)) {
      problems.push(`stderr want ${JSON.stringify(want.stderrContains)}, got ${JSON.stringify(run.stderr.trim().slice(0, 160))}`);
      console.error(`  ✗ ${fx.name} — ${problems.join('; ')}`);
      bad++;
      continue;
    }
    if (want.stderrContains) {
      pass++;
      continue;
    }
    let report = [];
    try {
      report = JSON.parse(run.stdout);
    } catch {
      problems.push(`report is not JSON: ${run.stdout.slice(0, 120)}`);
    }

    const gotErrors = report
      .filter((r) => r.error)
      .map((r) => ({ panel: r.panel, error: r.error }))
      .sort((a, b) => (a.panel < b.panel ? -1 : 1));
    const wantErrors = [...want.errors].sort((a, b) => (a.panel < b.panel ? -1 : 1));
    if (JSON.stringify(gotErrors) !== JSON.stringify(wantErrors)) {
      problems.push(`errors want ${JSON.stringify(wantErrors)}, got ${JSON.stringify(gotErrors)}`);
    }

    if (!existsSync(debtPath)) problems.push('parity-debt.json was not written');
    else {
      const got = JSON.parse(readFileSync(debtPath, 'utf8')).deferred.map((d) => ({
        panel: d.panel,
        kind: d.kind,
        ...(d.field ? { field: d.field } : {}),
      }));
      const wantDeferred = want.deferred.map((d) => ({
        panel: d.panel,
        kind: d.kind,
        ...(d.field ? { field: d.field } : {}),
      }));
      if (JSON.stringify(got) !== JSON.stringify(wantDeferred)) {
        problems.push(`deferred want ${JSON.stringify(wantDeferred)}, got ${JSON.stringify(got)}`);
      }
    }

    const clean = report
      .filter((r) => !r.error && !(r.missing && r.missing.length) && !r.drift)
      .map((r) => r.panel)
      .sort();
    const dirty = report
      .filter((r) => !r.error && ((r.missing && r.missing.length) || r.drift))
      .map((r) => r.panel)
      .sort();
    if (want.agree && JSON.stringify(clean) !== JSON.stringify([...want.agree].sort())) {
      problems.push(`clean rows want ${JSON.stringify(want.agree)}, got ${JSON.stringify(clean)}`);
    }
    if (want.dirty && JSON.stringify(dirty) !== JSON.stringify([...want.dirty].sort())) {
      problems.push(`dirty rows want ${JSON.stringify(want.dirty)}, got ${JSON.stringify(dirty)}`);
    }

    if (problems.length) {
      console.error(`  ✗ ${fx.name} — ${problems.join('; ')}`);
      bad++;
    } else {
      pass++;
    }
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

console.log(`field-parity selftest: ${pass}/${fixtures.length} fixtures ok, ${bad} problem(s)`);
process.exit(bad ? 1 : 0);
