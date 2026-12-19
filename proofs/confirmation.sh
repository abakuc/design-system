#!/bin/sh
# Supplemental presentation model. Never feeds release admission.
set -eu
gate() { /proofgate --evaluator /docs/proofs "$@"; }
compile() {
  gate compile-case --tools /tools --platform linux-arm64 --source "$1" \
    --initial /src/specs/confirmation.initial.json --output "$2" > "$2.json"
}
cd /src
sha256sum -c /src/proofs/confirmation.sha256
cd /results
compile /src/specs/confirmation.allium /results/positive
for name in PROOF REFERENCE; do
  gate proof --bend /tools/bend/bend/bin/bend --path "/results/positive/$name.bend" \
    --directory /results/positive --label "$name" --kernel /bendtt
done
for guard in reviewed unchanged valid; do
  sed "/^    requires: $guard = yes$/d" /src/specs/confirmation.allium > "$guard.allium"
  compile "/results/$guard.allium" "/results/$guard"
  gate proof --bend /tools/bend/bend/bin/bend --path "/results/$guard/PROOF.bend" \
    --directory "/results/$guard" --label negative-control --reject '- expected :' --reject '- observed :'
done
