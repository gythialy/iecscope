# iecscope feature breakdown

Requirement source for **iecscope**, a cross-platform IEC 60870-5-101/104 test
client for macOS, Windows and Linux, built on
[g60870](https://github.com/gythialy/g60870) and [MyGo](https://github.com/egoist/mygo).

## Positioning

- A 101/104 test client: master against a station under test, and outstation
  simulation answering one or more masters; serial and TCP carriers both count.
- Agent access over MCP so an agent can drive a whole test with no window: create
  or select an instance, connect, observe, await, command, run a plan, and get a
  code plus a layer on every failure.
- A workbench whose unit is the **instance**: one protocol endpoint with its own
  parameters, ledger, point panel, dataset copy and data directory. A dataset is
  reusable, copyable data configuration.
- Protocol work belongs to g60870: encoding, decoding, state machines and
  profiles are never reimplemented here.

Every feature below is in scope; there are no priority tiers. Delivery order is
dependency order (§4), not a schedule.

## Non-goals

- Not a production gateway or a long-running data collector.
- No 101 bus / multi-drop: one link, one peer, one station address.
- No remote security beyond TLS on the 104 session and the MCP endpoint; MCP stays loopback-only until its TLS work is implemented.
- MCP exposes the testing loop, not the desktop's configuration surfaces: dataset
  management, file transfer, redundancy setup and parameter-set management stay
  desktop-only.
- No localisation beyond English and Simplified Chinese.

Library prerequisites live in g60870: #63, #64, #65, #66, #67, #68, #69, #70, #71.

## 0. Flow ledger

```text
track: ui         evidence: ui/ views + `go tool mygo` packs a .app
stack: mygo       evidence: go.mod `tool github.com/egoist/mygo/cmd/mygo`, mygo.json
stackSkills: mygo-usage, mygo-desktop, mygo-components
baseline: none    evidence: AGENTS.md — the canvas and its board.css are the only visual source
```

> Delivery status lives only in `docs/product/flow.md`; this section keeps no second ledger.

## 1. User stories and scenarios

### 1.0 Object model

Three words carry the whole brief; the rest of the document assumes these meanings.

**Instance.** One protocol endpoint's full runtime identity: one role, one parameter
set, one point table, one ledger, one data directory. It carries one link (a master
instance, or 101) or several links (a 104 server instance, one per connected master).
An instance is neither a connection nor a process. Its role is fixed at creation and
cannot be switched — a different role means copying the instance or deleting it.
Nothing is shared between two instances.

Three words that neighbours borrow, fixed once: **session** is one g60870 link;
**process** is one running copy of the app; **agent workspace** is the instance set
owned by an MCP endpoint, separate from the window's set. An instance's
state summarises its links: all down → `idle`, at least one `ready` → `ready`, a
failed link → `degraded`.

| Role | What it does | Where its values come from |
| ---- | ------------ | -------------------------- |
| client (master) | Connects, interrogates, reads, commands | Whatever the station under test answers — read-only panel |
| server (outstation) | Listens, answers a master | Its own point table, moved by dataset rules; the panel can force a value |

**Point table.** A set of points addressed as `category → type block → point`:

```text
category ∈ AI | DI | AO | DO      (any of the four may be absent)
  block    = { asduType, ioaFrom, ioaTo, points[] }
  point    = { ioa, name, value, quality }
```

Three rules make it a table rather than a bag of IOAs:

- Inside one category, **points of the same ASDU type must be contiguous**. AI 0–5 as
  `M_ME_NA_1` and 6–10 as `M_ME_NB_1` is valid; adding a third block 11–12 back to
  `M_ME_NA_1` is not — the type would be split in two. Blocks may not overlap inside
  a category.
- The same IOA may appear in two categories (DI 1001 and AI 1001 are different
  objects). The contiguity rule is per category, never across categories.
- **CA is not in the model.** The common address (station address, 1–65535
  in the ASDU header) belongs to the **instance**: one instance answers under one CA,
  and every point in its table is served under that address.
- **101 is one-to-one.** One link, one peer, one station address — no bus, no second
  station on the same line. Multi-drop is not modelled, so a 101 instance never has to
  demultiplex CAs.

**Dataset.** A point table plus initial values plus change rules — **one library, one
file format**. A dataset with no rules *is* a point table: what a client saves from an
interrogation is exactly such a dataset, and a server can import it and add rules.
It is *only data configuration*: importing into an instance **copies** it; editing or
deleting the library copy changes no instance, and picking up a change takes an
explicit re-import that asks first and then resets values and rule state.

### 1.1 User stories

**Slice A — instances and the two roles.**

| US-ID | Role | Wants | So that | Scenario |
| ----- | ---- | ----- | ------- | -------- |
| US1 | Protocol engineer | Run several instances at once, each with its own configuration | One machine on site runs the regression for 3 stations without reconfiguring back and forth | S1, S13, S14 |
| US2 | Commissioning / acceptance engineer | Connect as a master to the station under test, interrogate, read points and send commands | Judge whether the values and confirmations coming back are right, not just whether it connects | S2, S3, S15 |
| US3 | Device / server developer | Let the software answer another master as an outstation | Test yourself before the master exists or the device is on site | S4 |
| US4 | Device developer | Let point values change by rules | Watch for 10 minutes and verify the master receives changes and timestamps correctly, without editing values by hand | S5, S16 |
| US5 | Operator / commissioning engineer | See all AI/AO/DI/DO on one panel and edit any category in place | Check one point on site without digging through the ledger or typing commands | S11 |

**Slice B — reuse and governance.**

| US-ID | Role | Wants | So that | Scenario |
| ----- | ---- | ----- | ------- | -------- |
| US6 | Device developer | Save a set of data behaviour as a dataset and copy it into new instances | Demo the same device configuration on 3 machines maintaining one rule set | S6 |
| US7 | Commissioning engineer | Reuse connection profiles, and be stopped when a port or serial device collides | Opening several instances never yields a fake fault from two of them fighting over one port | S7 |
| US8 | Acceptance engineer | Bring the station's point table in, grouped by category and message type | See a named, typed point table instead of a string of IOA numbers | S8 |
| US9 | User | Each instance's data lands in its own directory | Find recordings and exports per instance afterwards instead of digging through same-prefix files | S12 |

**Slice C — 101 over a serial line.**

| US-ID | Role | Wants | So that | Scenario |
| ----- | ---- | ----- | ------- | -------- |
| US11 | Field commissioning engineer | Reach a field device that only has RS-485 over a 101 serial line | Verify the device from the serial port when there is no Ethernet, without building a 104 gateway first | S10 |

**Slice D — forensics, automation, agents and the shell (C1–C8).**

| US-ID | Role | Wants | So that | Scenario |
| ----- | ---- | ----- | ------- | -------- |
| US12 | Protocol developer | Read a frame down to its bytes, and replay a recording | Locate a field's offset in one frame, and reproduce a field problem from a recorded session | S17–S19 |
| US13 | Commissioning engineer | Use the full command surface — clock, counters, parameters, monitoring telegrams, manual hex | Prove more than interrogation and process commands without a second tool | S20, S21 |
| US14 | Commissioning engineer | Set link and application parameters, save them as sets, protect 104 with TLS, and reconnect automatically | Tune a connection (and secure it) without hand-editing files, and see the attempt fail for the stated reason | S22, S23 |
| US15 | Vendor / integrator | Transfer files to and from the station, and watch dual-network redundancy switch over | Ship a firmware file per segment and verify it on the station, and confirm standby takeover | S24, S25 |
| US16 | Acceptance engineer | Run a declarative plan from the command line, and let the app patrol a station unattended for hours | A regression finishes headless with a truthful exit code, and a 24 h patrol logs only failures | S26, S27 |
| US17 | Agent author | Drive the whole test loop (connect → await → command) with no window | Every step an operator could do, an agent can do too — against its own workspace, never the window's | S28 |
| US18 | User | Switch language and global settings, and read the application log | After a language switch no screen shows mixed language, and failures are explainable from the log | S29 |

All seventeen are in scope; slice A alone is already a complete demo (a master and a server
talking to each other on one machine), slice B is what makes it repeatable, slice C is
what makes it usable where there is no Ethernet. US11 covers both 101 modes — unbalanced
is the wizard default, balanced is a switch — and it stays inside the instance model:
a serial instance is one instance, and F14.2 keeps two instances off one device.

### 1.2 Scenarios

| S-ID | US-ID | Job to be done | Success criterion | Steps |
| ---- | ----- | -------------- | ----------------- | ----- |
| S1 | US1 | From nothing to two server instances running at once | Both rows listening, different endpoints, independent counters | S1.1–S1.7 |
| S2 | US2 | A master connects to the station and interrogates | After ACT_TERM the object count and elapsed time are shown and the panel is filled | S2.1–S2.5 |
| S3 | US2 | Select-then-execute one command (including an AO/DO read-back) | The point changes and both confirmations are in the ledger | S3.1–S3.5 |
| S4 | US3 | A server answers a master under test (several masters possible) | Interrogation answers by type block; a command rewrites the point and broadcasts the change | S4.1–S4.4 |
| S5 | US4 | Rules drive values | Values change on their own period and the master sees spontaneous frames | S5.1–S5.2 |
| S6 | US6 | Save a dataset and reuse it by copying | Editing the library leaves existing instances unchanged | S6.1–S6.4 |
| S7 | US7 | Reuse a profile and intercept conflicts | A colliding port or serial device is stopped at the entry | S7.1–S7.3 |
| S8 | US8 | Import the station's point table | The table is grouped by category and type block | S8.1–S8.5 |
| S10 | US11 | 101 serial to a field device | The device is selectable, the parameters settable and the interrogation answered | S10.1–S10.5 |
| S11 | US5 | Force any of the four categories in place | The value is pinned, the rule paused, and it resumes on release | S11.1–S11.3 |
| S12 | US9 | An instance's own data directory | The directory survives a restart and recordings land there | S12.1–S12.2 |
| S13 | US1 | Open an instance's workspace | The workspace appears with the instance selected | S13.1 |
| S14 | US1 | Sidebar and toolbar interactions | Every affordance appears, acts and settles | S14.1–S14.32 |
| S15 | US2 | Compare two frames field by field | Only the differing field is marked; a fifth frame is refused | S15.1–S15.3 |
| S16 | US4 | Edit a block's range, initial values and rule | The range rebuilds, a bad value is refused, the rule touches only its block | S16.1–S16.3 |
| S17 | US12 | Locate a frame's byte offset | Every field carries an offset and the tree sums to the frame length | S17.1–S17.5 |
| S18 | US12 | Record and replay a session | The replay reproduces the recording and refuses commands | S18.1–S18.3 |
| S19 | US12 | The ledger and its filters | Rows append, pause keeps the counter honest, copy is byte-exact, filters apply at once | S19.1–S19.5 |
| S20 | US13 | Clock sync and clock read | Deviation shrinks and the station time is read; a refused write states the cause | S20.1–S20.2 |
| S21 | US13 | Counters, parameters, monitoring telegram, manual hex | Read-back equals the write; counters sum per IOA; a manual frame lands byte-exact | S21.1–S21.5 |
| S22 | US14 | Link/application parameters and saved sets | K=0 refused in place; a saved set survives restart; the set in use cannot be deleted | S22.1–S22.4 |
| S23 | US14 | 104 TLS and automatic reconnect | A self-signed cert is refused unless verification is off; a dropped link returns within 30 s | S23.1–S23.3 |
| S24 | US15 | Directory, download, upload | Sizes match at each step; a checksum failure is explicit and retryable; a refusal names its cause | S24.1–S24.4 |
| S25 | US15 | Redundancy switchover | Standby takes over within 20 s; flapping stays under 3 switches/min; both planes down is one explicit failure | S25.1–S25.2 |
| S26 | US16 | A declarative plan runs and locates the failure | A failed assertion stops at that step with expected vs actual; bad syntax is found before execution | S26.1–S26.4 |
| S27 | US16 | Unattended master patrol | A 24 h run logs only deviating steps, each with its frame; a station restart is reconnected and continued | S27.1–S27.2 |
| S28 | US17 | Agent goes connect → await → command, no window | The agent's ledger fills, the window's does not; a wrong token gets 401 and executes nothing | S28.1–S28.4 |
| S29 | US18 | Language, global settings, application log | No mixed-language screen after switching; the 5th master is refused at a ceiling of 4; a protocol error lands in the log without secrets | S29.1–S29.5 |
| S30 | US12 | Row fields, change highlighting, CSV export, type mapping | An unknown type shows `0xNN`; ten identical values count 10; the CSV has 4 lines; an illegal or interleaved type is refused | S30.1–S30.6 |

State vocabulary for the step tables (the contract's `states` must be extended to
cover it): `none` · `draft` · `idle` · `starting` · `listening` · `connecting` ·
`ready` · `degraded` · `failed` · `closed`.

### 1.3 Scenario steps

**S1 · two server instances running (US1)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S1.1 | Click "new instance" | none | The wizard opens, focus on the protocol choice, "next" disabled | The entry stays enabled; a duplicate name or a taken port is caught in step 2 |
| S1.2 | Choose 104 + server | draft | Step 2 has only listen port / CA / accept parameters, **no** host field | Cancel → back to none, the list unchanged |
| S1.3 | Enter port 2404 | draft | The summary beside the port reads "2404 · free" | Taken: the field is red + "2404 is used by RTU-1", next disabled |
| S1.4 | Choose dataset "device A" | draft | Step 3's summary: "device A · 4 categories, 12 points · 3 blocks · 2 rules" | Not chosen: defaults to an empty point table, 0 points, and it can still continue |
| S1.5 | Click "save and start" | draft | A new row: RTU-2 · 104 server · listening · 2404 · 12 points | Port taken by another process: the row reads failed + the reason, and the instance stays idle |
| S1.6 | Create RTU-3 (2405) | listening | Both rows listening, their tx/rx and point counts independent | Enter 2404 → back to the conflict state of S1.3 |
| S1.7 | Row menu "duplicate" on RTU-2 | listening | The wizard opens at its last step with the name and port prefilled | Saving the same port → refused by F14.2; with 2406 → the copy keeps RTU-2's parameters and dataset and starts with an empty ledger |

**S2 · client connects and interrogates (US2)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S2.1 | Select the instance, click "connect" | idle | State connecting, the connection strip reads "handshaking · T0 30s", "connect" disabled and "disconnect" enabled | Repeated clicks do nothing; failure within 5 s → degraded + the reason |
| S2.2 | The link is up | connecting | ready, the strip shows 192.168.5.10:2404 and the elapsed time, and a STARTDT pair appears in the ledger | STARTDT unanswered: degraded "application layer not started · T1 timeout", retryable |
| S2.3 | Click "interrogate" | ready | The row reads "interrogating · waiting for ACT_CON", "interrogate" disabled | Not connected: the button is disabled and hovering explains why |
| S2.4 | ACT_CON arrives | ready | "confirmed · receiving", the point panel starts filling by IOA and type | Negative confirmation: the row turns red + the COT cause, the button recovers |
| S2.5 | ACT_TERM arrives | ready | "interrogation done · 38 objects · 1.2 s", 38 rows in the panel, ACT_TERM as the ledger's last row | No ACT_TERM: degraded "interrogation not finished", the objects received so far stay |

**S3 · select-then-execute one command (US2)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S3.1 | Click "read" on an AO row | ready | The value column fills with the read-back value, the source column reads "read-back" | Station refuses (COT 47) or times out: the last sent value is shown, source "last sent", no error dialog |
| S3.2 | Click "send" on a DO row of the panel | ready | The command drawer opens, IOA and type prefilled, the hex to be sent at the bottom | idle / not connected: the button is disabled with the reason |
| S3.3 | Enter ON, tick SBE, click "select" | ready | "selected · awaiting confirmation", the execute button becomes clickable only now | Select times out after 10 s: back to unselected + "selection expired" |
| S3.4 | Click "execute" | ready | "executed · ACT_CON positive", the row turns ON and highlights | Negative confirmation: the drawer is red + the COT cause, the value unchanged |
| S3.5 | Close the drawer | ready | The value stays, the ledger gains 4 rows (select / confirm / execute / confirm) | Execute times out: "no confirmation · T1" + retry, the UI is never locked |

**S4 · a 104 outstation answers several masters (US3)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S4.1 | Two external masters connect to the server instance one after the other | listening | The row reads "2 masters connected", the ledger labels each row A / B by connection | Malformed frame: the ledger marks it red and the instance stays up; the 17th connection: refused with the ceiling stated |
| S4.2 | Master A interrogates | listening | In A's segment: RX interrogation / TX three answer ASDUs (AI 6+5, DI 10), the status line "interrogation answered · 21 points" | An empty point table: answers an empty ASDU (0 objects), never silence |
| S4.3 | Master A sends a DO command | listening | The point turns ON and highlights, the row reads "master A write" and becomes forced; the spontaneous frame goes to A and B at once | Undefined IOA: negative confirmation COT 47, the ledger marks it red, the point table unchanged |
| S4.4 | Master B disconnects | listening | The row reads "1 master", back to listening, spontaneous frames go to A only, the rules keep running | Master B drops abnormally: the error counter rises, master A and the rules keep running |

**S5 · rules drive values (US4)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S5.1 | Click "start" | idle | starting → listening, the rules column reads "2 running" | Port taken: failed + the reason, never listening |
| S5.2 | Wait two periods | listening | DI-1 flips every 2 s: the panel value changes and the ledger gains one spontaneous frame every 2 s | No master connected: the rules still run, only the spontaneous frames are absent |

**S6 · dataset saved and copied into an instance (US6)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S6.1 | In the dataset editor pick AI, add block 0–5 → `M_ME_NA_1` | none | 6 rows in the block, IOAs 0–5 automatically, "unsaved" at the bottom | IOA overlaps an existing block of the category: marked in place |
| S6.2 | Add DI, block 1001–1010 → `M_SP_NA_1`, rule "flip every 2 s" | none | 10 DI rows, the rule column reads "flip every 2 s" | The same type is not contiguous: save disabled + "1006's `M_SP_NA_1` is split from 1002–1005" |
| S6.3 | Click "save as dataset", name it "device A" | none | The library row: "device A · 4 categories, 12 points · 3 blocks · 2 rules" | Duplicate name: confirm overwrite or rename |
| S6.4 | Create an instance copying "device A", then edit the library copy | draft → listening | The instance is unchanged with no notice — it is a copy; to update, re-import manually and confirm | Cancel the re-import: the point table and values stay as they were |

**S7 · profile reuse with conflict interception (US7)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S7.1 | Instance settings → "apply profile…" | idle | The profile library is listed; picking one fills the fields and marks "from site A" | Empty library: the entry is disabled + "save a profile first" |
| S7.2 | Apply the profile with port 2404 to a second instance | idle | Refused in place: "2404 is used by RTU-1", the fields keep their values | The same `/dev/tty.*` serial device is refused the same way |
| S7.3 | Change the port to 2405, apply again | idle | Applied, the summary updates | Saving a duplicate port: the save is refused naming the conflicting instance |

**S8 · client point table imported from the station (US8)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S8.1 | Connect to the station and interrogate | ready | The panel blocks itself by received ASDU type: `M_SP_NA_1` 1001–1010, `M_ME_NA_1` 2001–2006 | No answer from the station: the panel shows its empty state and no empty point table is built |
| S8.2 | Click "save as point table" | ready | Named and stored; the entry reads "station A · 4 categories, 38 points · 6 blocks" | 0 points: the button is disabled |
| S8.3 | Create a client instance choosing that point table | draft | The summary: "station A · AI 12 · DI 18 · DO 8" (AO is hidden when absent) | Not chosen: the panel is built dynamically from received frames |
| S8.4 | Connect and interrogate | ready | 38 rows filled by matching IOA + type; extra IOAs on the station go into "not in the point table" and are counted | Missing points on the station: the row shows "—", the row is never deleted |
| S8.5 | Import a malformed CSV | draft | "line 3: `M_XX` is not a legal DI type", the import disabled | Interleaved type blocks: "1006's `M_SP_NA_1` is split from 1002–1005", the import disabled |

**S10 · 101 serial session against a field device (US11)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S10.1 | Create an instance, choose 101 + master | none | Step 2 shows serial device / baud / data bits / parity / stop bits / link address / CA / OA / balanced mode, and **no** TCP host field | No serial device found: the drop-down is empty and reads "no serial port found; a TCP carrier is also possible" |
| S10.2 | Pick `/dev/tty.usbserial-1420` | draft | The summary reads "selected · free" | Taken by another instance: red + "used by RTU-3", next disabled |
| S10.3 | 9600 / 8 / E / 1, unbalanced, link address 1 | draft | The parameters summarise into one line, "next" enabled | An illegal combination (e.g. 0 stop bits): refused in place |
| S10.4 | Save and start | draft | The row goes connecting → ready; Class 1 / Class 2 polling appears in the ledger | The device cannot open: failed + the OS reason (busy / permission); open but unanswered: degraded "T1 timeout · no link confirmation" |
| S10.5 | Click "interrogate" | ready | The row reads "interrogating · waiting for ACT_CON", then the panel fills by category | The device answers negatively: red in the row + the reason; a checksum-error frame: the ledger marks it red and does not advance |

**S11 · force a value on any of the four categories (US5)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S11.1 | Force AI-1 to 12.5 | listening | The value pins to 12.5, source "forced", its rule reads "paused" | Out of the type's range: marked in place, not submitted |
| S11.2 | Force DI-1 | listening | The input offers only 0 / 1; after choosing 1 the row reads forced | There is no other value, so an illegal input cannot exist |
| S11.3 | Click "release force" | listening | forced disappears and the next period (≤ 2 s) resumes the rule | The rule was deleted meanwhile: the force is released and the row says the rule is gone |

**S12 · an instance keeps its own data directory (US9)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S12.1 | Change the data directory in instance settings | idle | The summary shows the new path; recordings and exports land there by default | Unwritable directory: an error in place, the old directory kept |
| S12.2 | Restart the app | none | The instance list and directories return, instances fall back to idle | Corrupt configuration: that instance is marked unusable, the others are unaffected |

**S13 · open an instance's workspace (US1)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S13.1 | Click the instance name | none | The workspace opens with the top bar visible | Instance already deleted or unusable: the workspace does not open, a notice names it |

**S14 · sidebar and toolbar interactions (US1)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S14.1 | Hover an instance row | listening | The row's actions appear | Row disabled while its instance is being deleted: no actions appear |
| S14.2 | Move off the row | listening | The row's actions hide | Keyboard focus still inside the row: actions stay until focus leaves |
| S14.3 | Hover a live connection row | ready | The connection's actions appear | Connection already closed: no actions appear |
| S14.4 | Keep hovering | ready | The subtitle yields to the action buttons | Row too narrow: the action buttons wrap instead of squeezing the subtitle |
| S14.5 | Right-click an instance row | listening | The context menu opens | Menu already open on another row: the old menu closes first |
| S14.6 | Stop the instance, then choose "delete" | listening | A confirmation is shown; once confirmed, the instance is removed | Cancel in the confirmation: nothing is deleted; deleting a running instance stops it first |
| S14.7 | Traffic flows on a connection | ready | The live indicator animates | Reduce motion is on: the indicator does not animate (S14.9) |
| S14.8 | No frame for 3 s | ready | The indicator stops animating | A new frame arrives: the indicator animates again |
| S14.9 | The OS turns on "reduce motion" | ready | The indicator does not animate | Setting turned off again: the animation resumes |
| S14.10 | Switch the view segment to "objects" | listening | The segment's value is `objects` | The objects view has no data: it shows its empty state, not a blank pane |
| S14.11 | Hover an instance row and click "stop" | listening | RTU-2's row reads `idle` | Instance already stopped: the stop button is disabled |
| S14.12 | Drag the sidebar's right edge | listening | The width stays within 200–400 | Dragged past the bounds: the width clamps at 200 or 400 |
| S14.13 | Double-click the splitter | listening | The width resets to 240 | Already 240 wide: nothing changes (the reset is idempotent) |
| S14.14 | Narrow the window below 1180 | listening | The toolbar overflow button appears | Widened past 1180 again: the overflow button disappears |
| S14.15 | Click "send" | ready | The send control reads `sending` | Not connected: the send button is disabled with the reason |
| S14.16 | ACT_CON arrives | ready | The send control reads "sent" | Negative confirmation: the cause is shown and the button returns to sendable |
| S14.17 | T1 expires with no confirmation | ready | The send control reads "retry" | Retries exhausted: a failed state with the reason, not a stuck retry |
| S14.18 | Focus an instance row and press ↓/↑, Home/End | listening | Focus moves to the next/previous instance row; Home/End jump to the first/last row | No row in that direction: focus stays where it is |
| S14.19 | Click an instance row's fold arrow | listening | The subtree folds (expanded=false); its connection rows and the "more" line hide | A leaf row without connection rows: the twist is inert |
| S14.20 | Restart the window after folding | listening | The fold is remembered; the subtree stays folded | Layout file missing or malformed: falls back to expanded |
| S14.21 | Look at the sidebar when no instance exists | none | The sidebar shows its empty-state line | — |
| S14.22 | Open an instance row below the visible list | listening | The row is scrolled into view | Already visible: no scroll |
| S14.23 | Double-click an instance row, or press F2 on it | listening | The name becomes an in-place text field | — |
| S14.24 | Type RTU-3B in the field and press Enter | listening | The row reads RTU-3B | Duplicate name: refused in place, field stays open (S14.29) |
| S14.25 | Type a new name, then move focus away | listening | The row reads the new name (RTU-3B) | — |
| S14.26 | Edit the name and press Esc | listening | The name stays RTU-3; the field closes without writing | — |
| S14.27 | Clear the name (spaces only) and press Enter | listening | The name stays RTU-3; a blank name is refused | — |
| S14.28 | Open the rename field and press Enter without editing | listening | Nothing is written; the name stays RTU-3 | — |
| S14.29 | Rename to an existing name (SITE-A) and press Enter | listening | An error is shown in place under the field; no suffix is added; editing stays open | — |
| S14.30 | Focus an instance row and press Shift+F10 or the ContextMenu key | listening | The row's context menu opens; ↑↓/Enter/Esc and focus return work | — |
| S14.31 | A station with 8 connections in the sidebar | listening | Its fold line reads "展开其余 5 个连接…" (total − 3) | 3 or fewer connections: no fold line |
| S14.32 | Click the sidebar's assets entry (list.assets) | listening | The asset library screen opens (Assets.New visible) | — |

**S15 · two frames compared field by field (US2)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S15.1 | Click "compare…" in the detail page to pin the current frame | idle | The summary reads "2 frames compared" | No frame selected: the compare entry is disabled |
| S15.2 | Pin a second frame that differs only in the time tag | idle | Only the time-tag field is marked | The two frames are identical: a notice says so instead of showing no marks |
| S15.3 | Pin a fifth frame | idle | "at most 4 frames compared at once" | At the limit already: the same notice stays (idempotent) |

**S16 · a block's range, its initial values and its own rule (US4)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S16.1 | Click "edit block" and widen the range from 1–10 to 1–12 | idle | The block label reads "12 points" | The widened range overlaps another block: refused in place, naming the block |
| S16.2 | Enter an initial value the type cannot hold | idle | Refused in place, the old value kept | A legal value: accepted and the row updates |
| S16.3 | Click "apply rule to this block" | idle | This block's points carry rules; the other block's do not | The block is empty: the entry is disabled, there is nothing to apply to |

**S17 · locate a frame's byte offset (US12)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S17.1 | Open a frame from the ledger | ready | The link-layer fields expand, each with an offset, a length, its hex and its meaning | A truncated frame: a partial tree plus the first failing offset |
| S17.2 | Expand the ASDU header | ready | Type, COT (with P/N), CA and the object count each carry an offset | The object count disagrees with the payload: the point where they diverge is marked |
| S17.3 | Expand one information object | ready | Every element expands and each quality bit is individually visible | An unknown type degrades to raw bytes, labelled unknown |
| S17.4 | Paste a frame's hex into the ad-hoc dissector | ready | The same tree appears and nothing is sent | An odd number of hex characters: flagged in place |
| S17.5 | Compare it with the original frame | ready | Only the fields that differ are marked | A fifth window: refused with the limit stated |

**S18 · record and replay a session (US12)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S18.1 | Record a two-minute session, then stop | ready | The file is written and its path is reported | Disk full: recording stops with a clear message and never drops frames silently |
| S18.2 | Open the recording and replay it | ready | The frame count matches the recording, by original timestamps | An unknown file version or a truncated tail: a warning, replay up to the last complete frame |
| S18.3 | Try a command during replay | ready | It is refused with the reason stated | Replay ends: the command controls become usable again |

**S19 · the ledger and its filters (US12)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S19.1 | Let frames arrive | ready | Each row carries timestamp, direction, type, COT, CA, IOA, length and summary | An unknown type: `0xNN` in the type column and the first 8 bytes as hex |
| S19.2 | Pause, then resume | ready | The paused counter equals the number of inserted rows and no frame is lost | Frames arriving while paused are not lost: the counter equals the rows inserted on resume; clearing asks for confirmation |
| S19.3 | Select three rows and copy as hex | ready | The clipboard holds them in arrival order and matches the original bytes | Empty selection copies the current row |
| S19.4 | Filter by CA and IOA | ready | Only matching rows remain within 100 ms (target) and the hit count is visible | Non-numeric input: flagged, the filter is not applied |
| S19.5 | Fill the ledger past its ceiling | ready | The oldest row is dropped and the dropped counter increments | Clearing asks for confirmation |


**S20 · clock sync and clock read (US13)**

> Known gap: no screen board draws the clock drawer yet; until one does, S20's steps are carried by the flow board `Flow-S20`.

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S20.1 | Synchronise the clock (station is 3 minutes off) | ready | The echoed deviation converges to ≤ 500 ms (final 120 ms) | The station refuses: the COT cause is shown on the result line |
| S20.2 | Read the station clock | ready | Station time and its difference from local are both shown | A timeout is stated; the UI never locks |

**S21 · counters, parameters, monitoring telegram, manual hex (US13)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S21.1 | Request counters (QCC freeze) | ready | Counters summarise per IOA and match each answering frame | Negative confirmation or invalid QCC: the cause is stated |
| S21.2 | Write a parameter threshold, then read it back | ready | The read-back value equals the written value | A non-parameter object is refused with the reason |
| S21.3 | Activate the parameter set (P_AC) | ready | Activation is confirmed in the result line | Timeout or negative confirmation: stated, never locked |
| S21.4 | Send one monitoring telegram in the reverse direction | ready | The frame appears in the ledger and its detail matches the constructed fields one by one | A type that cannot travel in this direction is refused in place |
| S21.5 | Paste a frame as hex and send it | ready | The ledger bytes match the input exactly | Invalid hex: refused with the failing offset named |

**S22 · link/application parameters and saved sets (US14)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S22.1 | Set K=0 and commit | draft | Rejected in place, the old value kept and nothing stored | T0 > T1 or an out-of-range field size: same refusal |
| S22.2 | Change the COT size, send a frame | ready | The ledger frame length changes accordingly | An illegal COT size: refused in place, the old value kept |
| S22.3 | Save the parameters as a named set, restart the app | idle | The set is still there with identical fields | Same-name save asks for confirmation before overwriting |
| S22.4 | Try to delete the set in use | idle | Refused; the set remains applied | A corrupt entry is marked unusable without breaking the others |

**S23 · 104 TLS and automatic reconnect (US14)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S23.1 | Connect over TLS with verification on, to a self-signed certificate | none | The connection is refused and the certificate reason is shown — the same 104 flow never starts | Handshake timeout / expired cert / SNI mismatch: the reason is named per cause |
| S23.2 | Turn verification off and connect | none | The session comes up and interrogation proceeds as plaintext | N/A (server-side TLS and mTLS stay designed, not implemented) |
| S23.3 | Drop the link with reconnect on (backoff ceiling set, initialisation replayed) | ready | Within 30 s of the network returning the session is ready again; information objects are not registered twice and frame counters do not double | Switch off: it stays closed. Server-side TLS and mTLS remain designed, not implemented |

**S24 · directory, download, upload (US15)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S24.1 | Read the directory (three files present) | ready | Three entries appear with matching sizes and last-modified | Empty directory: NO_DATA is stated. Unsupported / timeout / negative confirmation: stated per cause |
| S24.2 | Download a 2 MB file | ready | Segments transferred over total advance to completion; the local checksum matches the station's | Checksum failure: explicit, retryable. Link drop / disk full: transfer stops, memory does not grow with file size |
| S24.3 | Upload a local file the station refuses | listening | The F_LS_NA_1 cause is shown | Station storage full: stated, not silently truncated |
| S24.4 | Upload the same file again, accepted | listening | The entry is visible in the station directory with matching size | Link drop mid-transfer: the partial segment state is shown, resumable by retry |

**S25 · redundancy switchover (US15)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S25.1 | Drop the active plane (cold/warm policy) | listening | The standby takes over within 20 s and the data flow resumes; the active plane, the switch reason and the duration are shown | Repeated flapping: at most three switches per minute |
| S25.2 | Take both planes down | listening | One explicit overall failure is shown | Recovery of either plane resumes the session without reconfiguring |

**S26 · a declarative plan runs and locates the failure (US16)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S26.1 | Run a plan with a syntax error | idle | The error is reported with its position before anything executes | An unknown step type is refused by name |
| S26.2 | Run a plan whose assertion fails | ready | Execution stops at that step and shows expected versus actual | The run continues only when the operator chooses to |
| S26.3 | Run the same plan from the command line, all passing | idle | Exit code 0, headless, no display required | `-l` / `-s` / `-o` log flags accepted; `-o` replays a saved log |
| S26.4 | Run the plan with bad arguments | idle | Exit code 2, usage stated | A failed assertion from the CLI is exit code 1, never 0 |

**S27 · unattended master patrol (US16)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S27.1 | Run a 24 h patrol (interrogation + read + optional command, periodic) | ready | At the end the failure log lists only deviating steps, each with the frame that caused it; memory does not grow per iteration | A stop request finishes the current step before exiting |
| S27.2 | Restart the station mid-patrol | ready | The app reconnects and continues the plan from the next cycle | Reconnect must not double-register objects or counters |

**S28 · agent goes connect → await → command, no window (US17)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S28.1 | Connect to the agent endpoint with a wrong token | none | 401, and no tool executes | A missing token behaves identically |
| S28.2 | Agent creates an instance; the window shows nothing new | none | The agent workspace holds its own instance; the window's instance list is unchanged | Port 7700 taken: the status row says so, no random port is substituted; an unwritable token file: it does not start and says why |
| S28.3 | Agent calls connect, then await until ready | none | The await resolves per instance; the agent's ledger fills while the window ledger stays unchanged | Two agents awaiting different instances resolve independently |
| S28.4 | Agent sends a command, then reads its result | ready | One result line per command, cause byte-equal to the frame's COT; the endpoint's own workspace is torn down when the switch goes off | Non-loopback bind without TLS: startup refused (TLS/mTLS designed, not implemented) |

**S29 · language, global settings, application log (US18)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S29.1 | Switch the UI language (Chinese system, fresh start) | idle | First run is Chinese; after switching to English every screen — including error and acceptance-reason strings — is English, no mixed-language residue | A missing translation key fails the build instead of rendering the key name |
| S29.2 | Set the master ceiling to 4, connect a 5th master to the server | listening | The 5th is refused with the ceiling stated; the four connected masters are unaffected | An unwritable data root: error in place, the old value kept |
| S29.3 | Change the data root | idle | Only instances created afterwards use it; existing ones keep their own directory with a notice | A corrupt settings file: defaults restored and said so |
| S29.4 | Cause a protocol error | ready | The application log holds the frame summary and the cause, worded exactly as the UI; no token or password ever appears | An unwritable log directory: the app runs anyway and says so in settings |
| S29.5 | Fill the log file to its size limit | ready | A new file starts; the oldest beyond the kept count is removed; the last lines survive a kill | Log directory unwritable: the app runs anyway and says so in settings |

**S30 · row fields, change highlighting and CSV export (US12)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S30.1 | Display one frame of unknown type ID | ready | The type column shows `0xNN` and the summary the first 8 bytes of hex; expanded, the row matches the F3.x detail exactly | A truncated frame: red with a length-mismatch note |
| S30.2 | Send the same value ten times | listening | The change count reads 10 and only the first arrival highlighted | An identical repeat only increments the count |
| S30.3 | Export a three-row table to CSV | listening | The file has four lines (fixed header first) and every column matches the UI; timestamps are RFC 3339 | An empty table writes only the header |
| S30.4 | Export to an unwritable target | listening | An explicit error; no half-written file | The existing file is left untouched and the error names the path |
| S30.5 | Define a block whose type is illegal for its category (`M_SP_NA_1` inside AI) | idle | Refused with the legal types listed | An IOA beyond the instance's IOA width: refused in place; a missing category is not an error |
| S30.6 | Make one AI type interleaved (7 back to `M_ME_NA_1` between `M_ME_NB_1` 6–10) | idle | Save refused naming IOA 7 | DI 1001 and AI 1001 together: allowed (different categories may share an IOA) |

### 1.4 Slices not decomposed yet

_None left._ C1 landed as S17–S19 (US12); C2 as S20–S21 (US13); C3 as S22–S23
(US14); C4 as S24–S25 (US15); C5 as S26–S27 (US16); C6 as S28 (US17); C7 and C8
folded into S29 (US18) and S30 (US12) — S30 also carries the two orphans with no
slice: F2.2 (row fields) and F13.6 (type mapping and contiguity). Every F-ID is
therefore reached by at least one scenario step or carries a written noDesign
reason in the contract; closing that gap is what let 01 go back to `done`.

## 2. Atomic features

> Numbers inside acceptance lines are targets, not gates; §5 lists them. Behavioural literals are not targets: a count of 10 (F5.2), a 4-frame compare limit (F3.4), exit codes 0/1/2 (F8.2), HTTP 401 (F11.12) and a master ceiling of 4 (F9.6) are asserted literally in the contract's `expect`.
> A block marked `Status: designed, not implemented` is specified here but not built yet; every other feature is current.

Every feature in groups L–N carries a `Story:` line and is covered by a scenario
above. A feature without a `Story:` line is a known gap listed in section 1.4.

### A. Connection and parameters

**F1.1 104 plain session**

- Input/trigger: host:port + CA, press connect → TCP handshake, STARTDT/STARTDT_CON, optional clock sync → session reaches ready and the connection bar shows endpoint and state.
- Acceptance: given a reachable 104 station when connecting then the state reaches ready within 3 s and the ledger shows the STARTDT act/con pair.
- Depends on: — | Non-happy paths: host unreachable (error within 5 s, no hang), port refused, STARTDT unanswered (T1 timeout), CA outside 1..65535.

**F1.2 104 TLS session**

- Input/trigger: TLS switch + verification mode (system CA / custom PEM / none) + SNI → same 104 flow after the handshake.
- Acceptance: given a self-signed certificate when verification is on then the connection is refused with the certificate reason; when verification is off then it connects.
- Status: client-side TLS is implemented; server-side TLS and mTLS are designed, not implemented. A server instance presents its own certificate, and with a client CA configured it requires a client certificate.
- Depends on: F1.1 | Non-happy paths: handshake timeout, expired certificate, SNI mismatch.

**F1.3 101 session (serial or TCP carrier, unbalanced or balanced)**

- Story: US11 (serves US2, US3)
- Input/trigger: choose the carrier (device, baud, data bits, parity, stop bits) or a TCP wrapper, plus CA and OA; choose the mode → unbalanced polls from the master, balanced lets either side initiate. The device list refreshes on hot-plug without reopening the dialog.
- Acceptance: given unbalanced when interrogating then Class1/Class2 polling is visible during the answer; given balanced when two consecutive frames are sent then the FCB flips on each new frame (frame 1 = 1, frame 2 = 0) and does not flip on a retransmission of the same frame; given a device is plugged in while the panel is open then it appears in the list without a restart. The carrier is one acceptance axis, not two: the serial acceptance set also runs unchanged over the TCP wrapper, plus one end-to-end pass to prove it.
- Depends on: — | Non-happy paths: device busy, device missing, baud mismatch (framing-error counter rises), address conflict, device removed mid-session (state goes closed, not stuck).

**F1.4 Link and application parameter editing**

- Input/trigger: edit K/W/T0/T1/T2/T3, OA, COT/CA/IOA sizes, 101 poll interval / DIR bit / own address / default slave address → validated in place, applied on commit.
- Acceptance: given K=0 when committing then it is rejected in place and not stored; given a changed COT size when sending then the frame length in the ledger changes accordingly.
- Depends on: F1.1 or F1.3 | Non-happy paths: contradictory combinations (T0 > T1) rejected, field sizes outside the standard range rejected.

**F1.5 Parameter sets: save / load / delete**

- Input/trigger: name and save the current parameters, load or delete them; built-in templates (104 default, 101 9600 8E1, ...).
- Acceptance: given a saved set when restarting the app then it is still there with identical fields; given deleting the set in use then it is refused.
- Depends on: F1.4 | Non-happy paths: same-name overwrite needs confirmation; a corrupt entry is marked unusable without breaking the others.
- Reuse (2026-12-02): one saved set can be applied to any instance, before or after creation (F14.1). F14.2 rejects a set that would put two live instances on one TCP port or one serial device.
- Storage: one JSON file per set in the OS configuration directory — macOS `~/Library/Application Support/iecscope/`, Windows `%AppData%\iecscope\`, Linux `~/.config/iecscope/`. Writes are atomic (temp file plus rename), so an interrupted save never leaves a half file.
- Upgrade safety: file carries a version; unknown fields are preserved, so load-then-save loses nothing.

**F1.6 Connection state and layered diagnosis**

- Input/trigger: state machine idle → connecting → initialising → ready / degraded / closed; on failure the failing layer is named (TCP / link / application).
- Acceptance: given the peer process is killed when the state changes then it shows closed and says whether the link or the application failed; given an interrogation is refused then it shows degraded with the negative cause.
- Depends on: F1.1 / F1.3 | Non-happy paths: repeated failures collapse into one summary line instead of flooding.

**F1.7 Automatic reconnect**

- Input/trigger: switch + backoff ceiling + whether the initialisation sequence is replayed.
- Acceptance: given a dropped link when the network returns then it is ready again within 30 s; given the switch is off then it stays closed.
- Depends on: F1.6 | Non-happy paths: reconnect must not register information objects twice or double the frame counters.

### B. Telegram ledger

**F2.1 Live telegram list**

- Input/trigger: every frame is appended on arrival, virtual scrolling.
- Acceptance: given 100 000 rows when frames keep arriving then appending and scrolling stay interactive (budget: < 16 ms per frame; measured value recorded).
- Depends on: — | Non-happy paths: full ledger → F2.7.

**F2.2 Row fields and summary**

- Input/trigger: every row shows millisecond timestamp, direction, type name, COT, CA, IOA, length, summary.
- Acceptance: given an unknown type ID when displayed then the type column shows `0xNN` and the summary the first 8 bytes of hex; given the same frame when expanded then it matches the F3.x detail exactly.
- Depends on: F2.1 | Non-happy paths: truncated frame marked red with a length mismatch note.

**F2.3 Pause / resume and follow-tail**

- Input/trigger: paused frames only raise a counter; resuming inserts them in one go.
- Acceptance: given a 30 s pause when resuming then the counter equals the number of inserted rows and no frame is lost.
- Depends on: F2.1 | Non-happy paths: N/A.

**F2.4 Selection and multi-format copy**

- Input/trigger: select one or several rows, copy as hex, space-separated, `0x` prefixed, C array, JSON.
- Acceptance: given three selected rows when copying as hex then the clipboard holds them in arrival order and matches the original bytes.
- Depends on: F2.1 | Non-happy paths: empty selection copies the current row.

**F2.6 Filter form (quick and advanced)**

- Input/trigger: CA, IOA, COT, a set of type IDs, and categories (monitoring / process command / system command / parameter / file); criteria combine with AND. Typing CA and/or IOA filters immediately; clearing restores everything.
- Acceptance: given category=monitoring and COT=spontaneous both checked then only frames satisfying both remain; given nothing checked then nothing is filtered; given CA=1 typed when the input settles then within 100 ms (target) only CA=1 remains and the hit count is visible.
- Depends on: F2.1 | Non-happy paths: non-numeric input is flagged and the filter is not applied; a frame that fails to decode is never silently dropped — it is kept and marked undecodable.

**F2.7 Clear and capacity ceiling**

- Input/trigger: configurable ceiling (default 50 000, configurable above 100 000); overflow drops the oldest and accumulates a dropped counter.
- Acceptance: given a ceiling of 50 000 when the 50 001st frame arrives then the oldest row disappears and the status bar dropped counter increments.
- Depends on: F2.1 | Non-happy paths: clearing needs a confirmation.

**F2.8 Recording to disk**

- Input/trigger: writes frames live, rotates by size or duration, reports the path on stop. Uses the g60870 `capture` file format.
- Acceptance: given a two-minute recording when stopped then the file replays completely in F2.9 with an identical frame count.
- Depends on: F2.1 | Non-happy paths: disk full → recording stops with a clear message and never drops frames silently.

**F2.9 Open a recording for replay**

- Input/trigger: open a recording, replay by the original timestamps, pause and seek.
- Acceptance: given a replay in progress when a command is attempted then it is refused with the reason stated.
- Depends on: F2.8 | Non-happy paths: unknown file version or truncated tail → warning, replay up to the last complete frame.

### C. Frame dissection

**F3.1 Link-layer dissection**

- Input/trigger: 104 expands APCI (I/S/U, send sequence, receive sequence); 101 expands FT1.2 (control-field bits, address, checksum).
- Acceptance: given any frame when opened then every field carries an offset, a length, its hex and its interpretation, and the offsets sum to the frame length.
- Depends on: g60870 #68 | Non-happy paths: truncated frame → partial tree plus the first failing offset.

**F3.2 ASDU header dissection**

- Input/trigger: type ID, SQ, object count, COT (with P/N, TEST, ORIGIN), CA, time-tag presence.
- Acceptance: given a COT with P/N set when displayed then P/N is separately visible and positive/negative is distinguishable.
- Depends on: F3.1 | Non-happy paths: object count disagreeing with the payload marks where the two diverge.

**F3.3 Information object and element dissection**

- Input/trigger: per IOA, per element (SIQ / DIQ / QDS / CP56Time2a / setpoint …).
- Acceptance: given a frame with eight single points when opened then each IOA expands and each quality bit is individually visible.
- Depends on: F3.2 | Non-happy paths: unknown type degrades to raw bytes, labelled unknown.
- Time tags: CP56Time2a is shown in **UTC** by default, with a display-only conversion to local time or an explicit offset. Conversion never changes the raw bytes.

**F3.4 Side-by-side detail comparison**

- Input/trigger: up to four detail windows; fields on the same path are marked where they differ.
- Acceptance: given two frames differing only in the time tag when compared then only the time-tag field is marked.
- Depends on: F3.3 | Non-happy paths: a fifth window is refused with the limit stated.

**F3.5 Ad-hoc hex dissection**

- Input/trigger: paste arbitrary bytes, get the layered tree immediately, nothing is sent.
- Acceptance: given a valid frame's hex when pasted then the tree matches the dissection of that frame; given invalid input then the first failing offset is marked.
- Depends on: F3.1–F3.3 | Non-happy paths: empty input, an odd number of hex characters → flagged in place.

### D. Command centre

**F4.1 Station interrogation**

- Input/trigger: choose QOI (station / group 1–16) → send C_IC_NA_1, show ACT_CON, the data frames and ACT_TERM.
- Acceptance: given a ready session when interrogating then after ACT_TERM the object count and the elapsed time are shown and the data has landed in F5.1.
- Depends on: F1.6 | Non-happy paths: negative confirmation shows the COT cause; a timeout is stated and never locks the UI.

**F4.2 Read request**

- Story: US2 (serves US5)
- Input/trigger: one IOA, `C_RD_NA_1`, current value returned. The AO/DO rows of a client panel call it on open and on demand.
- Acceptance: given a known IOA when reading then value and quality are shown and the row's source column reads "read-back"; given a refusal or a timeout then the row keeps the last sent value with source "last sent" and no error dialog; given a nonexistent IOA then the unknown-address cause appears in the row, not as a popup.
- Depends on: g60870 #64 | Non-happy paths: timeout, negative cause, a point type that cannot be read.

**F4.3 Clock synchronisation**

- Input/trigger: write the time tag (local clock or a typed value) or read the station clock — `C_CS_NA_1`, time tag CP56Time2a (7 bytes).
- Acceptance: given a station clock 3 minutes off when synchronising then the echoed deviation converges to within 500 ms (CP56Time2a resolution is 1 ms; 500 ms absorbs one echo round) within 2 echo rounds, and the final echoed deviation reads ≤ 500 ms; given reading the clock then station time and its difference from local are both shown.
- Depends on: — | Non-happy paths: station refuses → cause shown; DST boundaries do not crash.

**F4.4 Process commands: single / double / regulating step / setpoint**

- Input/trigger: pick the type and CA/IOA, enter the value and QU/QL (normalised / scaled / short float); the hex to be sent is shown before sending.
- Acceptance: given one send per type when issued then each is positively confirmed and the matching point in F5.1 changes.
- Depends on: — | Non-happy paths: value out of range, IOA out of range, type/target mismatch rejected in place.

**F4.5 Select-Before-Execute**

- Input/trigger: select → await ACT_CON → execute; direct-execute mode can be enabled.
- Acceptance: given SBE mode when only execute is sent then it is refused with "select first"; given a select that timed out when executing then it is refused.
- Depends on: F4.4 | Non-happy paths: a select and execute naming different objects is refused.

**F4.6 Command result reporting**

- Input/trigger: one result line per command — success / negative (with COT cause) / timeout — linking back to the frame.
- Acceptance: given a refused command when reading the result then the cause matches the COT of that frame in the ledger exactly.
- Depends on: F4.1–F4.5 | Non-happy paths: consecutive results are kept in time order and never overwrite each other.

**F4.7 Counter interrogation**

- Input/trigger: QCC (freeze / request / reset) → C_CI_NA_1, collecting the counter values across frames.
- Acceptance: given a multi-frame answer when finished then counters are summarised per IOA and match each frame.
- Depends on: g60870 #65 | Non-happy paths: negative confirmation, invalid QCC.

**F4.8 Parameter read, write and activation (110–113)**

- Input/trigger: write P_ME_NA/NB/NC, read them back, activate/deactivate with P_AC_NA_1.
- Acceptance: given a written threshold when read back then the value matches; given a non-parameter category object then it is refused with the reason.
- Depends on: g60870 #66 | Non-happy paths: negative confirmation, timeout.

**F4.9 Monitoring telegram in the reverse direction**

- Input/trigger: pick a monitoring type + CA/IOA + COT + value/quality/time tag and send it to the station.
- Acceptance: given one M_SP_TA_1 when sent then the frame appears in the ledger and its detail matches the constructed fields one by one.
- Depends on: g60870 #63 | Non-happy paths: a type that cannot travel in this direction is refused.

**F4.11 Manual hex send**

- Input/trigger: paste a frame as hex text → layered preview → send it exactly as written.
- Acceptance: given a valid frame when sent then the ledger bytes match the input exactly; given invalid manual hex then sending is refused with the failing offset named.
- Depends on: F3.1–F3.3 | Non-happy paths: odd number of hex characters, length over the ceiling.

### E. Information object view

**F5.1 Per-instance point panel, grouped by category and type**

- Story: US5 (serves US2, US3, US8)
- Input/trigger: one panel per instance; tabs by category AI / AO / DI / DO, showing only the categories the instance has data for; inside a category, grouped by type block (F13.6), ascending by IOA inside a block. Columns = name / IOA / type / value / **source** / quality / timestamp / COT / update count; quality expands into individual bits. Timestamps are UTC by default; conversion changes the display only (same as F3.3).
- Value source: source ∈ interrogation / spontaneous / read-back (F4.2) / last sent / rule / forced / master write. The AO/DO rows of a master instance read back first, and show the last sent value marked "last sent" when that read fails; the AI/DI of a server instance show the rule or force source.
- Acceptance: given a finished interrogation when the panel opens then each category has one table and each block one section heading, and the row count matches the ledger's object count; given a quality bit is set then that bit reads true; given the instance only configured DI and DO then the AI / AO tabs are not rendered; given switching instances then the panel keeps no row of the previous instance.
- Depends on: g60870 #71 | Non-happy paths: an empty table shows an empty state ("no data yet — interrogate or start first"), never a blank panel.

**F5.2 Change highlighting**

- Input/trigger: a value change highlights the row for a few seconds; a repeated identical value only increments the count.
- Acceptance: given the same value sent ten times when observed then the count is 10 and only the first arrival highlighted.
- Depends on: F5.1 | Non-happy paths: N/A.

**F5.3 CSV export**

- Input/trigger: export the current table with a fixed header, RFC 3339 tags, optional UTF-8 BOM.
- Acceptance: given a three-row table when exported then the file has four lines and every column matches the UI; given an empty table then only the header is written.
- Depends on: F5.1 | Non-happy paths: unwritable target → explicit error and no half-written file.
- Scope: CSV only for now; no spreadsheet format.

**F5.4 Manual force and master write-back (server instances only)**

- Story: US5 (serves US4)
- Input/trigger: the inline "force" action → enter a value; the value is validated against the point's type. A server can force **all four categories**: AI changes the analogue value, DI manufactures a single-point change, AO changes the setpoint, DO manufactures a command state.
- Batch scope: the UI can submit a multi-selection at once, but **the protocol has no batch command** — an ASDU whose `iec.TypeID.IsCommand()` (45–69) allows exactly one information object and forbids the SQ bit (`asdu.go:50`); SQ only applies to consecutive IOAs in the monitoring direction. So a batch force is N independent operations, one per point, and its result is N independent spontaneous frames (COT 3, one per point). Force itself is not a protocol message: it is a local action that triggers a spontaneous frame through `SetPoint` (`sim/rules.go:377`).
- Batch limits: validate grouped by point type before submitting; if any value is out of range nothing is submitted and the offending row is named. No partial submit (the same rule as the CSV import in F5.5).
- Behavior: a force detaches the point from its rule, marks it `forced` and pins the value; the rule keeps running for the other points and skips this one. **A master command to DO/AO equals an automatic force**: the value is written, the source reads "master X write", and the rule no longer overrides it; only a manual release returns it to the rule — otherwise the 2 s flip would wipe out the command just sent and nothing could be tested in the field. A value change is sent to every connected master (COT 3); an unchanged value is not sent.
- Acceptance: given a DI point with a "flip every 2 s" rule forced to 1 when observed for 60 s then it stays 1 and the ledger holds no spontaneous frame for it (the value never changed); given 3 points of the same type multi-selected when forced in one batch then the ledger gains 3 spontaneous frames (not one multi-object frame), and one out-of-range point means none are sent and that row is named; given an AI / AO / DO row when forced then the input is validated by type (DI offers 0/1 only, AI/AO a number and its range) and all four categories can submit; given a release then the next flip (≤ 2 s) resumes; given a master command writes DO while its rule is flipping it then the value keeps the command value, the row reads "master A write" and the rule shows "paused"; given a master instance (client) then the panel has no force entry, only DO/AO dispatch, and AI/DI rows say "the value is decided by the station under test".
- Depends on: F5.1, F13.2 | Non-happy paths: an out-of-range value is marked in place and not submitted; on a read-only point (master instance) the entry does not exist rather than being disabled.
- Deferred (registered 2026-12-11): the batch toolbar (multi-select force/dispatch/clear drawn on Objects-A) is not yet implemented; single-point force and master write-back auto-force are delivered. The batch entry is deferred to its own sprint — the selection model and the grouped-validation UX still need design. The board keeps the pill bar drawn but marked planned; the acceptance clauses above stay in force and are not deleted.

**F5.5 Point table = a dataset without rules: save and client import**

- Story: US8 (serves US2, US6)
- Input/trigger: three sources — ① the station's interrogation result, "save as point table"; ② an instance's dataset on this machine (a copy); ③ a CSV import. Same structure as F13.6: category → type block → point.
- Output/state: **there is no second library**. A point table is a dataset with no rules, stored in the same library as datasets with rules (F13.3); the entry reads "name · categories and points · blocks · rules", marked "point table only" when the rule count is 0. Creating a client instance, or importing a point table later, binds a copy.
- Acceptance: given 3 ASDU types received by interrogation when saved then the entry enters the dataset library with 0 rules and its IOA ranges match the ledger frame by frame; given a rules-free point table imported into a server instance then it starts and answers, but its values do not change (no rules); given an import into a client then the panel groups by block and shows "—" while disconnected; given an IOA outside the table appears on the station then it goes into a "not in the point table" group and is counted, never silently dropped; given an IOA in the table is missing on the station then the row stays and shows "—".
- Depends on: F5.1, F13.3, F13.6 | Non-happy paths: the save entry is disabled at 0 points; an illegal CSV type or an interleaved block → the line number and IOA are named and the whole file is rejected (no partial import).

### F. File transfer

**F6.1 Directory read**

- Input/trigger: send the directory request; list name / size / last modified.
- Acceptance: given three files when reading then three entries appear with matching sizes; given an empty directory then NO_DATA is stated.
- Depends on: g60870 #67 | Non-happy paths: unsupported by the station, timeout, negative confirmation.

**F6.2 File download**

- Input/trigger: pick a directory entry → segment-wise download to disk, showing segments transferred over total.
- Acceptance: given a 2 MB file when the download completes then the local checksum matches; given a checksum failure then it fails explicitly and can be retried.
- Depends on: F6.1 | Non-happy paths: link drop mid-transfer, disk full, memory must not grow with file size.

**F6.3 File upload**

- Input/trigger: pick a local file → segment-wise upload.
- Acceptance: given the station refuses when uploading then the F_LS_NA_1 cause is shown; given success then the entry is visible in the station directory with matching size.
- Depends on: F6.1 | Non-happy paths: link drop mid-transfer, station storage full.

### G. Redundancy

**F7.1 Dual-network redundancy session and switchover observation**

- Input/trigger: two endpoints + a policy (cold / warm standby); shows the active plane, the switch reason and the switch duration.
- Acceptance: given the active plane drops when the switch triggers then the standby takes over within 20 s and the data flow resumes; given flapping when switching repeatedly then no more than three switches per minute.
- Depends on: F1.1 | Non-happy paths: both planes down → an explicit overall failure.

### H. Automation

**F8.1 Declarative test plan execution**

- Input/trigger: a YAML plan whose steps are connect / send / wait / assert / delay; execution shows each step's result and duration.
- Acceptance: given a plan whose assertion fails when executed then it stops at that step and shows expected versus actual.
- Depends on: the send abilities of F1–F4 | Non-happy paths: a syntax error is reported with its position before execution starts; an unknown step type is refused by name.

**F8.2 Command-line run and exit codes**

- Input/trigger: `iecscope run plan.yaml`, exit code 0 / 1 / 2; `-l` log level, `-s` save log, `-o` load log.
- Acceptance: given everything passes when run then exit code 0; given any failed assertion then 1; given bad arguments then 2.
- Depends on: F8.1 | Non-happy paths: must run headless with no display and never require the GUI.

### I. Shell and usability

**F9.1 Menu bar and shortcuts**

- Input/trigger: File / Connection / Telegrams / Commands / View / Help; every action is reachable from the menu and its shortcut is shown there.
- Acceptance: given any UI action when looking at the menu then an equivalent entry exists; given keyboard only then the main flow — new instance (S1.1–S1.5), connect and interrogate (S2.1–S2.5), one command end to end (S3.2–S3.4), and open the point panel (S2.4) — can be completed, with every control reachable in reading order.
- Depends on: — | Non-happy paths: unavailable actions are greyed out with the reason (e.g. not connected).

**F9.2 Status bar and statistics**

- Input/trigger: connection state, frames sent/received, error/timeout counts, ledger rows, dropped count.
- Acceptance: given one interrogation when it completes then the frame counter delta equals the number of new ledger rows.
- Depends on: F1.6, F2.1 | Non-happy paths: counters are 64-bit.

**F9.3 Theme and layout persistence**

- Input/trigger: light/dark follows the system; pane widths, window size and column widths are remembered; a reset is offered.
- Acceptance: given an adjusted layout when restarting then it is restored; given reset then defaults return without losing connection parameters.
- Storage: same OS configuration directory as F1.5, a single layout file; a malformed file falls back to defaults instead of refusing to start.
- Depends on: — | Non-happy paths: a monitor change leaving the window off-screen pulls it back into view.

**F9.5 Bilingual interface (English / Simplified Chinese)**

- Input/trigger: the UI follows the system locale on first run, and the language is switchable in settings; all product strings live in ICU catalogs, no literal user-facing string in code.
- Acceptance: given a Chinese system when starting fresh then the UI is Chinese; given switching to English then every screen, including error and acceptance reason strings, is English with no mixed-language residue; given a missing key then the build fails rather than rendering a key name.
- Depends on: — | Non-happy paths: an untranslated new string must break the check, not ship silently.

**F9.6 Global settings**

- Story: US9 (serves US1)
- Input/trigger: the settings window has five pages (see `skeleton.md` §5.1) and holds no business items (point tables, datasets and protocol parameters belong to per-instance settings, F9.7, in a drawer): 网络 (connection: **104 server master ceiling, 1–64, default 16**, reconnect backoff), 数据与时标 (data and time tags: data root, ledger ceiling, logging), 录制 (records: file ceiling), 外观与语言 (appearance: language, theme, applied on 保存）, Agent 访问 (agent access: endpoint, token, allow commands).
- Acceptance: given the master ceiling is 4 when a 5th master connects to the server then it is refused with the ceiling stated and the 4 connected ones are unaffected; given the data root is changed then only instances created afterwards are affected, existing ones keep their own directory with a notice; given a corrupt settings file then defaults are restored and said so; given the settings child window and the main window on screen together then they share one theme source — under an explicit light/dark choice the child's frame and content both follow it, and under 跟随系统 the frame follows the OS while the content mirrors `Dark` in the same frame — verified on a real machine with both windows on screen, a single-window Tester frame never counts (P0, 2026-12-13).
- Depends on: F9.3, F9.5 | Non-happy paths: an unwritable root → an error in place, the old value kept.

**F9.7 Per-instance settings**

- Story: US9
- Input/trigger: instance settings: data directory (default `root/inst-<n>/`, decoupled from the display name, renaming does not move it), ledger ceiling override, dataset binding and re-import, applying a connection profile; the data directory's size is shown and it can be opened in the file manager.
- Acceptance: given a custom directory then this instance's recordings and exports land there by default and survive a restart; given a rename then the directory does not change; given the custom directory is cleared then the default returns; given an unwritable directory then an error in place and the old directory is kept; given recordings in the directory then nothing there is deleted automatically.
- Depends on: F9.6, F12.1 | Non-happy paths: a deleted directory → a notice at startup and a red mark in settings; never a silent switch elsewhere.

**F9.8 Application log**

- Story: US2 (serves US1)
- Input/trigger: every run writes a log file under the data root (`log/iecscope-<date>.log`), rotated by size and keeping a bounded number of files, at a level set in the settings (default `info`).
- Acceptance: given a protocol error when it happens then the log holds the frame summary and the cause with the same wording as the UI; given the file reaches its size limit then a new file starts and the oldest beyond the kept count is removed; given a token or a password then it never appears in the log; given the app is killed then the last flushed lines survive.
- Depends on: F9.6 | Non-happy paths: an unwritable log directory → the app runs anyway and says so in settings, never silently.

**F9.9 Accessibility**

- Input/trigger: no separate screen: keyboard reach, focus order, contrast, state not by colour alone, reduced motion and scaling apply across the window.
- Acceptance: given the whole window when navigating by keyboard only then every control is reachable in reading order with a visible focus; given a status shown by colour then it also carries text or shape; given the OS "reduce motion" setting then animations stop; given a larger font or DPI level at 1080×720 then nothing clips.
- Depends on: F9.1, F9.2 | Non-happy paths: a control with no accessible name fails the L0 test, not the user.

### J. Simulation

**F10.1 Outstation simulation**

- Story: US3 (serves US4, US5)
- Input/trigger: an instance with the server role listens. Its point table comes from a dataset copy (F13.4), and its accept parameters (K/W/T0–T3, CA, OA) come from the instance configuration; 104 uses TCP/TLS, 101 a serial or TCP carrier (F1.3).
- Answer policy: one ASDU per type block, ascending by IOA inside a category; categories that were never configured are not answered; each connection handles its own interrogation and timeouts; a command writes a point → the value changes → a spontaneous frame (COT 3) goes to **every** connected master; clock sync and counters follow g60870's defaults.
- Multiple masters: **104 only**. One 104 server instance can be connected by several masters at once (the ceiling is a setting, default 16, and a further connection is refused with the ceiling stated); each connection has its own link, polling and timeout counters; there is one point table and one rule set, and a value change is broadcast to every connected master. **101 is one-to-one**: the server accepts one master, and a second connection is refused with "101 is point-to-point".
- Self-loop: a master instance on the same machine can connect to a local server instance, with fully isolated ledgers and parameters; this is also the e2e base.
- Acceptance: given a configured point table when an external master interrogates then each type block is one ASDU with matching object counts and IOA order; given two masters connected at once then each is shown independently, the ledger labels the source per connection, and both can interrogate; given master A sends a command then the point value changes and the spontaneous frame reaches both A and B; given a local master connects to a local server then the interrogation completes and neither ledger holds the other's frames; given two instances run at once then changing one's parameters does not affect the other.
- Acceptance (answer policy): given AI (0–5 `M_ME_NA_1`, 6–10 `M_ME_NB_1`) and DI (1001–1010 `M_SP_NA_1`) configured when interrogated then 3 answer ASDUs with 6 / 5 / 10 objects, IOA ascending; given no AO/DO configured then those categories are absent from the answer and no error is raised; given a 104 server with two masters when one sends a command then both receive the spontaneous frame, each recorded in its own ledger segment; given a 101 server with one master then a second connection is refused as point-to-point; given one master disconnects then the other continues and the rules keep running; given an undefined IOA then a negative confirmation with COT 47.
- Depends on: g60870 `station.Outstation`, F13.2 | Non-happy paths: no point table → an empty ASDU, not silence; a malformed frame from a master → logged and dropped, the instance stays up; a taken listen port → a named error; a connection during server startup → retried, never stuck; a master asking for an unconfigured group → an empty ASDU, not a negative confirmation.

**F10.2 Master simulation (unattended patrol)**

- Input/trigger: the app acts as a master against a station under test, running a repetition of interrogation + read + optional command with a period, unattended over hours.
- Acceptance: given a 24 h patrol when it finishes then the failure log lists only the steps that deviated, each with the frame that caused it; given the station restarts mid-patrol then the app reconnects and continues the plan.
- Depends on: F1.7, F4.1, F4.2 | Non-happy paths: the patrol must not grow memory per iteration; a stop request finishes the current step before exiting.

### K. Agent access (MCP)

The contract with an agent is not "the GUI with fewer buttons". Three properties
carry it: the server waits for the answer instead of making the agent sleep, every
read is bounded and resumable by cursor, and every failure is a code plus a layer
rather than a sentence. Without them an agent cannot tell a slow station from a
wrong one, and its tests are flaky by construction.

The tool set is the test loop, not the window's feature list: instances and
sessions, bounded reads, await, control, plans, recording, simulation and audit.
Dataset management, file transfer and redundancy are desktop-only (see Non-goals).

**F11.1 MCP server over stdio**

- Input/trigger: `iecscope mcp [--allow-control] [--workspace dir] [--audit path]`, launched by an MCP client over stdio.
- Behavior: answers `initialize` / `tools/list` / `tools/call` and honours `notifications/cancelled`; stdout carries protocol only and every log line goes to stderr; the server instructions state the read-only default and the await-first workflow. The endpoint owns an agent workspace: every tool takes an optional `instance` (default: the selected one), and one call at a time runs per instance.
- Output/state: serverInfo name and version; a tool list with a JSON Schema and `readOnlyHint`/`destructiveHint` per tool; the process outlives many calls and exits when stdin closes.
- Acceptance: given a client when it initialises then name, version and capabilities come back and `tools/list` covers every tool with a schema; given a malformed JSON-RPC line when sent then an error response returns and the process survives; given the whole run when every stdout line is parsed then each one is valid JSON-RPC (a test scans all of them, not a sample); given a blocked await when a cancellation arrives then it returns `cancelled` within 200 ms.
- Depends on: — | Non-happy paths: stdin closes mid-call → the in-flight action is cancelled and the session closed; unknown method → `-32601`; a second `initialize` → refused.

**F11.2 Session tools**

- Tools: `instance_list`, `instance_create(role, addr?)`, `instance_select(name)`, `instance_close(name)`, `connect(addr, ca, profile, tls, timeout)`, `configure(params)`, `disconnect`, `session_status`.
- Behavior: `configure` takes the F1.4 parameter set (K/W/T0–T3, OA, COT/CA/IOA widths, 101 carrier and link-address width) and validates field by field; `session_status` returns state, endpoint, CA, tx/rx, dropped count and the applied widths. The cause of a failure arrives on the call that failed, not on a later status. Every tool takes `instance` (default: the selected one); an unknown instance fails `unknown_instance`.
- Acceptance: given the loopback outstation when connecting then the state is `ready` with the endpoint and CA echoed and the elapsed time under the timeout; given a closed port then code `connect_refused`, layer `tcp`, `retriable` true, and the next status is still `closed` rather than stuck connecting; given already connected when connecting again then `already_connected` names the current endpoint and no second link opens; given K=0 when configuring then `invalid_param` names `k`; given a changed COT width when the next frame is sent then its ledger length changes; given two disconnects then the second succeeds with state `closed`.
- Depends on: — | Non-happy paths: addr without a port, CA outside 1..65535, TLS verification failure with the certificate reason, `connect` while a plan runs → `busy`.

**F11.3 Bounded read tools**

- Tools: `ledger(since, limit, dir, ca, ioa, cot, type)`, `frame(seq)`, `objects()`, `counters()`, `results(since)`.
- Behavior: pages by `seq` cursor, `limit` defaults to 50 and is capped at 200 (a larger value is clamped and the applied value echoed); `frame` returns the flat field records of F3.1–F3.3 (path/offset/length/hex/meaning) plus `raw`.
- Acceptance: given a full ledger (50 000 rows by default) when reading with `limit=50` then exactly 50 rows ascend with a `next` cursor and the `dropped` count; given that cursor when paging on then the next 50 follow with no gap and no duplicate; given a frame with eight single points when opened then every IOA and every quality bit is present and the offsets are contiguous and sum to the length; given a `seq` already evicted then `evicted` names the retained range; given an undecodable frame when read then it is returned marked `undecodable` with its raw hex and never omitted.
- Depends on: — | Non-happy paths: `seq=0` or unknown, `limit=0` takes the default, a filter with no hit returns an empty array and a total of zero rather than an error.

**F11.4 Await: the server holds the wait**

- Tool: `await(condition, timeout, since)`, with three condition kinds: an object or counter (`ioa` plus a comparison), a frame predicate (`dir`/`type`/`cot`/`ioa`/`summary_contains`), and a connection state (`ready`/`closed`/`degraded`).
- Behavior: the server blocks and polls internally, then returns the first match with the `seq` that satisfied it, or `deadline` carrying the last observed state and the time waited so the agent can diagnose instead of retrying. One waiter per instance; waits on different instances run in parallel.
- Acceptance: given a command that changes a point when awaiting the new value then it returns within 200 ms of the change with `matched_seq`; given a station that never changes then `deadline` at T ±100 ms with `last_observed` and `waited`, and the server does not spin; given a condition already true at call time then it returns at once with `already` true; given the link drops mid-wait then `state_changed` with the new state, not `deadline`; given a second concurrent await on the same instance then `busy_await`.
- Depends on: F11.2, F11.3 | Non-happy paths: an unknown condition field is refused by name; a timeout over 120 s is clamped and stated; `timeout=0` takes 10 s.

**F11.5 Control tools and the read-only gate**

- Tools: `interrogate(qoi)`, `read_point(ioa)`, `send_command(kind, ioa, value, encoding, sbe)`, `clock_sync()`, `counter_interrogation(group, freeze, reset)`, `parameter(op, ioa, encoding, value, qualifier, qpa)`, `send_monitoring(type, ca, ioa, cot, value, quality)`, `send_hex(text)`. A command carries a command object, never a monitoring one; the station refuses the latter by type.
- Behavior: the server starts read-only, so every control tool returns `control_disabled` naming `--allow-control`; control tools carry `destructiveHint: true` in the list. The tools follow the F11.1 instance convention.
- Acceptance: given a read-only server when a command is called then `control_disabled` returns and the session's tx counter and ledger length are both unchanged, which proves nothing left the process; given the gate open and one single command then the result carries success/negative/timeout, the COT name and the matching ledger `seq`; given a negative confirmation then `negative_confirm` plus the standard cause text; given an execute without a select in SBE mode then `select_required` and no frame; given a value outside the type's range then `invalid_value` with the range; given an unknown IOA then the negative cause surfaces rather than a timeout; given an odd number of hex characters then `invalid_hex` names the failing offset.
- Depends on: F11.2 | Non-happy paths: not connected → `not_connected`; a plan running → `busy`.

**F11.6 Result and error envelope**

- Behavior: every result is `{ok, data}` or `{ok:false, error:{code, layer, message, cot?, retriable, details}}`; `code` is a closed enumeration; `message` is English and is never the only carrier of the cause.
- Acceptance: given at least eight failure paths (refused connect, T1 timeout, negative COT, unknown IOA, read-only refusal, plan validation error, evicted cursor, path outside the workspace) when invoked then code, layer and `retriable` match a golden table; given the enumeration when every code is exercised then at least one test reaches each; given any error message when assembled then it contains no Go type name and no `file:line`; given a success then no `error` key is present.
- Depends on: — | Non-happy paths: N/A.

**F11.7 Plan tools**

- Tools: `plan_validate(yaml | path)`, `plan_run(yaml | path, log_path?, timeout?)`, `plan_status()`, `plan_cancel()`.
- Behavior: validating never connects; running reuses `plan.Runner` and returns the `Report` structurally (per step index/kind/name/detail/took and an error code, plus `ran`); a `path` must resolve under `--workspace`.
- Acceptance: given a plan with an extra key when validated then a positional error returns and zero frames are sent; given a passing plan when run then every step is present with its duration; given a failed assertion then `ok:false` with the failing index, expected against actual, and only the steps that ran; given a path outside the workspace then `path_outside_workspace` before the file is read; given a cancel then the current step fails `cancelled` and the session ends disconnected; given a second run while one is active then `busy`.
- Depends on: F11.2, F11.5 | Non-happy paths: missing file, an empty plan refused by name, a whole-run timeout.

**F11.8 Recording, replay and export**

- Tools: `record_start(path)`, `record_stop()`, `replay(path, speed)`, `export(path, what: ledger|objects)`.
- Acceptance: given a 60 s recording when stopped then the reported frame count equals the file's and a replay reports the same count; given a replay in progress when a control tool is called then `replay_active` and nothing is sent; given a truncated tail then replay stops at the last complete frame with a warning rather than an error; given an unwritable export target then it fails before truncating an existing file.
- Depends on: the capture reader/writer behind F2.8/F2.9 | Non-happy paths: a speed of zero or less is refused by name.

**F11.9 Simulation control**

- Tools: `sim_start(points, listen="127.0.0.1:0", mode)`, `sim_status()`, `sim_set_point(ioa, value, quality)`, `sim_stop()`.
- Behavior: wraps `sim.Outstation`; port 0 returns the resolved port so a test needs no fixed one; one simulated outstation per server.
- Acceptance: given port 0 when starting then the returned address accepts a master and interrogation answers every point in table order; given `sim_set_point` then a subscribed master sees a spontaneous frame and the table reads back the new value; given a taken port then `listen_failed` with the OS error; given a stop then the port is released and the server's own session is unaffected; given the session connects to its own simulation then neither ledger holds the other's frames.
- Depends on: F10.1, F11.2 | Non-happy paths: an empty point table answers explicitly empty rather than staying silent.

**F11.10 Audit trail**

- Behavior: one JSON line per call — time, tool, parameters with tokens and file bodies redacted, result code, duration, endpoint — rotated by size.
- Acceptance: given a mixed run of 20 calls when the log is read then there are 20 lines in order with matching codes; given a token in the parameters when the file is searched then it does not appear; given an unwritable log target then the server refuses to start instead of auditing silently.
- Depends on: F11.1 | Non-happy paths: N/A.


**F11.12 HTTP transport and token**

- Surface: `iecscope mcp --http 127.0.0.1:0 --token-file path [--tls-cert cert.pem --tls-key key.pem] [--tls-client-ca ca.pem]`, streamable HTTP, loopback bind by default, sessions scoped by the transport's session id.
- Status: TLS and mTLS are designed, not implemented. Until they are, a non-loopback bind is refused.
- TLS design: a non-loopback bind requires `--tls-cert` and `--tls-key`; `--tls-client-ca` turns on mTLS and requires a client certificate signed by it. The bearer token stays required in every mode: TLS protects it in transit, the token authorises.
- Acceptance: given a missing or wrong token then 401 and no tool executes; given a non-loopback bind without TLS then startup is refused with the reason; given a loopback bind then plaintext is allowed; given two clients then their sessions and ledgers do not mix; given a client disconnects then its session closes and the port stays up.
- Non-happy paths: port taken, token file unreadable, certificate unreadable.

**F11.13 Agent access switch in the settings panel**

- Behavior: one group in the settings panel starts and stops a standalone F11.12 endpoint on a fixed `127.0.0.1:7700`. The endpoint owns its own agent workspace, ledgers and parameters: an agent creates or selects an instance and calls `connect` / `configure` itself, and the window's instances are never shared. The switch is the start button — there is no Apply. The token is generated on first enable (0600) and can be copied or regenerated; regenerating disconnects the clients. "Allow commands" is off by default and needs one confirmation dialog. Design canvas: `open-artifact://artifact/art_0mx5f4lev8a6cfa5b9b896733`.
- Acceptance: given the switch is off when read then no port is bound and no token exists; given it is on and the port is free then the status row says listening and names the endpoint; given an agent connects with the token and connects to a station then its own ledger fills while the window ledger stays unchanged; given the port is taken then the status row says so and no random port is substituted; given the token file cannot be written then the endpoint does not start and says why; given commands are off when the switch is toggled then a confirmation dialog appears first and cancelling leaves it read-only; given the switch is turned off then connected clients drop and the window session keeps running.
- Depends on: F11.12, F11.10, F11.5, the config store, UI | Non-happy paths: regenerating the token drops the current clients and they must reconnect with the new one; the address is read-only while listening; switching off during a running tool cancels that call without taking the app down.


### L. Instances (2026-12-02)

**F12.1 Instance list and lifecycle**

- Story: US1
- Input/trigger: new (opens the wizard) / start / stop / rename / delete. Each row = name · role · protocol · endpoint or serial device · state · point count · tx/rx; a server row also shows "N masters"; selecting a row switches the main area to that instance's workspace.
- Behavior: start opens or listens by role; stop releases the endpoint; delete requires a stopped instance, and the port or serial device is immediately reusable after it.
- Output/state: `none` (no instance yet) · `draft` · `idle` · `starting` · `listening` · `connecting` · `ready` · `degraded` · `failed` · `closed`.
- Acceptance: given two server instances when both are listening then both rows read listening with different endpoints; given RTU-2 is stopped then 2405 is immediately usable by a new instance; given delete on a running instance then it is refused with a stop-first message; given an app restart then the list, its order and the directories are restored, and instances fall back to idle without connecting; given a duplicate name then it is refused in place (no automatic suffix).
- Depends on: — | Non-happy paths: a port or serial device taken by another process → the row reads failed with the named reason and stays idle; a corrupt config entry → that row is marked unusable while the rest start.

**F12.2 Instance isolation**

- Story: US1, US9
- Behavior: each instance holds its own parameter snapshot, ledger, point panel, dataset copy and data directory; across instances only read-only libraries are shared (connection profiles, datasets, point tables).
- Acceptance: given a local A (server) and B (master) connected when each receives 100 frames then each ledger holds its 100 and neither shows the other's local frames; given A's K/W changes then B's ledger and frame lengths do not; given A drops then B stays ready.
- Depends on: F12.1 | Non-happy paths: one corrupt instance config does not block the others from starting.

**F12.4 Role fixed at creation**

- Story: US1 (serves US2, US3)
- Input/trigger: after choosing the protocol in wizard step 1, choose the role: master client / server outstation; step 2 branches its fields by role.
- Acceptance: given master when step 2 opens then host / port / CA / OA appear and no listen field does; given server then listen port / CA / accept parameters appear and no host does; given any existing instance when looking for a role switch then none exists (copy it or delete and recreate).
- Depends on: F12.1 | Non-happy paths: N/A.

**F12.5 Duplicate an instance**

- Story: US1
- Input/trigger: the row menu's "duplicate" → the copy opens at the wizard's last step, where the name and the port / serial device must change.
- Acceptance: given duplicating a 104 server when saving without changing the port then F14.2 refuses it; given a changed port then the copy's parameters and dataset copy are identical and its ledger empty.
- Depends on: F12.1, F13.4, F14.2 | Non-happy paths: N/A.

### M. Datasets and point tables (2026-12-02)

**F13.1 Dataset editor: categories and type blocks**

- Story: US4, US6
- Input/trigger: four category tabs (AI / AO / DI / DO), each can add a "type block": pick the ASDU type + IOA from/to; each point in a block = name / initial value / quality / rule.
- Acceptance: given only DI was added when saved then the library entry shows 1 category; given a new block's IOAs overlap an existing block of the same category then it is marked in place and names the block it conflicts with; given one block over 1000 points then it is refused; given an empty category then that category is not written to the file.
- Depends on: F13.6 | Non-happy paths: an initial value outside the type's range → marked in place; a rename does not affect instances that copied it.

**F13.2 Change rules**

- Story: US4
- Rules: constant / periodic flip (DI, DO) / linear ramp (AI, AO: from–to value + duration + whether it wraps) / random walk (AI, AO: step + bounds). A rule hangs on a point; a block can apply one rule to every point in it.
- Acceptance: given a DI point flipping every 2 s when running then a value change and one spontaneous frame every 2 s; given an AI ramp 0→100 over 10 minutes when read at minute 5 then about 50 (±2%); given a random walk for 1 hour then the value stays inside the bounds; given an AO point when choosing "periodic flip" then the item is absent from the drop-down.
- Depends on: F13.1 | Non-happy paths: duration 0, step 0, or from = to → refused in place.

**F13.3 Dataset library**

- Story: US6
- Input/trigger: save / rename / copy / delete; the entry shows name · categories and points · blocks · rules · modified time.
- Scope: this is the **only** library. A point table saved from a station by a client lands here too (0 rules, marked "point table only"); F5.5 has no second library.
- Acceptance: given an instance has copied "device A" when the library copy is deleted then the instance's point table and values are unchanged, with no prompt; given saving under an existing name then either overwrite is confirmed or the name changes; given a corrupt file then that entry is marked unusable and can be deleted while the others load; given a restart then the content is identical and unknown fields survive a re-save (versioned).
- Depends on: F13.1, the config store (the same directory and atomic write as F1.5) | Non-happy paths: a full disk → the save fails and never overwrites the old file.

**F13.4 Import into an instance (copy)**

- Story: US6 (serves US3)
- Input/trigger: wizard step 3, or "re-import" in instance settings; both copy.
- Behavior: a re-import asks first; once confirmed it resets the instance to the dataset's point table, initial values and rules (the ledger is kept); cancelling changes nothing.
- Acceptance: given an import then the panel's point count and blocks match the dataset block by block; given a confirmed re-import then values return to their initial ones and rules restart at t=0; given cancel then the point table, values and rule state are untouched; given a rules-free dataset then the instance starts and interrogation answers an empty ASDU.
- Depends on: F13.3, F12.1 | Non-happy paths: an instance that already holds the same category → replaced whole, not merged, and the confirmation says so.


**F13.6 Type mapping and contiguity check**

- Story: US4, US8
- Behavior: each type block has one ASDU type that must belong to its category — AI ∈ {`M_ME_NA_1`, `M_ME_NB_1`, `M_ME_NC_1`, `M_ME_TF_1`}, AO ∈ {`C_SE_NA_1`, `C_SE_NB_1`, `C_SE_NC_1`}, DI ∈ {`M_SP_NA_1`, `M_DP_NA_1`}, DO ∈ {`C_SC_NA_1`, `C_DC_NA_1`}. Inside one category the same type must be contiguous and blocks must not overlap; different categories may share an IOA.
- Acceptance: given AI 0–5 `M_ME_NA_1` + 6–10 `M_ME_NB_1` then it passes; given 7 is then changed back to `M_ME_NA_1` then the save is refused naming IOA 7; given `M_SP_NA_1` inside AI then it is refused with the legal types listed; given DI 1001 and AI 1001 together then it is allowed.
- Depends on: — | Non-happy paths: an IOA beyond the instance's IOA width → refused in place; a missing category is not an error.

### N. Reuse (2026-12-02)

**F14.1 Profile reuse across instances**

- Story: US7
- Input/trigger: wizard step 3 to pick an existing profile, or "apply profile…" in instance settings; it changes connection parameters only, never the point table or dataset.
- Acceptance: given applying "site A" then host / port / CA / OA / K / W / T are replaced and the summary reads "from site A"; given a running instance then it must stop first; given several fields were edited by hand then it counts as a new profile and must be saved separately (the library copy is never silently overwritten).
- Depends on: F1.5, F14.2 | Non-happy paths: no usable entry in the library → the entry is disabled with a save-first hint.

**F14.2 Resource conflict detection**

- Story: US7
- Behavior: one rule in three places — saving a profile, applying one, starting an instance: two **running** server instances must not share one TCP port, and no two running instances may share one serial device (master and server alike).
- Acceptance: given RTU-1 listening on 2404 when a new instance enters 2404 then it is marked at input time naming the holder; given two instances use one port one after the other then the second starts once the first stops; given a second instance picks the same serial device then it is refused naming the holder; given a profile is only saved, not started then duplicates are allowed with a "they cannot run together" warning.
- Depends on: F12.1, F1.5 | Non-happy paths: a port taken by another process → `failed` at start with the OS reason (conflict detection cannot see it).

## 3. UI handoff → design-router

The canvas is the visual source and is rebuilt in `04`; this table maps each screen
to its board and the features it must show. Four areas of this brief are **not on
the canvas yet**: the dataset editor, the asset library, the point panel and
per-instance settings. Those are `to draw` and must be drawn in
`04` before `05` writes a line — a screen that is not on the canvas is not
implemented. `Board` holds the canvas file name, not a screen name.

| US | S-ID | Screen | Board (canvas file) | Feature IDs | States to cover | Status |
| -- | ---- | -- | ----------------- | ----------- | --------------- | ---- |
| US1, US9 | S1 | Instance sidebar (part of the workspace, not a separate screen) | `Workspace-Light/Dark.dc.html` | F12.1, F12.2, F12.4, F12.5, F10.1, F9.6 | none / idle / starting / listening / connecting / ready / failed / 2 masters connected / corrupt entry | merged into the workspace board |
| US2, US3, US11 | S1.2, S10.1 | New-instance wizard · 1 protocol and role | `Wizard-Step1-Light/Dark.dc.html` | F12.4 | 104 / 101 / master / server | change: add the role choice |
| US2, US3, US7, US11 | S1.3, S7.2, S10.2 | New-instance wizard · 2 carrier and parameters | `Wizard-Step2-Light/Dark.dc.html` | F1.3, F1.4, F12.4, F14.2 | TCP: empty / illegal value / port taken · serial: no device / device taken / illegal parameters | change: branch by protocol and role |
| US6, US8 | S1.4, S8.3 | New-instance wizard · 3 data and directory | `Wizard-Step3-Light/Dark.dc.html` | F13.4, F5.5, F9.7 | dataset picked / point table only / empty point table / directory unset | change: one library, marked whether it has rules |
| US2, US7, US11 | S2.1, S4.1, S10.4 | New-instance wizard · failure | `Wizard-Failure-Light/Dark.dc.html` | F1.6, F1.3, F14.2 | refused / T1 timeout / listen port taken / serial busy or no permission | keep |
| US6, US7, US8 | S6.3, S7.1, S8.2 | Asset library (datasets / connection profiles) | `Assets-Light/Dark.dc.html` | F13.3, F14.1, F5.5 | empty / has entries / duplicate name / corrupt entry / rules-free entry | to draw |
| US4, US6 | S6.1–S6.3 | Dataset editor | `Dataset-Editor-Light/Dark.dc.html` | F13.1, F13.2, F13.6 | empty / 1 category / 4 categories / overlapping blocks / non-contiguous type / initial value out of range | to draw |
| US2, US3, US5, US11 | S2, S4, S10.5 | Instance workspace (the old main window) | `Workspace-Light/Dark.dc.html` | F2.1–F2.4, F4.1, F9.1, F9.2 | idle / connecting / ready / degraded / listening / paused / multi-master segments | change: tab strip → left instance sidebar; drop the "5 sessions" limit |
| US3, US5, US8 | S2.4, S3.1, S4.2, S5.2, S11.1–S11.3, S8.3 | Point panel | `Points-Light/Dark.dc.html` | F5.1–F5.5 | empty / four category tabs / master read-only / forced row / read-back / read failure shows the last sent value / master write / 10 000 rows / IOA outside the table | drawn as `Objects-A` (`Objects` merged in, to avoid two "point tables") |
| US2 | S3 | Command drawer | `Commands-Light/Dark.dc.html` | F4.4–F4.6 | not connected / selecting / executing / positive / negative / timeout | keep |
| US9 | S12.1 | Instance settings | `Instance-Settings-Light/Dark.dc.html` | F9.7, F12.1, F13.4 | default directory / custom / unwritable / re-import confirmation | drawn as `InstanceSettings-A` (the workspace's 480-wide right drawer, `skeleton.md` §5.2) |
| US9 | S12.1 | Settings | `Settings-Light/Dark.dc.html` | F9.3, F9.5, F9.6 | default / modified / master ceiling below current connections / data root unwritable | change: add the master ceiling and data root |
| US1–US5 | — | States and edges | `States-Light/Dark.dc.html` | — | starting / listening / failed / port conflict / forced / degraded | change: add 5 state groups |
| C1 (1.4) | — | Frame detail | `Detail-Light/Dark.dc.html` | F3.1–F3.5 | valid / truncated / unknown type / compare / 4-window limit | keep |
| C1 (1.4) | — | Filter bar | `Workspace-Light/Dark.dc.html` | F2.6–F2.7 | no hit / multiple conditions / illegal value | keep |
| C4 (1.4) | — | File transfer / redundancy | not drawn | F6.*, F7.1 | — | waits until that slice has its US |
| agent | — | Settings · agent access | `Agent-Dialog-Light/Dark.dc.html` (`art_0mx5f4lev8a6cfa5b9b896733`) | F11.12, F11.13 | off / listening / client attached / port taken / token not writable | keep |

`Simulation` board retires: with F10.1 in scope, a server instance *is* the
simulation, and its controls live in `Instances` + `Points` + `Dataset-Editor`. Say
so on the canvas instead of keeping a stale panel.

### 3.1 Canvas-less features

| F-ID | Why there is no screen |
| ---- | -------------- |
| F11.1–F11.10 | MCP is a machine interface; F11.12/F11.13 have the settings screen |

## 4. Code handoff → plan-weave / gh stack

Architecture is not fixed yet. This table fixes only responsibility boundaries and
the acceptance source, so tasks can be sliced without pre-empting it.

| Module/entity | Feature IDs | Interface boundary | Acceptance source |
| ------------- | ----------- | ------------------ | ----------------- |
| session | F1.1–F1.7, F10.1, F10.2 | depends only on g60870 `sdk`/`apci`/`ft12`/`station`/`redundancy`; exposes state plus a frame event stream upwards | in-process outstation loopback e2e |
| ledger | F2.1–F2.9, F3.1–F3.5 | frames in, rows out; no protocol parsing of its own, delegation to g60870 | table-driven tests plus golden frames |
| commands | F4.1–F4.11 | one intent struct per command; every result normalised to success / negative / timeout + COT | loopback outstation, one test per type |
| information objects | F5.1–F5.3 | read-only snapshot plus CSV writer; the store lock never escapes | snapshot ordering plus byte-exact CSV |
| simulation | F10.1, F10.2 | wraps g60870 `station.Outstation`; point table is an editable model | external master (test harness) against it |
| file transfer | F6.1–F6.3 | segment streaming; memory independent of file size | fake backend: success / checksum error / timeout |
| redundancy | F7.1 | wraps g60870 `redundancy`, adds observation points only | fake connections forcing a switch |
| plan runner | F8.1, F8.2 | pure Go, no GUI dependency | iterator plus exit-code assertions |
| config store | F1.5, F9.3, F9.5 | resolves the OS configuration directory once; one JSON file per parameter set; every write is atomic (temp plus rename) | temp-directory tests plus per-GOOS path resolution |
| i18n | F9.5 | ICU catalogs; a missing key fails the build | `go tool mygo vet` plus a key-coverage check |
| shell / UI | F9.1–F9.3 | MyGo views read the model only; side effects go through command objects | `ui.NewTester` plus golden images |
| `internal/mcp` (handler, registry, envelope) | F11.1, F11.6, F11.10 | one transport-agnostic handler; calls session/plan/ledger/objects/sim and never g60870 directly; owns the code enumeration and the schemas | stdio contract tests plus a full stdout purity scan |
| `internal/mcp` session tools | F11.2, F11.5 | one tool is one session method; validation before the call; the read-only gate lives in the registry, not in each tool | loopback outstation, one case per tool |
| `internal/mcp` read tools | F11.3, F11.4 | reads ledger and object snapshots; cursor arithmetic has one owner; the wait loop has one owner | 100 k-row paging without gap or duplicate; deadline assertions |
| `internal/mcp` plan tools | F11.7 | reuses `plan.Parse`/`Load` and `Runner`; serializes the `Report`, never reimplements execution | exit-code parity with `iecscope run` |
| `internal/mcp` simulation tools | F11.9 | wraps `sim.Listen` and `Outstation` | external master against it |
| `internal/mcp` recording tools | F11.8 | capture writer and reader plus the objects CSV writer | frame-count equality |
| `internal/mcp` transport | F11.12, F11.13 | stdio and HTTP behind the same handler; token auth; loopback by default | HTTP client harness |
| settings (UI) | F11.13 | reads and writes the settings model and starts or stops the endpoint; no protocol logic of its own | state tests plus a golden image |
| instances | F12.1, F12.2, F12.4, F12.5 | owns the list, the lifecycle and endpoint reservation; one instance = one endpoint + one ledger + one point table + one data directory; no mutable state is shared between instances | loopback A(server) ↔ B(client) on `127.0.0.1`, both ledgers stay separate |
| datasets / point tables | F13.1–F13.6, F5.5 | one model `category → type block → point`; type legality, contiguity and overlap are pure validation living with the model; the library stores copies, never references | table-driven validation cases; save/load round-trip preserves unknown fields |
| simulation engine | F13.2, F13.4, F10.1 | wraps `station.Outstation`; rules tick on a scheduler a virtual clock can advance; a forced point is a flag the ticker consults | external master plus advance-clock assertions |
| settings (global / per instance) | F9.6, F9.7 | one settings model, one store, two scopes; path resolution stays in the store | temp-directory tests, unwritable directory, ceiling correction |

The MCP handler is transport-agnostic from the first commit, so F11.12 adds a
listener rather than a second implementation. Protocol revision and SDK are chosen
by `plan-weave`, not here; the official Go SDK is on v1.9.0 as of 2026-12-01, so
nothing has to be framed by hand.

Stack order: F11.1 + F11.6 + F11.3 + F11.4 first — that is the demoable loop —
then F11.2 + F11.5 for control, then the rest in dependency order.

The instance slice has its own dependency order: the point model and its validation
(F13.6) before the editor (F13.1) before rules (F13.2) before the answer policy
(F10.1); the instance list and isolation (F12.1, F12.2, F12.4) before the conflict
check (F14.2); panels last, because they read everything above. No schedule is fixed
here — that is `plan-weave`'s job.

g60870 prerequisites: #63 → F4.9; #64 → F4.2; #65 → F4.7; #66 → F4.8;
#67 → F6.*; #68 → F3.*; #70 → F2.6; #71 → F5.*.

Only F3.* (#68) and F5.1 (#71) are blocked externally. Every other feature can be
built today.

Large UI surfaces are split for downstream so no single task says "implement all
screens": theme/navigation, connect/diagnostics, ledger/detail, commands,
information objects, settings/i18n — each with its own tester coverage.

## 5. Non-functional requirements

Every number in an acceptance line is a **target, not a gate**: a test proves the
behaviour, a benchmark records the number. A number without a limiter and runs is
not evidence (`perf.md`); it never blocks a merge.

| NFR-ID | Requirement | Target | How it is checked |
| --- | --- | --- | --- |
| NFR1 | Ledger stays interactive while frames arrive | append + scroll < 16 ms/frame at 100 000 rows | benchmark, limiter and runs recorded |
| NFR2 | A 104 connect reaches ready | ≤ 3 s on a reachable station | loopback e2e |
| NFR3 | An await returns after the change | ≤ 200 ms after the change | await test on the virtual clock |
| NFR4 | Cancelling a blocked await | returns `cancelled` ≤ 200 ms | stdio contract test |
| NFR5 | Redundancy switchover | ≤ 20 s, and ≤ 3 switches per minute | fake connections |
| NFR6 | File transfer memory | independent of file size | fake backend, 2 MB and 200 MB |
| NFR7 | Instance isolation | one corrupt instance is marked unusable; the rest run | isolation test |
| NFR8 | Restart | lands on `idle`, never auto-connects or auto-listens | restart test |
| NFR9 | MCP exposure | loopback by default, token 0600, audit trail | HTTP harness |
| NFR10 | Unattended patrol | 24 h patrol: RSS peak ≤ 250 MB and growth ≤ 100 KB/h after a 60 min warm-up (load and method in `perf.md`) | patrol log, slope by least squares, worst of 3 |
| NFR11 | Ceilings | master limits are configuration limits, not a promise to run them all at once; per master connection ≤ 256 KB heap (64 connections ≤ 16 MB, process ≤ 400 MB RSS when loaded) | pprof inuse_heap after GC, N=1/16/64, median of 3 |
| NFR12 | Keyboard reach and naming | every control is tab-reachable, has an accessible name and a visible focus, and the tab order matches the reading order | L0: `AccessAll()` covers everything, `AccessByRole` per control |
| NFR13 | Contrast | body text ≥ 4.5:1, large text ≥ 3:1, control boundaries and graphics ≥ 3:1, in both themes, with the measured values recorded | computed from the contract tokens, values written into the design docs |
| NFR14 | Never colour alone | a state also carries text or shape, never only a colour | L0 (manual): every status pill (`.stt` variants: ready / listening / connecting / failed / closed), ledger row markers (TX/RX direction, spawn/interrogated) and error marks checked at stage 06, listed per board in `docs/verification/` |
| NFR15 | Reduced motion | the OS "reduce motion" setting turns animation off | with the setting on, no animation |
| NFR16 | Scaling without clipping | at the minimum window 1080×720, font scales 100% / 125% / 150% / 200% do not clip | L1 geometry assertions re-run at 100%, 125%, 150%, 200% at 1080×720; any clip fails the run |

## Decisions (2026-12-01)

| # | Question | Decision |
| - | -------- | -------- |
| 1 | CP56Time2a display time zone | UTC by default, with display-only conversion to local time or an explicit offset |
| 2 | Interface language | Bilingual English / Simplified Chinese, system locale on first run, switchable (F9.5) |
| 3 | 101 device selection | Hot-plug detection required (F1.3) |
| 4 | Export format | CSV only for now, no spreadsheets (F5.3) |
| 5 | Plan file format | YAML (F8.1) |
| 6 | Concurrent instances | No ceiling; the machine is the limit (F12.1) |
| 7 | Recording format | Reuse the g60870 `capture` format (F2.8) |
| 8 | Simulation | Both roles supported: outstation (F10.1) and unattended master (F10.2) |
| 9 | Scope | Keep all three areas (file transfer, redundancy, unattended master); nothing is cut |
| 10 | Code signing | Out of scope for now; distribute unsigned builds and say so |
| 11 | 101 TCP carrier | One acceptance axis, not two: the serial set runs unchanged over the TCP wrapper, plus a single end-to-end pass (F1.3) |
| 12 | Distribution | GitHub Releases first (unsigned archives) + a Homebrew cask in `gythialy/homebrew-tap` pointing at the same release assets, checksum updated per release. No winget, no AUR yet |
| 13 | Simulation self-loop | Supported: the own master session can connect to the own simulated outstation on `127.0.0.1`, with fully isolated ledgers and parameters (F10.1). It is also the e2e base |
| 14 | Configuration location | OS configuration directory, resolved once: macOS `~/Library/Application Support/iecscope/`, Windows `%AppData%\iecscope\`, Linux `~/.config/iecscope/`. No portable mode |

### MCP access (2026-12-01)

| # | Question | Decision |
| - | -------- | -------- |
| 15 | Control default | Read-only unless `--allow-control` is given; every control tool then answers `control_disabled` naming the flag (F11.5) |
| 16 | Concurrent waits | One waiter per instance: a second concurrent `await` on the same instance is refused with `busy_await`, so a run stays deterministic; waits on different instances run in parallel (F11.4) |
| 17 | Instances per server | The endpoint owns an agent workspace; every tool takes an `instance` (default: the selected one); session ids appear only with the HTTP transport (F11.12) |
| 18 | Plan input | Inline YAML, or a path that must resolve under `--workspace` (default: the working directory) (F11.7) |
| 19 | Simulation control order | Early: without it an agent cannot test a master it wrote without external hardware (F11.9) |
| 20 | Agent access endpoint | The settings switch starts a standalone endpoint that owns its own agent workspace, ledgers and parameters; the window's instances are never shared (F11.13) |
| 21 | Human confirmation of destructive calls | No elicitation in this scope; the gate, the `destructiveHint` annotations and the audit trail carry the safety instead (F11.5, F11.10) |
| 22 | Tool naming | Bare names (`connect`, `await`), not a server prefix; the server name already scopes them (F11.1) |
| 23 | Error language | English for `message`; the ICU catalogue keeps serving the UI only (F11.6) |
| 24 | Agent access panel | Fixed `127.0.0.1:7700` (a taken port is reported, never replaced by a random one); the switch starts and stops the endpoint; the token is generated on first enable, stored 0600, copyable, and regenerating it drops the clients; "Allow commands" is off by default behind one confirmation (F11.13) |

### Instance model (2026-12-02)

| # | Question | Decision |
| - | -------- | -------- |
| 25 | What an instance is | One protocol endpoint's full runtime identity: one role, one parameter set, one point table, one ledger, one data directory; it may carry one or several links, but it is neither a connection nor a process. The role is fixed at creation and cannot be switched; changing it means copying or recreating (F12.1–F12.4) |
| 27 | Dataset: reference or copy | Copy. Editing or deleting the library entry affects no existing instance; updating takes a manual, confirmed re-import (F13.3, F13.4) |
| 28 | Panel force | Exists only on server instances; a master panel is read-only and its values are decided by the station under test (F5.4) |
| 29 | Point table shape | Category → type block → point; four fixed categories AI/AO/DI/DO, any may be absent; inside a category the same type must be contiguous and blocks must not overlap; different categories may share an IOA (F13.6) |
| 30 | Point table sources | The station (interrogation result saved), an instance's dataset on this machine (a copy), a CSV import; when two instances of this tool talk to each other, the mock server's dataset is authoritative (F5.5) |
| 31 | Instance state after a restart | Falls back to `idle`, no automatic connect or listen — a test tool should not hold a port unattended (F12.1) |
| 32 | Duplicate instance names | Refused in place, no automatic suffix (F12.1) |
| 33 | Port / serial conflict | Judged among **running** instances only; saving a profile may repeat one with a warning; a port held by another process is a start failure, not a conflict (F14.2) |
| 34 | 101 in this scope | Yes. F1.3 is in scope and adds US11 + S10; unbalanced is the wizard default and balanced is a switch; **one-to-one**: one link, one master, one station address, no bus multi-drop; 101 over TCP uses the same acceptance as decision #11 |
| 35 | Masters per server instance | **104 allows several**, the ceiling a setting (default 16, range 1–64), a further one refused with the ceiling stated, and lowering it never kicks existing connections: each connection has its own link / polling / timeout, there is one point table and one rule set, spontaneous frames are broadcast to every connected master, and the ledger labels each connection's segment; **101 allows one**, a second connection is refused (F10.1, F9.6) |
| 36 | Point table and dataset | One model, one library: a point table is a dataset with no rules; a client's saved station table enters the same library marked "point table only"; the point ↔ ASDU type mapping stays mandatory (F13.6, F13.3, F5.5) |
| 37 | AO/DO value display | AO/DO are read-write: the panel tries a read-back first (`C_RD_NA_1`) and shows it with source "read-back"; if that fails it shows the last sent value marked "last sent"; the panel gains a source column (F4.2, F5.1) |
| 38 | Control scope and write-back | A master may command only DO/AO and reads AI/DI; **a master write turns the point forced automatically**, rules no longer override it, and only a manual release returns it to the rule; a server can force **all four categories** (AI the analogue value, DI a single-point change, AO the setpoint, DO a command state) (F5.4, F10.1) |

## Open questions

- The CSV point-table columns are not defined yet (suggested `ioa,category,type,name,initial`, aligned with the F5.3 export header). The CSV path in F5.5 comes last and blocks no other source.
- No open slice remains: C2–C8 are decomposed above (US13–US18, S20–S30).
