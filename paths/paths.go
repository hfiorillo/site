// Package paths centralises the website route and asset path constants so
// paths are defined once and reused across routing, handlers, feeds and templates.
package paths

const (
	// Routes registered on the chi router.
	Root              = "/"
	Blog              = "/blog"
	BlogPost          = Blog + "/{filename}"
	AboutMe           = "/aboutme"
	AboutThisSite     = "/about-this-site"
	AboutThisSitePost = Blog + "/about-this-site"
	Pictures          = "/pictures"
	Work              = "/work"
	Routes            = "/routes"
	RouteDetail       = Routes + "/{slug}"
	Feed              = "/feed.xml"
	Sitemap           = "/sitemap.xml"

	// Standalone Markdown sources and the separate published-post collection.
	AboutMeMarkdown  = "./content/aboutme/aboutme.md"
	PicturesMarkdown = "./content/pictures/pictures.md"
	WorkMarkdown     = "./content/work/work.md"
	PostsDirectory   = "./content/posts"

	// URL query parameters.
	BlogQueryTag = "tag"
	BlogQueryCat = "category"

	// Static asset paths (served from the embedded /public tree).
	PublicAssets = "/public/"
	Styles       = "/public/styles.css"
	Script       = "/public/site.js"
	Font         = "/public/geist-latin-v5.woff2"
	Favicon      = "/public/favicon.svg"
	Avatar       = "/public/images/avatar.webp"

	// Content file paths (read from disk at runtime).
	SiteYAML   = "./content/site.yml"
	RoutesYAML = "./content/routes/routes.yml"
)

// These URLs are fingerprinted from the embedded assets before the server starts.
var StylesURL, ScriptURL = Styles, Script

const (
	// GalleryManifest contains the precomputed, published-post gallery.
	GalleryManifest     = "./content/pictures/gallery.json"
	GalleryDescriptions = "./content/pictures/descriptions.yml"
	// GalleryAssets is reserved for content-hashed, immutable WebP previews.
	GalleryAssets = "/public/gallery/"
	// PostImages and PostImagesDirectory identify local post photo folders.
	PostImages          = "/public/images/posts/"
	PostImagesDirectory = "./public/images/posts"
)
