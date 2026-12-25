# iecscope — build, test and check the way CI does.
#
# The tool versions here are the ones the workflows pin, so `make check` and a
# green run mean the same thing. Override any of them from the command line,
# e.g. `make lint GOLANGCI=v2.16.0`.

GOFUMPT  ?= v0.12.0
GOLANGCI ?= v2.15.0

BIN  ?= bin/iecscope
PLAN ?= plan.yaml

.DEFAULT_GOAL := help

## help: list the targets
help:
	@awk -F': ' '/^## / {printf "  \033[36m%-10s\033[0m %s\n", substr($$1, 4), $$2}' $(MAKEFILE_LIST)

## build: build a plain binary into bin/iecscope, for a quick check
build:
	@mkdir -p $(dir $(BIN))
	go build -trimpath -o $(BIN) .

## app: build the .app bundle, signed, without the disk image
app:
	go tool mygo build -skip-dmg

## package: build what a user installs, the disk image included
package:
	go tool mygo build

## dev: run the real app with live reload
dev:
	go tool mygo dev

## dev-web: the same UI in a browser tab
dev-web:
	go tool mygo dev -web

## vet-mygo: the project checks MyGo ships (assets, configuration)
vet-mygo:
	go tool mygo vet .

## test: run the tests once
test:
	go test ./...

## race: run the tests under the race detector, which is what CI runs
race:
	go test -race ./...

## lint: run golangci-lint at the pinned version
lint:
	@command -v golangci-lint >/dev/null || { echo "golangci-lint not found; install $(GOLANGCI) or run: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI)"; exit 1; }
	golangci-lint run

## fmt: format with gofmt and gofumpt
fmt:
	gofmt -w .
	go run mvdan.cc/gofumpt@$(GOFUMPT) -w .

## fmt-check: fail when a file is not formatted
fmt-check:
	@out=$$({ gofmt -l .; go run mvdan.cc/gofumpt@$(GOFUMPT) -l .; } | sort -u); \
	if [ -n "$$out" ]; then printf 'needs formatting:\n%s\n' "$$out"; exit 1; fi

## vet: run go vet
vet:
	go vet ./...

## vet-linux: vet the tree the way CI builds it
#
# CI runs on Linux while this checkout is usually macOS. A termios ioctl number
# is not portable, and the difference is invisible to a local vet: the BSDs say
# TIOCGETA, Linux says TCGETS. Vetting a Linux build here is what turns that
# into a local failure instead of a red PR.
vet-linux:
	GOOS=linux GOARCH=amd64 go vet ./...

## check: everything a commit must pass before it is green
##
## design-check is in here on purpose. `make check` used to be fmt/vet/lint/race
## only — code that compiles and is clean, which is exactly what a window that
## draws five of a board's twelve fields also is. The design gate has to be part
## of the definition of green, or it is a thing someone remembers to run.
check: fmt-check vet vet-linux vet-mygo lint race design-check stack-check rules-audit
	@echo "check: clean"

## stack-check: 契约声明的技能，与 go.mod 实际编译的那一版，是不是同一套 API
##
## 2026-12-09 之前没有任何门看这件事。`contract.stackSkills` 只检查数组非空，
## 于是「填了 mygo-usage」就算合规 —— 而 mygo-usage 讲的是 1.0 的 Signal/Store，
## 一个 v0.11 的项目照它写，写出的是 go.mod 里没有的东西。
## 栈属于项目：哪一版、哪些技能适用，写在 docs/design/stack-mygo.md。
stack-check:
	@node tools/stack-check.mjs

## design-check: 画板 ↔ 实现在字段和框架两层的一致性
##
## 这是 `check` 的设计面。它在 2026-12-08 之前只有一件工具（06 的 parity），
## 而 parity 只看得见「契约点名过的 observable」—— 概览没有流程步，于是它
## 12 行里有 7 行缺失、四道门全绿。这两门补的就是那一层。
##
## 没有跳过开关：红的时候它说的是真话，补 UI 之后跑绿，不靠跳过来换绿。
design-check:
	@$(MAKE) --no-print-directory field-parity-selftest
	@$(MAKE) --no-print-directory chrome

## field-parity-selftest: field-parity 的 11 条 fixture
##
## 每条 fixture 自建 canvas / dump / contract / scope 再跑一遍门，不读仓库文件：
## 读仓库的 fixture 只能证明今天的读数，规则没实现时它也会过。
field-parity-selftest:
	@node tools/canvas-audit/field_parity_selftest.mjs

## field-parity: 画板字段 ↔ 实现字段（双向；缺字段是红）
##
## 它拦的是「契约全绿、屏幕少一半字段」：概览的板有 12 行，实现画了 5 行，
## 而 G3 只检查契约登记的 observable —— 概览没有流程步，就把它的字段全漏了。
##
## 数据来自 `go test ./ui -run TestDumpStructure` 写出的 build/canvas/structure.json。
field-parity:
	@go test ./ui -run TestDumpStructure -count=1 >/dev/null || { echo "structure dump failed"; exit 1; }
	@node tools/canvas-audit/field_parity.mjs

## chrome-parity: 四个共享区（顶栏/工具栏/侧栏/状态栏）的条目 ↔ 画板
##
## 它拦的是「框架走了样」：设计稿把品牌画在侧栏顶部，实现放进了顶栏；
## 实现顶栏多出连接芯片、会话页签，画板没有 —— 这些 G3 全看不见，因为它们
## 既不是流程步，也不是字段行。
chrome-parity:
	@go test ./ui -run TestDumpStructure -count=1 >/dev/null || { echo "structure dump failed"; exit 1; }
	@node tools/canvas-audit/chrome_parity.mjs

## chrome: 两门一起跑（字段 + 框架）
##
## 两门都跑完再汇总：一门红了不该把另一门的输出吞掉，两份清单要一起看。
chrome:
	@go test ./ui -run TestDumpStructure -count=1 >/dev/null || { echo "structure dump failed"; exit 1; }
	@node tools/canvas-audit/field_parity.mjs; fp=$$?; \
	 node tools/canvas-audit/chrome_parity.mjs; cp=$$?; \
	 echo; [ $$fp -eq 0 ] && echo "field parity: 通过" || echo "field parity: 有缺口"; \
	 [ $$cp -eq 0 ] && echo "chrome parity: 通过" || echo "chrome parity: 有缺口"; \
	 test $$fp -eq 0 -a $$cp -eq 0

## contract-eval: 契约 observable ↔ 实测证据判定器（含 fixture 自测）
contract-eval:
	@node tools/contract-eval/selftest.mjs

## check-fields: 每条 observable 必带 measuredAt（规矩 63）
check-fields:
	@node tools/contract-eval/run.mjs --check-fields

## rules-audit: 新规矩准入（规矩 57 v4）— 8 条 fixture 自测 + 审计 docs/rules.json
rules-audit:
	@node tools/rules-audit/selftest.mjs
	@node tools/rules-audit/rules-audit.mjs

## gate-real: S0 底座门 — 真机 smoke：行/按钮/输入框/chip 四类控件点下去有变化
##
## Launches the packaged .app over a throwaway HOME, presses one control of
## each class and requires pixels inside the target region to change after the
## press (the frame before the press already has the pointer hovering, so a
## hover reaction never counts). Report: build/gate/<sha>/smoke.json.
## Needs a real macOS desktop session — it posts Quartz clicks.
gate-real: app
	@python3 tools/realapp/probe/probe.py

## run: open the window
run:
	go run .

## plan: run a YAML plan headless, e.g. make plan PLAN=smoke.yaml
plan:
	go run . run $(PLAN)

## e2e: cross-check a third-party stack (red until g60870#84 and #85 are fixed)
e2e: build
	cd tools/e2e && go run . -iecscope ../../$(BIN)

## screenshots: render docs/images from the real view
screenshots:
	go run ./tools/screenshots

## shot BOARD=<id>: render one board's implementation frame into build/visual
##   e.g. make shot BOARD=workspace-light
shot:
	@test -n "$(BOARD)" || { echo "usage: make shot BOARD=<board-id>"; exit 2; }
	go run ./tools/screenshots -out build/visual
	PLAYWRIGHT_DIR=$${PLAYWRIGHT_DIR:-$$HOME/.cache/pw} node tools/verify/shot-compare.mjs \
		--board $(BOARD) --impl-dir build/visual --out build/visual

## visual: every screen board, canvas beside implementation, into build/visual
##   A picture is not a verdict: read each pair, then fix or record why not.
visual:
	go run ./tools/screenshots -out build/visual
	PLAYWRIGHT_DIR=$${PLAYWRIGHT_DIR:-$$HOME/.cache/pw} node tools/verify/shot-compare.mjs \
		--all --impl-dir build/visual --out build/visual

## icons: render resources/icon.png, the app icon mygo build turns into .icns/.ico
icons:
	@command -v rsvg-convert >/dev/null || { echo "rsvg-convert not found; install librsvg"; exit 1; }
	@mkdir -p resources
	rsvg-convert -w 1024 -h 1024 tools/banner/mark.svg -o resources/icon.png

## assets: regenerate .github/assets and the app icon (requires rsvg-convert)
assets: icons
	@mkdir -p .github/assets
	rsvg-convert -w 2560 -h 1280 tools/banner/banner.svg -o .github/assets/banner.png
	rsvg-convert -w 1280 -h 640 tools/banner/banner.svg -o .github/assets/social-preview.png
	rsvg-convert -w 512 -h 512 tools/banner/mark.svg -o .github/assets/icon.png
	cp tools/banner/mark.svg .github/assets/mark.svg

## site: serve the GitHub Pages landing page at http://127.0.0.1:8000
site:
	python3 -m http.server 8000 --directory docs

## clean: remove build output
clean:
	rm -rf $(dir $(BIN)) build/

.PHONY: help build app package dev dev-web vet-mygo test race lint fmt fmt-check vet check design-check chrome field-parity field-parity-selftest chrome-parity run plan contract-eval check-fields rules-audit gate-real e2e screenshots shot visual icons assets site clean
