# Abakuc visual library

[Browse visual assets](https://design.abakuc.com/#visuals) or
[try the video examples](https://design.abakuc.com/#films).

The [inventory](../components/src/visuals/index.json) records stable IDs, file names,
dimensions, SHA-256 hashes and the source revision. WebP dimensions are intrinsic
pixels. SVG dimensions are viewBox units. The source on an individual asset takes precedence over the inventory default.
The original public art and product
symbols come from Starbase's site/assets. The 22 interface icons preserve the
currentColor paths and strokes from ICON_PATHS. The nine resource diagrams
preserve the paths and colours from resource_illustration. The mark and live text
together form the brand lockup. Preserve its proportions. Reference boards, design
crops, private media and third-party thumbnails are excluded.

## Consuming a release

Use the inventory from the pinned core manifest at
`components/src/visuals/index.json` (npm export `@abakuc/design-system/visuals.json`).
Download the matching `visuals-VERSION.zip` and verify the release checksum.
Compare its `visuals/index.json` with the pinned inventory. Copy only the
`visuals/<file>` entries you need after checking each digest. The gallery's
Download all link follows its deployed catalogue revision, which can be ahead
of the package release. Never hotlink the gallery from an application.

Use the classes in [media.css](../components/src/media.css) inside an
`ak-surface`. Give informative images a contextual alternative and decorative
images an empty one. For a single-colour inline icon, let currentColor inherit
from its control. Give the control an accessible name. Film cards are links.
Players use native controls or a host-approved, titled iframe. The local silent
signal clip is a specimen only. Regenerate with `bash specimens/media/render.sh`
using FFmpeg with VP9 support.

## Updating artwork

Review the source rights and provenance. Update the asset and its inventory
entry together. Refresh the inventory digest in components/SHA256SUMS. Run
`make verify pack`, `go run ./cmd/design-system check-package` and
`npm run test:browser`. An inventory edit changes the core manifest and
therefore needs a new release review.
