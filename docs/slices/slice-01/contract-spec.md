# slice-01 contract spec (v3.1, frozen 2026-12-25)

Scope: `docs/slices/slice-01/scope.md`. Applies to the slice-01 L0 contract and to
the observables section of `docs/design/contract.json`.

## 1. Evidence channels (`measuredAt`)

`measuredAt` takes exactly three values:

| value | meaning | counts toward release |
|---|---|---|
| `realappPixel` | pixels of the shipped app window, both widths 1440×900 and 1080×720 | yes — the only release source |
| `implTree` | layout frames exported by the running app (diagnostic export switch) | no — diagnostic only |
| `testDouble` | Go Tester / in-process harness, DOM of `make dev-web` | no — reported separately |

`webviewDom` and `axTree` are removed from the enum. The shipped app has no DOM
(mygo native Go UI); `axTree` carries accessibility nodes without layout frames and
cannot measure row height or type steps. An entry carrying either value is a field
error (fail), not `no-source`.

### 1.1 `implTree` is diagnostic-only

`implTree` proves layout was computed; it cannot prove a click is wired to an event
chain. Evidence: the 2.1 hit-layer defect — `TestObjectInspectorForces` passes in the
Tester, while 12 tap coordinates in the real app produce zero pixel change.

- `implTree` measurements are reproducible and printed in the 07 report, in their own
  column.
- They never enter the verdict summary, never count toward the pass rate, and never
  substitute for a `realappPixel` entry.
- A `compare` / `derived` / `metric` entry whose `measuredAt` is `implTree` is
  reported as `diagnostic` (not `pass`), and blocks release while it is the only
  evidence for that entry.

### 1.2 Evidence class by observable

- Behavior observables (`visible / selected / open / focused / value / text`): judged
  by pixel difference of the target region before and after the action. A frame
  state flip reported by `implTree` does not count as pass.
- Geometry and color observables (`rowHeight / height / width / typeSteps / deltaE /
  contrast`): require `realappPixel`.
- Invariants — tap target ≥ 44pt, contrast ≥ 4.5, card shell `#c6d0d5` vs row
  hairline `#dce3e7` distinguishable at 1x — are `realappPixel` only.

## 2. Observable kinds

| kind | required fields | judged by |
|---|---|---|
| `metric` | `expect.op`, `expect.threshold`, `expect.unit` (`pt`/`px`/`ratio`/`count`), `metric` for color/contrast props | measured value against the threshold |
| `compare` | `compareTo`, `authority` (`design`/`implementation`), `expect.tolerance`, `expect.unit` | `authority=design`: \|impl − design\| ≤ tolerance; `authority=implementation`: the follow-up (`artboard`, `anchor`, `ownerQuote`) carries the impl value, all three required |
| `derived` | `selectors[]` (≥ 2), `agg` (`distinct`/`range`/`ratio`), `expect.op`, `expect.threshold` | aggregate over the measured values |

`kind` is exactly `metric / compare / derived`. Existing `kind: widget` entries
(18 catalog observables and the 166 step observables) keep their kind and only get
`measuredAt` filled in.

`compareTo` resolves to a single value via `contract://<field path>` or
`artboard://<id>#<anchor>`. The compared value is never written a second time as a
literal inside the observable; the artboard supplies the anchor.

`threshold` always carries `unit`. `capture` names an evidence capture
`{viewport, scale, png}`; `scale` lives in capture metadata only and is verified
against the image dimensions before any tolerance comparison.

## 3. Evaluation order (`tools/contract-eval`)

1. Field shape: `kind`, `measuredAt`, `expect`, `unit`, kind-specific fields —
   missing or out of enum is a field error.
2. Channel: `testDouble` is reported separately, not counted toward release;
   `webviewDom` / `axTree` is a field error; `implTree` is diagnostic.
3. Capture existence and `png.width / capture.viewportWidth == capture.scale`;
   mismatch fails and does not enter tolerance comparison.
4. Measurement presence, `hits` (0 is fail, not skip), and `source` agreement with
   `measuredAt`.
5. `compareTo` resolution — unresolved or ambiguous is fail.
6. Compare and aggregate; emit per-entry verdict plus summary.

## 4. 07 entry conditions

- 07 accepts only `realappPixel` as release evidence; `implTree` is listed under
  diagnostics and excluded from the pass rate; `testDouble` is excluded too.
- 07 does not implement a second comparator; it calls `tools/contract-eval` and
  applies the gate below.
- Fail (no N/A accepted):
  - `measuredAt` missing or not in `realappPixel | implTree | testDouble`
  - `metric` missing `op` / `threshold` / `unit`; `unit` outside `pt | px | ratio | count`
  - `compare` missing `authority`; `tolerance < 0`; `compareTo` unresolved
  - `derived` with fewer than 2 `selectors`, or missing `agg` / `expect`
  - `selector` matching 0 elements
  - `capture` missing, or image size not equal to viewport × scale
  - behavior observable with no pixel difference before/after the action — a frame
    flip alone is fail
- Slice release requires every in-scope entry to be `pass` on `realappPixel`, plus
  the two-width side-by-side screenshots.

## 5. slice-01 verdict set

With `implTree` diagnostic-only, a numeric entry (row height, button height tiers,
type steps) has no pass-source until a pixel measuring method exists. Such an entry
stays in slice-01 and is counted as `unverified`, which means not passed.

| entry class | slice-01 status | source |
|---|---|---|
| invariants — tap target ≥ 44pt, contrast ≥ 4.5, shell `#c6d0d5` vs hairline `#dce3e7` | in scope, judged | `realappPixel` |
| behavior activation — row / button / input / chip produce a pixel change on click | in scope, judged | `realappPixel` |
| numeric geometry — 2-4 row height, 7-10 settings heights, 7-5 type steps, 2-2 segment width | in scope, `unverified` until the pixel method lands | `realappPixel` |

- Pass rate is `pass / N`, where `N` is every `metric`, `compare` and `derived`
  entry in scope for the slice. `unverified` entries stay in `N` and count as not
  passed; they are printed as their own `unverified` line so the readout cannot
  look better than the product.
- `implTree` and `testDouble` are listed as diagnostics and are excluded from both
  the numerator and the denominator.
- The pixel measuring method (which two edges are read off a screenshot for row
  height, height tiers and type steps, plus its anchors) is a slice-01 deliverable
  owned by Designer, implemented by Developer in `tools/realapp/measure/` and run
  against the same capture as the full-screen pair. Deadline D2; if it has not
  landed, slice-01 does not release.
- The method must state its tolerance and account for the 1px anti-aliased grey
  edge at screenshot boundaries, otherwise a value read as 41–42 against a 40
  design value turns 2-4 back into undefined at the pixel tier.
- `unverified` cannot be replaced by a side-by-side eyeball judgement.
- The in-scope set is the part that is red today (2.1 hit layer, tap target, contrast,
  stroke roles, numeric geometry), so slice-01 closes by turning red to green, not
  by shrinking the denominator.

## 6. Change log

- v3.2 (2026-12-25, frozen): pass rate denominator fixed to all in-scope
  `metric` / `compare` / `derived` entries; numeric geometry stays in slice-01 as
  `unverified` (= not passed) instead of moving to slice-02; the pixel measuring
  method becomes a slice-01 deliverable with deadline D2 and must declare its
  tolerance for the 1px anti-aliased edge.
- v3.1 (2026-12-25, frozen): `measuredAt` reduced to `realappPixel / implTree /
  testDouble`; `webviewDom` and `axTree` removed; `implTree` declared diagnostic-only
  and excluded from verdict summary and pass rate; release gating rests solely on
  `realappPixel`; behavior observables judged by pixel difference.
- v3 (2026-12-25): `kind` fixed to `metric / compare / derived`; `compareTo`
  replaces inline design literals; derived aggregation field renamed `agg`;
  capture scale verified before tolerance.
