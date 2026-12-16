# stage 05 · 证据快照

| 字段 | 内容 |
| --- | --- |
| artifact | 代码 + 测试 |
| flow | 124 步全有测试，结构 26/26 |
| evidence | `go test ./... -count=1` → 全绿（17 包，1 包无测试）；统一双口径：`go test -list ".*" ./...` 顶层 Test = 530（根 3 · applog 3 · config 17 · dataset 19 · filetransfer 14 · i18n 7 · instance 31 · ledger 20 · mcp 50 · objects 4 · plan 25 · record 5 · redundancy 3 · session 37 · sim 17 · ui 275），`go test -v ./... -count=1` 含子测 RUN = 623、--- PASS = 530、FAIL = 0（2026-12-12 批一复测）。收口批一更正（2026-12-12）：上轮「List 本就经 note 落行」结论有误——`ui/files.go:listFiles` 失败分支曾只写信息行（msg），结果行与 CSV 只读 `Results()`，目录失败不落行；client 层 `Directory` 的 note/do 本就记录，本批已修 UI 对齐（msg+Results 同写、失败块与导出自洽，断言 `TestFilesListFailureRecordedAndExported`），不得再引旧口径；折叠字形与 IOA 预览的 Tester 证据只证应用侧机制，真机到达/真键盘待四门。旧数 552/271 与 502/618 均非此口径：552 是 stage-05 当日混合计数、271 是 ui 顶层旧数（今 275）、502/618 对应批一前树（今 +5 断言：根 +1、ui +4，净 +28/+5 系整改期他批新增，非本批引入）；parity → all checks passed（flow tests 124/124）；契约 verify / semantics / style-ownership 全绿。PM 首轮复核不通过后逐项修复（手动断开改走 `a.link()`、定时器持锁赋值 + 失败循环重拨、S22.2 真链路、ReplayInit 只作用于重连、SkipVerify 不丢证书、观察者改到主站分发处修 ACT_CON 时序竞态），Evaluator 按 PM 清单复验通过（必须修 6/6、应修 5/5）；follow-up 的 ReplayInit 仅重连、证书装配断言、ze_debug 删除均已在本轮一并关闭 |
| approved | 2026-12-11 |
