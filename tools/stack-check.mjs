#!/usr/bin/env node
// stack-check — does this project's declared stack still match what it compiles?
//
// The stack belongs to the project: contract.json names the skills this app uses,
// docs/design/stack-<id>.md records which version of the framework that means, and
// go.mod decides what is actually built. Those three drift independently — a
// project on mygo v0.11 reading a 1.0 skill writes API go.mod does not have, and
// nothing else in the pipeline notices.
//
// What this checks:
//   1. every stackSkills entry exists as a skill, and its metadata `mygo:` line
//      names the same version line as go.mod (1.0 vs 0.x is the split that bites);
//   2. the profile named by contract.stackProfile exists and its 版本 table agrees
//      with go.mod;
//   3. stackSkills and the profile's 适用性 table name the same skills.
//
// It does not read the framework's source or judge the code. A version match here
// means "the skill is talking about this API", not "the code is right".

import { existsSync, readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { homedir } from "node:os";

const here = dirname(fileURLToPath(import.meta.url));
const repo = resolve(here, "..");
const contractPath = join(repo, "docs", "design", "contract.json");

const fail = [];
const ok = [];
const warn = [];

const read = (p) => readFileSync(p, "utf8");

// --- 1. what does this project compile -------------------------------------

function goModVersion(mod) {
  // go.mod is the file the compiler reads; `go list -m` needs a working toolchain
  // and a warm module cache. This check must run anywhere `make check` does.
  const gomod = join(repo, "go.mod");
  if (!existsSync(gomod)) return null;
  const lines = read(gomod).split("\n");
  for (const raw of lines) {
    // Two shapes: inside a require block ("\tgithub.com/egoist/mygo v1.0.0-beta.4")
    // and inline ("require github.com/egoist/mygo v1.0.0-beta.4"). Reading only the
    // first made a single-line go.mod look like it pinned nothing.
    const l = raw.trim().replace(/^require\s+/, "").replace(/\s*\/\/.*$/, "");
    if (!l.startsWith(mod + " ")) continue;
    const rest = l.slice(mod.length).trim();
    if (rest.startsWith("v")) return rest;
  }
  return null;
}

// --- 2. version lines -------------------------------------------------------

// "1.0.0-beta.4" → "1.0". The line is what matters: a skill written against the
// 1.0 ui describes signals, stores and one-shot views; a 0.x app has none of them.
function versionLine(v) {
  const m = /^v?(\d+)\.(\d+)/.exec(v || "");
  return m ? `${m[1]}.${m[2]}` : null;
}

// --- 3. skill metadata ------------------------------------------------------

function skillMeta(name) {
  for (const base of [join(homedir(), ".agents", "skills"), join(homedir(), ".config", "alma", "skills")]) {
    const p = join(base, name, "SKILL.md");
    if (!existsSync(p)) continue;
    const text = read(p);
    const m = /^metadata:\s*\n(?:[ \t]+.*\n)*?[ \t]+mygo:\s*"?([^"\n]+)"?/m.exec(text);
    return { path: p, mygo: m ? m[1].trim() : null };
  }
  return null;
}

// --- 4. the profile's own version table -------------------------------------

function profileVersion(text) {
  // "| `go.mod` | `github.com/egoist/mygo v1.0.0-beta.4` |"
  const m = /^\|\s*`?go\.mod`?\s*\|([^|]*)\|/m.exec(text);
  if (!m) return null;
  const v = /v\d+\.\d+\.\d+[-\w.]*/.exec(m[1]);
  return v ? v[0] : null;
}

function profileSkills(text) {
  // The 适用性 table's first column, minus the header and the separator.
  const rows = [...text.matchAll(/^\|\s*`([a-z0-9-]+)`\s*\|/gm)].map((m) => m[1]);
  return [...new Set(rows)];
}

// --- 5. run -----------------------------------------------------------------

if (!existsSync(contractPath)) {
  console.error(`stack-check: no contract at ${contractPath}`);
  process.exit(2);
}
const contract = JSON.parse(read(contractPath));
const stack = contract.stack;
const skills = Array.isArray(contract.stackSkills) ? contract.stackSkills : [];
const profileRef = contract.stackProfile;

if (stack === "none") {
  console.log("stack-check: stack=none, nothing to reconcile");
  process.exit(0);
}

const stackMod = {
  mygo: "github.com/egoist/mygo",
}[stack];

if (!stackMod) {
  warn.push(
    `stack=${stack} has no module mapping in this script. Add it here, or set stackProfile and check by hand — an unmapped stack is not a passing one.`,
  );
} else {
  const declared = goModVersion(stackMod);
  if (!declared) {
    fail.push(`go.mod has no ${stackMod} requirement — stack=${stack} but nothing pins it`);
  } else {
    const line = versionLine(declared);
    ok.push(`go.mod pins ${stackMod} ${declared} (line ${line})`);

    // 1. skills against the line this project builds
    for (const s of skills) {
      const meta = skillMeta(s);
      if (!meta) {
        fail.push(`stackSkills names "${s}" but no ~/.agents/skills/${s}/SKILL.md or ~/.config/alma/skills/${s}/SKILL.md exists`);
        continue;
      }
      if (!meta.mygo) {
        warn.push(`${s}: metadata has no mygo: line, so its version cannot be checked`);
        continue;
      }
      if (versionLine(meta.mygo) !== line) {
        fail.push(
          `${s} documents mygo ${meta.mygo} (line ${versionLine(meta.mygo)}), this project builds ${declared} (line ${line}) — ` +
            `the skill describes an API go.mod does not have. Upgrade mygo, or drop "${s}" from stackSkills.`,
        );
      } else {
        ok.push(`${s} documents mygo ${meta.mygo} — same line as go.mod`);
      }
    }
  }
}

// 2. the profile, when one is named
if (profileRef) {
  const m = /^project:(.+)$/.exec(profileRef);
  if (!m) {
    fail.push(`stackProfile "${profileRef}" is not of the form project:<path>`);
  } else {
    const p = join(repo, m[1]);
    if (!existsSync(p)) {
      fail.push(`stackProfile names ${m[1]}, which does not exist`);
    } else {
      const text = read(p);
      const pv = profileVersion(text);
      const actual = goModVersion(stackMod || "");
      if (!pv) {
        fail.push(`${m[1]} has no 版本 table row for go.mod — the profile cannot be compared`);
      } else if (actual && pv !== actual) {
        fail.push(`${m[1]} says ${pv}, go.mod says ${actual} — the profile is stale`);
      } else {
        ok.push(`${m[1]} records ${pv}, same as go.mod`);
      }

      // 3. the two lists name the same skills
      const listed = profileSkills(text);
      const onlySkill = skills.filter((s) => !listed.includes(s));
      const onlyProfile = listed.filter((s) => !skills.includes(s));
      if (onlySkill.length) {
        fail.push(`stackSkills has ${onlySkill.join(", ")} but ${m[1]} does not mention them`);
      }
      if (onlyProfile.length) {
        fail.push(`${m[1]} lists ${onlyProfile.join(", ")} but stackSkills does not`);
      }
      if (!onlySkill.length && !onlyProfile.length) {
        ok.push(`${m[1]} and stackSkills name the same ${skills.length} skill(s)`);
      }
    }
  }
} else {
  warn.push("contract has no stackProfile — the stack's version facts live nowhere in the repo");
}

// --- 6. report --------------------------------------------------------------

const verbose = process.argv.includes("--verbose") || process.argv.includes("-v");
for (const o of verbose ? ok : []) console.log(`✓ ${o}`);
for (const w of warn) console.log(`! ${w}`);
for (const f of fail) console.log(`✗ ${f}`);

if (fail.length) {
  console.log(`\nstack-check: ${fail.length} failure(s), ${warn.length} warning(s)`);
  process.exit(1);
}
console.log(
  `\nstack-check: ${stack} ${goModVersion(stackMod || "") || ""} — ${skills.length} skill(s) agree` +
    (warn.length ? `, ${warn.length} warning(s)` : ""),
);
