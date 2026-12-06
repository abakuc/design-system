# Proof boundaries

`specs/typography.allium` models admission of three semantic font roles under a
verified-input flag. `specs/design-system.allium` models release admission under
current/verified/review-bound flags. These flags represent external checks; the
models do not prove hashes, identities, bytes, accessibility, glyphs or browser
rendering. `scripts/policy.py` is compared with every compiled transition, including
rejected inputs. Guard-removal controls must disagree with that reducer. The Go reducer
the build and release commands use (internal/designsystem/policy.go) is held by `go test`
to the same transitions and controls, compiled by this checker and frozen in
comparison/design-system-build/corpus/models.

Use the canonical Abakuc docs portable checker pinned in dependencies.lock.json.
It is a development verification dependency only; application packages contain no
checker or reference to Vinculum/Holodeck. Input hashes and negative controls are in
manifest.json. Full generated evidence stays outside source control.

```sh
python3 proofs/check.py --docs ../docs --tools ../docs/.tools/linux-x64 \
  --conformance-only --output ../local-evidence/design-system-conformance
python3 proofs/check.py --docs ../docs --tools ../docs/.tools/linux-arm64 \
  --kernel ../docs/.tools/kernel-linux-arm64/bendtt \
  --output ../local-evidence/design-system-proof
```

The first command checks parsing/enumeration/reference equivalence and implementation
conformance; it is NOT a BendTT proof. The second requires the pinned ARM64 tools and
Lean-built kernel. Missing tools/kernel block the proof and release. Prepare them
with the docs-owned portable prepare.py and ci/build-kernel.py, following its README.
The release workflow requires both model proofs, negative controls and implementation
checks. This is explicit candidate evaluator policy, self-reviewed under bootstrap;
there is no fictitious independent review or automatic visual baseline approval.
