# Abakuc design system

[Try the catalogue](https://design.abakuc.com) · [Component integration](components/README.md) · [Assurance scope](proofs/README.md)

Abakuc's shared Elm tables, date filters, native drawer controls, typography and semantic tokens. Application state and permissions remain with each consumer. Abakuc code is MIT licensed. Katagami fonts retain their SIL Open Font License. See LICENSE for third-party notices.

[Visual assets and video components](icons/README.md) include an optional artwork ZIP, a searchable inventory and reusable media styles.

[Origin for command-line tools](terminal/origin/README.md) provides an importable Rust component and a standalone helper with caller-supplied version details.

[Origin opening and terminal cuts](media/origin/v1/README.md) are optional, individually pinned media downloads.

## Build and verify

Go 1.27 (standard library only) runs the offline source checks, generation, builds,
packaging and release checks: `go run ./cmd/design-system <command>`, where the command
is build, build-preview, verify-fonts, generate-tokens, pack, check-package, check-live or
admit-release. It replaced the Python scripts of the same names, retired under the
runtime ownership law after an exact comparison (comparison/design-system-build/record.json,
reproducible at commit 57cb06ab with `make compare`).
Font transformation is an explicit update operation using its separately pinned tools.

```sh
npm ci --ignore-scripts
make verify
make pack
npx playwright install chromium
npm run test:browser
make preview
```

`dist/` contains `abakuc.css`, `typography.css`, `tokens.css`, `tokens.json`, eight
content-hashed WOFF2 files, the provenance manifest, licences, a file manifest and
checksums. CSS font URLs are relative: copy the whole dist tree into each application's
own deployment, at any prefix. There is no runtime central CDN or application startup
fetch. Serif/Round are optional fallback roles, with no Katagami assets loaded.
The initial core coverage is Latin/Greek/Cyrillic/symbols; other scripts use OS fallback.

## Pinned consumption

For public installs, use the versioned GitHub Release tarball. No account or registry configuration is required.

```sh
npm install --ignore-scripts https://github.com/abakuc/design-system/releases/download/v0.4.0/abakuc-design-system-0.4.0.tgz
```

Commit the lockfile to retain the exact URL and integrity hash. GitHub Packages also hosts the npm package and requires authentication even for public packages.

For a reviewed release, configure `@abakuc:registry=https://npm.pkg.github.com`
and authenticate with a read-packages credential or an authorised Actions GITHUB_TOKEN:

```sh
npm install --save-exact @abakuc/design-system@0.4.0
```

Copy `node_modules/@abakuc/design-system/dist/` intact into a versioned application
asset directory and link `abakuc.css`. `typography.css` is the same aggregate in v0.4.0;
`tokens.css` is available for consumers that only need tokens. No install lifecycle
scripts or runtime dependencies exist. Verify the manifest/checksums before adoption.
For non-npm applications, use the matching GitHub release ZIP and its published hash;
it contains the identical dist bytes. `make pack` prepares both locally without publishing.

Applications retain ownership of domain logic, authentication, financial calculations,
E2E tests and deployment approvals. Their existing colour/layout styles are not migrated
by this release. Rollback pins the previous package and redeploys the entire prior app
artifact. Do not replace CSS without the matching fonts. See docs/ADOPTION.md.

## Preview and release boundaries

`make preview` serves the standalone catalogue on localhost:8030. `preview-dist/`
is separate from the distributable package. The public catalogue is hosted on
Cloudflare Pages at https://design.abakuc.com. Infrastructure resources belong to
`abakuc/infra`; this repository verifies and deploys the exact static artifact.
The GitHub Packages registry has separate visibility controls. The release ZIP is usable without npm. See docs/HOSTING.md.

The original Allium models cover role selection and release admission. They
are checked against the Go reducer (internal/designsystem/policy.go) by the proof
checker `cmd/proof-check` (which replaced proofs/check.py and its Python reducer
scripts/policy.py) and by `go test` on the same compiled transitions; a protected
ARM64 BendTT proof is separate from enumeration and from browser evidence. `proofs/README.md` records prerequisites.
The separate confirmation model checks three guards and compares all 128 transitions
with the shipped predicate. Browser tests check invalidation on edits.
Release is manual, version/tag bound and requires an exact reviewed manifest digest
plus passing verification/proof jobs. Never infer approval from a tag or a label.
The bootstrap review basis is self-reviewed automation, not independent approval.

[Engineering sphere and orbital navigation](icons/sphere.md) documents the static and interactive variants, local assets, slots and accessibility contract.

### Read-only source

Use ordinary escaped server text, including for fragment updates. For a block use

```html
<pre class="source-block" tabindex="0" role="region" aria-label="Example"><code class="type-code" data-source="sample">a &lt; b</code></pre>
```

Use the code element alone inline. Set data-wrap on pre for wrapping, or set
--source-tabs and --source-size locally. Keep labels and copy controls outside
code. Do not trim text. Preserve carriage returns with character references where
needed. Keep original files available for byte-sensitive use.

Experimental only. Once a host has admitted an immutable local font, its own
stylesheet can set --source-face to the approved @font-face alias followed by
var(--font-code). Use font-display swap. Explicitly set data-renderer="font"
on that sample and choose data-palette="light" or data-palette="dark" for the actual
background of that code, even when it differs from the page theme. An absent or
unknown palette leaves the standard face in place. Remove data-renderer
to restore the default. Do not apply to editable ancestors or other renderers.
No Highlight asset, preload, token markup or script is included.
