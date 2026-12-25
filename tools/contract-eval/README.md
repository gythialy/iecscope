# contract-eval

Reads contract observables and measured evidence, and emits one verdict per
observable. 07 consumes its JSON; the comparison logic lives here only.

## Run

```sh
# judge the contract against an evidence file (JSON document on stdout)
node tools/contract-eval/run.mjs --evidence build/realapp/evidence.json \
  [--contract docs/design/contract.json] [--scope docs/slices/slice-01/scope.json] [--out build/contract-eval.json]

# exit code: 1 when any verdict is fail or unverified, or when nothing could be judged, 0 otherwise
# contract-side field check: every observable (18 catalog + 168 step) carries measuredAt
node tools/contract-eval/run.mjs --check-fields docs/design/contract.json

# fixture self-test (metric / compare / derived + field errors)
make contract-eval
```

## Observable kinds

| kind | required fields | judged by |
|---|---|---|
| `metric` | `expect.op`, `expect.threshold`, `expect.unit`; `metric` for colour/contrast props | impl value against the threshold |
| `compare` | `compareTo` (`contract://…` or `artboard://id#anchor`), `authority`, `expect.tolerance`, `expect.unit` | `authority=design`: \|impl − design\| ≤ tolerance; `authority=implementation`: the artboard follow-up (`followup.artboard/anchor/ownerQuote`) must carry the impl value |
| `derived` | `selectors[]` (≥ 2), `agg`, `expect.op`, `expect.threshold` | aggregate of the measured values |

`measuredAt` is one of `realappPixel`, `implTree`, `testDouble`. Any other value is a
field error. `realappPixel` is the only release source; `implTree` lands in `diagnostic`
and `testDouble` in `testDouble`, neither counting toward release.
`capture` names an evidence capture `{viewport, scale, png}`; the png size is checked
against `viewport × scale` before any tolerance comparison.

## Join key

Every observable is addressed by `stepId#id` (catalog entries: `catalog#id`).
The 168 step observables carry only 131 distinct ids, so a bare id cannot be
joined to a verdict; the same rule keys `measurements`, the `--scope` list and
the output record, which also keeps `id` and `prop` as separate fields.
A scope entry without `#` is a fail, and a measurement stored under a bare id
is a fail (`evidence: measurement keyed by bare id …`).

`--scope` reads `{denominator:{entries:[…]}}` from `scope.md`'s frozen block,
or a bare `{ids:[…]}`. Entries outside the scope go to `extra` as
`out-of-scope` and never into `results`.

## Evidence file

```jsonc
{
  "captures": { "cap-1440x900-1x": { "viewport": "1440x900", "scale": 1, "png": { "width": 1440, "height": 900 } } },
  "artboardValues": { "overview-a": { "kv-row": 41 } },
  "methods": { "rowHeight": "pixel-hairline-edges" },
  "measurements": {
    "S2.4#Overview.KvRowHeight": { "value": 41, "source": "implTree" },
    "S3.2#Buttons.HeightTiers": { "values": [32, 28, 24], "source": "implTree" },
    "S4.1#Objects.RowTap": { "value": 44, "source": "realappPixel", "hits": 1 }
  }
}
```

`hits: 0` means the locator matched no node and is judged fail. When the
evidence declares `methods` (prop → how it is measured), a prop absent from it
is `unverified` with reason `measure-method-missing`.

## Fail-closed inputs

Empty inputs never read as green, each with its own reason and exit 1:

| case | reason |
|---|---|
| scope present and `state != "frozen"` | `scope-unfrozen` |
| evidence carries no `measurements` | `empty-evidence` |
| scope list is empty | `empty-scope` |
| scope or contract yields zero `metric`/`compare`/`derived` entries | `no-evaluable` |

The last row is the case the first three miss: a frozen scope whose 15 keys all
match `widget`/`text` observables hits every entry, judges none, and used to
return `pass 0 / fail 0` with exit 0.

The scope key set is picked by `pickScope`: a non-empty `denominator.entries`
wins, else the fixed footer key list (`scopeSteps`), else `entries` / `ids`, else
the file as an array. slice-01 carries `scopeSteps` while `denominator` is still
empty, so it reaches `no-evaluable` instead of reading as `empty-scope`.

## Evaluation order

1. field shape (`kind`, `measuredAt`, `expect`, `unit`, kind-specific fields)
2. `testDouble` / no-source channel
3. capture existence and png ↔ viewport × scale
4. measurement presence (`no-source` → `unverified`), hit count, source agreement
5. comparison by kind

Verdicts: `pass`, `fail`, `unverified`, `diagnostic`, `testDouble`; `out-of-scope`
appears only in `extra`. `unverified` reasons are limited to `no-source` and
`measure-method-missing`; both stay in the denominator and are never counts of pass.
Exit code is 1 when any `fail` or `unverified` is present.
