PYTHON ?= python3
.PHONY: build generate verify pack preview browser proof
build:
	$(PYTHON) scripts/build.py > /dev/null
generate:
	$(PYTHON) scripts/generate-tokens
verify: build
	$(PYTHON) scripts/verify-fonts
	$(PYTHON) -m unittest discover -s tests/unit -v
pack: verify
	$(PYTHON) scripts/pack.py
preview: build
	$(PYTHON) scripts/build-preview.py
	$(PYTHON) -m http.server 8030 --bind 127.0.0.1 --directory preview-dist
browser: build
	$(PYTHON) scripts/build-preview.py
	npx playwright test
proof:
	$(PYTHON) proofs/check.py --docs ../docs --tools ../docs/.tools/linux-arm64 --kernel ../docs/.tools/kernel-linux-arm64/bendtt --output ../local-evidence/design-system-proof
