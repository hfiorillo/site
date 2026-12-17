# site

Personal blog at [blog.fiorillo.xyz](https://blog.fiorillo.xyz). Go + templ + Tailwind v4 + daisyUI.

## Quick start

```sh
task run       # hot reload (air + templ watch + tailwind watch)
```

Or manually:

```sh
templ generate && npx @tailwindcss/cli -i view/css/app.css -o public/styles.css && go run ./main.go
```

## Structure

| Path | What |
|------|------|
| `content/site.yml` | Site metadata (title, description, OG image) |
| `content/posts/{year}/` | Blog posts (markdown with YAML front matter) |
| `content/routes/routes.yml` | Route metadata |
| `content/aboutme/` | About page content |
| `public/images/` | Blog images, avatar |
| `view/` | templ templates |
| `handler/` | Go HTTP handlers |
| `internal/markdown/` | Markdown parser |
| `scripts/newpost.sh` | Creates a new blog post template |

## Adding a blog post

```sh
task new-post TITLE="My post title"
```

This creates an unpublished draft and refuses to reuse an existing slug. Set
`published: true` when it's ready.

Or manually create `content/posts/{year}/{slug}.md`:

```markdown
---
title: My Post
date: 2026-05-01
tags:
- tag1
published: true
description: Short description.
---

Content here...
```

Keep draft photos outside `public/`. Published images go in `public/images/posts/{slug}/`
and are referenced as `/public/images/posts/{slug}/photo.jpg`. Direct post photos
require a published slug; previews must belong to the published gallery. CI rejects
unpublished post media and obsolete previews. Unpublishing cannot revoke cached copies.

## Adding a route

Add an entry to `content/routes/routes.yml`. The listing links to Komoot,
an optional packlist and the published trip report identified by `post_slug`.
Existing route detail URLs redirect to Komoot.

```yaml
- name: Route Name
  slug: route-slug
  post_slug: my-post
  location: Start to End, Country
  date: 2026-05-01
  route_url: https://www.komoot.com/tour/YOUR_TOUR_ID
  distance_km: 126
  elevation_gain: 3519
  packlist: https://lighterpack.com/r/YOUR_LIST
```

## Building for production

```sh
docker build -t site .
```

Pull requests to `main` run the photo metadata check, Go race tests, vet and govulncheck.
On pushes to `main`, those checks must pass before the image is built, scanned
and deployed to Cloud Run.

Deployment uses [Workload Identity Federation](https://github.com/google-github-actions/auth#setting-up-workload-identity-federation).
Before merging to `main`, restrict provider trust to this repository's main-branch
deploy workflow and `google` environment. Grant its federated identity Workload
Identity User on the deployment service account. That account needs permission to
push to the target registry, deploy the service and act as the runtime account.
Set `GCP_WORKLOAD_IDENTITY_PROVIDER` (full provider resource name) and
`GCP_SERVICE_ACCOUNT` (email) as GitHub `google` environment variables.
Without this setup, authentication fails before publishing. Verify a successful
deployment before revoking the old service-account key and removing its secret.

The production build minifies CSS. The site serves its own script and Geist variable fonts (Latin and Latin Extended,
Google Fonts v5, licence in `public/geist-OFL.txt`). CSP permits local scripts,
style attributes for author content and map frames from `www.komoot.com`.

## Photo gallery

The Pictures page includes JPEG and PNG files in `public/images/posts/{post-filename}/`
for published posts. Images are grouped by the post's year, not inferred EXIF dates.
Missing historical images are not listed, and byte-identical photos are deduplicated.

Keep camera masters outside `public/`. For new photos, install `webp` and
`exiftool` (`brew install webp exiftool` on macOS), then run:

```sh
task images
```

`task images` converts HEICs, strips GPS metadata from publication copies without
re-encoding their pixels, then regenerates the gallery. To check metadata without
writing anything, run `python3 scripts/photo_gps.py`. Gallery descriptions come
from the post's image alt text. For gallery-only images, add a `slug/filename.jpg`
entry to `content/pictures/descriptions.yml`. Run `task gallery` after changing
publication status, titles or descriptions. Commit the public photos,
`content/pictures/gallery.json` and the generated
`public/gallery/` files with the post, then rebuild/redeploy. No encoder runs in Cloud
Run. Existing previews are reused on subsequent runs.

The gallery uses one 720px WebP preview per photo, lazy loading and fixed image
dimensions. Original files load when a visitor opens a photo. Preview filenames
include a content/settings hash and receive a one-year immutable cache header.
`task gallery` removes obsolete generated previews after updating the manifest,
so there is only one preview per current photo. Gallery generation itself only
reads the full-size photos.

Posts and homepage previews use the original images and reserve space using
the gallery dimensions. The first cover loads at high priority; later covers
load lazily. Open a photo in a post or the gallery to share its address.
Use the arrow keys to browse and Escape to return to the page.

`task run` watches content, source CSS, YAML/JSON and image changes. Generated
`public/styles.css` is excluded to prevent rebuild loops. Content changes restart
the server and refresh its parsed-post and manifest caches.
