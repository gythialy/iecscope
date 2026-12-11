# Task breakdown

Derived from `feature-breakdown.md` (74 F-IDs, 16 NFRs; F9.4 is a numbering gap, not a missing row). There are no priority
tiers: the order is dependency order. A task's acceptance is the acceptance of the
F-IDs it covers; this file adds none.

## 1. Rules

- IDs: `Tnn` for the process tasks, `E<group>.<n>` for implementation tasks. A range
  such as `E3.1–E3.6` means every task in it.
- A task is done when every F-ID it covers passes its acceptance in the spec and the
  test layers it names are green.
- Dependencies are hard: a task starts only when all of its dependencies are done.
- Tasks without F-IDs (`E10.*`) carry NFRs instead.
- Nothing here is scheduled; the order is the dependency order.

## 2. Process tasks

| Task | What | Artifact | Gate |
| --- | --- | --- | --- |
| T02 | Confirm the stack and baseline | `docs/design/stack-mygo.md` | `make stack-check` |
| T03 | Derive the design contract from the spec | `docs/design/contract.json` + `token-mapping.md` | `contract.mjs verify` |
| T04 | Draw every screen and state on the canvas | Open Artifact | `parity.mjs` + the canvas audits |
| T05 | Implement (§3 below) | code + tests | per-task acceptance |
| T06 | Run the gates | this ledger + `gates.mjs` output | G0–G10 green |
| T07 | Verify on the OA verify page | verify page | human check |
| T08 | Keep the rules that the work taught | `MEMORY.md` or `docs/design/` | human check |

Order: T02 → T03 → T04 → T05 → T06 → T07 → T08.

## 3. Implementation tasks

### E1 · Session and connection

| Task | Covers | Depends on |
| --- | --- | --- |
| E1.1 104 TCP session, state machine, layered diagnosis | F1.1, F1.6 | — |
| E1.2 101 serial / TCP carrier, balanced and unbalanced | F1.3 | E1.1 |
| E1.3 Link and application parameters, parameter sets | F1.4, F1.5 | E1.1 |
| E1.4 Automatic reconnect | F1.7 | E1.1 |
| E1.5 104 server-side TLS / mTLS (designed, not implemented) | F1.2 | E1.1 |

### E2 · Ledger and dissection

| Task | Covers | Depends on |
| --- | --- | --- |
| E2.1 Ledger buffer, ceiling, pause / follow-tail | F2.1–F2.3, F2.7 | E1.1 |
| E2.2 Selection and multi-format copy | F2.4 | E2.1 |
| E2.3 Filters (quick and advanced) | F2.6 | E2.1 |
| E2.4 Recording and replay | F2.8, F2.9 | E2.1 |
| E2.5 Layered dissection: link, ASDU, information object | F3.1–F3.3 | E2.1 |
| E2.6 Side-by-side compare, ad-hoc hex | F3.4, F3.5 | E2.5 |

### E3 · Command centre

| Task | Covers | Depends on |
| --- | --- | --- |
| E3.1 Interrogation, read | F4.1, F4.2 | E1.1 |
| E3.2 Single / double / step / setpoint, select-before-execute | F4.4, F4.5 | E3.1 |
| E3.3 Command result reporting | F4.6 | E3.2 |
| E3.4 Clock sync and read | F4.3 | E3.1 |
| E3.5 Counter interrogation, parameter read / write / activation | F4.7, F4.8 | E3.1 |
| E3.6 Reverse monitoring, manual hex send | F4.9, F4.11 | E2.5 |

### E4 · Information objects and the point panel

| Task | Covers | Depends on |
| --- | --- | --- |
| E4.1 Object store, panel grouped by category and block | F5.1 | E2.1 |
| E4.2 Change highlighting, CSV export | F5.2, F5.3 | E4.1 |
| E4.3 Force / release, master write-back | F5.4 | E4.1, E5.7 |
| E4.4 Point table = a dataset without rules | F5.5 | E4.1, E5.8 |

### E5 · Instances and data

| Task | Covers | Depends on |
| --- | --- | --- |
| E5.1 Instance list and lifecycle | F12.1, NFR8, NFR11 | — |
| E5.2 Instance isolation | F12.2, NFR7 | E5.1 |
| E5.4 Role fixed at creation, duplicate an instance | F12.4, F12.5 | E5.1 |
| E5.5 Point-table model, type and contiguity checks | F13.6 | — |
| E5.6 Dataset editor | F13.1 | E5.5 |
| E5.7 Change rules | F13.2 | E5.6 |
| E5.8 Dataset library, import into an instance | F13.3, F13.4 | E5.6 |
| E5.9 Profile reuse, resource conflicts | F14.1, F14.2 | E5.1, E1.3 |

### E6 · Simulation

| Task | Covers | Depends on |
| --- | --- | --- |
| E6.1 Outstation simulation and answer policy (multi-master, 101 one-to-one) | F10.1 | E5.7, E5.8, E1.2 |
| E6.2 Master patrol | F10.2 | E1.4, E3.1 |

### E7 · MCP (the agent's test loop)

| Task | Covers | Depends on |
| --- | --- | --- |
| E7.1 Server skeleton, tool registry, result envelope | F11.1, F11.6 | E1.1 |
| E7.2 Bounded reads, await | F11.3, F11.4 | E2.1, E7.1 |
| E7.3 Instance and session tools | F11.2 | E5.1, E7.1 |
| E7.4 Control tools and the read-only gate | F11.5 | E3.1–E3.6, E7.3 |
| E7.5 Plan, recording and simulation tools | F11.7–F11.9 | E9.3, E2.4, E6.1 |
| E7.6 Audit trail | F11.10 | E7.1 |
| E7.7 HTTP transport and the settings switch (TLS designed, not implemented) | F11.12, F11.13, NFR9 | E7.1, E8.2 |

### E8 · Shell and settings

| Task | Covers | Depends on |
| --- | --- | --- |
| E8.1 Main frame: top bar, toolbar, sidebar, status bar | F9.1, F9.2 | — |
| E8.2 Global settings | F9.6 | E8.1 |
| E8.3 Per-instance settings | F9.7 | E8.2, E5.1 |
| E8.4 Theme and layout persistence | F9.3 | E8.1 |
| E8.5 Application log | F9.8 | — |
| E8.6 Bilingual catalogues | F9.5 | E8.1 |
| E8.7 Accessibility: focus order, live regions, reduced motion | F9.9 | E8.1, E10.3 |

### E9 · Files, redundancy, automation

| Task | Covers | Depends on |
| --- | --- | --- |
| E9.1 File transfer: directory, download, upload | F6.1–F6.3, NFR6 | E1.1 |
| E9.2 Dual-network redundancy and switchover observation | F7.1 | E1.1 |
| E9.3 YAML plan runner and CLI exit codes | F8.1, F8.2 | E3.1–E3.6 |

### E10 · Quality baselines

| Task | Covers | Depends on |
| --- | --- | --- |
| E10.1 Cross-implementation e2e (reference peer, third-party master) | NFR2 | E1.1, E1.2, E2.1, E2.5, E3.1, E3.2 |
| E10.2 Performance baselines (NFR1–NFR5, NFR10) | NFR1–NFR5, NFR10 | E2.1, E2.2, E3.1, E6.1, E9.2 |
| E10.3 Accessibility (NFR12–NFR16) | NFR12–NFR16 | E8.1, E8.2 |

## 4. Dependency check

Method: parse the `Depends on` column, expand ranges, depth-first search; compare the
covered F-IDs with the spec's definitions.

Result (2026-12-10):

```text
tasks 50 · edges 78
dangling task references: none
cycles: none
F-IDs covered: 73/73 (none unknown)
tasks without F-IDs: E10.1, E10.2, E10.3 (they carry NFRs)
```

## 5. Parallel tracks

```text
track A  E1 → E2 → E3 → E4 ──────────────┐
track B  E5 (E5.5 → E5.6 → E5.7 → E5.8) ──┤
track C  E8 (shell and settings) ─────────┼→ E6, E7, E9 → E10
track D  E9 (files, redundancy, plans) ───┘
```

- E5's model (F13.6) and E2's ledger do not depend on each other; they run in parallel.
- E7 must land E7.1 + E7.2 first (read → await); control comes after.
- E6 needs E5's rules and E1.2's 101 carrier.

## 6. Scale

50 implementation tasks across E1–E10, each covering one to four F-IDs. The largest
groups are E5 (8), E7 (7), and E2, E3 and E8 (6 each).
