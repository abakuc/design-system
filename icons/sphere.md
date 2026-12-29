# Engineering sphere

The sphere represents related obligations and retained evidence. No node is a verdict. The mark comes from the same artwork as the header. Keep the name and system description as text. Never put a claim, interactive label or control into the artwork.

## Package contract

Read the sphere API 1 binding in components/src/bindings.json. Import components/sphere.css and components/sphere.html through the package wildcard or the core archive. Verify matching visual archive entries against the core index. Map sphere.webp and mark-small.webp to /assets/art/ or rewrite those two paths in the host at build time.

Use the packaged template for the interactive variant. Replace the capabilities comment once with six native links. The host owns routes, request synchronisation, OOB targets and history. No script is required by the component.

```html
<a class="ak-node" href="/products/allium/" data-row="first" data-side="start" data-tone="blue">
  <svg aria-hidden="true" viewBox="0 0 24 24"><!-- layers icon --></svg>
  <span><strong>Specify</strong>Define what must be true.</span>
</a>
```

Use first, middle and last on each side, start with blue and end with gold. Use ak-system around an ak-stage with introductory HTML in ak-intro and the interactive sphere. Put a sibling ak-benefits navigation below the stage. Its ak-benefit links share the icon and text structure. Keep source order, real hrefs and a visible focus outline. Avoid nested controls.

For static use omit the nav and ak-interactive class. Keep ak-globe and its image with empty alt and intrinsic dimensions. The compact variant adds ak-compact to the host. Omit ak-signature for the brand variant. Apply ak-mono for grayscale. Print and forced colours suppress orbit and stream decoration. The default is motionless apart from hover and focus transitions, which are disabled for reduced motion.

The dark field uses brand-cyan, brand-gold, space and white. The hero stacks below 1200 CSS pixels of available width. The orbit converts to a grid below 715 pixels of its own available width. The grid becomes a list below 560 pixels. Do not override the relative artwork dimensions or use an orbit for long translated paragraphs.

## Artwork provenance

The text-free PNG provided for the homepage contains both the sphere and waves. After npm ci, run `node scripts/sphere.mjs path/to/source.png` with the original file identified by sphere_source_sha256 in icons/homepage-assets.json. The encoder verifies the digest and preserves the 1825 × 862 composition. Only the encoded WebP ships. The canonical mark-small.webp is layered independently with CSS. Override --ak-waveform with a local url() when using a different asset root. Omit the separate stream image, which remains available for older consumers. Keep labels, signature and navigation in HTML.

On a light-themed host, set data-theme="light" on an ancestor. The sphere uses the host background and text tokens, with navy text and darker blue and amber accents as defaults. The same particles print as coloured ink on the light surface using multiply blending. Keep the interactive globe transparent over the surrounding surface. Forced colours retain the text-only treatment.
