# Workload B: application adoption

Run separately for each application after a reviewed design-system release exists.
Pin exactly `@abakuc/design-system@0.2.0` (no caret or tilde) in its own lockfile, or
pin the release ZIP by SHA256. Do not use a mutable sibling path or runtime CDN.
Use the package's manifest/checksums to verify vendored files before application build.
Copy the complete dist tree at a versioned application-local prefix; its CSS uses
relative font URLs. Publish fonts and CSS atomically through that app's existing
Cloudflare artifact. Keep `font-src 'self'`; serve WOFF2 with correct MIME and immutable
caching for content-hashed filenames. No runtime credential is required.

Consume semantic tokens in SSR/HTMX/Elm/SVG; Canvas must wait/re-measure on font
resolution. Adopt roles at component boundaries. Do not override mathematical/icon
fonts, touch workflow state, change financial rounding or infer new charges.
Application-specific authentication, organisation membership, graph and billing E2E,
accessibility/visual review, performance, disposable qualification and rollback stay
with the application. This repository proves neither those domains nor their release.

The earlier uncommitted Starbase candidate remains preserved. It must be replaced by
this exact package in its own adoption change, after qualification; copying changes
here did not silently modify that candidate or migrate any consumer. Starbase's 8 MiB
site budget remains its own gate. The independent package has a 3 MiB artifact test.

Rollback selects the previous exact version/hash and redeploys the application's full
prior artifact. Keep previous release assets available. A new design-system version
never forces immediate consumer adoption. Github Packages consumers need read access;
grant cross-repository Actions access explicitly rather than supplying a broad PAT.

## Candidate compatibility

The verification workflow compiles a pinned public Latinum workspace against
the candidate Elm source and checks the browser API and static font inventory.
It runs on changes and during release verification. Run it locally after building
with `bash scripts/check-consumers.sh /path/to/pinned/latinum`. This check uses
only public source and synthetic values. Consumer CI remains responsible for the
complete site, desktop, browser, identity and financial behaviour checks.
