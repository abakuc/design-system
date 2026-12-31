# Components

This directory is the maintained successor to abakuc/ui at commit 4db108d7ca5b7e7e0d0461eca3c3633da68c4003. Verify the snapshot here with `sha256sum -c SHA256SUMS`. The same files ship in dist/components.

- Include src in the Elm source directories. Supply the current day, UTC interval boundaries, status predicate, numeric column names and row actions. See [the example](../specimens/components/Catalogue.elm).
- Include grid.css after the application theme. The host provides colours, spacing and responsive rules.
- Load ui.js to use AbakucUI.drawer with a native dialog. Keep unsaved-change policy in the host. The ticket helper checks whether a target and its context are current.
- For islands, load the public gohtmxelm v1.0.0 broker before using AbakucUI.islands. Pass a context callback and command handler. Unmount before replacing the enclosing subtree. Always enforce access at the API.

[Interaction contract](../specs/components.md) · [Browser comparisons](../tests/integration/components.spec.cjs)

For version 0.3.0, load abakuc.css and components/src/surface.css. Add
ak-surface to the root and set data-theme to light or dark. Use ak-bar for
navigation, ak-switch for the workspace selector, ak-fields for labelled controls,
ak-action for a primary action and ak-notice with role=status for feedback.
The financial example in specimens/typography/index.html and index.js demonstrates
decimal conversion, scoped account search and one-use confirmation.

## UTC range picker

Load src/ui.js and src/grid.css for the Custom popover. Browsers without native popovers retain the original date fields and select. The host owns the reference clock and committed filter. Use one precision for every row in a grid.

* Grid.view accepts ISO calendar dates (YYYY-MM-DD) in Row.day. The presets are today, seven days, thirty days and all dates. Relative days include today.
* Grid.viewAt takes an extra first argument, a UTC instant such as 2026-12-19T12:30:00.000Z. Pass Row.day in the same fixed-width UTC format with milliseconds. Include the corresponding UTC calendar date in snapshot.today. This enables minute and hour intervals, plus presets for one, three and twelve hours, one day and one week. Durations end at the supplied instant and commit fixed bounds.
* Absolute selections include both full UTC dates. Choose the same date twice for one day. Arrow keys move between dates. Apply range commits the draft. Escape or outside click discards it. Clear inside the popover clears only the date filter.

The standalone ak-date-range element takes today, optional instant, from and until attributes. Listen for rangechange and reflect detail.from and detail.until into the attributes. Empty strings mean no bound.

## Surface colours

Use the [catalogue swatches](https://design.abakuc.com/#colours) to inspect both palettes. The declarations in src/surface.css are the source for each sample. Apply ak-surface to inherit the palette and set data-theme to dark or light to pin a section. Use var(--gold) with var(--on-gold) for primary actions, var(--accent) for links and focus, and var(--invalid) for errors.

## Component bindings

The release manifest hashes src/bindings.json and every asset it names. Consumers select a component by key and check its API version before loading its ordered styles and scripts. Resolve paths from the distribution root. A change to required attributes, event meaning or host assumptions requires a new API version.

For a server form, set the period attribute alongside today and instant. Use an empty period for all dates or an absolute interval. Presets and relative choices send detail.period (for example 3h or 15m) along with the fixed snapshot bounds. Retain the code instead of the bounds for a rolling server query. Absolute and clear events send an empty code. Reflect current attributes after a change. The form owns submission, validation, search terms and scope.

## Code block (API 1)

Resolve `components["code-block"]` in `dist/components/src/bindings.json`. Copy its
template, stylesheet and script from the pinned distribution. The npm subpaths are
`@abakuc/design-system/components/code-block.{html,css,js}`. For a static server,
link the CSS after your theme and load the script once with `defer`. Keep the CSS
beside the script or set `data-code-css` on the script to its local URL for the
copy button's shadow root. No grammar engine runs in the browser.

At build time or during server rendering replace the one `<!--code-->` slot with
an audited, escaped `<pre class="sourceCode"><code>…</code></pre>` fragment.
Use a literal substitution (in JS, a replacement callback). Never interpolate
untrusted HTML. Include the toolbar only for classified examples. The palette
uses Pandoc token classes and the document's `data-theme="dark"` or light theme.
The checkbox works without scripts. With scripts, changes apply to other blocks
in the tab and persist for that session when storage is available. For plain
copy-only content, put `<code-copy></code-copy>` and one pre inside a
`.code-box`. Hosts own the decision of which source is eligible.

### Optional local run action

Import `attachRun` from `@abakuc/design-system/components/code-run.mjs` and
include `components/code-run.css` after the base styles. The inventory lists
these separately under `code-block.extensions.local-run`. Call
`const dispose = attachRun(block, execute, notice)` only on approved examples.
The notice should explain download cost before activation. The host supplies
`execute(signal)`, a promise of local plain text, and enforces identity,
resource and network limits. Abort must stop work. Call dispose before removing
a block. No result establishes approval. No execution engine ships here.

An optional fourth argument `swap(slot, fragment)` may implement a local
HTMX out-of-band swap. Use the generated slot ID, move the fragment as
nodes and swap innerHTML with zero delay. Never concatenate output into HTML.
Without an adapter, the component replaces the slot children directly.
Use the matching code-block.js to enable Copy output. The original pre
stays in flow while the visible result scrolls in the same rectangle.

### Access screens

Load abakuc.css and the ordered styles in the access binding. Use an
ak-surface document, an ak-access-page body and a main containing ak-access.
Use ak-brand with the mark-small visual, an article with ak-step and
type-heading, and an optional footer. Use ak-choices for organisation links,
ak-permissions for label and code rows, ak-notice for duration, and ak-actions
with ak-action and ak-switch for native decisions. The host provides escaped
text, validates links and handles form submission. No script is needed.
