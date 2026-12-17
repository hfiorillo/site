package markdown

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hfiorillo/site/internal/gallery"
	"github.com/hfiorillo/site/models"
	"github.com/hfiorillo/site/paths"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark-meta"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

const (
	avgWordsPerMinute = 200
	markdownExtension = ".md"
	dateFormat        = "2006-01-02"
)

var (
	parserInst goldmark.Markdown

	postsCache   []*models.BlogPost
	postsMu      sync.RWMutex
	postsCacheAt time.Time
	cacheTTL     = 60 * time.Second
)

func init() {
	parserInst = goldmark.New(
		goldmark.WithExtensions(
			highlighting.NewHighlighting(
				highlighting.WithStyle("dracula"),
			),
			meta.Meta,
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithUnsafe(),
		),
	)
}

func calculateReadTime(text string) int {
	wordCount := len(strings.Fields(text))
	if wordCount == 0 {
		return 0
	}
	return int(math.Ceil(float64(wordCount) / float64(avgWordsPerMinute)))
}

// LoadPage loads a standalone page from its configured content path.
func LoadPage(ctx context.Context, path string) (*models.BlogPost, error) {
	return loadParsedPost(ctx, path, strings.TrimSuffix(filepath.Base(path), markdownExtension))
}

func LoadMarkdownPosts(ctx context.Context) ([]*models.BlogPost, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	postsMu.RLock()
	if postsCache != nil && time.Since(postsCacheAt) < cacheTTL {
		defer postsMu.RUnlock()
		return postsCache, nil
	}
	postsMu.RUnlock()

	postsMu.Lock()
	defer postsMu.Unlock()

	if postsCache != nil && time.Since(postsCacheAt) < cacheTTL {
		return postsCache, nil
	}

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	posts, err := loadPostsUncached(ctx)
	if err != nil {
		return nil, err
	}

	postsCache = posts
	postsCacheAt = time.Now()
	return posts, nil
}

func loadPostsUncached(ctx context.Context) ([]*models.BlogPost, error) {
	posts := []*models.BlogPost{}
	slugs := make(map[string]string)

	err := filepath.WalkDir(paths.PostsDirectory, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), markdownExtension) {
			return nil
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		filenameWithoutExt := strings.TrimSuffix(d.Name(), markdownExtension)
		if previous, ok := slugs[filenameWithoutExt]; ok {
			return fmt.Errorf("duplicate post slug %q: %s and %s", filenameWithoutExt, previous, path)
		}
		slugs[filenameWithoutExt] = path
		post, err := loadParsedPost(ctx, path, filenameWithoutExt)
		if err != nil {
			return fmt.Errorf("loading %s: %w", path, err)
		}

		if !post.Metadata.Published {
			return nil
		}

		posts = append(posts, post)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading posts: %w", err)
	}

	sort.Slice(posts, func(i, j int) bool {
		return posts[i].Date.After(posts[j].Date)
	})

	return posts, nil
}

func ParseMarkdown(fileContent []byte, filename string) (*models.BlogPost, error) {
	if !bytes.HasPrefix(fileContent, []byte("---")) {
		return nil, errors.New("invalid markdown format: could not find metadata separator '---' at the beginning of the file")
	}

	var contentHTML bytes.Buffer
	ctx := parser.NewContext()
	if err := parserInst.Convert(fileContent, &contentHTML, parser.WithContext(ctx)); err != nil {
		return nil, fmt.Errorf("converting markdown for '%s': %w", filename, err)
	}

	metaData := meta.Get(ctx)
	if metaData == nil {
		return nil, errors.New("no metadata found in markdown file")
	}

	metadata := mapMetaToMetadata(metaData)

	postDate, err := time.Parse(dateFormat, metadata.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date '%s' for '%s': %w", metadata.Date, filename, err)
	}

	html := addImgAttrs(contentHTML.String())

	headers, alts, err := indexArticle(html)
	if err != nil {
		return nil, fmt.Errorf("indexing article %q: %w", filename, err)
	}

	return &models.BlogPost{
		Filename:        filename,
		Title:           metadata.Title,
		Date:            postDate,
		Description:     metadata.Description,
		Content:         template.HTML(html),
		Metadata:        metadata,
		ReadTimeMinutes: calculateReadTime(string(fileContent)),
		Headers:         headers,
		PhotoAlts:       alts,
	}, nil
}

func mapMetaToMetadata(metaData map[string]interface{}) models.Metadata {
	var m models.Metadata
	if v, ok := metaData["section"]; ok {
		m.Section = toString(v)
	}
	if v, ok := metaData["title"]; ok {
		m.Title = toString(v)
	}
	if v, ok := metaData["date"]; ok {
		m.Date = toString(v)
	}
	if v, ok := metaData["description"]; ok {
		m.Description = toString(v)
	}
	if v, ok := metaData["published"]; ok {
		m.Published = toBool(v)
	}
	if v, ok := metaData["categories"]; ok {
		m.Categories = toStringSlice(v)
	}
	if v, ok := metaData["tags"]; ok {
		m.Tags = toStringSlice(v)
	}
	if v, ok := metaData["image"]; ok {
		m.Image = toString(v)
	}
	if v, ok := metaData["preview-image"]; ok {
		m.PreviewImage = toString(v)
	}
	return m
}

func toString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func toBool(v interface{}) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

func toStringSlice(v interface{}) []string {
	switch s := v.(type) {
	case []interface{}:
		result := make([]string, len(s))
		for i, item := range s {
			result[i] = toString(item)
		}
		return result
	case []string:
		return s
	default:
		return nil
	}
}

var imageTags = regexp.MustCompile(`(?is)<img\b(?:[^>"']|"[^"]*"|'[^']*')*>`)
var imageLoading = regexp.MustCompile(`(?i)\sloading\s*=`)
var imageDecoding = regexp.MustCompile(`(?i)\sdecoding\s*=`)
var imageSize = regexp.MustCompile(`(?i)\s(?:width|height)\s*=`)
var imageSource = regexp.MustCompile(`(?i)\ssrc\s*=\s*["']([^"']+)["']`)

func addImgAttrs(html string) string {
	return imageTags.ReplaceAllStringFunc(html, func(tag string) string {
		attrs := ""
		if !imageSize.MatchString(tag) {
			if src := imageSource.FindStringSubmatch(tag); src != nil {
				if photo, ok := gallery.Photos()[src[1]]; ok {
					attrs = fmt.Sprintf(` width="%d" height="%d"`, photo.Width, photo.Height)
				}
			}
		}
		if !imageLoading.MatchString(tag) {
			attrs += ` loading="lazy"`
		}
		if !imageDecoding.MatchString(tag) {
			attrs += ` decoding="async"`
		}
		return tag[:4] + attrs + tag[4:]
	})
}

func Slugify(text string) string {
	var buf strings.Builder
	lower := strings.ToLower(text)
	prevHyphen := false

	for _, r := range lower {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			buf.WriteRune(r)
			prevHyphen = false
		} else if r == ' ' || r == '-' {
			if !prevHyphen && buf.Len() > 0 {
				buf.WriteRune('-')
				prevHyphen = true
			}
		}
	}

	result := strings.Trim(buf.String(), "-")
	if result == "" {
		return "heading"
	}
	return result
}
