package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/hfiorillo/site/internal/markdown"
)

func TestScaffoldCreatesDraftAndRefusesOverwrite(t *testing.T) {
	script, err := filepath.Abs("newpost.sh")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	title := "It's a draft: part 1"
	if output, err := exec.Command(script, title).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v", output, err)
	}
	files, err := filepath.Glob("content/posts/*/it-s-a-draft-part-1.md")
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected scaffold paths: %v, %v", files, err)
	}
	draft, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	post, err := markdown.ParseMarkdown(draft, "draft")
	if err != nil || post.Title != title || post.Metadata.Published {
		t.Fatalf("expected an unpublished draft with original title, got %v, %v", post, err)
	}
	if err := os.WriteFile(files[0], []byte("edited draft"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(script, title).Run(); err == nil {
		t.Fatal("accepted a duplicate slug")
	}
	if got, err := os.ReadFile(files[0]); err != nil || string(got) != "edited draft" {
		t.Fatal("existing draft was modified")
	}
}
