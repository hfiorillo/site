# Hosting improvements

Status: planned. Production currently runs on Google Cloud Run; this document does not change the deployment.

## Proposed approach

Generate the website as static files using the existing Go, templ and Markdown code, then deploy those files to Cloudflare Workers Static Assets. Keep the current design, content structure and local Go preview server. Go would run during the build rather than for every visitor request.

This suits a blog whose pages change when content is committed. It removes the need for a continuously available application server and serves pages and photos through Cloudflare's network.

## Costs and limits

Cloudflare currently lists static asset requests as free and unlimited, with no additional charge for asset storage. The free plan allows 20,000 assets per version, with a maximum individual file size of 25 MiB. Recheck these limits before migration. Worker execution has separate limits and billing, so the proposed deployment should serve static assets directly without a Worker script in front of every request. See [Cloudflare's billing and limitations](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/).

The target is £0 for static hosting within those terms, including photo delivery. Domain renewal remains separate, and GitHub Actions builds remain subject to the repository's available allowance. Optional paid services or future dynamic features would need their own cost review. This is a hosting estimate, not a claim that the entire site has no expenses.

## Implementation steps

### 1. Add a static build

- Reuse the current content loaders and templ templates in a build command.
- Render the homepage, blog listing, published posts, work section, pictures, routes and standalone pages into `dist/`.
- Generate RSS, sitemap, robots.txt and a proper 404 page.
- Copy the existing public assets while preserving their URLs. Publish only `dist/`, not source files, documentation or draft posts.
- Keep generated output out of Git. Fail the build on missing content or broken asset references.

### 2. Preserve current behaviour

- Keep existing public URLs and canonical URLs on `blog.fiorillo.xyz`.
- Prebuild the pages needed for category and tag filtering. Choose and verify how existing query-string filter links continue to work; static hosting does not run the current Go handlers.
- Preserve redirects from old route detail URLs to the correct Komoot tours.
- Keep unpublished posts out of exported pages, feeds and the sitemap, with their URLs returning 404.
- Use absolute publication dates or client-side relative dates so labels such as “posted 3 days ago” do not become stale between builds.
- Retain the theme toggle, gallery lightbox, embeds and mobile layout.
- Configure caching so updates to HTML and assets appear reliably. Use long-lived immutable caching only for assets whose URLs change when their contents change.

### 3. Keep development simple

- Add `task build` for the complete static build: CSS, templ generation and page export.
- Keep `task run` for local development and `task images` for photo preparation.
- Retain sharp original post images and the existing single gallery preview per photo. This migration does not need additional image sizes or formats.
- Check the generated site through a local static server, including links, images, filters, redirects, feeds, themes, mobile layouts and missing-page responses.
- Run Go tests, `go vet ./...` and a clean production build before deployment.

### 4. Set up Cloudflare and a preview deployment

- Create a Cloudflare account/project for Workers Static Assets and configure the build output directory.
- Configure a deployment API token with only the required account permissions. Store it in GitHub Actions secrets and configure the Cloudflare account ID; never commit credentials.
- Add a GitHub Actions workflow that builds and validates the site, then uploads `dist/` with Wrangler.
- Verify asset count and largest file size against the free plan limits.
- Review the deployment on its temporary Cloudflare address before changing production DNS. Confirm unknown URLs return an actual 404 rather than the homepage.
- Keep the existing Cloud Run production deployment available during this stage.

### 5. Move the domain

- Configure `blog.fiorillo.xyz` as the Cloudflare deployment's custom domain, following the provider's DNS requirements.
- Record the existing DNS configuration and working Cloud Run revision before changing traffic routing.
- Verify HTTPS, canonical URLs, representative posts, the gallery, redirects, RSS and sitemap on the production domain.
- Keep Cloud Run available briefly as a rollback option. If necessary, restore the previous DNS configuration while fixing the static deployment.

### 6. Retire unused Google resources

- Once production is verified, disable the old Google deployment workflow and remove the unused Cloud Run service.
- Review Artifact Registry images and other resources associated with this site, deleting only those confirmed to be unused.
- Check subsequent billing for any remaining charges.
- Update the README and the post explaining how the website works to describe the new deployment accurately.

## Publishing afterwards

Write or edit Markdown, run `task images` when adding photos, then commit and push. GitHub Actions builds and publishes the static site. New content still requires a successful deployment before it appears publicly.

Analytics can be added separately. The proposed hosted GoatCounter setup does not require keeping the Go server running.
