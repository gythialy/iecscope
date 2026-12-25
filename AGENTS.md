# iecscope — repository conventions

An application repository. It consumes g60870 and never reimplements it.

## Where the work is

| Thing | Path |
| --- | --- |
| Feature contract (single source of acceptance) | `docs/product/feature-breakdown.md` |
| Delivery ledger | `docs/product/flow.md` |
| Design source (structure + values) | `docs/design/skeleton.md`, `docs/design/contract.json` |
| Design canvas (Open Artifact) | `artifacts/iecscope-mvp-桌面界面/project/` |
| Acceptance evidence | `docs/verification/` |

The delivery workflow is defined by `~/.config/alma/FLOW.md`; this repository only
adds the project-specific facts below.

## Design

- **Baseline: none.** The approved canvas and its `board.css` are the only visual
  source. No external design system is a reference, and no choice needs justifying
  as a "deviation" from one.
- **`docs/design/contract.json` is the one source the implementation reads.**
  `contract.mjs emit` writes `docs/design/tokens.css` and `ui/contract_gen_test.go`;
  `docs/design/token-mapping.md` is the role → token → platform → verification table.
  Change the canvas first, then the contract, then emit.
- A screen that is not on the canvas is not implemented; draw it first.
- Components live in `components[]`: every entry names its `stack.widget` (or
  `custom:true` with `why/reconcile`), `states`, `impl` anchor and `tests`.
- **Component-layer geometry is defined only in the component impl files.** Pages
  call component functions; `parity style leak` guards the boundary.

## Boundaries

- **Protocol work belongs to g60870.** Encoding, decoding, state machines, profiles,
  framing and file transfer all live there. A missing capability becomes an issue in
  g60870 carrying the F-ID it blocks; it is never solved by copying code here.
- **F-IDs are stable.** `F1.1`–`F14.x` are acceptance identifiers. Do not renumber,
  reuse or invent one; when a feature is dropped, say so in the breakdown instead of
  freeing the number.
- **Design changes go through the canvas.** Edit `artifacts/<canvas>/project/` only;
  `_agent/`, `history/`, `.artifact.json` and `.sharing.json` are machine state and
  stay untracked. The canvas is presented through Open Artifact, never replaced by a
  hand-rolled HTML preview.

## Dependency on g60870

Development uses a local checkout:

```
replace github.com/gythialy/g60870 => ../g60870
```

Release builds drop the directive and pin a tag. Never commit the `replace`.

## Verification

- Loopback end to end: an in-process station driven by the app's own master,
  `127.0.0.1:2404`. No external device in the test path.
- UI: `ui.NewTester` layout assertions (names, target sizes, bounds, overlap, reading
  order); `tt.FramePending()` must be false wherever the view settles. Screenshots are
  a human review aid, never the gate.
- Before commit: `make check` — gofumpt clean, `go vet ./...`, `golangci-lint run`,
  `go test -race ./...`. It pins the same tool versions as the workflows, so a
  green `make check` and a green run mean the same thing. `--no-verify` is not green.
- The delivery gates are `gates.mjs`; run it in full rather than reading a table
  of them here: `node ~/.config/alma/skills/06-check-parity/scripts/gates.mjs`.

## Commits

`scope: what changed`, English, imperative, ≤72 characters, no trailing period.
Numbers and behaviour in the body only when the diff does not show them.
