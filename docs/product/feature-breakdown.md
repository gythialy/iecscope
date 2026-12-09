# iecscope feature breakdown

Source brief: analyse the MZ Automation IEC 60870-5-101/104 Test Client 1.4.8 user
guide and build a cross-platform 101/104 tester on g60870 + MyGo.

Second brief (2026-12-01): expose the same capability to AI agents over MCP, so an
agent can drive a point-by-point protocol test with no window and no guesswork.

Third brief (2026-12-02): the product is a **multi-instance master/slave workbench**,
not a single-session tester. Each instance is one 101/104 endpoint — client (master,
drives a station under test) or server (outstation, answers one or more masters) —
with its own configuration, point panel and data directory. Up to ten instances by
default, the ceiling configurable. 101 over a serial line is part of this slice, not
a follow-up. Data behaviour is a reusable, **copyable** dataset: points mapped onto
concrete ASDU types, plus the rules that move their values. This supersedes `F9.4`
(five sessions) and decision #6, and promotes `F10.1` to MVP.

Defined 2026-12-01, revised 2026-12-02. Architecture is deliberately out of scope
here; section 4 only fixes responsibility boundaries and the acceptance source for
each. Delivery order is **not** scheduled in this document.

Library prerequisites live in g60870: #63, #64, #65, #66, #67, #68, #69, #70, #71.

Priority: **MVP** = demoable end to end (instance list → create a client or a server
→ dataset with type blocks → panels → commands → rules move values). **P1** / **P2**
depend on MVP and are scope labels only, not a schedule. The older single-session
slice (connect → ledger → detail → interrogation → single command → objects) is the
behaviour *inside* one instance and is still MVP.

The MCP slice has its own demoable MVP — F11.1–F11.6: an agent connects, reads,
awaits, commands and gets a code back, with no window anywhere.

## 0. Flow ledger

```text
track: ui         evidence: ui/ views + `go tool mygo` packs a .app
stack: mygo       evidence: go.mod `tool github.com/egoist/mygo/cmd/mygo`, mygo.json
stackSkills: mygo-usage, mygo-desktop, mygo-components, mygo-drawing, mygo-motion
baseline: none    evidence: AGENTS.md — the canvas and its board.css are the only visual source
```

| stage | status | artifact | flow | approved |
| ----- | ------ | -------- | ---- | -------- |
| 01 | done | feature-breakdown.md | US 11 · 场景 12 / 步 46 | 2026-12-02 |
| 02 | done | 路由结论：mygo + baseline none；3 页画布；标注层 ann-* | — | 2026-12-02 |
| 03 | done | docs/design/contract.json（schema 2） | 11 · 60 · 12/46 | 2026-12-02 |
| 04 | done | canvas 51 板 / 3 页（23 新画 + 10 块旧板改完） | — | 2026-12-02 |
| 05 | pending | ui/ | — | — |
| 06 | pending | — | — | — |
| 07 | pending | — | — | — |
| 08 | pending | — | — | — |

## 1. User stories and scenarios

### 1.0 Object model

Three words carry the whole brief; the rest of the document assumes these meanings.

**Instance.** One protocol endpoint. Its role is fixed at creation and cannot be
switched — a different role means copying the instance or deleting it. Each instance
owns its parameters, its ledger, its point panel, its dataset snapshot and its data
directory; nothing is shared between two instances.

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
- **CA is not in the model.** The common address (公共地址 / station address, 1–65535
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

**Slice A — instances and the two roles (MVP, demoable on its own).**

| US-ID | Role | Wants | So that | Priority | Scenario |
| ----- | ---- | ----- | ------- | -------- | -------- |
| US1 | 协议工程师 | 同时开多个实例，各用各的配置 | 现场只有一台机器，把 3 个站的回归一起跑完，不必来回改配置 | MVP | S1 |
| US2 | 调试 / 验收工程师 | 作为主站连上被测站，主动总召、读点、下命令 | 判断被测站返回的值和确认对不对，而不是只知道它能不能连上 | MVP | S2, S3 |
| US3 | 装置 / 服务端开发者 | 让软件作为从站应答别人的主站 | 主站还没做好、装置还没上现场时也能自测 | MVP | S4 |
| US4 | 装置开发者 | 让点值按规则自己变 | 连续观察 10 分钟，验证主站收变化值与时标是否正确，不必手动改 | MVP | S5 |
| US5 | 值班 / 调试员 | 一块面板看全 AI/AO/DI/DO，并能就地改任一类型的值 | 现场核对某一点时，不必翻账本或敲命令 | MVP | S11 |

**Slice B — reuse and governance (MVP, second demoable slice).**

| US-ID | Role | Wants | So that | Priority | Scenario |
| ----- | ---- | ----- | ------- | -------- | -------- |
| US6 | 装置开发者 | 把一套数据行为存成数据集，新建实例时拷贝进来 | 同一个装置配置在 3 台机器上演示，只维护一份规则 | MVP | S6 |
| US7 | 调试工程师 | 复用连接配置，撞端口或撞串口时被拦住 | 多开实例时不会因为抢同一端口出现假故障，把时间浪费在误判上 | MVP | S7 |
| US8 | 验收工程师 | 把被测站的点表带进来，按类别和报文类型分组显示 | 看到的是有名字、有类型的点表，而不是一串 IOA 数字 | MVP | S8 |
| US9 | 使用者 | 每个实例的数据落到自己的目录 | 事后按实例找录制和导出，不必在一堆同名前缀里翻 | MVP | S12 |
| US10 | 使用者 | 自己决定最多开几个实例 | 机器弱时降上限，机器强时多开，而不是被写死 5 个 | MVP | S9 |

**Slice C — 101 over a serial line (MVP).**

| US-ID | Role | Wants | So that | Priority | Scenario |
| ----- | ---- | ----- | ------- | -------- | -------- |
| US11 | 现场调试员 | 用 101 串口连上只有 RS-485 的现场装置 | 现场没有网口，只能从串口验证装置，不必先搭一套 104 网关 | MVP | S10 |

MVP is all eleven; slice A alone is already a complete demo (a master and a server
talking to each other on one machine), slice B is what makes it repeatable, slice C is
what makes it usable where there is no Ethernet. US11 covers both 101 modes — unbalanced
is the wizard default, balanced is a switch — and it stays inside the instance model:
a serial instance is one instance, and F14.2 keeps two instances off one device.

### 1.2 Scenarios

| S-ID | US-ID | Job to be done | Success criterion | Steps |
| ---- | ----- | -------------- | ----------------- | ----- |
| S1 | US1 | 从零到两个从站实例同时在跑 | 两行同时 listening，端点不同，计数互不影响 | S1.1–S1.6 |
| S2 | US2 | 主站连上被测站并总召 | ACT_TERM 后给出对象数与耗时，面板已填 | S2.1–S2.5 |
| S3 | US2 | 选择-执行一条遥控（含 AO/DO 读回） | 点值变化 + 两条确认都在账本里 | S3.1–S3.5 |
| S4 | US3 | 从站应答被测主站（可多主站） | 总召按类型块回值；命令改写点并广播自发 | S4.1–S4.4 |
| S5 | US4 | 规则驱动 | 值按周期自己变，主站看到自发帧 | S5.1–S5.2 |
| S6 | US6 | 数据集保存与拷贝复用 | 库里改了不影响已建实例 | S6.1–S6.4 |
| S7 | US7 | 配置复用与冲突拦截 | 撞端口/串口在入口被拦住 | S7.1–S7.3 |
| S8 | US8 | 主站点表导入 | 点表按类别与类型块分组显示 | S8.1–S8.5 |
| S9 | US10 | 实例上限 | 上限即时生效，降上限不杀已有实例 | S9.1–S9.2 |
| S10 | US11 | 101 串口连上现场装置 | 设备可选、参数可设、总召有答 | S10.1–S10.5 |
| S11 | US5 | 四类点就地强制 | 值固定、规则暂停、取消后恢复 | S11.1–S11.3 |
| S12 | US9 | 实例自己的数据目录 | 目录改完重启仍在，录制落这里 | S12.1–S12.2 |

State vocabulary for the step tables (the contract's `states` must be extended to
cover it): `none` · `draft` · `idle` · `starting` · `listening` · `connecting` ·
`ready` · `degraded` · `paused` · `failed` · `closed`.

### 1.3 Scenario steps

**S1 · two server instances running (US1)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S1.1 | 点「新建实例」 | none | 向导出现，焦点在协议选择，「下一步」禁用 | 已到上限：入口禁用并写「已达上限 10」 |
| S1.2 | 选 104 + 从站 | draft | 第 2 步只有监听端口 / CA / 接受参数，**没有**主机字段 | 取消 → 回 none，列表不变 |
| S1.3 | 端口填 2404 | draft | 端口旁摘要「2404 · 未被占用」 | 被占用：框红 +「2404 已被 RTU-1 使用」，下一步禁用 |
| S1.4 | 选数据集「装置 A」 | draft | 第 3 步摘要「装置 A · 4 类 12 点 · 3 块 · 2 条规则」 | 不选：默认「空点表」，摘要 0 点，仍可继续 |
| S1.5 | 点「保存并启动」 | draft | 列表新增行：RTU-2 · 104 从站 · listening · 2404 · 12 点 | 端口被别的进程占：行标 failed + 原因，实例保留为 idle |
| S1.6 | 再建 RTU-3（2405） | listening | 两行同时 listening，各自 tx/rx 与点数互不影响 | 填 2404 → 回到 S1.3 的冲突态 |

**S2 · client connects and interrogates (US2)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S2.1 | 选中实例点「连接」 | idle | 状态 connecting，连接条「正在握手 · T0 30s」，「连接」禁用、「断开」可点 | 连点无效；5s 内失败 → degraded + 原因 |
| S2.2 | 建链成功 | connecting | ready，连接条显示 192.168.5.10:2404 与耗时，账本出现 STARTDT 一对 | STARTDT 无应答：degraded「应用层未启动 · T1 超时」，可重试 |
| S2.3 | 点「总召」 | ready | 行内「总召 · 等待 ACT_CON」，「总召」禁用 | 未连接：按钮禁用，悬浮说明原因 |
| S2.4 | ACT_CON 到达 | ready | 「已确认 · 接收中」，点面板按 IOA 与类型开始填 | 负确认：行内红 + COT 原因，按钮恢复 |
| S2.5 | ACT_TERM 到达 | ready | 「总召完成 · 38 个对象 · 1.2s」，面板 38 行，账本末行 ACT_TERM | 无 ACT_TERM：degraded「总召未结束」，已收对象保留 |

**S3 · select-then-execute one command (US2)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S3.1 | AO 行点「读取」 | ready | 值列出现读回值，来源列标「读回」 | 站拒绝（COT 47）或超时：显示最近一次下发值，来源标「下发值」，不弹错误框 |
| S3.2 | 点面板 DO 行「下发」 | ready | 命令抽屉打开，预填 IOA 与类型，底部显示将发送的十六进制 | idle / 未连接：按钮禁用并说明 |
| S3.3 | 填值 ON、勾 SBE、点「选择」 | ready | 「已选择 · 等待确认」，执行按钮此刻才可点 | 选择超时 10s：回未选择态 +「选择已过期」 |
| S3.4 | 点「执行」 | ready | 「执行成功 · ACT_CON 正」，面板该行变 ON 并高亮 | 负确认：抽屉红 + COT 原因，点值不变 |
| S3.5 | 关闭抽屉 | ready | 值保留，账本新增 4 行（选择 / 确认 / 执行 / 确认） | 执行超时：「无确认 · T1」+ 可重试，不锁 UI |

**S4 · a 104 outstation answers several masters (US3)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S4.1 | 两个外部主站先后连上从站实例 | listening | 行显示「2 个主站已连接」，账本每行按连接标 A / B | 帧格式错：账本标红，实例不退出；第 17 个连接：拒绝并说明上限 |
| S4.2 | 主站 A 总召 | listening | 账本 A 段 RX 总召 / TX 三个应答 ASDU（AI 6+5、DI 10），状态行「已应答总召 · 21 点」 | 点表为空：回空 ASDU（0 对象），不是不回 |
| S4.3 | 主站 A 下发 DO 命令 | listening | 该点变 ON、高亮，行标「主站 A 写入」并转 forced；自发帧同时发给 A 与 B | IOA 未定义：负确认 COT 47，账本标红，点表不变 |
| S4.4 | 主站 B 断开 | listening | 行显示「1 个主站」，回 listening，自发帧只发 A，规则照跑 | N/A |

**S5 · rules drive values (US4)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S5.1 | 点「启动」 | idle | starting → listening，规则列「运行中 2 条」 | 端口被占：failed + 原因，不进 listening |
| S5.2 | 等 2 个周期 | listening | DI-1 每 2s 翻转：面板值变，账本每 2s 一条自发帧 | 无主站连接：规则照跑，只是没有自发帧 |

**S6 · dataset saved and copied into an instance (US6)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S6.1 | 数据集编辑器选 AI 类，加块 0–5 → `M_ME_NA_1` | none | 块内 6 行，IOA 自动 0–5，底部「未保存」 | IOA 与同类已有块重叠：就地红框 |
| S6.2 | 再加 DI 类，块 1001–1010 → `M_SP_NA_1`，规则「2s 翻转」 | none | DI 块 10 行，规则列「2s 翻转」 | 同类型不连续：保存禁用 +「1006 的 `M_SP_NA_1` 与 1002–1005 分开」 |
| S6.3 | 点「保存为数据集」命名「装置 A」 | none | 库列表「装置 A · 4 类 12 点 · 3 块 · 2 条规则」 | 重名：确认覆盖或改名 |
| S6.4 | 新建实例拷贝「装置 A」，之后改库里的它 | draft → listening | 实例值不变、也没有提示——它是拷贝；要更新就手动「重新导入」并确认 | 取消重新导入：点表与值保持原样 |

**S7 · profile reuse with conflict interception (US7)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S7.1 | 实例设置「应用配置…」 | idle | 列出配置库，选中后字段回填，标「来自 现场 A」 | 库空：入口禁用 +「先保存一个配置」 |
| S7.2 | 选端口 2404 的配置给第二实例 | idle | 就地拒绝「2404 已被 RTU-1 占用」，字段保持原值 | 串口同一 `/dev/tty.*` 同样拒绝 |
| S7.3 | 改端口 2405 再应用 | idle | 应用成功，摘要更新 | 保存时端口重复：保存被拒并指出冲突实例 |

**S8 · client point table imported from the station (US8)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S8.1 | 连上被测站并总召 | ready | 面板按收到的 ASDU 类型自动分块：`M_SP_NA_1` 1001–1010、`M_ME_NA_1` 2001–2006 | 站上无答：面板空态，不建空点表 |
| S8.2 | 点「保存为点表」 | ready | 命名后入库，条目「站 A · 4 类 38 点 · 6 块」 | 点数 0：按钮禁用 |
| S8.3 | 新建 client 实例时选该点表 | draft | 摘要「站 A · AI 12 · DI 18 · DO 8」（没有 AO 就不显示 AO） | 不选：面板按收帧动态生成 |
| S8.4 | 连上并总召 | ready | 38 行按 IOA + 类型匹配填值；站上多出的 IOA 归「未在点表中」并计数 | 站上少点：该行显示「—」，不删行 |
| S8.5 | 导入一张格式错的 CSV | draft | 「第 3 行：`M_XX` 不是 DI 的合法类型」，导入禁用 | 类型块交错：「1006 的 `M_SP_NA_1` 与 1002–1005 分开」，导入禁用 |

**S9 · instance ceiling (US10)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S9.1 | 设置 → 实例 → 上限 10 → 12 | none | 生效，新建入口恢复可用 | 0 / 负数 / 超 50：就地红 |
| S9.2 | 已有 8 个实例时把上限改回 5 | none | 8 个保留可运行，新建入口禁用「已超出上限，停用 3 个后可新建」 | 停用后再启用第 9 个：仍拒绝 |

**S10 · 101 serial session against a field device (US11)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S10.1 | 新建实例，选 101 + 主站 | none | 第 2 步出现 串口设备 / 波特率 / 数据位 / 校验 / 停止位 / 链路地址 / 平衡模式，**没有** TCP 主机字段 | 一个串口都没发现：设备下拉为空并写「未发现串口，可改用 TCP 载体」 |
| S10.2 | 设备选 `/dev/tty.usbserial-1420` | draft | 摘要「已选 · 未占用」 | 被别的实例占用：红框 +「被 RTU-3 占用」，下一步禁用 |
| S10.3 | 9600 / 8 / E / 1，非平衡，链路地址 1 | draft | 参数摘要成一行，「下一步」可用 | 参数组合非法（如停止位 0）：就地拒绝 |
| S10.4 | 保存并启动 | draft | 行状态 connecting → ready；账本出现 Class 1 / Class 2 轮询 | 设备打不开：failed + OS 原因（busy / permission）；打开后无应答：degraded「T1 超时 · 无链路确认」 |
| S10.5 | 点「总召」 | ready | 行内「总召 · 等待 ACT_CON」，随后面板按类别填充 | 装置回否定：行内红 + 原因；校验错误帧：账本标红且不推进 |

**S11 · force a value on any of the four categories (US5)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S11.1 | AI-1 行点「强制」填 12.5 | listening | 值固定 12.5、来源「强制」，该条规则「已暂停」 | 超出该类型范围：就地红框，不提交 |
| S11.2 | DI-1 行点「强制」 | listening | 输入只有 0 / 1 两态，选 1 后行标 forced | 没有其他可选值，非法输入不存在 |
| S11.3 | 点「取消强制」 | listening | forced 消失，下一个周期（≤2s）按规则继续 | N/A |

**S12 · an instance keeps its own data directory (US9)**

| Step | Action | From | Observable result | Failure / cancel / back |
| ---- | ------ | ---- | ----------------- | ----------------------- |
| S12.1 | 实例设置改数据目录 | idle | 选定后摘要显示新路径，录制与导出默认落这里 | 目录不可写：就地报错，保持原目录 |
| S12.2 | 重启应用 | none | 实例列表、上限、各目录都恢复，实例回落 idle | 配置损坏：该实例标「不可用」，不影响其他 |

### 1.4 Slices not decomposed yet

The feature groups A–K below predate this model. They keep their acceptance, but
their user stories and scenario steps are **not written**, so they do not enter
Gate 2 and `03` cannot raise the contract to `schema: 2` until each slice lands.
Listing them here is deliberate: an unwritten story is a known gap, not a silent one.

| Slice | Domain | F-IDs | Blocked on |
| ----- | ------ | ----- | ---------- |
| C1 | 报文取证（账本 / 过滤 / 逐层解析 / 对比 / 录制回放） | F2.*, F3.* | 需要 2 条场景：定位一帧的字节偏移、录制后回放 |
| C2 | 完整命令面（时钟、计数器、参数、反向监视、构造器） | F4.3–F4.11 | 需要 2 条场景：时钟同步、参数写读回（读点已由 S3.1 覆盖） |
| C3 | TLS 会话 | F1.2 | 需要 1 条场景：证书校验与拒绝连接（101 已由 US11 覆盖） |
| C4 | 文件传输与冗余 | F6.*, F7.1 | 需要 2 条场景：下载并校验、强制切换 |
| C5 | 自动化（计划文件、退出码、无人值守） | F8.*, F10.2 | 需要 1 条场景：计划跑完并给失败定位 |
| C6 | Agent 访问（MCP） | F11.* | 需要 1 条场景：agent 无窗口走完 connect → await → command |
| C7 | 外壳（菜单 / 状态栏 / 主题 / 语言） | F9.1–F9.3, F9.5 | 需要 1 条场景：换语言后全界面无残留 |

The old section 1 role table (commissioning engineer, protocol developer,
acceptance/regression, vendor/integrator, AI agent) folds into these slices: C1/C2
cover the protocol developer, C5 the acceptance engineer, C6 the agent author.

## 2. Atomic features

Every feature in groups L–N carries a `Story:` line and is covered by a scenario
above. Groups A–K keep their acceptance from the 2026-12-01 breakdown but their
`Story:` lines are still owed (section 1.4); they are not part of this gate.

### A. Connection and parameters

**F1.1 104 plain session [MVP]**

- Input/trigger: host:port + CA, press connect → TCP handshake, STARTDT/STARTDT_CON, optional clock sync → session reaches ready and the connection bar shows endpoint and state.
- Acceptance: given a reachable 104 station when connecting then the state reaches ready within 3 s and the ledger shows the STARTDT act/con pair.
- Depends on: — | Non-happy paths: host unreachable (error within 5 s, no hang), port refused, STARTDT unanswered (T1 timeout), CA outside 1..65535.

**F1.2 104 TLS session [P1]**

- Input/trigger: TLS switch + verification mode (system CA / custom PEM / none) + SNI → same 104 flow after the handshake.
- Acceptance: given a self-signed certificate when verification is on then the connection is refused with the certificate reason; when verification is off then it connects.
- Depends on: F1.1 | Non-happy paths: handshake timeout, expired certificate, SNI mismatch.

**F1.3 101 session (serial or TCP carrier, unbalanced or balanced) [MVP]**

- Story: US11（服务 US2、US3）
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
- Reuse (2026-12-02): one saved set can be applied to any instance, before or after creation (F14.1). F14.2 rejects a set that would put two live instances on one TCP port or one serial device.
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

**F4.2 Read request [MVP]**

- Story: US2（服务 US5）
- Input/trigger: one IOA, `C_RD_NA_1`, current value returned. The AO/DO rows of a client panel call it on open and on demand.
- Acceptance: given a known IOA when reading then value and quality are shown and the row's source column reads「读回」; given a refusal or a timeout then the row keeps the last sent value with source「下发值」and no error dialog; given a nonexistent IOA then the unknown-address cause appears in the row, not as a popup.
- Depends on: g60870 #64 | Non-happy paths: timeout, negative cause, a point type that cannot be read.

**F4.3 Clock synchronisation [P1]**

- Input/trigger: write the time tag (local clock or a typed value) or read the station clock — `C_CS_NA_1`, time tag CP56Time2a (7 bytes).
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

**F5.1 Per-instance point panel, grouped by category and type [MVP]**

- Story: US5（服务 US2、US3、US8）
- Input/trigger: 每个实例一块面板；页签按类别 AI / AO / DI / DO，只显示该实例有数据的类别；类内按类型块分段（F13.6），块内按 IOA 升序。列 = 名称 / IOA / 类型 / 值 / **来源** / 品质 / 时标 / COT / 更新次数；品质展开成单个位。时标默认 UTC，转换只改显示（同 F3.3）。
- Value source: 来源 ∈ 总召 / 自发 / 读回（F4.2）/ 下发值 / 规则 / 强制 / 主站写入。主站实例的 AO/DO 行先尝试读回，读不到就显示最近一次下发值并标「下发值」；从站实例的 AI/DI 显示规则或强制来源。
- Acceptance: given 总召完成 when 打开面板 then 每类一张表、每块一个分段标题，行数与账本对象数一致；given 品质位被置位 then 该位读到 true；given 该实例只配了 DI and DO then 不渲染 AI / AO 页签；given 切换实例 then 面板不残留上一个实例的行。
- Depends on: g60870 #71 | Non-happy paths: 空表显示空态（说明「尚无数据，先总召或启动」），不是空白面板。

**F5.2 Change highlighting [P2]**

- Input/trigger: a value change highlights the row for a few seconds; a repeated identical value only increments the count.
- Acceptance: given the same value sent ten times when observed then the count is 10 and only the first arrival highlighted.
- Depends on: F5.1 | Non-happy paths: N/A.

**F5.3 CSV export [P1]**

- Input/trigger: export the current table with a fixed header, RFC 3339 tags, optional UTF-8 BOM.
- Acceptance: given a three-row table when exported then the file has four lines and every column matches the UI; given an empty table then only the header is written.
- Depends on: F5.1 | Non-happy paths: unwritable target → explicit error and no half-written file.
- Scope: CSV only for now; no spreadsheet format.

**F5.4 Manual force and master write-back (server instances only) [MVP]**

- Story: US5（服务 US4）
- Input/trigger: 行内「强制」→ 输入值；值按该点的类型校验。从站**四类点都能强制**：AI 改模拟量、DI 制造开关变位、AO 改设定值、DO 造遥控状态。
- Batch scope: 界面可多选一次提交，但**协议层没有批量命令**——`iec.TypeID.IsCommand()`（45–69）的 ASDU 只允许 1 个信息对象且禁止 SQ 位（`asdu.go:50`），SQ 仅用于监视方向的连续 IOA。所以「批量强制」= N 条独立操作，每点一条，其结果也是 N 条独立自发帧（COT 3，每点各一条）。强制本身不是协议报文：它是本地动作，经 `SetPoint` 触发自发帧（`sim/rules.go:377`）。
- Batch limits: 提交前按点类型分组校验，任一值越界则整体不提交并指出是哪一行；不做部分提交（与 F5.5 的 CSV 导入同一条原则）。
- Behavior: 强制把该点从规则上摘下来，标 `forced`，值固定；规则继续跑其他点、跳过这一个。**主站对 DO/AO 下命令等于自动强制**：值被写入、来源标「主站 X 写入」，规则不再覆盖，只有人工「取消强制」才回到规则 —— 否则 2s 翻转会把刚下的命令冲掉，现场没法测。值变化发给所有已连主站（COT 3）；值没变就不发。
- Acceptance: given 规则「2s 翻转」的 DI 点被强制为 1 when 观察 60s then 该点始终为 1，且账本没有这个点的自发帧（值没变）；given 多选 3 个同类型点 when 一次批量强制 then 账本新增 3 条自发帧（不是 1 条多对象帧），任一点越界则一条都不发并指出该行；given AI / AO / DO 行 when 点强制 then 输入按该类型校验（DI 只给 0/1，AI/AO 给数值与范围），四类都能提交；given 取消强制 then 下一次跳变（≤2s）恢复；given 主站命令写 DO 而规则正在翻它 then 值保持命令值、行标「主站 A 写入」、该条规则显示「已暂停」；given 主站实例（client）then 面板没有强制入口，只能对 DO/AO 下发，AI/DI 行内写「值由被测站决定」。
- Depends on: F5.1, F13.2 | Non-happy paths: 值越界就地红框不提交；对只读点（主站实例）调用时入口不存在，不是禁用。

**F5.5 Point table = a dataset without rules: save and client import [MVP]**

- Story: US8（服务 US2、US6）
- Input/trigger: 三种来源 —— ① 被测站总召结果「保存为点表」；② 本机某实例的数据集（拷一份）；③ CSV 导入（P1）。结构同 F13.6：类别 → 类型块 → 点。
- Output/state: **没有第二个库**。点表就是「规则为空」的数据集，和带规则的数据集存在同一个库（F13.3），条目写「名称 · 类数与点数 · 块数 · 规则数」，规则数为 0 时标「纯点表」。client 实例创建时或之后「导入点表」绑定一份拷贝。
- Acceptance: given 总召收到 3 个 ASDU 类型 when 保存 then 条目进数据集库、规则数为 0、IOA 区间与账本逐帧一致；given 把纯点表导入从站实例 then 能启动、能应答，但值不变（没有规则）；given 导入到 client then 面板按块分组，未连接时值为「—」；given 站上出现表外 IOA then 归入「未在点表中」分组并计数，绝不静默丢弃；given 站上少了点表里的 IOA then 该行保留并显示「—」。
- Depends on: F5.1, F13.3, F13.6 | Non-happy paths: 0 点时保存入口禁用；CSV 类型非法或块交错 → 指明行号与 IOA，整份不导入（不做部分导入）。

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

**F9.4 Multiple sessions (max 5) [superseded 2026-12-02 by F12.1–F12.3]**

- Original scope: up to five simultaneous connections as tabs, each with its own ledger and parameters.
- Why superseded: the 2026-12-02 brief makes the **instance** the unit (role, dataset, data directory) and raises the ceiling to ten, configurable. Isolation moved to F12.2, the ceiling to F12.3, the list itself to F12.1.
- Kept for traceability: the ID is not reused and resolves to F12.1–F12.3.

**F9.5 Bilingual interface (English / 简体中文) [P1]**

- Input/trigger: the UI follows the system locale on first run, and the language is switchable in settings; all product strings live in ICU catalogs, no literal user-facing string in code.
- Acceptance: given a Chinese system when starting fresh then the UI is Chinese; given switching to English then every screen, including error and acceptance reason strings, is English with no mixed-language residue; given a missing key then the build fails rather than rendering a key name.
- Depends on: — | Non-happy paths: an untranslated new string must break the check, not ship silently.

**F9.6 Global settings [MVP]**

- Story: US10（服务 US9）
- Input/trigger: 设置面板只有一组「通用」——全局设置里没有业务项（点表、数据集、协议参数属实例设置 F9.7，走抽屉）。分组：网络（**104 从站的主站上限 1–64，默认 16**）、数据与时标（时标显示、账本上限、暂停行为、数据根目录）、录制、外观与语言、Agent 访问。实例数上限已随 F12.3 退休，设置里不出现。
- Acceptance: given 主站上限改为 4 when 第 5 个主站连上从站 then 拒绝并说明上限，已连的 4 个不受影响；given 改数据根目录 then 只影响之后新建的实例，已存在的保留自己的目录并提示；given 设置文件损坏 then 回落默认并说明。
- Depends on: F12.3, F9.3, F9.5 | Non-happy paths: 根目录不可写 → 就地报错，保持原值。

**F9.7 Per-instance settings [MVP]**

- Story: US9
- Input/trigger: 实例设置：数据目录（默认 `根目录/inst-<序号>/`，与显示名解耦，改名不搬目录）、账本上限覆盖、数据集绑定与「重新导入」、应用连接配置。
- Acceptance: given 设了自有目录 then 该实例的录制与导出默认落这里，重启后保持；given 改名 then 目录不变；given 清除自有目录 then 回到默认目录；given 目录不可写 then 就地报错并保持原目录。
- Depends on: F9.6, F12.1 | Non-happy paths: 目录被删除 → 启动时提示并在设置里标红，不静默改用别处。

### J. Simulation

**F10.1 Outstation simulation [MVP]**

- Story: US3（服务 US4、US5）
- Input/trigger: 实例角色为 server 时启动监听。点表来自数据集的拷贝（F13.4），接受参数（K/W/T0–T3、CA、OA）来自实例配置；104 走 TCP/TLS，101 走串口或 TCP 载体（F1.3）。
- Answer policy: F13.5 — 每个类型块一个 ASDU，类内按 IOA 升序；没配的类别不回。
- Multiple masters: **仅 104**。一个 104 从站实例可被多个主站同时连接（上限在设置里调，默认 16，超过拒绝并说明）；每个连接独立建链、独立轮询、独立超时计数；点表与规则只有一份，值变化广播给所有已连主站。**101 是一对一**：从站只接受一个主站，第二个连接直接拒绝并说明「101 点对点」。
- Self-loop: 同机的主站实例可连本机从站实例，两边账本与参数完全隔离；这也是 e2e 的基座。
- Acceptance: given 配好的点表 when 外部主站总召 then 每个类型块一个 ASDU，对象数与 IOA 顺序一致；given 两个主站同时连上 then 各行独立显示，账本按连接标注来源，两边都能总召成功；given 主站 A 下命令 then 点表值变，自发帧同时到达 A 与 B；given 本机主站连本机从站 then 总召完成且两边账本不出现对方的帧；given 两个实例同时跑 then 改一个的参数不影响另一个。
- Depends on: g60870 `station.Outstation`, F12.3, F13.5 | Non-happy paths: 无点表 → 回空 ASDU，不是沉默；主站发来畸形帧 → 记日志丢弃，实例不退出；监听端口被占 → 具名错误；从站启动中就被连 → 重试而不是卡死。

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

### L. Instances (2026-12-02)

**F12.1 Instance list and lifecycle [MVP]**

- Story: US1
- Input/trigger: 新建（进向导）/ 启动 / 停止 / 改名 / 删除。每行 = 名称 · 角色 · 协议 · 端点或串口 · 状态 · 点数 · tx/rx；从站行额外显示「N 个主站」；选中一行，主区切到该实例的工作区。
- Behavior: 启动按角色建链或监听；停止释放端点；删除要求先停止，删完端口或串口立刻可被复用。
- Output/state: `none`（还没有实例）· `idle` · `starting` · `listening` · `connecting` · `ready` · `degraded` · `paused` · `failed` · `closed`。
- Acceptance: given 两个从站实例 when 都在监听 then 两行都 listening 且端点不同；given 停止 RTU-2 then 2405 可立刻被新实例使用；given 对运行中的实例点删除 then 拒绝并提示先停止；given 重启应用 then 列表、顺序、上限、目录都恢复，实例回落 idle 且不自动建链；given 名称重复 then 就地拒绝（不自动加后缀）。
- Depends on: — | Non-happy paths: 端口或串口被其他进程占用 → 行标 failed + 具名原因并保留为 idle；配置条目损坏 → 该行标「不可用」，其余照常。

**F12.2 Instance isolation [MVP]**

- Story: US1、US9
- Behavior: 每个实例持有自己的参数快照、账本、点面板、数据集拷贝、数据目录；跨实例只共享只读的库（配置库、数据集库、点表库）。
- Acceptance: given 同机 A（从站）与 B（主站）互连 when 各收 100 帧 then 两边账本各 100 条且都不出现对方的本地帧；given 改 A 的 K/W then B 的账本与帧长不变；given A 掉线 then B 仍 ready。
- Depends on: F12.1 | Non-happy paths: 一个实例的配置损坏不阻塞其余实例启动。

**F12.3 Instance ceiling [MVP]** — supersedes F9.4

- Story: US10
- Input/trigger: 全局设置「实例上限」，默认 10，范围 1–50。
- Acceptance: given 上限 10 且已有 10 when 看新建入口 then 禁用并写「已达上限 10」；given 已有 8 个 when 把上限降到 5 then 8 个仍能运行与停止，但不能新建，提示「已超出上限，停用 3 个后可新建」；given 输入 0、负数或大于 50 then 就地拒绝；given 重启 then 上限保持。
- Depends on: F12.1, F9.6 | Non-happy paths: 配置文件里超范围的值 → 回落到 10 并在设置里说明「已修正」。

**F12.4 Role fixed at creation [MVP]**

- Story: US1（服务 US2、US3）
- Input/trigger: 向导第 1 步选协议后选角色：主站 client / 从站 server；第 2 步字段按角色分支。
- Acceptance: given 选主站 when 进第 2 步 then 出现 主机 / 端口 / CA / OA，不出现监听字段；given 选从站 then 出现 监听端口 / CA / 接受参数，不出现主机；given 任何已有实例 when 找角色切换 then 不存在（只能复制或删除重建）。
- Depends on: F12.1 | Non-happy paths: N/A。

**F12.5 Duplicate an instance [P1]**

- Story: US1
- Input/trigger: 行菜单「复制」→ 副本进向导最后一步，名称与端口/串口必须改。
- Acceptance: given 复制一个 104 从站 when 不改端口就保存 then 被 F14.2 拒绝；given 改了端口 then 副本的参数与数据集拷贝完全一致，账本为空。
- Depends on: F12.1, F13.4, F14.2 | Non-happy paths: 已到上限 → 入口禁用。

### M. Datasets and point tables (2026-12-02)

**F13.1 Dataset editor: categories and type blocks [MVP]**

- Story: US4、US6
- Input/trigger: 四类页签（AI / AO / DI / DO），每类可加「类型块」：选 ASDU 类型 + IOA 起止；块内每点 = 名称 / 初值 / 品质 / 规则。
- Acceptance: given 只加 DI 一类 when 保存 then 库条目显示 1 类；given 新块的 IOA 与同类已有块重叠 then 就地红框并指出与哪块冲突；given 单块超过 1000 点 then 拒绝；given 某类为空 then 该类别不写入文件。
- Depends on: F13.6 | Non-happy paths: 初值超出该类型范围 → 就地红框；改名不影响已拷贝它的实例。

**F13.2 Change rules [MVP]**

- Story: US4
- Rules: 常量 / 周期翻转（DI、DO）/ 线性斜坡（AI、AO：起止值 + 时长 + 是否回绕）/ 随机游走（AI、AO：步长 + 边界）。规则挂在点上；块可以把一条规则批量套到块内所有点。
- Acceptance: given DI 点 2s 翻转 when 运行 then 每 2s 一次值变与一条自发帧；given AI 斜坡 0→100 用 10 分钟 when 第 5 分钟读 then 约 50（±2%）；given 随机游走跑 1 小时 then 值始终在边界内；given 给 AO 点选「周期翻转」then 下拉里不出现该项。
- Depends on: F13.1 | Non-happy paths: 时长 0、步长 0、起止值相同 → 就地拒绝。

**F13.3 Dataset library [MVP]**

- Story: US6
- Input/trigger: 存 / 改名 / 复制 / 删除；条目显示 名称 · 类数与点数 · 块数 · 规则数 · 修改时间。
- Scope: 这是**唯一**的库。client 从被测站保存的点表也进这里（规则数为 0，标「纯点表」），F5.5 不再有第二个库。
- Acceptance: given 实例已拷贝「装置 A」when 删除库里的它 then 实例点表与值不变且无提示；given 同名保存 then 确认覆盖或改名；given 文件损坏 then 该条标「不可用」并可删除，其他条目照常加载；given 重启 then 内容一致，未知字段在重新保存后仍在（版本化）。
- Depends on: F13.1、config store（同 F1.5 的目录与原子写）| Non-happy paths: 磁盘满 → 保存失败且不覆盖旧文件。

**F13.4 Import into an instance (copy) [MVP]**

- Story: US6（服务 US3）
- Input/trigger: 向导第 3 步导入，或实例设置「重新导入」；两者都是拷一份。
- Behavior: 重新导入需确认；确认后用数据集的点表、初值与规则重置该实例（账本不清空），取消则一切不变。
- Acceptance: given 导入 then 面板点数与分块与数据集逐块一致；given 重新导入并确认 then 值回到初值、规则从 t=0 重新计时；given 取消 then 点表、值与规则状态原样；given 数据集是空点表 then 实例可启动，总召回空 ASDU。
- Depends on: F13.3, F12.1 | Non-happy paths: 实例已有同类别数据 → 整体替换而不是合并，确认文案里写明。

**F13.5 Outstation answer policy [MVP]**

- Story: US3
- Behavior: 总召按类型块组包，一块一个 ASDU，块内 IOA 升序，只回配置了的类别；每个连接独立处理总召与超时；命令写点 → 值变 → 向**所有**已连主站发自发帧（COT 3）；时钟同步与计数器按 g60870 默认实现。
- Acceptance: given 配了 AI（0–5 `M_ME_NA_1`、6–10 `M_ME_NB_1`）与 DI（1001–1010 `M_SP_NA_1`）when 总召 then 3 个应答 ASDU，对象数 6 / 5 / 10，IOA 升序；given 未配 AO/DO then 总召不出现这两类且不报错；given 104 从站有两个主站已连 when 其中一个下命令 then 两个都收到自发帧，账本各自记在自己那一段；given 101 从站已有一个主站 then 第二个连接被拒绝并说明是点对点；given 一个主站断开 then 另一个照常，规则继续跑；given 未定义 IOA then 负确认 COT 47。
- Depends on: F10.1, F13.2 | Non-happy paths: 点表为空 → 空 ASDU（0 对象）；主站请求未配置的组 → 空 ASDU，不是负确认。

**F13.6 Type mapping and contiguity check [MVP]**

- Story: US4、US8
- Behavior: 每个类型块一个 ASDU 类型，且必须属于该类别 —— AI ∈ {`M_ME_NA_1`, `M_ME_NB_1`, `M_ME_NC_1`, `M_ME_TF_1`}，AO ∈ {`C_SE_NA_1`, `C_SE_NB_1`, `C_SE_NC_1`}，DI ∈ {`M_SP_NA_1`, `M_DP_NA_1`}，DO ∈ {`C_SC_NA_1`, `C_DC_NA_1`}。同一类别内同一类型必须连续，块不得重叠；不同类别可以共用 IOA。
- Acceptance: given AI 0–5 `M_ME_NA_1` + 6–10 `M_ME_NB_1` then 通过；given 再把 7 改回 `M_ME_NA_1` then 保存被拒并指出 IOA 7；given 在 AI 里放 `M_SP_NA_1` then 拒绝并列出该类的合法类型；given DI 1001 与 AI 1001 同时存在 then 允许。
- Depends on: — | Non-happy paths: IOA 超出实例的 IOA 宽度 → 就地拒绝；类别缺席不算错误。

### N. Reuse (2026-12-02)

**F14.1 Profile reuse across instances [MVP]**

- Story: US7
- Input/trigger: 向导第 3 步选已有配置，或实例设置「应用配置…」；只改连接参数，不碰点表与数据集。
- Acceptance: given 应用「现场 A」then 主机 / 端口 / CA / OA / K / W / T 全被替换，摘要标「来自 现场 A」；given 实例在运行 then 应用前要求先停止；given 手工改了其中几项 then 视为新配置，需另存（不静默覆盖库里的）。
- Depends on: F1.5, F14.2 | Non-happy paths: 库里没有可用条目 → 入口禁用并提示先保存。

**F14.2 Resource conflict detection [MVP]**

- Story: US7
- Behavior: 同一份规则用在三处 —— 保存配置、应用配置、启动实例：两个**在运行**的 server 实例不得共用同一 TCP 端口；任意两个在运行的实例不得共用同一串口设备（主站与从站都算）。
- Acceptance: given RTU-1 在 2404 监听 when 新实例填 2404 then 输入阶段就红框并指出占用者；given 两个实例先后用同一端口 then 前者停止后后者能启动；given 第二个实例选了同一串口 then 拒绝并指出占用实例；given 只保存配置不启动 then 允许重复，但给出「两者不能同时运行」的警告。
- Depends on: F12.1, F1.5 | Non-happy paths: 端口被系统里其他进程占用 → 启动时报 failed + OS 原因（冲突检测拦不到这种）。

## 3. UI handoff → design-router

The canvas has 28 boards on two pages (`light`, `dark`). The contract now declares
**51**: the 28 existing ones rebound to files, 5 new screens × light/dark, and a
third page `flow` holding the navigation map, 12 storyboards, the legend and the one
interactive board. Five areas of this brief are **not on the canvas yet**: the
instance list, the dataset editor, the asset library, the point panel and
per-instance settings. Those are `新画` and must be drawn in `04` before `05` writes
a line — a screen that is not on the canvas is not implemented. `Board` holds the
canvas file name, not a screen name.

| US | S-ID | 屏 | Board（画布文件） | Feature IDs | States to cover | 现状 |
| -- | ---- | -- | ----------------- | ----------- | --------------- | ---- |
| US1, US9, US10 | S1, S9.1–S9.2 | 实例列表（首页） | `Instances-Light/Dark.dc.html` | F12.1–F12.5, F10.1, F9.6 | none / idle / starting / listening / connecting / ready / failed / 2 个主站已连 / at ceiling / corrupt entry | 新画 |
| US2, US3, US11 | S1.2, S10.1 | 新建向导 · 1 协议与角色 | `Wizard-Step1-Light/Dark.dc.html` | F12.4 | 104 / 101 / 主站 / 从站 | 改：加角色选择 |
| US2, US3, US7, US11 | S1.3, S7.2, S10.2 | 新建向导 · 2 载体与参数 | `Wizard-Step2-Light/Dark.dc.html` | F1.3, F1.4, F12.4, F14.2 | TCP：空 / 非法值 / 端口被占 · 串口：无可用设备 / 设备被占 / 参数非法 | 改：按协议与角色分支 |
| US6, US8 | S1.4, S8.3 | 新建向导 · 3 数据与目录 | `Wizard-Step3-Light/Dark.dc.html` | F13.4, F5.5, F9.7 | 选数据集 / 纯点表 / 空点表 / 目录未设 | 改：一个库，标有无规则 |
| US2, US7, US11 | S2.1, S4.1, S10.4 | 新建向导 · 失败 | `Wizard-Failure-Light/Dark.dc.html` | F1.6, F1.3, F14.2 | 拒绝 / T1 超时 / 监听端口被占 / 串口 busy 或无权限 | 保留 |
| US6, US7, US8 | S6.3, S7.1, S8.2 | 资产库（数据集 / 连接配置） | `Assets-Light/Dark.dc.html` | F13.3, F14.1, F5.5 | 空 / 有条目 / 重名 / 条目损坏 / 纯点表条目 | 新画 |
| US4, US6 | S6.1–S6.3 | 数据集编辑器 | `Dataset-Editor-Light/Dark.dc.html` | F13.1, F13.2, F13.6 | 空 / 1 类 / 4 类 / 块重叠 / 类型不连续 / 初值越界 | 新画 |
| US2, US3, US5, US11 | S2, S4, S10.5 | 实例工作区（原主窗口） | `Workspace-Light/Dark.dc.html` | F2.1–F2.4, F4.1, F9.1, F9.2 | idle / connecting / ready / degraded / listening / paused / 多主站分段 | 改：标签条 → 左侧实例栏；删「5 个会话上限」 |
| US3, US5, US8 | S2.4, S3.1, S4.2, S5.2, S11.1–S11.3, S8.3 | 点面板 | `Points-Light/Dark.dc.html` | F5.1–F5.5 | 空 / 四类页签 / 主站只读 / 强制行 / 读回 / 读不到显示下发值 / 主站写入 / 10 000 行 / 表外 IOA | 新画（`Objects` 并入，避免两个「点表」） |
| US2 | S3 | 命令抽屉 | `Commands-Light/Dark.dc.html` | F4.4–F4.6 | 未连接 / 选择中 / 执行中 / 正 / 负 / 超时 | 保留 |
| US9 | S12.1 | 实例设置 | `Instance-Settings-Light/Dark.dc.html` | F9.7, F12.1, F13.4 | 默认目录 / 自定义 / 不可写 / 重新导入确认 | 新画（也可做成 Instances 的右侧抽屉，`04` 定） |
| US10 | S9.1–S9.2 | 设置 | `Settings-Light/Dark.dc.html` | F9.3, F9.5, F9.6 | 默认 / 已修改 / 实例上限低于现有实例数 / 主站上限低于当前连接数 / 根目录不可写 | 改：加实例上限、主站上限、数据根目录 |
| US1–US5 | — | 状态与边界 | `States-Light/Dark.dc.html` | — | starting / listening / failed / 端口冲突 / forced / degraded | 改：补 5 组状态 |
| C1 (1.4) | — | 报文详情 | `Detail-Light/Dark.dc.html` | F3.1–F3.5 | 有效 / 截断 / 未知类型 / 对比 / 4 窗上限 | 保留 |
| C1 (1.4) | — | 过滤条 | `Workspace-Light/Dark.dc.html` | F2.5–F2.7 | 无命中 / 多条件 / 非法值 | 保留 |
| C4 (1.4) | — | 文件传输 / 冗余 | 未画 | F6.*, F7.1 | — | 待该片拆 US 后再画 |
| agent | — | 设置 · Agent 访问 | `Agent-Dialog-Light/Dark.dc.html`（`art_0mx5f4lev8a6cfa5b9b896733`） | F11.12, F11.13 | off / listening / client attached / port taken / token not writable | 保留 |

`Simulation` board retires: with F10.1 promoted to MVP, a server instance *is* the
simulation, and its controls live in `Instances` + `Points` + `Dataset-Editor`. Say
so on the canvas instead of keeping a stale panel.

### 3.1 No design

| F-ID | 为什么没有界面 |
| ---- | -------------- |
| F11.1–F11.11, F11.14 | MCP 是机器接口；唯一界面是「设置 · Agent 访问」 |
| F8.2 | 退出码属于 CLI 契约，不是屏 |
| F13.5 | 从站应答策略是引擎行为，只在点面板与账本上可见 |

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
| shell / UI | F9.1–F9.3 | MyGo views read the model only; side effects go through command objects | `ui.NewTester` plus golden images | MVP |
| `internal/mcp` (handler, registry, envelope) | F11.1, F11.6, F11.10 | one transport-agnostic handler; calls session/plan/ledger/objects/sim and never g60870 directly; owns the code enumeration and the schemas | stdio contract tests plus a full stdout purity scan | MVP |
| `internal/mcp` session tools | F11.2, F11.5 | one tool is one session method; validation before the call; the read-only gate lives in the registry, not in each tool | loopback outstation, one case per tool | MVP |
| `internal/mcp` read tools | F11.3, F11.4, F11.11 | reads ledger and object snapshots; cursor arithmetic has one owner; the wait loop has one owner | 100 k-row paging without gap or duplicate; deadline assertions | MVP |
| `internal/mcp` plan tools | F11.7 | reuses `plan.Parse`/`Load` and `Runner`; serializes the `Report`, never reimplements execution | exit-code parity with `iecscope run` | P1 |
| `internal/mcp` simulation tools | F11.9 | wraps `sim.Listen` and `Outstation` | external master against it | P1 |
| `internal/mcp` recording tools | F11.8 | capture writer and reader plus the objects CSV writer | frame-count equality | P1 |
| `internal/mcp` transport | F11.12, F11.13 | stdio and HTTP behind the same handler; token auth; loopback by default | HTTP client harness | P2 |
| settings (UI) | F11.13 | reads and writes the settings model and starts or stops the endpoint; no protocol logic of its own | state tests plus a golden image | P2 |
| instances | F12.1–F12.5 | owns the list, the lifecycle and endpoint reservation; one instance = one session + one panel model + one data directory; no mutable state is shared between instances | loopback A(server) ↔ B(client) on `127.0.0.1`, both ledgers stay separate | MVP |
| datasets / point tables | F13.1–F13.6, F5.5 | one model `category → type block → point`; type legality, contiguity and overlap are pure validation living with the model; the library stores copies, never references | table-driven validation cases; save/load round-trip preserves unknown fields | MVP |
| simulation engine | F13.2, F13.4, F13.5 | wraps `station.Outstation`; rules tick on a scheduler a virtual clock can advance; a forced point is a flag the ticker consults | external master plus advance-clock assertions | MVP |
| settings (global / per instance) | F9.6, F9.7 | one settings model, one store, two scopes; path resolution stays in the store | temp-directory tests, unwritable directory, ceiling correction | MVP |

The MCP handler is transport-agnostic from the first commit, so F11.12 adds a
listener rather than a second implementation. Protocol revision and SDK are chosen
by `plan-weave`, not here; the official Go SDK is on v1.9.0 as of 2026-12-01, so
nothing has to be framed by hand.

Stack order: F11.1 + F11.6 + F11.3 + F11.4 first — that is the demoable loop —
then F11.2 + F11.5 for control, then the P1 block, then the P2 block.

The instance slice has its own dependency order: the point model and its validation
(F13.6) before the editor (F13.1) before rules (F13.2) before the answer policy
(F13.5); the instance list and isolation (F12.1, F12.2, F12.4) before the conflict
check (F14.2); panels last, because they read everything above. No schedule is fixed
here — that is `plan-weave`'s job.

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
| F9.3, F9.5 | 设置 | shell, i18n | layout survives restart; missing key fails the build | #14 |
| F9.4 | — | — | superseded by F12.1–F12.3 | — |
| F10.1, F10.2 | 模拟 | simulation | external master against it; 24 h patrol log | #18 |
| F11.1, F11.6, F11.10 | —（无界面） | `internal/mcp` | stdio contract; stdout purity; code table | #31 |
| F11.2, F11.5 | —（无界面） | `internal/mcp` | loopback, one case per tool; gate proven by an unchanged tx counter | #31 |
| F11.3, F11.4 | —（无界面） | `internal/mcp` | cursor paging; deadline and state-change assertions | #31 |
| F11.7, F11.8, F11.9 | —（无界面） | `internal/mcp` | plan parity; frame-count equality; external master | #31 |
| F11.11, F11.12, F11.14 | —（无界面） | `internal/mcp` | notification, 401, rendered prompt text | #31 |
| F11.13 | 设置 · Agent 访问 | settings, `internal/mcp` | the agent ledger fills alone; the window ledger and session stay untouched | #31 |
| F12.1, F12.2, F12.4 | 实例列表 / 向导 | instances | loopback A↔B; ledgers never mix; restart lands on idle | TBD |
| F12.3, F9.6 | 设置 | settings | ceiling lowered below the current count | TBD |
| F13.1–F13.3, F13.6 | 数据集编辑器 / 资产库 | datasets | contiguity rejected with the IOA named; corrupt entry isolated | TBD |
| F13.4, F13.5, F10.1 | 实例工作区 | simulation | 3 ASDUs per interrogation, IOA ascending | TBD |
| F5.1, F5.4 | 点面板 | objects | four category tabs; force suppresses the tick | TBD |
| F5.5 | 点面板 / 向导 3 | datasets | a table saved from an interrogation matches the ledger | TBD |
| F14.1, F14.2 | 向导 2 / 实例设置 | instances, config store | port conflict named at input time | TBD |
| F9.7 | 实例设置 | settings | recordings land in the instance directory | TBD |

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
| 6 | Concurrent sessions | ~~Maximum 5 (F9.4)~~ — superseded 2026-12-02 by #26: default 10, configurable, hard cap 50 |
| 7 | Recording format | Reuse the g60870 `capture` format (F2.8) |
| 8 | Simulation | Both roles supported: outstation (F10.1, MVP as of 2026-12-02) and unattended master (F10.2, P2) |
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

### Instance model (2026-12-02)

| # | Question | Decision |
| - | -------- | -------- |
| 25 | 实例是什么 | 一个实例 = 一个协议端点。角色创建时定死、不可切换，换角色就删除重建或复制；实例持有自己的参数、账本、点面板、数据集拷贝、数据目录（F12.1–F12.4） |
| 26 | 并发上限 | 默认 10，设置可改，硬顶 50；降上限不杀已有实例，只挡新建（F12.3，supersedes #6） |
| 27 | 数据集是引用还是拷贝 | 拷贝。库里的修改与删除不影响任何已建实例；要更新就手动「重新导入」并确认（F13.3, F13.4） |
| 28 | 面板强制 | 只在从站实例存在；主站面板只读，值由被测站决定（F5.4） |
| 29 | 点表结构 | 类别 → 类型块 → 点；固定四类 AI/AO/DI/DO，类别可缺席；同类同类型必须连续，块不重叠；不同类可共用 IOA（F13.6） |
| 30 | 点表来源 | 被测站（总召结果保存）、本机某实例的数据集（拷一份）、CSV 导入（P1）；同工具互联时以 mock 从站那份数据集为准（F5.5） |
| 31 | 重启后的实例状态 | 回落 `idle`，不自动建链、不自动监听 —— 测试工具不该在没人看着时占端口（F12.1） |
| 32 | 实例重名 | 拒绝并就地报错，不自动加后缀（F12.1） |
| 33 | 端口 / 串口冲突判定 | 只在**运行中**判定；保存配置允许重复但给警告；端口被系统进程占用算启动失败，不算冲突检测（F14.2） |
| 34 | 101 在本期 | 是。F1.3 升 MVP，新增 US11 + S10；非平衡是向导默认，平衡是开关；**一对一**：一条链路一个主站、一个站地址，不支持总线多站；101 over TCP 载体沿用决策 #11 的同一套验收 |
| 35 | 一个从站实例的主站数 | **104 允许多个**，上限在设置面板调（默认 16，范围 1–64），超过拒绝并说明，降上限不踢已有连接：每条连接独立建链 / 轮询 / 超时，点表与规则只有一份，自发帧广播给所有已连主站，账本按连接分段标注；**101 只允许一个**，第二个连接拒绝（F10.1, F13.5, F9.6） |
| 36 | 点表与数据集 | 合并成一个模型、一个库：点表 = 规则为空的数据集；client 从被测站保存的点表进同一库、标「纯点表」；点 ↔ 报文类型的映射仍然必做（F13.6, F13.3, F5.5） |
| 37 | AO/DO 的值显示 | AO/DO 是读写属性：面板先尝试读回（`C_RD_NA_1`），读到就显示并标来源「读回」；读不到就显示最近一次下发值并标「下发值」；面板加「来源」列（F4.2, F5.1） |
| 38 | 控制范围与写回 | 主站只能对 DO/AO 下发，AI/DI 只读；**主站写入后该点自动转 forced**，规则不再覆盖，只有人工取消强制才回到规则；从站**四类点都能强制**（AI 改模拟量、DI 造开关变位、AO 改设定值、DO 造遥控状态）（F5.4, F13.5） |

## Open questions

- CSV 点表的列定义还没定（建议 `ioa,category,type,name,initial`，与 F5.3 的导出头对齐）。F5.5 的 CSV 路径是 P1，不挡 MVP。
- 实例列表是首页还是常驻侧栏，属于 `02` 的版式决定，本文件不定。
- 1.4 的 C1–C7 片还需要各自的 US 与场景步骤，`03` 才能把契约升到 `schema: 2`；这个缺口是显式登记的，不是遗漏。
