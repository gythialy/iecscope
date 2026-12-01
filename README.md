# iecscope

A cross-platform IEC 60870-5-101/104 test client for macOS, Windows and Linux,
built on [g60870](https://github.com/gythialy/g60870) and
[MyGo](https://github.com/egoist/mygo).

**Status: specification and design only.** The application is not implemented yet.
This repository currently holds the feature contract and the MVP design; the first
Go code has not landed.

## What it is for

| Role | Job | Success looks like |
| --- | --- | --- |
| Commissioning engineer | Verify an RTU point table and remote control on site | One session: interrogation, per-point read, a successful single command |
| Protocol developer | Locate a byte-level mismatch | Jump from a frame to a field offset, compare two frames side by side |
| Acceptance / regression | Replay a fixed interaction | One command runs the plan and reports pass or fail through the exit code |

## Planned capabilities

- 104 over TCP and TLS; 101 over serial or a TCP carrier, unbalanced and balanced
- APCI and application-layer parameters (K/W/T0/T1/T2/T3, OA, COT/CA/IOA sizes), saved as named parameter sets
- Live telegram ledger with replay, recording in the g60870 `capture` format, and filtering by CA, IOA, COT, type and category
- Layered dissection with per-field offset, length and raw bytes; side-by-side comparison
- Command centre: interrogation, read, clock sync, single/double/regulating-step/setpoint commands with select-before-execute, counters, parameters, reverse-direction monitoring, user-defined types, manual hex
- Information object view with quality bits, UTC-first timestamps and CSV export
- File transfer, dual-network redundancy observation, simulation of both roles, and YAML test plans runnable from the command line
- Bilingual interface (English / 简体中文), light and dark themes

**Out of scope:** anything the library owns. Protocol encoding, decoding, state
machines and profiles live in g60870; this repository consumes them and never
copies them.

## What is in this repository today

- [`docs/product/feature-breakdown.md`](docs/product/feature-breakdown.md) — 48 atomic
  features with stable F-IDs, acceptance criteria, UI and code handoff views, and the
  decision record.
- `artifacts/iecscope-mvp-桌面界面/` — the MVP design canvas: 7 screens in light and
  dark (main window, connection panel, dissection, commands, information objects,
  states, settings), with `DIRECTION.md` and `CONTRAST.md` as its evidence.
- [`AGENTS.md`](AGENTS.md) — repository conventions for anyone (human or agent)
  changing this repo.

## License

MIT — see [LICENSE](LICENSE).
