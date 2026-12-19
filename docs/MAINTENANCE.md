# Updates, provenance and distribution

The adopted upstream release is Katagami v1.8 at
2cfb37fcabd101faa0f35519007baa2cfa19e023. Original source and output bytes are pinned in
typography/katagami/{upstream.lock.json,fonts.lock.json}. OFL.txt retains the upstream
copyrights and the Plex RFN notice. The Abakuc source licence does not limit OFL rights.

The font fetch and qualification scripts (scripts/fetch-fonts, scripts/qualify-fonts.py)
were withdrawn without a port under the runtime ownership law (abakuc/docs#139); they
remain in Git history at a9bf939b. A future font update writes its fetch and
qualification steps afresh in Go. Future adoption requires reviewing
README/SPEC/RELEASE/OFL, exact release commit, acquisition URLs, hashes and coverage.
Do not change hashes to conceal unexpected upstream changes. Normal builds stay offline.

The four normal Sans/Mono subsets came from the hash-pinned subset-origin.py.
Text and italics are byte-identical upstream core subsets. The script is historical
provenance checked by verify-fonts. Do not run it or install the old decoder.
The obsolete installation instructions were retired after
[GHSA-9v8h-qqgm-4m35](https://github.com/advisories/GHSA-9v8h-qqgm-4m35).
Future updates require a fresh, reviewed toolchain and regenerated evidence.

The original Python 3.14.4 environment used these wheel SHA-256 values.

| Historical input | Digest |
| --- | --- |
| FontTools 4.61.1 | 17d2bf5d541add43822bcf0c43d7d847b160c9bb01d15d5007d84e2217aaa371 |
| Brotli 1.2.0 | cf9cba6f5b78a2071ec6fb1e7bd39acf35071d90a81231d67e92d637776a6a63 |
| Retired requirements file | e2f2c04fe404de1e68b95e5ee419d6502e2af51741540eddf332a340762ffcbb |

`make generate` generates CSS from the authoritative lock and JSON tokens; `make verify`
rejects drift. `make pack` builds deterministic npm tarball and release ZIP. Both carry
identical dist bytes. npm metadata has no install hooks or application runtime dependency.
Do not publish to the public npm registry: publishConfig binds npm.pkg.github.com and
public access. Check package visibility separately in GitHub Packages.

Release workflow: create the exact version tag only after reviewing the candidate;
dispatch release.yml from main with version_tag and SHA256(dist/manifest.json).
The workflow resolves that tag once and verifies the immutable source commit, then
rechecks the tag binding before publication. Workflow repairs never move source tags. Full verification
and pinned ARM64 model proof must pass first. The review input is an operator attestation
bound to the manifest, not independent review. Failed or partial publication requires
reconciliation; never overwrite a published version or silently retry under a new tag.
New visual baselines and performance budgets require explicit reviewed changes.

Roadmap: 0.2 colours/themes; 0.3 spacing/geometry; 0.4 primitives/icons; 0.5 operational
patterns; 0.6 agent-consumable enforcement; 1.0 stable contracts. No later capability
is implied by the reserved directories. Colour/spacing enforcement in Vinculum belongs
to a separate consumer/evaluator change; this package never imports the engine.
