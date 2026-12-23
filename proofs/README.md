# Proof boundaries

`specs/typography.allium` models admission of three semantic font roles under a
verified-input flag. `specs/design-system.allium` models release admission under
current/verified/review-bound flags. These flags represent external checks; the
models do not prove hashes, identities, bytes, accessibility, glyphs or browser
rendering. The Go reducer the build and release commands use
(internal/designsystem/policy.go) is compared with every compiled transition, including
rejected inputs, by the Go checker `cmd/proof-check`, and guard-removal controls must
disagree with it; `go test` holds it to the same transitions and controls, frozen in
comparison/design-system-build/corpus/models. `cmd/proof-check` and `cmd/proof-run`
replaced `proofs/check.py`, `proofs/run.py` and their Python reducer `scripts/policy.py`
(kept only until they are retired); comparison/design-system-proofs/record.json records
the comparison.

Use the canonical Abakuc docs evaluator pinned in dependencies.lock.json: the checker
verifies the pinned docs files (the Go evaluator `proofs/go` and the locks) and then calls
`proofgate`, built from that checkout, for tool verification, compilation and Bend proofs.
It is a development verification dependency only; application packages contain no
checker or reference to Vinculum/Holodeck. Input hashes and negative controls are in
manifest.json. Full generated evidence stays outside source control.

```sh
GOWORK=off CGO_ENABLED=0 go build -trimpath -o bin/linux-amd64/proof-check ./cmd/proof-check
GOWORK=off CGO_ENABLED=0 go -C ../docs/proofs/go build -trimpath -o "$PWD/bin/linux-amd64/proofgate" ./cmd/proofgate
bin/linux-amd64/proof-check --docs ../docs --tools ../docs/.tools/linux-x64 \
  --conformance-only --output ../local-evidence/design-system-conformance
make proof   # bin/<os>-<arch>/proof-check with the ARM64 tools and kernel
go run ./cmd/proof-run --docs ../docs --tools TOOLS --kernel KERNEL --output evidence/proof
```

The first command checks parsing/enumeration/reference equivalence and implementation
conformance; it is NOT a BendTT proof. `make proof` requires the pinned ARM64 tools and
Lean-built kernel; `cmd/proof-run` builds the checker and proofgate for linux/arm64 and
runs the checker in the bounded, network-disabled container, as CI does. Missing
tools/kernel block the proof and release. Prepare them with the docs `proofgate prepare`
and `docsnative build-kernel` (docs `ci/go-native`), following the docs README. The result's `checker_sha256` is the
digest of every source file the checker is built from (internal/proofgate.CheckerDigest),
which admit-release requires; proofs/check.py recorded the digest of itself.
The release workflow requires both model proofs, negative controls and implementation
checks. This is explicit candidate evaluator policy, self-reviewed under bootstrap;
there is no fictitious independent review or automatic visual baseline approval.

The supplemental confirmation check runs in the same pinned environment with a
separate output directory. It compares all 128 state/input pairs with the shipped
JavaScript predicate and requires each of three guard removals to change 16 verdicts.
The three flags abstract host observations. DOM invalidation is checked by Playwright.
This evidence cannot authorise a transfer or satisfy a release review.

The static sphere is a presentation export. Existing release admission and
typography models remain unchanged. Image fidelity, anchor behaviour and
accessible names require separate visual and browser checks.
