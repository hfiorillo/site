package markdown

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestParsedCacheReuseAndInvalidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "post.md")
	content := []byte("---\ntitle: Before\ndate: 2026-03-01\npublished: true\n---\nHello")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	first, err := loadParsedPost(context.Background(), path, "post")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cached, err := loadParsedPost(context.Background(), path, "post")
			if err != nil || cached != first {
				t.Error("cache miss for unchanged content")
			}
		}()
	}
	wg.Wait()
	if err := os.WriteFile(path, []byte("---\ntitle: After editing\ndate: 2026-03-01\npublished: true\n---\nUpdated"), 0600); err != nil {
		t.Fatal(err)
	}
	updated, err := loadParsedPost(context.Background(), path, "post")
	if err != nil {
		t.Fatal(err)
	}
	if updated == first || updated.Title != "After editing" {
		t.Fatal("stale cached content")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loadParsedPost(ctx, path, "post"); err != context.Canceled {
		t.Fatal("cancelled load did not stop")
	}
}

func TestDuplicatePostSlug(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, year := range []string{"2025", "2026"} {
		dir := filepath.Join("content", "posts", year)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "same.md"), []byte("---\ntitle: Test\ndate: "+year+"-01-01\npublished: true\n---\nBody\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if posts, err := loadPostsUncached(t.Context()); err == nil || !strings.Contains(err.Error(), "duplicate post slug") || len(posts) != 0 {
		t.Fatalf("expected duplicate slug error without partial posts, got %v, %v", posts, err)
	}
}

func TestArticleIndexUsesRenderedHeadingsAndDescriptions(t *testing.T) {
	post, err := ParseMarkdown([]byte(`---
title: Test
date: 2026-01-01
published: true
---
## The **route**

<img src="/photo.jpg" alt="Hill &amp; valley">

### The route

    ## Not a heading
`), "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(post.Headers) != 2 || post.Headers[0].Title != "The route" || !post.Headers[1].Subsection || post.Headers[0].ID == post.Headers[1].ID {
		t.Fatalf("unexpected section links: %+v", post.Headers)
	}
	if post.PhotoAlts["/photo.jpg"] != "Hill & valley" {
		t.Errorf("photo description: %v", post.PhotoAlts)
	}
}
