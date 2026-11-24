package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hfiorillo/site/paths"
)

func TestBadPostPreservesGallery(t *testing.T) {
	t.Chdir(t.TempDir())
	preview := "public/gallery/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-720.webp"
	files := map[string]string{
		"content/posts/2026/bad.md": "---\ndate: invalid\npublished: true\n---\n",
		paths.GalleryManifest:       "previous manifest",
		preview:                     "previous preview",
		"bin/cwebp":                 "#!/bin/sh\nexit 1\n",
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	bin, err := filepath.Abs("bin")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if err := generate(); err == nil || !strings.Contains(err.Error(), "bad.md") {
		t.Fatalf("want content error, got %v", err)
	}
	for _, path := range []string{paths.GalleryManifest, preview} {
		data, err := os.ReadFile(path)
		if err != nil || string(data) != files[path] {
			t.Errorf("failed generation changed %s", path)
		}
	}
}
