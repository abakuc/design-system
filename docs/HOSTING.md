# Internal catalogue activation

Requested project: `abakuc-design-system`; hostname: `design.abakuc.com`.
Audience, explicitly chosen by the owner: **existing authenticated Abakuc organisation
members**. This is not equivalent to a matching email domain or any logged-in user.
Infrastructure remains owned by `abakuc/infra`; no competing Pages/DNS resources are
silently provisioned from this package repository.

The local preview and private Actions artifact are implemented. Public deployment
is not activated. Discovery found that current native and portal sessions use
`__Host-abakuc_native` / `__Host-abakuc_session`, with no Domain attribute. A session
on abakuc.com is therefore not a session on design.abakuc.com. The current Starbase
identity proxy explicitly permits only https://abakuc.com. Reusing that proxy on a
new hostname, weakening its origin check, or sharing a Domain cookie would change
identity/security contracts and does not solve organisation-member authorisation.

A separate, reviewed identity/infra integration must provide an authenticated
cross-origin sign-in handoff plus current Abakuc organisation membership enforcement,
or a Cloudflare Access identity integration that faithfully enforces that membership.
Protect both the custom hostname and the Pages default/preview domains. Deny anonymous,
nonmember, revoked and expired sessions; verify refresh/revocation and direct-origin
bypass tests before enabling the deploy workflow. No fabricated identity endpoint or
email allowlist is used as a substitute. No new Worker is required for asset delivery;
an eventual authentication gateway is a separate security capability.

After that integration, infra creates the Direct Upload Pages project and domain.
The deployment workflow should publish the exact verified preview-dist artifact,
under an exact candidate approval. Package consumers still bundle assets locally;
the catalogue is never a runtime font CDN. Current preview.yml only uploads a private
Actions artifact and cannot accidentally expose the catalogue publicly.
