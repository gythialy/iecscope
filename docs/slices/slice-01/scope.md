# slice-01 scope

Owner 已批准本片范围（原话：「4条都同意」，2026-12-25）。

## 1. 本片屏

| screen | 说明 |
|---|---|
| startup | 启动屏 |
| connect | 连接屏 |
| dashboard | 总召 |
| objects | 对象读值 |

推后到后续片：files、settings、commands；实例管理动作（实例设置、删除、重命名、复制、上限）也不在本片。`startup` 屏按 Designer 画板核对落在 `instancesa`，实例行的创建、进入、连接在片内。

## 2. 机器可读冻结块

冻结块在 `scope.json`，runner 用 `--scope docs/slices/slice-01/scope.json` 读取。
本文件只写口径与原话；数字以 `scope.json` 为准。

| 字段 | 含义 |
|---|---|
| `state` | `draft` 时 runner 判 `scope-unfrozen`（非 0）；现为 `frozen`（2026-12-25，`frozenAt: 16a158f`） |
| `frozenAt` | S1 冻结时 HEAD 的 sha；`smoke.json` 只落 `build/gate/<sha>/` 并写入台账 S0 行，不是本文件的前置字段 |
| `denominator.entries[]` | 本片 `metric` / `compare` / `derived` 条目键，形如 `stepId#id`（契约目录条目为 `catalog#id`）；2026-12-25 S3 补入 11 条（metric 5 / compare 3 / derived 3） |
| `scopeSteps[]` | 本片成员步骤的 15 个 `stepId#id` 键（widget/text），只作范围成员，不进分母 |
| `denominator.count` | 等于 `entries[]` 长度 |
| `ownerConfirm` | S7 的用户原话，与 S6 `verdicts.json#sha` 绑定 |

## 3. 分母口径

- 分母含 `unverified`，缺条目的键按 `unverified` 记，计入分母、不计为通过。
- 读数：S6 `verdicts.json` 回写前，通过率读作「未测（0 / 11）」，不写 0% 也不写 100%。
- 额外键（不在本片 `entries[]` 内）记 `out-of-scope`，不进入比率。
- 分母只能在 S3 契约变更时改，改时必须带 `ownerQuote`。
- 已冻结：范围成员 `scopeSteps` 15 条；分母 `count: 11`，为契约 `Slice01.*` 的 11 条 `metric/compare/derived` 目录条目（`catalog#id` 键，见 `scope.json` 的 `denominator.entries`），2026-12-25 由 S3 契约变更补入，沿用 ownerQuote「4条都同意」。按规矩 65，分母取本片全部可判条目，未测到的条目记 `unverified` 仍计入分母，不得剔出。成员来自 Designer 的四屏→flow 名单，并把启动屏的向导步骤 `S1.1–S1.4` 纳入（启动屏首帧不能是空态，见规矩 47）；不含 `S7`、`S8`（向导板但其 flow 属设置/点表导入）。
- 板归属：startup → wizard1a/wizard2a/wizard3a/instancesa；connect → workspacea；dashboard → workspacea/objectsa；objects → objectsa。

## 4. field-parity 的 scope 判定

`tools/canvas-audit/field_parity.mjs` 读 `scope.json` 的 `boards` 决定判谁：

- 画板 id 由文件名归一化得到（`Objects-A.dc.html` → `objectsa`），命中 `boards` 的屏在本片 scope 内，缺字段或契约漂移判 fail（exit 1）。
- 未命中的屏记欠账，不判 fail；欠账项数写进 `field-parity-debt.json` 的 `cap`，只减不增，超过上限判 fail。
- `scope.json` 缺失或 `state != "frozen"` 时 fail closed，不按「全量」放行。
- 当前本片命中 `objects`、`commands` 两屏；片外欠账 2 项（`ledger`、`files` 各一条契约漂移），上限 2。
