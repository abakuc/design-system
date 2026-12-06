PYTHON ?= python3
GO ?= go
DESIGN_SYSTEM = GOWORK=off $(GO) run ./cmd/design-system
BUILD = $(DESIGN_SYSTEM) build
GENERATE = $(DESIGN_SYSTEM) generate-tokens
VERIFY_FONTS = $(DESIGN_SYSTEM) verify-fonts
UNIT = GOWORK=off $(GO) vet ./... && test -z "$$(gofmt -l cmd internal)" && GOWORK=off $(GO) test ./...
PACK = $(DESIGN_SYSTEM) pack
BUILD_PREVIEW = $(DESIGN_SYSTEM) build-preview
.PHONY: build generate verify pack preview browser proof
build:
	$(BUILD) > /dev/null
generate:
	$(GENERATE)
verify: build
	$(VERIFY_FONTS)
	$(UNIT)
pack: verify
	$(PACK)
preview: build
	$(BUILD_PREVIEW)
	$(PYTHON) -m http.server 8030 --bind 127.0.0.1 --directory preview-dist
browser: build
	$(BUILD_PREVIEW)
	npx playwright test
proof:
	$(PYTHON) proofs/check.py --docs ../docs --tools ../docs/.tools/linux-arm64 --kernel ../docs/.tools/kernel-linux-arm64/bendtt --output ../local-evidence/design-system-proof
