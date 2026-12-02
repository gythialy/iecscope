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

## check: everything a commit must pass before it is green
check: fmt-check vet vet-mygo lint race
	@echo "check: clean"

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

.PHONY: help build app package dev dev-web vet-mygo test race lint fmt fmt-check vet check run plan e2e screenshots icons assets site clean
