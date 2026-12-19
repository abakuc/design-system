# Design system: agent notes

Read README.md, specs/components.md and proofs/README.md before changing behaviour. Keep evidence outside the working tree.

## This repository

The design system holds Abakuc's versioned presentation foundations: tokens, typography (Katagami Sans, Mono and Text, plus measured fallback faces) and the specimen catalogue. Reusable Elm grids, browser adapters and dialog controls live in components. Applications pin a release and vendor its `dist/` bytes.

## Commands

- `go run ./cmd/design-system <command>`, or the `make` wrappers `make verify`, `make pack` and `make browser`. The Go tooling uses the standard library only.
- `make preview` serves the catalogue on localhost:8030.
- Proofs: `make proof`, using the pinned evaluator in CI.

## Gates and releases

- To release, tag the version, then dispatch `release.yml` with `version_tag` and `reviewed_manifest_sha256`. That is the manifest digest a person reviewed. A tag or a label is never approval.
- Consumers adopt a release in their own change. Starbase records its pin in `design/design-system.lock.json`. Adopting a release is a separate workload with its own browser checks.
- The public static catalogue at design.abakuc.com is authorised. Keep private source, evidence and credentials out of the published tree.

## Watch out for

- Dependencies flow outward only. Never import Vinculum, Holodeck, Alcove or application domain code.
- Fallback-font metrics are measured, and a browser test with an unscaled control checks them. If you change a face or a size, re-measure; don't retune by eye.
