# Components

This directory is the maintained successor to abakuc/ui at commit 4db108d7ca5b7e7e0d0461eca3c3633da68c4003. Verify the snapshot here with `sha256sum -c SHA256SUMS`. The same files ship in dist/components.

- Include src in the Elm source directories. Supply the current day, UTC interval boundaries, status predicate, numeric column names and row actions. See [the example](../specimens/components/Catalogue.elm).
- Include grid.css after the application theme. The host provides colours, spacing and responsive rules.
- Load ui.js to use AbakucUI.drawer with a native dialog. Keep unsaved-change policy in the host. The ticket helper checks whether a target and its context are current.
- For islands, load the public gohtmxelm v1.0.0 broker before using AbakucUI.islands. Pass a context callback and command handler. Unmount before replacing the enclosing subtree. Always enforce access at the API.

[Interaction contract](../specs/components.md) · [Browser comparisons](../tests/integration/components.spec.cjs)
