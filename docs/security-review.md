# Security review — 4 November 2026

## Scope

Reviewed the Go HTTP handlers, static-file serving, content rendering, dependency locks, Dockerfile and GitHub deployment workflow. Ran npm audit, govulncheck and Trivy against the working tree and a locally built production image. This was a source/build review and local verification, not a production penetration test or Google Cloud IAM audit. No production deployment was made.

## Fixes

| Finding | Change |
| --- | --- |
| chi 5.3.0 included a client-IP spoofing vulnerability in `ClientIPFromXFF` | Updated to 5.4.0. This application does not use the affected middleware. |
| CSS build dependencies had CPU-exhaustion advisories | Updated `source-map-js` to 1.2.2 and overrode typography's pinned selector parser with 6.1.5. These tools run during builds, not in the deployed Go server. |
| Local Go 1.27.2 had a certificate-verification advisory | Selected Go 1.27.3 in the project toolchain and Docker build. The scanner found no reachable call to the affected function before the update. The system-wide Go installation was not changed. |
| The runtime image was pinned to unsupported Debian 11 with outdated timezone data | Replaced it with a digest-pinned Debian 13 distroless nonroot image. Set the working directory and executable path explicitly; verified startup. |
| Static asset directories could be listed | Return 404 for directory requests and paths outside the public asset namespace. Individual images, CSS and gallery cache headers still work. |
| Some page failures rendered internal error strings with HTTP 200 | Return errors through the central handler, which logs details and sends a generic HTTP 500 response. |
| Missing defensive browser headers | Added MIME-sniffing protection, framing protection, referrer policy, and CSP restrictions for base URLs, plugins and framing. |
| Missing explicit header/idle timeouts | Added a five-second header timeout and sixty-second idle timeout alongside existing request timeouts. |
| Build-context credential exclusions were incomplete | Excluded environment variants, generated Google credential files and local agent/AWS directories. Added Git exclusions for environment variants and generated Google credentials. This is preventive hardening; no credential leak was detected. |
| Deployment actions followed mutable tags and published without an image scan | Pinned action revisions, disabled persisted checkout credentials, removed unused OIDC permission, and added a Trivy high/critical vulnerability and secret scan before publishing. Deployment still targets the commit-SHA image. |

The templ compiler in Docker now matches the application's templ dependency (0.3.1020).

## Verification

- `npm audit --json`: zero advisories after patching.
- `go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...` with Go 1.27.3: no vulnerabilities found.
- Trivy repository scan, including development dependencies: zero dependency vulnerabilities and zero secret findings.
- Trivy scan of the rebuilt production image: zero vulnerabilities and zero secret findings.
- `go test -race ./...`, `go vet ./...`, CSS/templ generation and a clean Go build passed.
- Docker production build passed. A temporary localhost-only container served the main pages and CSS with security headers, rejected directory/private-file requests, and was stopped after verification.
- Regression tests cover directory exposure, safe error responses, security headers and escaping of user-supplied blog filters.

## Limits and follow-up

- Trivy retains one low-priority Docker configuration warning: no Docker `HEALTHCHECK`. Cloud Run uses platform probes rather than a shell health check in this shell-free image. The deployed probe configuration was not audited or changed.
- The CSP deliberately does not restrict script sources or remove inline execution: existing Alpine expressions and author-written embeds need a separate compatibility migration before a strict script policy can be introduced. It is not a complete XSS policy.
- Markdown raw HTML is intentionally trusted author content. There is no public content-editing or upload endpoint. Do not reuse this rendering path for untrusted submissions without sanitisation.
- Alpine and fonts still load from third-party CDNs. npm audit covers the locked build dependencies, not those remote assets.
- Files in `public/` are public even if they are not linked in a gallery. Hiding a draft does not make an image URL private; do not put sensitive files there.
- Secret scanning covered the current working tree and final image, not all Git history or cloud secret/IAM configuration.
- The Google deployment still uses the existing service-account key. Workload Identity Federation would remove that long-lived credential, but requires a separately configured Google trust relationship and workflow settings.
- The revised workflow has not been executed on GitHub. Local build and runtime checks do not validate the repository's cloud credentials or permissions.
- Pin updates need maintenance. Re-run these checks when changing dependencies or base-image/action revisions; a clean result only covers known advisories at scan time.

## Sources

- [PostCSS selector-parser advisory](https://github.com/advisories/GHSA-rj75-hqrm-r3gf)
- [source-map-js advisory](https://github.com/advisories/GHSA-68fv-2mgg-jv7q)
- [Go certificate-verification advisory](https://pkg.go.dev/vuln/GO-2026-6809)
- [chi client-IP advisory](https://avd.aquasec.com/nvd/cve-2026-114437)
- [Supported distroless images](https://github.com/GoogleContainerTools/distroless)
- [Google authentication action and credential-file exclusions](https://github.com/google-github-actions/auth)

## Rollback

Before deploying, record the current healthy Cloud Run revision. If a deployment fails validation, route traffic back to that revision through the normal Cloud Run deployment process, then verify the homepage, a post, gallery assets and feeds. Do not disable the security gate just to publish a failing image. No traffic or revision changes were performed during this review.
