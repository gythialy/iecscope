# Test plans (F8.1, F8.2)

A plan is a YAML file of steps run headlessly by `iecscope run`. It exists for CI
and for regression: one command, one exit code, no window.

```
iecscope run [-l level] [-s path] [-o path] plan.yaml
```

| Flag | Meaning |
| --- | --- |
| `-l debug\|info\|warn\|error` | level of the run log |
| `-s path` | write the run log to `path` (also raises the default level to `info`) |
| `-o path` | print a saved log before the run starts |

Exit codes, and nothing else:

| Code | Meaning |
| --- | --- |
| `0` | every step passed |
| `1` | a step failed: an assertion that did not hold, or a request that did not complete. The plan stops at that step and its line carries expected versus actual |
| `2` | the run never started: a bad argument, a missing file, or a plan that does not parse or does not validate. Nothing connected |

The file is read and checked to the end before the first step runs, so a syntax
error is a line number and never a half-executed run. Decoding is strict: a key
nobody reads is an error, and a step type is looked up in a registry, so a
misspelt step is refused by the name it was written under.

## Shape

```yaml
name: switch round trip        # optional; the file name is used when absent
description: |                 # optional
  Interrogate, prove the point is open, close it, prove it moved.
steps:
  - name: dial                 # optional label, shown in the run log
    connect:                   # ...and exactly one step type per step
      addr: 127.0.0.1:2404
```

## Steps

| Step | Body |
| --- | --- |
| `connect` | `addr` (required), `ca`, `timeout` |
| `send` | `timeout`, plus exactly one payload from the table below |
| `wait` | a condition plus `timeout` (default `10s`): block until it holds |
| `assert` | a condition: check it once, no waiting |
| `delay` | a duration, such as `500ms` |
| `disconnect` | empty |

A step is its own body, so the fields of one payload are the only fields it can
carry: a `qoi` on a `read` is refused rather than ignored.

### `send` payloads

| Payload | Fields | Sends |
| --- | --- | --- |
| `interrogation` | `qoi` (default `20`, station) | station interrogation |
| `counter_interrogation` | `group` (default `5`, general), `freeze`, `reset` | counter interrogation |
| `read` | `ioa` | read one object |
| `single` | `ioa`, `value` (`on`/`off`), `select_before_execute` | single command |
| `double` | `ioa`, `value` (`on`, `off`, `middle`, `indeterminate` or `0..3`), `select_before_execute` | double command |
| `step` | `ioa`, `value` (`0..3`, 1 lower, 2 higher), `select_before_execute` | regulating step command |
| `setpoint` | `ioa`, `value`, `encoding` (`float` default, `scaled`, `normalized`), `select_before_execute` | setpoint command |
| `hex` | the frame as one scalar of hex text | that ASDU, exactly as written |

### `assert` and `wait` conditions

One address, read as a value or as a counter:

| Field | Meaning |
| --- | --- |
| `ioa` | the address to read (required) |
| `value` | the value the object must hold |
| `counter` | `exactly: N` or `at_least: N` |

A value compares numerically when both sides are numbers (`21.5` matches what a
short float carries), and otherwise by spelling: `on`/`true`/`合`/`通` all mean
the same thing, as do `off`/`false`/`分`/`断`. A failure prints both spellings,
`expected off, actual 合 (on)`, so a plan written in English explains a table
drawn in Chinese.

An `assert` reads what the session already holds: after `connect` the
initialisation sequence has interrogated, so the point table is populated. A
`wait` is what a plan uses for an answer that has not arrived yet — the
spontaneous change after a command, for instance — because it re-reads the
session until the condition holds or the deadline passes.

A counter condition only sees counters a `counter_interrogation` has answered:
the fold is per address and per request.

## Example

```yaml
name: switch round trip
description: |
  Interrogate, prove the point is open, close it, prove it moved, then read the
  counters. Nothing here waits on a sleep: every wait is a frame, bounded.
steps:
  - name: dial
    connect:
      addr: 127.0.0.1:2404
      ca: 1
      timeout: 5s
  - send:
      interrogation:
        qoi: 20
  - assert:
      ioa: 100
      value: off
  - send:
      read:
        ioa: 100
  - send:
      single:
        ioa: 100
        value: on
  - name: wait for the change
    wait:
      ioa: 100
      value: on
      timeout: 5s
  - send:
      counter_interrogation:
        group: 1
  - assert:
      ioa: 501
      counter:
        at_least: 1
  - send:
      hex: "01 01 03 00 01 00 00 00 00 01"
  - delay: 200ms
  - disconnect: {}
```
