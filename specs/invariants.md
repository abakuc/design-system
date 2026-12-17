# Typography v0.1.0 acceptance

The implementation is presentation-only. Model proof, implementation conformance,
browser observations, visual review and deployment qualification are separate claims.

| ID | Contract | Evidence boundary |
|---|---|---|
| T01 | Every distributed font has pinned provenance, source/output hashes and size. | Offline verifier and corrupt/missing/duplicate controls; not a signed upstream attestation. |
| T02 | Interface, machine and prose roles resolve through approved tokens. | JSON alias resolution, approved-family reducer and wrong-role rejection; consumer-wide linting is v0.6 work. |
| T03 | Builds and normal application operation require no external font service. | Retained inputs, no build networking, relative URL browser test. |
| T04 | Financial strings retain their original meaning and precision. | Styling has no accounting code; fixture strings survive fallback. Consumers must qualify real ledgers. |
| T05 | Typography cannot change execution semantics. | No dependency/import of execution engines; consumers own real execution E2E. |
| T06 | Supported Mono glyphs preserve expected cells. | Source/output advances and browser widths; not native terminal/ANSI qualification. |
| T07 | Missing fonts leave controls usable. | Browser request-abort control. |
| T07a | The font swap does not materially rewrap text where an Arial-metric face is installed. | Browser width and line-box comparison at normal and bold weights, with an unscaled control; other devices keep the OS font, and Mono is not covered. |
| T08 | Readable scaling, reflow, text spacing and focus. | 320px reflow, enlarged root text, spacing and keyboard checks; no claim of full WCAG AA certification. |
| T09 | Families/styles/subsets load on demand. | Minimal consumer fixture loads only normal Sans/Mono common subsets, <=200 KiB. |
| T10 | Same pinned inputs produce identical generated files and archives. | Deterministic build/pack comparisons and independent-directory font reproduction. |
| T11 | Typography role changes preserve object identity and displayed strings. | Pure token functions, unchanged specimen strings; no domain mutation API. |
| T12 | Applicable licences/copyrights travel with the assets. | OFL digest and archive inventory checks. |

Preserve all core upstream cmap coverage. System fallbacks cover unadopted scripts;
the optional CJK/Arabic/Indic companions remain a separately reviewed addition. Full
grapheme shaping, multilingual OS fallback and mathematical typesetting are not proved
by cmap/advance equality. MathML retains dedicated mathematical fonts.

The finite models abstract approved role selection and release facts. They cannot
establish the truth of verification/review flags. internal/designsystem/policy.go enforces the same decisions; source verification and release
admission independently derive facts.
The preview's local colours/layout are explicitly specimen-only, not future colour,
spacing or geometry contracts. No empty future token files imply approved values.
