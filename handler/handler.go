package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/hfiorillo/site/internal/markdown"
	"github.com/hfiorillo/site/models"
	"github.com/hfiorillo/site/paths"
	"github.com/hfiorillo/site/view/pages"
)

func personJSON(siteURL string) string {
	b, _ := json.Marshal(map[string]string{
		"@context": "https://schema.org",
		"@type":    "Person",
		"name":     "Harry Fiorillo",
		"url":      siteURL,
	})
	return string(b)
}

type PageHandler struct {
	Logger  *slog.Logger
	SiteURL string
}

func NewPageHandler(logger *slog.Logger, siteURL string) *PageHandler {
	return &PageHandler{
		Logger:  logger,
		SiteURL: siteURL,
	}
}

func Make(h func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			slog.Error("internal server error", "err", err, "path", r.URL.Path)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
	}
}

func (p PageHandler) HandleIndexPage(w http.ResponseWriter, r *http.Request) error {
	return p.HandleBlogPage(w, r)
}

func NotFound(w http.ResponseWriter, r *http.Request) error {
	w.Header().Add("Vary", "Accept")
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		http.NotFound(w, r)
		return nil
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	return pages.ErrorPage().Render(r.Context(), w)
}

func (p PageHandler) HandleAboutMePage(w http.ResponseWriter, r *http.Request) error {
	aboutme, err := markdown.LoadPage(r.Context(), paths.AboutMeMarkdown)
	if err != nil {
		p.Logger.Error("failed to load aboutme", "err", err, "path", r.URL.Path)
		return err
	}

	siteOnce.Do(loadSiteMeta)
	meta := models.PageMeta{
		Title:          siteMeta.Title,
		Description:    siteMeta.Description,
		URL:            p.SiteURL + paths.AboutMe,
		Canonical:      p.SiteURL + paths.AboutMe,
		Image:          p.SiteURL + siteImage(),
		StructuredData: personJSON(p.SiteURL),
	}
	return pages.AboutMe(aboutme, meta).Render(r.Context(), w)
}

// Preserve bookmarks to the former standalone page.
func (p PageHandler) HandleAboutThisSite(w http.ResponseWriter, r *http.Request) error {
	http.Redirect(w, r, paths.AboutThisSitePost, http.StatusMovedPermanently)
	return nil
}

func toTitle(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
