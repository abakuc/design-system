PYTHON ?= python3
GO ?= go
# The Go command (cmd/design-system) is the live implementation. The Python scripts
# stay as the fallback until they are retired: DESIGN_SYSTEM_RUNTIME=python selects them.
DESIGN_SYSTEM_RUNTIME ?= go
COMPARE_WORK ?= $(CURDIR)/../local-evidence/design-system-comparison
ifeq ($(DESIGN_SYSTEM_RUNTIME),python)
BUILD = $(PYTHON) scripts/build.py
GENERATE = $(PYTHON) scripts/generate-tokens
VERIFY_FONTS = $(PYTHON) scripts/verify-fonts
UNIT = $(PYTHON) -m unittest discover -s tests/unit -v
PACK = $(PYTHON) scripts/pack.py
BUILD_PREVIEW = $(PYTHON) scripts/build-preview.py
else
DESIGN_SYSTEM = GOWORK=off $(GO) run ./cmd/design-system
BUILD = $(DESIGN_SYSTEM) build
GENERATE = $(DESIGN_SYSTEM) generate-tokens
VERIFY_FONTS = $(DESIGN_SYSTEM) verify-fonts
UNIT = GOWORK=off $(GO) vet ./... && test -z "$$(gofmt -l cmd internal)" && GOWORK=off $(GO) test ./...
PACK = $(DESIGN_SYSTEM) pack
BUILD_PREVIEW = $(DESIGN_SYSTEM) build-preview
endif
.PHONY: build generate verify pack preview browser proof compare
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
# Python reference against the Go command on the frozen corpus (runtime ownership
# migration, comparison/design-system-build). Needs git history for the corpus states.
compare:
	GOWORK=off $(GO) run ./cmd/design-system-compare -python $(PYTHON) -work $(COMPARE_WORK) -record $(COMPARE_WORK)/record.json -controls
