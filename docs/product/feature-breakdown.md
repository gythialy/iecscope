# iecscope feature breakdown

Source brief: analyse the MZ Automation IEC 60870-5-101/104 Test Client 1.4.8 user
guide and build a cross-platform 101/104 tester on g60870 + MyGo.

Second brief (2026-12-01): expose the same capability to AI agents over MCP, so an
agent can drive a point-by-point protocol test with no window and no guesswork.

Defined 2026-12-01. Architecture is deliberately out of scope here; section 4 only
fixes responsibility boundaries and the acceptance source for each.

Library prerequisites live in g60870: #63, #64, #65, #66, #67, #68, #69, #70, #71.

Priority: **MVP** = demoable end to end (connect → ledger → detail → interrogation
→ single command → information objects). **P1** / **P2** depend on MVP.

The MCP slice has its own demoable MVP — F11.1–F11.6: an agent connects, reads,
awaits, commands and gets a code back, with no window anywhere.

## 1. Core scenarios

| Role | Job to be done | Success criterion |
| ---- | -------------- | ----------------- |
| Commissioning engineer | Verify an RTU point table and remote control on site | One session suffices for interrogation + per-point read + a successful single command |
| Protocol developer | Locate a byte-level mismatch | Jump from a frame to a specific field offset and compare two frames side by side |
| Acceptance / regression | Run a fixed set of interactions | One command runs the plan to completion and reports pass/fail through the exit code |
| Vendor / integrator | Prove that their own master works | Simulation mode answers as an outstation with a configureable point table |
| AI agent / test author | Drive a station, or a simulated one, from an MCP client | One MCP client session: connect → interrogate → await the change → command → pull the evidence, with no window and no sleep |

## 2. Atomic features

### A. Connection and parameters

**F1.1 104 plain session [MVP]**

- Input/trigger: host:port + CA, press connect → TCP handshake, STARTDT/STARTDT_CON, optional clock sync → session reaches ready and the connection bar shows endpoint and state.
- Acceptance: given a reachable 104 station when connecting then the state reaches ready within 3 s and the ledger shows the STARTDT act/con pair.
- Depends on: — | Non-happy paths: host unreachable (error within 5 s, no hang), port refused, STARTDT unanswered (T1 timeout), CA outside 1..65535.

**F1.2 104 TLS session [P1]**

- Input/trigger: TLS switch + verification mode (system CA / custom PEM / none) + SNI → same 104 flow after the handshake.
- Acceptance: given a self-signed certificate when verification is on then the connection is refused with the certificate reason; when verification is off then it connects.
- Depends on: F1.1 | Non-happy paths: handshake timeout, expired certificate, SNI mismatch.

**F1.3 101 session (serial or TCP carrier, unbalanced or balanced) [P1]**

- Input/trigger: choose the carrier (device, baud, data bits, parity, stop bits) or a TCP wrapper; choose the mode → unbalanced polls from the master, balanced lets either side initiate. The device list refreshes on hot-plug without reopening the dialog.
- Acceptance: given unbalanced when interrogating then Class1/Class2 polling is visible during the answer; given balanced when two consecutive frames are sent then the FCB flips correctly; given a device is plugged in while the panel is open then it appears in the list without a restart. The carrier is one acceptance axis, not two: the serial acceptance set also runs unchanged over the TCP wrapper, plus one end-to-end pass to prove it.
- Depends on: — | Non-happy paths: device busy, device missing, baud mismatch (framing-error counter rises), address conflict, device removed mid-session (state goes closed, not stuck).

**F1.4 Link and application parameter editing [MVP]**

- Input/trigger: edit K/W/T0/T1/T2/T3, OA, COT/CA/IOA sizes, 101 poll interval / DIR bit / own address / default slave address → validated in place, applied on commit.
- Acceptance: given K=0 when committing then it is rejected in place and not stored; given a changed COT size when sending then the frame length in the ledger changes accordingly.
- Depends on: F1.1 or F1.3 | Non-happy paths: contradictory combinations (T0 > T1) rejected, field sizes outside the standard range rejected.

**F1.5 Parameter sets: save / load / delete [MVP]**

- Input/trigger: name and save the current parameters, load or delete them; built-in templates (104 default, 101 9600 8E1, ...).
- Acceptance: given a saved set when restarting the app then it is still there with identical fields; given deleting the set in use then it is refused.
- Depends on: F1.4 | Non-happy paths: same-name overwrite needs confirmation; a corrupt entry is marked unusable without breaking the others.
- Storage: one JSON file per set in the OS configuration directory — macOS `~/Library/Application Support/iecscope/`, Windows `%AppData%\iecscope\`, Linux `~/.config/iecscope/`. Writes are atomic (temp file plus rename), so an interrupted save never leaves a half file.
- Upgrade safety: file carries a version; unknown fields are preserved, so load-then-save loses nothing.

**F1.6 Connection state and layered diagnosis [MVP]**

- Input/trigger: state machine idle → connecting → initialising → ready / degraded / closed; on failure the failing layer is named (TCP / link / application).
- Acceptance: given the peer process is killed when the state changes then it shows closed and says whether the link or the application failed; given an interrogation is refused then it shows degraded with the negative cause.
- Depends on: F1.1 / F1.3 | Non-happy paths: repeated failures collapse into one summary line instead of flooding.

**F1.7 Automatic reconnect [P2]**

- Input/trigger: switch + backoff ceiling + whether the initialisation sequence is replayed.
- Acceptance: given a dropped link when the network returns then it is ready again within 30 s; given the switch is off then it stays closed.
- Depends on: F1.6 | Non-happy paths: reconnect must not register information objects twice or double the frame counters.

### B. Telegram ledger

**F2.1 Live telegram list [MVP]**

- Input/trigger: every frame is appended on arrival, virtual scrolling.
- Acceptance: given 100 000 rows when frames keep arriving then appending and scrolling stay interactive (budget: < 16 ms per frame; measured value recorded).
- Depends on: — | Non-happy paths: full ledger → F2.7.

**F2.2 Row fields and summary [MVP]**

- Input/trigger: every row shows millisecond timestamp, direction, type name, COT, CA, IOA, length, summary.
- Acceptance: given an unknown type ID when displayed then the type column shows `0xNN` and the summary the first 8 bytes of hex; given the same frame when expanded then it matches the F3.x detail exactly.
- Depends on: F2.1 | Non-happy paths: truncated frame marked red with a length mismatch note.

**F2.3 Pause / resume and follow-tail [MVP]**

- Input/trigger: paused frames only raise a counter; resuming inserts them in one go.
- Acceptance: given a 30 s pause when resuming then the counter equals the number of inserted rows and no frame is lost.
- Depends on: F2.1 | Non-happy paths: N/A.

**F2.4 Selection and multi-format copy [MVP]**

- Input/trigger: select one or several rows, copy as hex, space-separated, `0x` prefixed, C array, JSON.
- Acceptance: given three selected rows when copying as hex then the clipboard holds them in arrival order and matches the original bytes.
- Depends on: F2.1 | Non-happy paths: empty selection copies the current row.

**F2.5 Quick filter by CA / IOA [P1]**

- Input/trigger: typing CA and/or IOA filters immediately; clearing restores everything.
- Acceptance: given CA=1 typed when the input settles then within 100 ms only CA=1 remains and the hit count is visible.
- Depends on: F2.1 | Non-happy paths: non-numeric input flagged, filter not applied.

**F2.6 Advanced filter form [P1]**

- Input/trigger: CA, IOA, COT, a set of type IDs, and categories (monitoring / process command / system command / parameter / file); criteria combine with AND.
- Acceptance: given category=monitoring and COT=spontaneous both checked then only frames satisfying both remain; given nothing checked then nothing is filtered.
- Depends on: F2.1, F2.5 | Non-happy paths: a frame that fails to decode is never silently dropped — it is kept and marked undecodable.

**F2.7 Clear and capacity ceiling [MVP]**

- Input/trigger: configurable ceiling (default 50 000); overflow drops the oldest and accumulates a dropped counter.
- Acceptance: given a ceiling of 50 000 when the 50 001st frame arrives then the oldest row disappears and the status bar dropped counter increments.
- Depends on: F2.1 | Non-happy paths: clearing needs a confirmation.

**F2.8 Recording to disk [P1]**

- Input/trigger: writes frames live, rotates by size or duration, reports the path on stop. Uses the g60870 `capture` file format.
- Acceptance: given a two-minute recording when stopped then the file replays completely in F2.9 with an identical frame count.
- Depends on: F2.1 | Non-happy paths: disk full → recording stops with a clear message and never drops frames silently.

**F2.9 Open a recording for replay [P1]**

- Input/trigger: open a recording, replay by the original timestamps, pause and seek.
- Acceptance: given a replay in progress when a command is attempted then it is refused with the reason stated.
- Depends on: F2.8 | Non-happy paths: unknown file version or truncated tail → warning, replay up to the last complete frame.

### C. Frame dissection

**F3.1 Link-layer dissection [MVP]**

- Input/trigger: 104 expands APCI (I/S/U, send sequence, receive sequence); 101 expands FT1.2 (control-field bits, address, checksum).
- Acceptance: given any frame when opened then every field carries an offset, a length, its hex and its interpretation, and the offsets sum to the frame length.
- Depends on: g60870 #68 | Non-happy paths: truncated frame → partial tree plus the first failing offset.

**F3.2 ASDU header dissection [MVP]**

- Input/trigger: type ID, SQ, object count, COT (with P/N, TEST, ORIGIN), CA, time-tag presence.
- Acceptance: given a COT with P/N set when displayed then P/N is separately visible and positive/negative is distinguishable.
- Depends on: F3.1 | Non-happy paths: object count disagreeing with the payload marks where the two diverge.

**F3.3 Information object and element dissection [MVP]**

- Input/trigger: per IOA, per element (SIQ / DIQ / QDS / CP56Time2a / setpoint …).
- Acceptance: given a frame with eight single points when opened then each IOA expands and each quality bit is individually visible.
- Depends on: F3.2 | Non-happy paths: unknown type degrades to raw bytes, labelled unknown.
- Time tags: CP56Time2a is shown in **UTC** by default, with a display-only conversion to local time or an explicit offset. Conversion never changes the raw bytes.

**F3.4 Side-by-side detail comparison [P1]**

- Input/trigger: up to four detail windows; fields on the same path are marked where they differ.
- Acceptance: given two frames differing only in the time tag when compared then only the time-tag field is marked.
- Depends on: F3.3 | Non-happy paths: a fifth window is refused with the limit stated.

**F3.5 Ad-hoc hex dissection [P1]**

- Input/trigger: paste arbitrary bytes, get the layered tree immediately, nothing is sent.
- Acceptance: given a valid frame's hex when pasted then the tree matches the dissection of that frame; given invalid input then the first failing offset is marked.
- Depends on: F3.1–F3.3 | Non-happy paths: empty input, an odd number of hex characters → flagged in place.

### D. Command centre

**F4.1 Station interrogation [MVP]**

- Input/trigger: choose QOI (station / group 1–16) → send C_IC_NA_1, show ACT_CON, the data frames and ACT_TERM.
- Acceptance: given a ready session when interrogating then after ACT_TERM the object count and the elapsed time are shown and the data has landed in F5.1.
- Depends on: F1.6 | Non-happy paths: negative confirmation shows the COT cause; a timeout is stated and never locks the UI.

**F4.2 Read request [P1]**

- Input/trigger: one IOA, C_RD_NA_1, current value returned.
- Acceptance: given a known IOA when reading then value and quality are shown; given a nonexistent IOA then the unknown-address cause is shown.
- Depends on: g60870 #64 | Non-happy paths: timeout, negative cause.

**F4.3 Clock synchronisation [P1]**

- Input/trigger: write the time tag (local clock or a typed value) or read the station clock.
- Acceptance: given a station clock 3 minutes off when synchronising then the echoed deviation converges; given reading the clock then station time and its difference from local are both shown.
- Depends on: — | Non-happy paths: station refuses → cause shown; DST boundaries do not crash.

**F4.4 Process commands: single / double / regulating step / setpoint [MVP]**

- Input/trigger: pick the type and CA/IOA, enter the value and QU/QL (normalised / scaled / short float); the hex to be sent is shown before sending.
- Acceptance: given one send per type when issued then each is positively confirmed and the matching point in F5.1 changes.
- Depends on: F4.5 | Non-happy paths: value out of range, IOA out of range, type/target mismatch rejected in place.

**F4.5 Select-Before-Execute [MVP]**

- Input/trigger: select → await ACT_CON → execute; direct-execute mode can be enabled.
- Acceptance: given SBE mode when only execute is sent then it is refused with "select first"; given a select that timed out when executing then it is refused.
- Depends on: F4.4 | Non-happy paths: a select and execute naming different objects is refused.

**F4.6 Command result reporting [MVP]**

- Input/trigger: one result line per command — success / negative (with COT cause) / timeout — linking back to the frame.
- Acceptance: given a refused command when reading the result then the cause matches the COT of that frame in the ledger exactly.
- Depends on: F4.1–F4.5 | Non-happy paths: consecutive results are kept in time order and never overwrite each other.

**F4.7 Counter interrogation [P2]**

- Input/trigger: QCC (freeze / request / reset) → C_CI_NA_1, collecting the counter values across frames.
- Acceptance: given a multi-frame answer when finished then counters are summarised per IOA and match each frame.
- Depends on: g60870 #65 | Non-happy paths: negative confirmation, invalid QCC.

**F4.8 Parameter read, write and activation (110–113) [P2]**

- Input/trigger: write P_ME_NA/NB/NC, read them back, activate/deactivate with P_AC_NA_1.
- Acceptance: given a written threshold when read back then the value matches; given a non-parameter category object then it is refused with the reason.
- Depends on: g60870 #66 | Non-happy paths: negative confirmation, timeout.

**F4.9 Monitoring telegram in the reverse direction [P2]**

- Input/trigger: pick a monitoring type + CA/IOA + COT + value/quality/time tag and send it to the station.
- Acceptance: given one M_SP_TA_1 when sent then the frame appears in the ledger and its detail matches the constructed fields one by one.
- Depends on: g60870 #63 | Non-happy paths: a type that cannot travel in this direction is refused.

**F4.10 User-defined type descriptors [P2]**

- Input/trigger: define a type ID plus an ordered element list, saved by name; once defined it works for both sending and dissection.
- Acceptance: given a user-defined type when a frame is sent and dissected then the bytes round-trip exactly; given a standard type ID then the definition is refused.
- Depends on: g60870 #69 | Non-happy paths: empty element list, duplicate definition, corrupt descriptor file.

**F4.11 Frame builder and manual hex send [P2]**

- Input/trigger: pick a type → fill the form → live hex plus layered preview → send; manual hex can override.
- Acceptance: given a constructed ASDU when sent then the ledger bytes match the preview exactly; given invalid manual hex then sending is refused with the failing field named.
- Depends on: F3.1–F3.3, F4.10 | Non-happy paths: illegal field combinations, length over the ceiling.

### E. Information object view

**F5.1 Latest-value table with quality expansion [MVP]**

- Input/trigger: ordered by CA/IOA; columns = IOA / type / value / quality / time tag / COT / update count; quality expands into individual bits. Time tags are UTC by default with the same display-only conversion as F3.3.
- Acceptance: given an interrogation when opened then there is one row per IOA and each value matches the ledger; given a quality bit set then that bit reads true.
- Depends on: g60870 #71 | Non-happy paths: an empty table shows an empty state, not a blank pane.

**F5.2 Change highlighting [P2]**

- Input/trigger: a value change highlights the row for a few seconds; a repeated identical value only increments the count.
- Acceptance: given the same value sent ten times when observed then the count is 10 and only the first arrival highlighted.
- Depends on: F5.1 | Non-happy paths: N/A.

**F5.3 CSV export [P1]**

- Input/trigger: export the current table with a fixed header, RFC 3339 tags, optional UTF-8 BOM.
- Acceptance: given a three-row table when exported then the file has four lines and every column matches the UI; given an empty table then only the header is written.
- Depends on: F5.1 | Non-happy paths: unwritable target → explicit error and no half-written file.
- Scope: CSV only for now; no spreadsheet format.

### F. File transfer

**F6.1 Directory read [P2]**

- Input/trigger: send the directory request; list name / size / last modified.
- Acceptance: given three files when reading then three entries appear with matching sizes; given an empty directory then NO_DATA is stated.
- Depends on: g60870 #67 | Non-happy paths: unsupported by the station, timeout, negative confirmation.

**F6.2 File download [P2]**

- Input/trigger: pick a directory entry → segment-wise download to disk, showing segments transferred over total.
- Acceptance: given a 2 MB file when the download completes then the local checksum matches; given a checksum failure then it fails explicitly and can be retried.
- Depends on: F6.1 | Non-happy paths: link drop mid-transfer, disk full, memory must not grow with file size.

**F6.3 File upload [P2]**

- Input/trigger: pick a local file → segment-wise upload.
- Acceptance: given the station refuses when uploading then the F_LS_NA_1 cause is shown; given success then the entry is visible in the station directory with matching size.
- Depends on: F6.1 | Non-happy paths: link drop mid-transfer, station storage full.

### G. Redundancy

**F7.1 Dual-network redundancy session and switchover observation [P2]**

- Input/trigger: two endpoints + a policy (cold / warm standby); shows the active plane, the switch reason and the switch duration.
- Acceptance: given the active plane drops when the switch triggers then the standby takes over within 20 s and the data flow resumes; given flapping when switching repeatedly then no more than three switches per minute.
- Depends on: F1.1 | Non-happy paths: both planes down → an explicit overall failure.

### H. Automation

**F8.1 Declarative test plan execution [P2]**

- Input/trigger: a YAML plan whose steps are connect / send / wait / assert / delay; execution shows each step's result and duration.
- Acceptance: given a plan whose assertion fails when executed then it stops at that step and shows expected versus actual.
- Depends on: the send abilities of F1–F4 | Non-happy paths: a syntax error is reported with its position before execution starts; an unknown step type is refused by name.

**F8.2 Command-line run and exit codes [P2]**

- Input/trigger: `iecscope run plan.yaml`, exit code 0 / 1 / 2; `-l` log level, `-s` save log, `-o` load log.
- Acceptance: given everything passes when run then exit code 0; given any failed assertion then 1; given bad arguments then 2.
- Depends on: F8.1 | Non-happy paths: must run headless with no display and never require the GUI.

### I. Shell and usability

**F9.1 Menu bar and shortcuts [MVP]**

- Input/trigger: File / Connection / Telegrams / Commands / View / Help; every action is reachable from the menu and its shortcut is shown there.
- Acceptance: given any UI action when looking at the menu then an equivalent entry exists; given keyboard only then the main flow can be completed.
- Depends on: — | Non-happy paths: unavailable actions are greyed out with the reason (e.g. not connected).

**F9.2 Status bar and statistics [MVP]**

- Input/trigger: connection state, frames sent/received, error/timeout counts, ledger rows, dropped count.
- Acceptance: given one interrogation when it completes then the frame counter delta equals the number of new ledger rows.
- Depends on: F1.6, F2.1 | Non-happy paths: counters are 64-bit.

**F9.3 Theme and layout persistence [P1]**

- Input/trigger: light/dark follows the system; pane widths, window size and column widths are remembered; a reset is offered.
- Acceptance: given an adjusted layout when restarting then it is restored; given reset then defaults return without losing connection parameters.
- Storage: same OS configuration directory as F1.5, a single layout file; a malformed file falls back to defaults instead of refusing to start.
- Depends on: — | Non-happy paths: a monitor change leaving the window off-screen pulls it back into view.

**F9.4 Multiple sessions (max 5) [P2]**

- Input/trigger: up to five simultaneous connections as tabs, each with its own ledger and parameters.
- Acceptance: given two sessions when both receive frames then the ledgers never mix; given one closes then the other is unaffected; given a sixth is requested then it is refused with the limit stated.
- Depends on: F1–F5 | Non-happy paths: the limit is stated before the user builds the sixth session, not after.

**F9.5 Bilingual interface (English / 简体中文) [P1]**

- Input/trigger: the UI follows the system locale on first run, and the language is switchable in settings; all product strings live in ICU catalogs, no literal user-facing string in code.
- Acceptance: given a Chinese system when starting fresh then the UI is Chinese; given switching to English then every screen, including error and acceptance reason strings, is English with no mixed-language residue; given a missing key then the build fails rather than rendering a key name.
- Depends on: — | Non-happy paths: an untranslated new string must break the check, not ship silently.

### J. Simulation

**F10.1 Outstation simulation [P2]**

- Input/trigger: the app answers as an outstation. Configure a point table (CA/IOA, type, initial value, quality), the accepted K/W/T0/T1/T2/T3 and the 101 link parameters; listen on 104 TCP/TLS or a 101 serial/TCP carrier.
- Self-loop: the outstation is addressable from the app's own master session on `127.0.0.1`, so a demo and the e2e suite need no external device; both sessions keep fully separate ledgers and parameter sets.
- Acceptance: given a configured point table when an external master interrogates then every point is answered in the configured order and the values match; when it sends a single command then the point table changes and the change event is emitted; given the own master session connects to `127.0.0.1` then interrogation completes and neither ledger shows the other's frames; given both run at once then changing one session's parameters leaves the other untouched.
- Depends on: g60870 `station.Outstation`, F9.4 | Non-happy paths: no point table → an explicit empty answer, not silence; a malformed frame from the master is logged and dropped without killing the session; the listen port is in use → named error; connecting to the own outstation while it is starting → retried, not wedged.

**F10.2 Master simulation (unattended patrol) [P2]**

- Input/trigger: the app acts as a master against a station under test, running a repetition of interrogation + read + optional command with a period, unattended over hours.
- Acceptance: given a 24 h patrol when it finishes then the failure log lists only the steps that deviated, each with the frame that caused it; given the station restarts mid-patrol then the app reconnects and continues the plan.
- Depends on: F1.7, F4.1, F4.2 | Non-happy paths: the patrol must not grow memory per iteration; a stop request finishes the current step before exiting.

### K. Agent access (MCP)

The contract with an agent is not "the GUI with fewer buttons". Three properties
carry it: the server waits for the answer instead of making the agent sleep, every
read is bounded and resumable by cursor, and every failure is a code plus a layer
rather than a sentence. Without them an agent cannot tell a slow station from a
wrong one, and its tests are flaky by construction.

**F11.1 MCP server over stdio [MVP]**

- Input/trigger: `iecscope mcp [--allow-control] [--workspace dir] [--audit path]`, launched by an MCP client over stdio.
- Behavior: answers `initialize` / `tools/list` / `tools/call` and honours `notifications/cancelled`; stdout carries protocol only and every log line goes to stderr; the server instructions state the read-only default and the await-first workflow; one session at a time.
- Output/state: serverInfo name and version; a tool list with a JSON Schema and `readOnlyHint`/`destructiveHint` per tool; the process outlives many calls and exits when stdin closes.
- Acceptance: given a client when it initialises then name, version and capabilities come back and `tools/list` covers every MVP tool with a schema; given a malformed JSON-RPC line when sent then an error response returns and the process survives; given the whole run when every stdout line is parsed then each one is valid JSON-RPC (a test scans all of them, not a sample); given a blocked await when a cancellation arrives then it returns `cancelled` within 200 ms.
- Depends on: — | Non-happy paths: stdin closes mid-call → the in-flight action is cancelled and the session closed; unknown method → `-32601`; a second `initialize` → refused.

**F11.2 Session tools [MVP]**

- Tools: `connect(addr, ca, profile, tls, timeout)`, `configure(params)`, `disconnect`, `session_status`.
- Behavior: `configure` takes the F1.4 parameter set (K/W/T0–T3, OA, COT/CA/IOA widths, 101 carrier and link-address width) and validates field by field; `session_status` returns state, endpoint, CA, tx/rx, dropped count and the applied widths. The cause of a failure arrives on the call that failed, not on a later status.
- Acceptance: given the loopback outstation when connecting then the state is `ready` with the endpoint and CA echoed and the elapsed time under the timeout; given a closed port then code `connect_refused`, layer `tcp`, `retriable` true, and the next status is still `closed` rather than stuck connecting; given already connected when connecting again then `already_connected` names the current endpoint and no second link opens; given K=0 when configuring then `invalid_param` names `k`; given a changed COT width when the next frame is sent then its ledger length changes; given two disconnects then the second succeeds with state `closed`.
- Depends on: — | Non-happy paths: addr without a port, CA outside 1..65535, TLS verification failure with the certificate reason, `connect` while a plan runs → `busy`.

**F11.3 Bounded read tools [MVP]**

- Tools: `ledger(since, limit, dir, ca, ioa, cot, type)`, `frame(seq)`, `objects()`, `counters()`, `results(since)`.
- Behavior: pages by `seq` cursor, `limit` defaults to 50 and is capped at 200 (a larger value is clamped and the applied value echoed); `frame` returns the flat field records of F3.1–F3.3 (path/offset/length/hex/meaning) plus `raw`.
- Acceptance: given 100 000 buffered rows when reading with `limit=50` then exactly 50 rows ascend with a `next` cursor and the `dropped` count; given that cursor when paging on then the next 50 follow with no gap and no duplicate; given a frame with eight single points when opened then every IOA and every quality bit is present and the offsets are contiguous and sum to the length; given a `seq` already evicted then `evicted` names the retained range; given an undecodable frame when read then it is returned marked `undecodable` with its raw hex and never omitted.
- Depends on: — | Non-happy paths: `seq=0` or unknown, `limit=0` takes the default, a filter with no hit returns an empty array and a total of zero rather than an error.

**F11.4 Await: the server holds the wait [MVP]**

- Tool: `await(condition, timeout, since)`, with three condition kinds: an object or counter (`ioa` plus a comparison), a frame predicate (`dir`/`type`/`cot`/`ioa`/`summary_contains`), and a connection state (`ready`/`closed`/`degraded`).
- Behavior: the server blocks and polls internally, then returns the first match with the `seq` that satisfied it, or `deadline` carrying the last observed state and the time waited so the agent can diagnose instead of retrying. One waiter at a time.
- Acceptance: given a command that changes a point when awaiting the new value then it returns within 200 ms of the change with `matched_seq`; given a station that never changes then `deadline` at T ±100 ms with `last_observed` and `waited`, and the server does not spin; given a condition already true at call time then it returns at once with `already` true; given the link drops mid-wait then `state_changed` with the new state, not `deadline`; given a second concurrent await then `busy_await`.
- Depends on: F11.2, F11.3 | Non-happy paths: an unknown condition field is refused by name; a timeout over 120 s is clamped and stated; `timeout=0` takes 10 s.

**F11.5 Control tools and the read-only gate [MVP]**

- Tools: `interrogate(qoi)`, `read_point(ioa)`, `send_command(kind, ioa, value, encoding, sbe)`, `clock_sync()`, `counter_interrogation(group, freeze, reset)`, `parameter(op, ioa, encoding, value, qualifier, qpa)`, `send_monitoring(type, ca, ioa, cot, value, quality)`, `send_hex(text)`. A command carries a command object, never a monitoring one; the station refuses the latter by type.
- Behavior: the server starts read-only, so every control tool returns `control_disabled` naming `--allow-control`; control tools carry `destructiveHint: true` in the list.
- Acceptance: given a read-only server when a command is called then `control_disabled` returns and the session's tx counter and ledger length are both unchanged, which proves nothing left the process; given the gate open and one single command then the result carries success/negative/timeout, the COT name and the matching ledger `seq`; given a negative confirmation then `negative_confirm` plus the standard cause text; given an execute without a select in SBE mode then `select_required` and no frame; given a value outside the type's range then `invalid_value` with the range; given an unknown IOA then the negative cause surfaces rather than a timeout; given an odd number of hex characters then `invalid_hex` names the failing offset.
- Depends on: F11.2 | Non-happy paths: not connected → `not_connected`; a plan running → `busy`.

**F11.6 Result and error envelope [MVP]**

- Behavior: every result is `{ok, data}` or `{ok:false, error:{code, layer, message, cot?, retriable, details}}`; `code` is a closed enumeration; `message` is English and is never the only carrier of the cause.
- Acceptance: given at least eight failure paths (refused connect, T1 timeout, negative COT, unknown IOA, read-only refusal, plan validation error, evicted cursor, path outside the workspace) when invoked then code, layer and `retriable` match a golden table; given the enumeration when every code is exercised then at least one test reaches each; given any error message when assembled then it contains no Go type name and no `file:line`; given a success then no `error` key is present.
- Depends on: — | Non-happy paths: N/A.

**F11.7 Plan tools [P1]**

- Tools: `plan_validate(yaml | path)`, `plan_run(yaml | path, log_path?, timeout?)`, `plan_status()`, `plan_cancel()`.
- Behavior: validating never connects; running reuses `plan.Runner` and returns the `Report` structurally (per step index/kind/name/detail/took and an error code, plus `ran`); a `path` must resolve under `--workspace`.
- Acceptance: given a plan with an extra key when validated then a positional error returns and zero frames are sent; given a passing plan when run then every step is present with its duration; given a failed assertion then `ok:false` with the failing index, expected against actual, and only the steps that ran; given a path outside the workspace then `path_outside_workspace` before the file is read; given a cancel then the current step fails `cancelled` and the session ends disconnected; given a second run while one is active then `busy`.
- Depends on: F11.2, F11.5 | Non-happy paths: missing file, an empty plan refused by name, a whole-run timeout.

**F11.8 Recording, replay and export [P1]**

- Tools: `record_start(path)`, `record_stop()`, `replay(path, speed)`, `export(path, what: ledger|objects)`.
- Acceptance: given a 60 s recording when stopped then the reported frame count equals the file's and a replay reports the same count; given a replay in progress when a control tool is called then `replay_active` and nothing is sent; given a truncated tail then replay stops at the last complete frame with a warning rather than an error; given an unwritable export target then it fails before truncating an existing file.
- Depends on: the capture reader/writer behind F2.8/F2.9 | Non-happy paths: a speed of zero or less is refused by name.

**F11.9 Simulation control [P1]**

- Tools: `sim_start(points, listen="127.0.0.1:0", mode)`, `sim_status()`, `sim_set_point(ioa, value, quality)`, `sim_stop()`.
- Behavior: wraps `sim.Outstation`; port 0 returns the resolved port so a test needs no fixed one; one simulated outstation per server.
- Acceptance: given port 0 when starting then the returned address accepts a master and interrogation answers every point in table order; given `sim_set_point` then a subscribed master sees a spontaneous frame and the table reads back the new value; given a taken port then `listen_failed` with the OS error; given a stop then the port is released and the server's own session is unaffected; given the session connects to its own simulation then neither ledger holds the other's frames.
- Depends on: F10.1, F11.2 | Non-happy paths: an empty point table answers explicitly empty rather than staying silent.

**F11.10 Audit trail [P1]**

- Behavior: one JSON line per call — time, tool, parameters with tokens and file bodies redacted, result code, duration, endpoint — rotated by size.
- Acceptance: given a mixed run of 20 calls when the log is read then there are 20 lines in order with matching codes; given a token in the parameters when the file is searched then it does not appear; given an unwritable log target then the server refuses to start instead of auditing silently.
- Depends on: F11.1 | Non-happy paths: N/A.

**F11.11 MCP resources and subscriptions [P2]**

- Surface: `iecscope://session`, `iecscope://ledger/{seq}`, `iecscope://objects`, with `list`/`read`/`subscribe` and a notification on append and on state change.
- Acceptance: given a subscription when a frame arrives then a notification names the new cursor within 100 ms; given the same object read as a resource and as a tool then the bytes are identical because one serializer serves both; given no subscription then no notification is sent.
- Depends on: F11.3 | Non-happy paths: a resource read for an evicted `seq` returns the same `evicted` error as the tool; a client that never subscribes receives no traffic.

**F11.12 HTTP transport and token [P2]**

- Surface: `iecscope mcp --http 127.0.0.1:0 --token-file path`, streamable HTTP, loopback bind by default, sessions scoped by the transport's session id.
- Acceptance: given a missing or wrong token then 401 and no tool executes; given a non-loopback bind without an explicit `--bind` then startup is refused with the reason; given two clients then their sessions and ledgers do not mix; given a client disconnects then its session closes and the port stays up.
- Non-happy paths: port taken, token file unreadable.

**F11.13 Agent access switch in the settings panel [P2]**

- Behavior: one group in the settings panel starts and stops a standalone F11.12 endpoint on a fixed `127.0.0.1:7700`. The endpoint owns its own session, ledger and parameters: an agent calls `connect` and `configure` itself, and the window's session is never shared. The switch is the start button — there is no Apply. The token is generated on first enable (0600) and can be copied or regenerated; regenerating disconnects the clients. "Allow commands" is off by default and needs one confirmation dialog. Design canvas: `open-artifact://artifact/art_0mx5f4lev8a6cfa5b9b896733`.
- Acceptance: given the switch is off when read then no port is bound and no token exists; given it is on and the port is free then the status row says listening and names the endpoint; given an agent connects with the token and connects to a station then its own ledger fills while the window ledger stays unchanged; given the port is taken then the status row says so and no random port is substituted; given the token file cannot be written then the endpoint does not start and says why; given commands are off when the switch is toggled then a confirmation dialog appears first and cancelling leaves it read-only; given the switch is turned off then connected clients drop and the window session keeps running.
- Depends on: F11.12, F11.10, F11.5, the config store, UI | Non-happy paths: regenerating the token drops the current clients and they must reconnect with the new one; the address is read-only while listening; switching off during a running tool cancels that call without taking the app down.

**F11.14 Workflow prompts [P2]**

- Surface: `prompts/list` and `prompts/get` with `commission-point-table`, `diagnose-negative-cot` and `plan-from-checklist`.
- Acceptance: every prompt renders with its declared arguments; no rendered text tells the model to bypass the gate or to sleep instead of awaiting, asserted by a test on the rendered text; the text is English.
- Depends on: F11.5, F11.7 | Non-happy paths: an unknown prompt name is refused by name; a missing required argument is named rather than rendered as an empty slot.

## 3. UI handoff → design-router

| Screen/flow | Feature IDs | States to cover | Semantic roles (project tokens) |
| ----------- | ----------- | --------------- | ----------------------------- |
| Main window (connection bar + ledger + status bar) | F2.1–F2.4, F9.1, F9.2, F9.4 | disconnected / connecting / ready / degraded / paused / empty ledger / 5 tabs | surface, outline, status |
| Connection panel | F1.1–F1.4, F1.6 | empty / invalid / device busy / no permission / device hot-plugged / connect failed | input, error, supporting-text |
| Parameter set manager | F1.5 | empty / duplicate name / delete confirm / corrupt entry | list-item, dialog, badge |
| Filter form | F2.5, F2.6 | no hits / multiple criteria / invalid value | chip, checkbox, counter |
| Detail window | F3.1–F3.5 | valid / truncated / unknown type / diff / at the 4-window limit | tree, table, highlight |
| Command panel | F4.1–F4.11 | not connected / sending / success / negative / timeout | form, button, banner |
| Information object view | F5.1–F5.3 | empty / 10 000 rows / changing / export failed | table, badge, snackbar |
| File transfer panel | F6.1–F6.3 | idle / in progress / checksum failure / retry | progress, error |
| Redundancy panel | F7.1 | single plane / switching / flapping suppressed | badge, timeline |
| Simulation panel | F10.1, F10.2 | no point table / listening / patrol running / listen port taken | form, table, status |
| Settings | F1.5, F9.3, F9.5 | default / modified / reset confirm / language switch | tabs, switch, select |
| Settings · Agent access | F11.12, F11.13 | off / listening / client attached / port taken / token not writable / commands enabled | list-item, switch, supporting-text, badge, dialog |

Design sequence: MVP screens first — main window, connection panel, detail window,
command panel, information object view, settings. Simulation and file transfer are
designed only after their g60870 prerequisites land.

MCP is a machine interface: F11.1–F11.11 and F11.14 have no screen and need no
design work. Only the Agent access panel above reaches `design-router`; it is
designed (canvas `art_0mx5f4lev8a6cfa5b9b896733`, 3 states x light/dark) and the
implementation follows that canvas.

## 4. Code handoff → plan-weave / gh stack

Architecture is not fixed yet. This table fixes only responsibility boundaries and
the acceptance source, so tasks can be sliced without pre-empting it.

| Module/entity | Feature IDs | Interface boundary | Acceptance source | Priority |
| ------------- | ----------- | ------------------ | ----------------- | -------- |
| session | F1.1–F1.7, F10.1, F10.2 | depends only on g60870 `sdk`/`apci`/`ft12`/`station`/`redundancy`; exposes state plus a frame event stream upwards | in-process outstation loopback e2e | MVP |
| ledger | F2.1–F2.9, F3.1–F3.5 | frames in, rows out; no protocol parsing of its own, delegation to g60870 | table-driven tests plus golden frames | MVP |
| commands | F4.1–F4.11 | one intent struct per command; every result normalised to success / negative / timeout + COT | loopback outstation, one test per type | MVP |
| information objects | F5.1–F5.3 | read-only snapshot plus CSV writer; the store lock never escapes | snapshot ordering plus byte-exact CSV | MVP |
| simulation | F10.1, F10.2 | wraps g60870 `station.Outstation`; point table is an editable model | external master (test harness) against it | P2 |
| file transfer | F6.1–F6.3 | segment streaming; memory independent of file size | fake backend: success / checksum error / timeout | P2 |
| redundancy | F7.1 | wraps g60870 `redundancy`, adds observation points only | fake connections forcing a switch | P2 |
| plan runner | F8.1, F8.2 | pure Go, no GUI dependency | iterator plus exit-code assertions | P2 |
| config store | F1.5, F9.3, F9.5 | resolves the OS configuration directory once; one JSON file per parameter set; every write is atomic (temp plus rename) | temp-directory tests plus per-GOOS path resolution | MVP |
| i18n | F9.5 | ICU catalogs; a missing key fails the build | `go tool mygo vet` plus a key-coverage check | P1 |
| shell / UI | F9.1–F9.4 | MyGo views read the model only; side effects go through command objects | `ui.NewTester` plus golden images | MVP |
| `internal/mcp` (handler, registry, envelope) | F11.1, F11.6, F11.10 | one transport-agnostic handler; calls session/plan/ledger/objects/sim and never g60870 directly; owns the code enumeration and the schemas | stdio contract tests plus a full stdout purity scan | MVP |
| `internal/mcp` session tools | F11.2, F11.5 | one tool is one session method; validation before the call; the read-only gate lives in the registry, not in each tool | loopback outstation, one case per tool | MVP |
| `internal/mcp` read tools | F11.3, F11.4, F11.11 | reads ledger and object snapshots; cursor arithmetic has one owner; the wait loop has one owner | 100 k-row paging without gap or duplicate; deadline assertions | MVP |
| `internal/mcp` plan tools | F11.7 | reuses `plan.Parse`/`Load` and `Runner`; serializes the `Report`, never reimplements execution | exit-code parity with `iecscope run` | P1 |
| `internal/mcp` simulation tools | F11.9 | wraps `sim.Listen` and `Outstation` | external master against it | P1 |
| `internal/mcp` recording tools | F11.8 | capture writer and reader plus the objects CSV writer | frame-count equality | P1 |
| `internal/mcp` transport | F11.12, F11.13 | stdio and HTTP behind the same handler; token auth; loopback by default | HTTP client harness | P2 |
| settings (UI) | F11.13 | reads and writes the settings model and starts or stops the endpoint; no protocol logic of its own | state tests plus a golden image | P2 |

The MCP handler is transport-agnostic from the first commit, so F11.12 adds a
listener rather than a second implementation. Protocol revision and SDK are chosen
by `plan-weave`, not here; the official Go SDK is on v1.9.0 as of 2026-12-01, so
nothing has to be framed by hand.

Stack order: F11.1 + F11.6 + F11.3 + F11.4 first — that is the demoable loop —
then F11.2 + F11.5 for control, then the P1 block, then the P2 block.

g60870 prerequisites: #63 → F4.9, F4.11; #64 → F4.2; #65 → F4.7; #66 → F4.8;
#67 → F6.*; #68 → F3.*; #69 → F4.10; #70 → F2.6; #71 → F5.*.

Within the MVP slice only F3.* (#68) and F5.1 (#71) are blocked externally. Every
other MVP feature can be built today.

Large UI surfaces are split for downstream so no single task says "implement all
screens": theme/navigation, connect/diagnostics, ledger/detail, commands,
information objects, settings/i18n — each with its own tester coverage.

## 5. Traceability

Screens are named as they are on the canvas. Every row points at the issue that
owns the acceptance, so no feature can be dropped silently: an F-ID with no issue
is a gap, and an issue that closes without its F-IDs demonstrated is not done.

| F-ID | Screen | Component | Test | Issue |
| ---- | ------ | --------- | ---- | ----- |
| F1.1 | 主窗口 · 连接条 | session | loopback e2e | #1 |
| F1.2 | 连接面板 | session | self-signed cert, hostname mismatch | #13 |
| F1.3 | 连接面板 | session / ft12 | hot-plug, FCB flip, TCP carrier pass | #12 |
| F1.4, F1.5, F1.6 | 连接面板 | config store, session | K=0 rejected; set survives restart; layer named on failure | #3 |
| F1.7 | 连接条 | session | link drop then recovery within 30 s | #14 |
| F2.1, F2.2, F2.3, F2.4 | 主窗口 · 账本 | ledger | 100 k rows; U/S/I named; pause counter; copy bytes | #1 |
| F2.5, F2.6, F2.7 | 主窗口 · 过滤条 | ledger | 100 ms filter; undecodable row survives; ceiling drops oldest | #8 |
| F2.8, F2.9 | 账本 · 录制 | ledger, capture | replay frame count; truncated tail | #9 |
| F3.1, F3.2, F3.3 | 报文详情 | dissect (trace) | offsets sum to frame length | #5 |
| F3.4, F3.5 | 报文详情 | dissect | only differing fields marked; ad-hoc hex | #5 |
| F4.1, F4.2, F4.3, F4.4, F4.5, F4.6 | 命令中心 | commands, session | one result line per command matching the frame COT | #6 |
| F4.7, F4.8 | 命令中心 · 参数 | commands | counters per IOA; write then read back | #10 |
| F4.9, F4.10, F4.11 | 命令中心 · 构造器 | commands, iec descriptor | sent bytes equal preview; descriptor round-trip | #11 |
| F5.1, F5.2, F5.3 | 信息对象 | objects | snapshot ordering; quality bits; byte-exact CSV | #7 |
| F6.1, F6.2, F6.3 | 文件传输 | transfer | fake backend: success, checksum error, timeout | #15 |
| F7.1 | 冗余 | redundancy | forced switch within 20 s; anti-flap | #16 |
| F8.1, F8.2 | 计划运行 | plan runner | exit codes 0/1/2; headless | #17 |
| F9.1, F9.2 | 主窗口 | shell | every action reachable from the menu; counters match rows | #1 |
| F9.3, F9.4, F9.5 | 设置 | shell, i18n | 5-session limit; missing key fails the build; layout survives restart | #14 |
| F10.1, F10.2 | 模拟 | simulation | external master against it; 24 h patrol log | #18 |
| F11.1, F11.6, F11.10 | —（无界面） | `internal/mcp` | stdio contract; stdout purity; code table | #31 |
| F11.2, F11.5 | —（无界面） | `internal/mcp` | loopback, one case per tool; gate proven by an unchanged tx counter | #31 |
| F11.3, F11.4 | —（无界面） | `internal/mcp` | cursor paging; deadline and state-change assertions | #31 |
| F11.7, F11.8, F11.9 | —（无界面） | `internal/mcp` | plan parity; frame-count equality; external master | #31 |
| F11.11, F11.12, F11.14 | —（无界面） | `internal/mcp` | notification, 401, rendered prompt text | #31 |
| F11.13 | 设置 · Agent 访问 | settings, `internal/mcp` | the agent ledger fills alone; the window ledger and session stay untouched | #31 |

The F11 rows point at #31, the change that added the MCP server over stdio and
HTTP; the acceptance behind each row is `internal/mcp/*_test.go` — the stdio
purity scan, the read-only gate, paging, `plan_run` parity, record/replay, the
simulator, the HTTP 401 and non-loopback refusals, and the rendered prompts.

The loopback harness itself is #4: it is the acceptance source every row above
leans on, so it lands before the panels that depend on it.

## Decisions (2026-12-01)

| # | Question | Decision |
| - | -------- | -------- |
| 1 | CP56Time2a display time zone | UTC by default, with display-only conversion to local time or an explicit offset |
| 2 | Interface language | Bilingual English / 简体中文, system locale on first run, switchable (F9.5) |
| 3 | 101 device selection | Hot-plug detection required (F1.3) |
| 4 | Export format | CSV only for now, no spreadsheets (F5.3) |
| 5 | Plan file format | YAML (F8.1) |
| 6 | Concurrent sessions | Maximum 5 (F9.4) |
| 7 | Recording format | Reuse the g60870 `capture` format (F2.8) |
| 8 | Simulation | Both roles supported: outstation and unattended master (F10.1, F10.2) |
| 9 | P2 scope | Keep all three P2 areas; nothing is cut to P3 |
| 10 | Code signing | Out of scope for now; distribute unsigned builds and say so |
| 11 | 101 TCP carrier | One acceptance axis, not two: the serial set runs unchanged over the TCP wrapper, plus a single end-to-end pass (F1.3) |
| 12 | Distribution | GitHub Releases first (unsigned archives) + a Homebrew cask in `gythialy/homebrew-tap` pointing at the same release assets, checksum updated per release. No winget, no AUR yet |
| 13 | Simulation self-loop | Supported: the own master session can connect to the own simulated outstation on `127.0.0.1`, with fully isolated ledgers and parameters (F10.1). It is also the e2e base |
| 14 | Configuration location | OS configuration directory, resolved once: macOS `~/Library/Application Support/iecscope/`, Windows `%AppData%\iecscope\`, Linux `~/.config/iecscope/`. No portable mode |

### MCP access (2026-12-01)

| # | Question | Decision |
| - | -------- | -------- |
| 15 | Control default | Read-only unless `--allow-control` is given; every control tool then answers `control_disabled` naming the flag (F11.5) |
| 16 | Concurrent waits | One waiter: a second concurrent `await` is refused with `busy_await`, so a run is deterministic (F11.4) |
| 17 | Sessions per server | One session over stdio; session ids appear only with the HTTP transport (F11.12) |
| 18 | Plan input | Inline YAML, or a path that must resolve under `--workspace` (default: the working directory) (F11.7) |
| 19 | Simulation control priority | P1, not P2: without it an agent cannot test a master it wrote without external hardware (F11.9) |
| 20 | Agent access endpoint | The settings switch starts a standalone endpoint whose agent builds its own connection; the window session is never shared (F11.13, 2026-12-02, supersedes the earlier "attach to the desktop session") |
| 21 | Human confirmation of destructive calls | No elicitation in this scope; the gate, the `destructiveHint` annotations and the audit trail carry the safety instead (F11.5, F11.10) |
| 22 | Tool naming | Bare names (`connect`, `await`), not a server prefix; the server name already scopes them (F11.1) |
| 23 | Error language | English for `message` and every rendered prompt; the ICU catalogue keeps serving the UI only (F11.6, F11.14) |
| 24 | Agent access panel | Fixed `127.0.0.1:7700` (a taken port is reported, never replaced by a random one); the switch starts and stops the endpoint; the token is generated on first enable, stored 0600, copyable, and regenerating it drops the clients; "Allow commands" is off by default behind one confirmation (F11.13) |

## Open questions

None open as of 2026-12-01. Every ambiguity raised during the breakdown was
resolved in the tables above and folded back into section 2; nothing is left `TBD`
except the traceability columns in section 5, which fill in as design and tasks land.
