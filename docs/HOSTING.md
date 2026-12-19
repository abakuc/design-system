# Public catalogue hosting

The owner authorised a public static catalogue at **https://design.abakuc.com**.
This supersedes the earlier organisation-member-only proposal. Both the custom domain
and Pages domains are intentionally public. There is no login, membership integration,
identity proxy, API, Worker or customer data in this site. Public builds may contain only synthetic examples. Treat retained workflow artifacts as publicly readable.

## Ownership

- `abakuc/infra`: Pulumi prod stack owns Direct Upload project `abakuc-design-system`,
  custom domain and DNS. No Git-connected Pages builds or runtime service bindings.
- `abakuc/design-system`: source, build, tests, verified artifact and deployment CI.
- Consumers: pin package releases and bundle assets in their own deployments.
  The catalogue is not an application runtime font CDN.

`preview-dist/` is an explicit export: specimen HTML/CSS/JS and generated package assets
with licences/provenance. Tests, proofs, credentials and private execution data
are never copied into it. All examples are illustrative. Hashed fonts have immutable
cache headers; HTML and other mutable files revalidate. CSP permits same-origin assets.

## Deploy and verify

Provision via infra's documented `make preview` / `make up` procedure first. Configure
Actions secrets `ABAKUC_CF_API_TOKEN` and `ABAKUC_CF_ACCOUNT_ID` using the existing Abakuc
credential convention. A dedicated account-scoped Pages Edit token is preferred; DNS
and Pulumi state access are unnecessary for this workflow.

Review the exact main commit and dispatch `preview.yml` with `reviewed_source_sha`
matching it. Admission rejects another branch or digest. Reusable verification runs
unit/package/browser checks and pinned finite proofs. The deploy job downloads the
successful verification job's immutable catalogue artifact from the same workflow run;
it does not rebuild. It confirms the infra-owned project before Direct Upload and
checks every public file against the downloaded artifact on both production origins,
including CSP, MIME and immutable font caching. Production deployments are serialized.
This is owner-authorised, self-reviewed bootstrap automation, not independent review.

## Rollback and maintenance

Keep the prior successful deployment ID and workflow run. Roll back the Pages production
deployment to that ID through Cloudflare's deployment rollback control, then run
`go run ./cmd/design-system check-live` against the corresponding downloaded catalogue
artifact. Roll back all files together; do not overwrite individual font assets. Infrastructure resources remain
in infra and need no change for a content rollback. A later source correction can be
reviewed and dispatched through the same pipeline. Package releases are independent;
this hosting change does not move or republish v0.1.0.

Live deployment evidence and limitations are recorded outside source control. Browser
and finite checks do not constitute complete WCAG certification or proof of rendering.

Mutable catalogue files request no-transform to prevent automatic analytics injection. The public check compares the complete HTML to the build output, including the closing body tag.
