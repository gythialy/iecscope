# iecscope

[![CI](https://github.com/gythialy/iecscope/actions/workflows/ci.yaml/badge.svg?branch=main)](https://github.com/gythialy/iecscope/actions/workflows/ci.yaml)
[![Lint](https://github.com/gythialy/iecscope/actions/workflows/lint.yaml/badge.svg?branch=main)](https://github.com/gythialy/iecscope/actions/workflows/lint.yaml)
[![CodeQL](https://github.com/gythialy/iecscope/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/gythialy/iecscope/actions/workflows/codeql.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A cross-platform IEC 60870-5-101/104 test client for macOS, Windows and Linux,
built on [g60870](https://github.com/gythialy/g60870) and
[MyGo](https://github.com/egoist/mygo).

**Website:** [English](https://gythialy.github.io/iecscope/) · [简体中文](https://gythialy.github.io/iecscope/zh/)

**Status: working MVP.** The protocol, ledger, command centre, file transfer,
redundancy, simulation, YAML plans, MCP access and the main window are
implemented. The remaining work is UI alignment with the approved canvas
([#34](https://github.com/gythialy/iecscope/issues/34)) and the P1/P2 features in
the contract.

![The workspace: connection strip, telegram ledger and the selected frame](docs/images/workspace-light.png)

## What it does

- Connects over 104 TCP/TLS or 101 serial/TCP, with K/W/T0–T3, OA and COT/CA/IOA
  widths saved as named parameter sets.
- Records every frame in a live ledger with direction, type, COT, CA, IOA, length
  and summary; filters, pauses, selects and opens the byte-level dissection.
- Sends interrogation, read, clock sync, single/double/step/setpoint commands,
  counters and parameters, with select-before-execute and a result line per call.
- Tracks information objects with quality bits, a UTC-first timestamp and CSV
  export; transfers files; observes a dual-network redundancy session.
- Simulates an outstation and runs an unattended patrol; runs a YAML plan headless
  and reports pass/fail through the exit code.
- Serves the same capabilities to an AI agent over MCP, read-only by default,
  with a bounded ledger cursor and a server-side `await`.

Protocol encoding, decoding, state machines and profiles belong to g60870; this
repository consumes them and never copies them.

## Build and run

Requires Go (see `go.mod`) and the MyGo toolchain already declared as a tool
dependency.

```bash
make check     # gofumpt, vet, mygo vet, golangci-lint, race tests
go run .       # the window
make app       # build/<os>-<arch>/iecscope.app (add package for the dmg)
make dev       # MyGo hot reload
```

`make help` lists the rest, including `make screenshots` and `make assets`.
Details are in [docs/development.md](docs/development.md).

## Documentation

| Document | What it holds |
| --- | --- |
| [Feature contract](docs/product/feature-breakdown.md) | 62 atomic features (F-IDs), acceptance criteria, states and the decision record. The acceptance source. |
| [Design contract](docs/design/contract.json) | The one source the UI reads: colours, sizes, type scale, contrast pairs and the canvas hash. |
| [Token mapping](docs/design/token-mapping.md) | Role → token → platform expression → verification. |
| [Architecture](docs/architecture.md) | The layers, the g60870 boundary and how a frame reaches the window. |
| [Plan format](docs/plan-format.md) | The YAML test plan `iecscope run` executes. |
| [Development](docs/development.md) | Build, test, screenshots, assets and the layout-assertion ladder. |
| [Agent conventions](AGENTS.md) | Repository rules for anyone changing this repo. |
| [Design canvas](artifacts/iecscope-mvp-桌面界面/project/) | The approved MVP canvas (7 screens × light/dark), `DIRECTION.md` and `CONTRAST.md`. |

Design changes go through the canvas. Implementation changes go through the
contract: `docs/design/contract.json` → `contract.mjs emit` → `ui/tokens.go` and
`ui/contract_gen_test.go`.

## Repository layout

```text
main.go, shell.go        the window and the headless modes (`run`, `mcp`, patrol)
ui/                      the view, the ledger, the inspector and the panes
internal/session/        the connection, commands, recording and replay
internal/mcp/            the MCP server (stdio and HTTP)
internal/ledger/         the bounded telegram ring and its filters
internal/config/         settings and parameter sets
docs/                    product, design, plan format and development notes
artifacts/               the Open Artifact design canvas
```

## License

MIT — see [LICENSE](LICENSE).
