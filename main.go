package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/caarlos0/env"
	"github.com/hfiorillo/site/handler"
	"github.com/hfiorillo/site/paths"
	"github.com/hfiorillo/site/utils/logging"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

//go:embed public
var publicFS embed.FS

type config struct {
	Port    string `env:"HTTP_LISTEN_ADDR" envDefault:":3001"`
	SiteURL string `env:"SITE_URL" envDefault:"https://blog.fiorillo.xyz"`
}

func main() {
	logger := logging.NewJsonLogger()

	for path, target := range map[string]*string{paths.Styles: &paths.StylesURL, paths.Script: &paths.ScriptURL} {
		url, err := assetURL(publicFS, path)
		if err != nil {
			logger.Error("loading asset", "error", err)
			os.Exit(1)
		}
		*target = url
	}

	if err := godotenv.Load(); err != nil {
		slog.Info("no .env file found.")
	}

	cfg := config{}
	if err := env.Parse(&cfg); err != nil {
		logger.Error(err.Error())
	}

	pageHandler := handler.NewPageHandler(logger, cfg.SiteURL)

	router := chi.NewMux()
	router.Use(securityHeaders, chimiddleware.Logger, chimiddleware.Recoverer, chimiddleware.Timeout(30*time.Second))
	router.Handle("/*", public())
	router.Get(paths.Root, handler.Make(pageHandler.HandleIndexPage))
	router.Get(paths.Blog, handler.Make(pageHandler.HandleBlogPage))
	router.Get(paths.BlogPost, handler.Make(pageHandler.HandleBlogPostPage))
	router.Get(paths.AboutMe, handler.Make(pageHandler.HandleAboutMePage))
	router.Get(paths.AboutThisSite, handler.Make(pageHandler.HandleAboutThisSite))
	router.Get(paths.Pictures, handler.Make(pageHandler.HandlePictures))
	router.Get(paths.Work, handler.Make(pageHandler.HandleWork))
	router.Get(paths.Feed, handler.Make(pageHandler.HandleFeed))
	router.Get(paths.Sitemap, handler.Make(pageHandler.HandleSitemap))
	router.Get(paths.Routes, handler.Make(pageHandler.HandleRoutes))
	router.Get(paths.RouteDetail, handler.Make(pageHandler.HandleRoute))

	server := &http.Server{
		Addr:              cfg.Port,
		Handler:           router,
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	stop, cancelSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelSignals()
	if err := serve(stop, server); err != nil {
		logger.Error("server error", logging.ErrAttr(err))
		os.Exit(1)
	}
}

func serve(stop context.Context, server *http.Server) error {
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-stop.Done():
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

func public() http.Handler {
	files := http.FileServerFS(publicFS)
	notFound := handler.Make(handler.NotFound)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve individual public assets only, never directory inventories.
		if !strings.HasPrefix(r.URL.Path, paths.PublicAssets) {
			notFound(w, r)
			return
		}
		info, err := fs.Stat(publicFS, strings.TrimPrefix(r.URL.Path, "/"))
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, paths.PostImages) || strings.HasPrefix(r.URL.Path, paths.GalleryAssets) {
			if !handler.PublishedPhoto(r.URL.Path) {
				http.NotFound(w, r)
				return
			}
		}
		versioned := r.URL.RawQuery != "" && (r.URL.RequestURI() == paths.StylesURL || r.URL.RequestURI() == paths.ScriptURL)
		if versioned || strings.HasPrefix(r.URL.Path, paths.GalleryAssets) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if strings.HasSuffix(r.URL.Path, ".woff2") {
			w.Header().Set("Cache-Control", "public, max-age=2592000")
		} else if strings.HasPrefix(r.URL.Path, paths.PostImages) || r.URL.Path == paths.Avatar || r.URL.Path == paths.Favicon {
			w.Header().Set("Cache-Control", "public, max-age=14400")
		}
		files.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// The trusted Markdown uses style attributes for photos and code highlighting.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; img-src 'self' data:; frame-src https://www.komoot.com; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func assetURL(assets fs.FS, path string) (string, error) {
	data, err := fs.ReadFile(assets, strings.TrimPrefix(path, "/"))
	if err != nil {
		return "", fmt.Errorf("reading embedded %s: %w", path, err)
	}
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%s?v=%x", path, hash[:12]), nil
}
