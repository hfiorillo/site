package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/hfiorillo/site/internal/markdown"
	"github.com/hfiorillo/site/models"
	"github.com/hfiorillo/site/paths"
	"github.com/hfiorillo/site/view/pages"
)

var (
	galleryOnce  sync.Once
	galleryYears []models.GalleryYear
	galleryErr   error
	photoFolders map[string]bool
	previews     map[string]bool
)

// PublishedPhoto applies the same publication boundary to direct media requests
// as to the gallery. Air restarts the server when content changes.
func PublishedPhoto(url string) bool {
	galleryOnce.Do(loadGallery)
	if galleryErr != nil {
		return false
	}
	if strings.HasPrefix(url, paths.GalleryAssets) {
		return previews[url]
	}
	switch strings.ToLower(path.Ext(url)) {
	case ".jpg", ".jpeg", ".png":
		return photoFolders[path.Dir(url)]
	}
	return false
}

func loadGallery() {
	data, err := os.ReadFile(paths.GalleryManifest)
	if err != nil {
		galleryErr = fmt.Errorf("reading gallery: %w", err)
		return
	}
	if err := json.Unmarshal(data, &galleryYears); err != nil {
		galleryErr = fmt.Errorf("parsing gallery: %w", err)
		return
	}
	// Do not expose an unpublished post through an older generated manifest.
	posts, err := markdown.LoadMarkdownPosts(context.Background())
	if err != nil {
		galleryErr = err
		return
	}
	photoFolders = make(map[string]bool, len(posts))
	for _, post := range posts {
		photoFolders[paths.PostImages+post.Filename] = true
	}
	previews = make(map[string]bool)
	visible := []models.GalleryYear{}
	for _, group := range galleryYears {
		photos := []models.GalleryPhoto{}
		for _, photo := range group.Photos {
			dir := path.Dir(photo.Original)
			if photoFolders[dir] && photo.PostURL == paths.Blog+"/"+path.Base(dir) {
				previews[photo.Preview] = true
				photos = append(photos, photo)
			}
		}
		if len(photos) > 0 {
			group.Photos = photos
			visible = append(visible, group)
		}
	}
	galleryYears = visible
}

func (p PageHandler) HandlePictures(w http.ResponseWriter, r *http.Request) error {
	galleryOnce.Do(loadGallery)
	if galleryErr != nil {
		return galleryErr
	}
	siteOnce.Do(loadSiteMeta)
	pictures, err := markdown.LoadPage(r.Context(), paths.PicturesMarkdown)
	if err != nil {
		p.Logger.Error("failed to load pictures", "err", err, "path", r.URL.Path)
		return err
	}

	image := p.SiteURL + siteImage()
	if pictures.Metadata.Image != "" {
		image = p.SiteURL + pictures.Metadata.Image
	}

	meta := models.PageMeta{
		Title:          pictures.Title + " | Harry Fiorillo-Hughes",
		Description:    pictures.Description,
		URL:            p.SiteURL + paths.Pictures,
		Canonical:      p.SiteURL + paths.Pictures,
		Image:          image,
		StructuredData: personJSON(p.SiteURL),
	}
	return pages.Pictures(pictures, galleryYears, meta).Render(r.Context(), w)
}
