# Development

## Prerequisites

- Go 1.27.3 or newer (`go.mod`).
- MyGo v0.10.0 through the `tool` directive; `go tool mygo` needs no separate
  install.
- Optional: `rsvg-convert` for regenerating the banner assets.

## Commands

`make check` is the commit gate and mirrors CI: gofumpt, `go vet`,
`go tool mygo vet`, golangci-lint at the pinned version and `go test -race ./...`.
`--no-verify` is not green.

```bash
make check          # the gate
make test           # tests once
make race           # tests under -race
make build          # bin/iecscope
make run            # the window
make app            # build/<os>-<arch>/iecscope.app
make package        # the .app plus the dmg
make dev            # MyGo hot reload
make dev-web        # the same UI in a browser tab
```

Releasing is manual: a tag plus `gh release create` (there is no release
workflow).

## Test layers

| Layer | What it proves | Where |
| --- | --- | --- |
| Unit and loopback | Protocol behaviour, config, ledger, recording, plans. | `internal/**/*_test.go`, in-process outstation at `127.0.0.1:2404`. |
| UI structure (L0) | Every control is reachable, named, and has an observable result. | `ui/*_test.go` with `ui.NewTester`; `ui/layout_test.go` for names, targets, bounds, overlap and order. |
| UI geometry (L1) | The window holds at its default and minimum sizes, light and dark. | `ui/shell_test.go`, `checkControls` at 1440×900 and 1100×700. |
| Screenshots (L3) | A human checks the overall look. Never a gate. | `make screenshots` writes `docs/images/`. |
| MCP | Tools, envelope, read-only gate and the stdio boundary. | `internal/mcp/*_test.go`. |

Interaction tests follow the rule: an entry point must produce an observable
result — a state change, a rendered value, or a side effect waited on through a
channel, never a sleep. Mutation-check a new interaction test by removing its
handler and watching the test fail.

## Cross-implementation check

Every test above has g60870 at both ends, so a disagreement about the wire is
invisible. `make e2e` closes that hole with `tools/e2e`, its own module:

- **control** — `iecscope run` against our simulator started through MCP; both
  ends are g60870, so a failure here is the harness, not the protocol.
- **A** — `iecscope run` against a reference outstation written from the
  standard (`reference_peer.go`, lib60870's layout). It also asserts what the
  master put in `C_IC_NA_1`: the 1-octet QOI, no information object address.
- **B** — a go-iecp5 master against our simulator.

Each direction has to see a monitor ASDU come back from the interrogation.

Direction A is hand-built on purpose: both Go stacks it could link (go-iecp5 and
otfabric) write a 3-octet address into `C_IC_NA_1`, so a library peer would
measure their reading of the frame rather than ours.

It is not part of `make check`: it needs two free ports and a second module.

## Changing the UI

1. Change the canvas under `artifacts/iecscope-mvp-桌面界面/project/` first.
2. Copy the value into `docs/design/contract.json`.
3. Regenerate `docs/design/tokens.css` and `ui/contract_gen_test.go` with
   `contract.mjs emit`; never edit the generated files.
4. Read tokens through `ui/tokens.go` and `paletteFor`; no raw hex in a view.
5. Add the role to `docs/design/token-mapping.md` if it is new.

The contract is the single source: a colour that is not in it does not belong in
the window. `ui/token_test.go` also reads the canvas, so a canvas edit that skips
the contract fails twice.

## Screenshots

```bash
make screenshots   # real ui.NewTester frames, light and dark
```

The command renders the real view with sample frames into `docs/images/`. It is
deterministic and does not record the screen; a changed layout changes the image.
Screenshots are evidence for a human review, not a pass/fail gate.

## Banner and social preview

```bash
make icons         # resources/icon.png, the app icon `mygo build` renders to .icns/.ico
make assets        # icons plus .github/assets/banner.png, social-preview.png, mark.svg, icon.png
```

Sources live in `tools/banner/`; both targets need `rsvg-convert`. The social
preview is uploaded by hand in the repository settings (GitHub has no API for it).

## Landing page

```bash
make site          # http://127.0.0.1:8000
```

The page is static: `docs/index.html` (English), `docs/zh/index.html` (Chinese),
`docs/styles.css`, `docs/app.js` and `docs/images/`. `docs/.nojekyll` keeps the
folder from being processed by Jekyll. GitHub Pages serves the `main` branch,
`/docs`; the design canvas is `artifacts/iecscope-落地页/project/`.

The language switch is two real pages with `hreflang`, not a client-side swap.
The theme toggle stores its choice in `localStorage`; without one the page
follows `prefers-color-scheme`. Both pages use the same stylesheet and the same
tokens as the app; do not introduce a second palette for the site.

## Conventions

- Commits: `scope: what changed`, English, imperative, no trailing period; see
  `AGENTS.md`.
- Protocol gaps become issues in g60870 carrying the F-ID they block.
- A screen that is not on the canvas is not implemented; draw it first.
