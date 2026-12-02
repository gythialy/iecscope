# Architecture

The repository has one rule at its centre: **protocol work belongs to g60870.**
This app wires a session, a ledger and a window around it; it does not reimplement
encoding, decoding, state machines or profiles.

## Layers

| Layer | Package | Responsibility |
| --- | --- | --- |
| Entry | `main.go`, `shell.go` | Flags and subcommands (`run`, `mcp`, patrol), then the MyGo window. |
| View | `ui/` | Rebuilds the window from state every frame; no network call blocks a frame. |
| Session | `internal/session/` | One g60870 master, its carrier, recording, replay, commands, results and the object store. |
| Ledger | `internal/ledger/` | A bounded ring of summarised rows, its filters and direction counters. |
| Objects | `internal/objects/` | The latest value, quality and timestamp per IOA. |
| Config | `internal/config/` | Settings, parameter sets and the token file. |
| MCP | `internal/mcp/` | A transport-independent JSON-RPC handler over the same session and ledger. |
| Support | `internal/filetransfer`, `internal/redundancy`, `internal/sim`, `internal/record`, `internal/plan` | File transfer, dual-plane observation, simulation/patrol, capture replay and the YAML plan runner. |

## How a frame reaches the window

```text
g60870 master
   │  capture.Entry (sent or received)
   ▼
session recorder ──► ledger.Buffer.Append ──► ui frame
   │                         │
   │                         └─ filter judged once, at append
   ▼
objects.Store.Observe(ASDU)   (value / quality / timestamp per IOA)
```

`session` owns the tap that turns a `capture.Entry` into a `ledger.Row`: type,
COT, CA, IOA, length and a short summary. The ledger never decodes; rows are
already summarised when they arrive. The view reads one snapshot per frame and
fans it out to the table and the inspector.

The detail page is the exception: it asks `trace.Frame` for the flat field list,
so the offsets it shows are g60870's own decoder, not a second implementation.

## Threads and frames

MyGo calls the view function for every frame. The view holds `App.mu` for one
drawing pass; a button handler starts a goroutine for anything that waits on the
wire, and that goroutine takes the lock only around the fields it touches — never
across the call that waits. `App.redraw` is the way back to the UI thread.

## Headless modes

- `iecscope run plan.yaml` executes the YAML plan and exits 0/1/2.
- `iecscope mcp` serves stdio; `-mcp-http` serves the window's session over HTTP
  with a bearer token and a loopback default.
- `-patrol` runs the simulation patrol without a window.

## Boundaries

- A missing protocol capability becomes an issue in g60870 carrying the F-ID it
  blocks; it is never solved by copying code here.
- F-IDs are stable. A dropped feature is recorded as dropped, never renumbered.
- Design changes go through the canvas; implementation changes go through
  `docs/design/contract.json`.
