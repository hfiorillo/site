# Working on this site

These instructions apply throughout the repository. Keep this file concise and update it when the architecture or workflow changes. Check the actual code before relying on a detail that may have become stale. Plans under `improvements/` describe future work, not implemented behaviour or permission to deploy it.

## Priorities and working style

- Prefer small, focused changes that solve the requested problem. Preserve unrelated edits and avoid speculative refactors or dependencies.
- Keep hosting costs, bandwidth and maintenance low. Prefer build-time work and caching over per-request processing where practical.
- The owner normally runs the preview server separately. Use that preview when available; do not start a duplicate server unless needed or requested.
- Complete routine, reversible work within the request without repeated confirmation. Ask when a missing decision materially affects the outcome.
- Do not push, deploy, change DNS or remove cloud resources unless that action is authorised. Pushing to `main` deploys production.
- Report what changed, what was checked and any remaining limitations. Never describe an unrun check as passing.

## Design and editorial direction

- Preserve the personal weblog identity inspired by Kottke: readable posts, restrained typography, simple links and separators, distinctive colour dots/avatar, and sidebar navigation.
- Avoid turning the site into a generic portfolio, card dashboard or marketing landing page. Keep headings consistent between sections and preserve light/dark themes and mobile layouts.
- Keep keyboard navigation, visible focus, meaningful image descriptions and the skip link working when changing the UI.
- Preserve Harry's informal first-person voice and British English. Proofread grammar and clarity without rewriting posts into polished corporate prose.
- Add useful inline links in the existing style when requested; verify destinations and do not invent trip facts, distances, elevations or dates.
- A post's publication date and the date of its trip are separate facts. Change only the date requested.
- All published posts belong in the main blog listing. Work posts also appear under `/work`; they must not disappear from the main listing.

## Current architecture

Personal blog at `https://blog.fiorillo.xyz`, served by Go on Google Cloud Run. The container contains a compiled Go server; the website is not currently a static HTML export.

- Go with chi; module `github.com/hfiorillo/site`.
- `a-h/templ`: edit `.templ` sources; generated `*_templ.go` files are ignored by Git.
- Goldmark with YAML front matter and intentionally enabled raw HTML for trusted author-written content and embeds.
- Tailwind CSS v4, daisyUI v5 and the typography plugin.
- `public/site.js` handles the theme, progress and native photo dialog. Scripts and Geist are self-hosted; CSP blocks inline JavaScript.
- GitHub Actions checks photo metadata, Go race tests, vet and govulncheck on PRs and pushes to `main`. Only verified pushes to `main` build, scan, authenticate via Workload Identity Federation and deploy the Cloud Run image.
- Project builds select Go 1.27.5 via `go.mod`; Docker uses the same compiler and a digest-pinned Debian 13 distroless runtime. Keep these patched together.

## Where changes belong

| Location | Responsibility |
| --- | --- |
| `content/site.yml` | Site metadata and section headings/descriptions |
| `content/posts/{year}/*.md` | Blog content and front matter |
| `content/routes/routes.yml` | Route metadata, Komoot links and packlists |
| Other folders in `content/` | Standalone page content |
| `main.go` | Router, server lifecycle, embedded assets and CSS/JS fingerprints |
| `handler/` | HTTP handlers split by blog, work, pictures, routes, feeds and site metadata |
| `internal/markdown/` | Parsing, post discovery and shared parsed-post cache |
| `models/` | Shared content and page metadata types |
| `paths/paths.go` | Route, asset and content-path constants |
| `view/` | Layout, page and component templates |
| `view/css/app.css` | CSS source; compiles to `public/styles.css` |
| `public/` | Static assets embedded into the binary |
| `cmd/gallery/`, `internal/gallery/` | Preview generation and shared read-only gallery metadata |
| `scripts/` | Post scaffolding and HEIC conversion |
| `Taskfile.yml`, `.air.toml` | Local tasks and hot reload |
| `Dockerfile`, `.github/workflows/google.yml` | Production build and deployment |
| `improvements/` | Planned changes, including `hosting.md` |

Prefer Markdown/YAML edits for content changes. Change Go or templates when behaviour or structure actually needs to change. Keep handlers separated by domain rather than expanding `handler.go` into a monolith.

## Content and routing rules

- Front matter must start and end with `---`. Follow existing keys, including `title`, `date`, `categories`, `tags`, `published`, `description` and optional `preview-image`.
- Use the existing `section: work` metadata for work posts; the work handler filters on this section, not merely a tag.
- `published: false` must exclude a post from listings, feeds, sitemap and gallery; direct post requests must return 404.
- Keep listing and individual-post loading consistent. They share cached parsed posts: treat those values as immutable and preserve cache invalidation and locking behaviour.
- In Go and templ code, use `paths` constants for website routes, static URLs and content paths. Add a constant when necessary. Content Markdown/YAML can contain ordinary URLs and image references.
- Build page metadata through `PageMeta`, preserving canonical URLs, descriptions, social images and structured data.
- Routes link to Komoot and optional published trip reports (`post_slug`). Preserve old route-detail redirects; do not reintroduce custom GPX downloads, coordinate endpoints or links to removed GPX files.
- Keep LighterPack links and distance/elevation data in the existing content model.

## Images and gallery

- Post photos live under `public/images/posts/{post-slug}/`. Keep post images sharp; do not apply gallery-level compression to them.
- Avoid a proliferation of sizes and formats. The current design uses the existing post image plus **one gallery WebP preview per distinct image**.
- Keep camera masters outside `public/`. `task images` converts HEICs with macOS `sips`, removes GPS from publication copies with ExifTool (without recompression), then runs `task gallery`. Conversion caps the longest edge at 1600 pixels and deletes a HEIC only after successful conversion and validation.
- `task gallery` requires `cwebp` (macOS: `brew install webp`). It scans JPG/JPEG/PNG files in published posts' image folders, including photos not embedded in the Markdown.
- Gallery generation normalises EXIF orientation without altering source images, creates previews up to 720 pixels wide at quality 72, and writes `content/pictures/gallery.json` plus hashed files in `public/gallery/`.
- Reuse unchanged previews and prune only obsolete generated previews. Never remove source photos as gallery cleanup.
- Commit generated previews and the manifest with relevant content changes. Rebuild the gallery when changing its images, titles, inline alt text or gallery-only descriptions in `content/pictures/descriptions.yml`.
- Keep the gallery minimalist with year groupings. Currently years derive from post dates, not EXIF capture dates. Photo titles/captions belong in the selected-image view, not over every thumbnail.
- Preserve lazy loading, image proportions and orientation. Load the original when a photo is selected.

## Build and verification

Common existing commands:

```sh
task run         # Air development server; default port 3001
task new-post TITLE="Post title"  # Scaffold an unpublished draft with a unique slug
task images      # Convert HEIC files, then regenerate the gallery
task gallery     # Regenerate gallery previews and manifest only
```

`HTTP_LISTEN_ADDR` controls the listen address; `SITE_URL` controls the public base URL. Do not run `task init` for routine checks: it installs or updates dependencies. There is no `task build` yet; it is part of the hosting plan.

For application changes, regenerate assets/templates as relevant, run focused tests, `go vet ./...` and a clean production build. A full local build without starting a server is:

```sh
npx @tailwindcss/cli -i view/css/app.css -o public/styles.css
templ generate
go vet ./...
go build -a -o .build/site .
```

- Run `go test ./...` for changes to Go behaviour; add regression tests for meaningful bugs, not tests that merely duplicate the implementation.
- For documentation-only edits, check accuracy and `git diff --check`; no application rebuild is needed.
- For content edits, check front matter, dates, links and affected rendered pages. Do not rewrite unrelated text.
- For layout/CSS changes, inspect the affected pages at desktop/mobile sizes and in both themes using the existing preview where possible.
- Tailwind inputs explicitly include `.templ` and Markdown via `@source` in `view/css/app.css`. Retain these declarations: production compiles CSS before generating Go templates. Verify newly introduced classes reach the compiled CSS.
- Edit CSS source, not just its generated output. Preserve the CSS and script fingerprints based on embedded bytes.
- `//go:embed public` means asset changes require a rebuild and deployment. Check filename casing and committed assets when diagnosing production 404s.
- Air watches content, templates, CSS and supported image types, excluding generated CSS/Go output to avoid loops. Keep those exclusions; configuration changes may require restarting Air.

## Hosting and analytics plans

- `improvements/hosting.md` records the proposed static export to Cloudflare Workers Static Assets. Preserve Go/templ authoring and the existing appearance if implementing that plan later.
- Validate a preview deployment and preserve a rollback path before moving the domain or retiring Cloud Run.
- Prefer simple, free/open-source analytics where practical. Hosted GoatCounter has been discussed; a recommendation does not mean it is installed.
- Verify current provider pricing and limits before making cost claims. Distinguish hosting, bandwidth, build allowances and domain costs; do not promise zero total cost.
- Never commit credentials or secret values. Keep deployment credentials in the provider/GitHub secret configuration.
- Deployment actions are pinned to commit SHAs, and Trivy blocks publishing images with high/critical vulnerabilities or secret findings. Keep the scan before the push/deploy steps. Exclude `gha-creds-*.json` and environment files from Git and Docker contexts.
