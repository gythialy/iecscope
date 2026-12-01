# iecscope — repository conventions

An application repository. It consumes g60870 and never reimplements it.

## Where the work is

| Thing | Path |
| --- | --- |
| Feature contract (single source of acceptance) | `docs/product/feature-breakdown.md` |
| Design canvas (Open Artifact) | `artifacts/iecscope-mvp-桌面界面/project/` |

## Boundaries

- **Protocol work belongs to g60870.** Encoding, decoding, state machines, profiles,
  framing and file transfer all live there. A missing capability becomes an issue in
  g60870 carrying the F-ID it blocks; it is never solved by copying code here.
- **F-IDs are stable.** `F1.1`–`F10.2` are acceptance identifiers. Do not renumber,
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

- Loopback end to end: an in-process `station.Outstation` driven by the app's own
  master, `127.0.0.1:2404`. No external device in the test path.
- UI: `ui.NewTester` plus golden images; `tt.FramePending()` must be false wherever
  the view settles.
- Before commit: `make check` — gofumpt clean, `go vet ./...`, `golangci-lint run`,
  `go test -race ./...`. It pins the same tool versions as the workflows, so a
  green `make check` and a green run mean the same thing. `--no-verify` is not green.

## Commits

`scope: what changed`, English, imperative, ≤72 characters, no trailing period.
Numbers and behaviour in the body only when the diff does not show them.
