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
	npm run catalogue
	$(PYTHON) -m http.server 8030 --bind 127.0.0.1 --directory preview-dist
browser: build
	npm run catalogue
	npx playwright test
# The Go proof checker (cmd/proof-check, which replaced proofs/check.py) and the docs
# Go evaluator it calls (proofgate, built from the pinned ../docs checkout), side by
# side in bin/<os>-<arch>; the checker verifies the docs pins before running proofgate.
HOST = $(shell GOWORK=off $(GO) env GOOS)-$(shell GOWORK=off $(GO) env GOARCH)
proof:
	GOWORK=off CGO_ENABLED=0 $(GO) build -trimpath -o bin/$(HOST)/proof-check ./cmd/proof-check
	GOWORK=off GOPROXY=off CGO_ENABLED=0 $(GO) -C ../docs/proofs/go build -trimpath -o $(CURDIR)/bin/$(HOST)/proofgate ./cmd/proofgate
	bin/$(HOST)/proof-check --docs ../docs --tools ../docs/.tools/linux-arm64 --kernel ../docs/.tools/kernel-linux-arm64/bendtt --output ../local-evidence/design-system-proof
