package blog

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"
	"unicode/utf8"
)

func TestReadPostMarkdownAndHTML(t *testing.T) {
	t.Parallel()

	mdPost := "\xef\xbb\xbf<!--\n" +
		"Tags: go  testing\n" +
		"Type: markdown\n" +
		"Image.URL: https://cdn.dusted.codes/test.png\n" +
		"Image.Width: 1200\n" +
		"Image.Height: 630\n" +
		"Image.Size: 12345\n" +
		"Image.MimeType: image/png\n" +
		"-->\n\n" +
		"# Hello World\n\n" +
		"Some **bold** text and ~~strike~~.\n\n" +
		"```go\npackage main\n```\n"

	htmlPost := "<!--\n" +
		"Tags: html\n" +
		"Type: html\n" +
		"-->\n\n" +
		"# Raw HTML Post\n\n" +
		"<p>Hello <em>HTML</em></p>\n"

	fsys := fstest.MapFS{
		"2024_05_01-hello-world.md":    {Data: []byte(mdPost)},
		"2024_06_02-my-hello-world.md": {Data: []byte(mdPost)},
		"2024_07_03-raw-html.md":       {Data: []byte(htmlPost)},
	}

	ctx := context.Background()

	post, err := ReadPost(ctx, fsys, "hello-world")
	if err != nil {
		t.Fatalf("ReadPost(hello-world) error: %v", err)
	}
	if post.ID != "hello-world" {
		t.Errorf("ID = %q, want hello-world", post.ID)
	}
	if post.Title != "Hello World" {
		t.Errorf("Title = %q, want Hello World", post.Title)
	}
	if post.Year() != 2024 || post.PublishDate.Month() != time.May || post.PublishDate.Day() != 1 {
		t.Errorf("PublishDate = %v, want 2024-05-01", post.PublishDate)
	}
	if len(post.Tags) != 2 || post.Tags[0] != "go" || post.Tags[1] != "testing" {
		t.Errorf("Tags = %v, want [go testing]", post.Tags)
	}
	if !post.OpenGraphImage.Complete() {
		t.Errorf("OpenGraphImage.Complete() = false, want true: %+v", post.OpenGraphImage)
	}
	if len(post.HashCode) != 64 {
		t.Errorf("HashCode len = %d, want 64 (SHA-256 hex)", len(post.HashCode))
	}
	if !strings.Contains(string(post.HTML), "<strong>bold</strong>") {
		t.Errorf("HTML missing rendered markdown: %s", post.HTML)
	}

	// Ensure suffix-only ID does not match a longer slug.
	if _, notFoundErr := ReadPost(ctx, fsys, "world"); !errors.Is(notFoundErr, ErrBlogPostNotFound) {
		t.Errorf("ReadPost(world) err = %v, want ErrBlogPostNotFound", notFoundErr)
	}

	htmlRes, err := ReadPost(ctx, fsys, "raw-html")
	if err != nil {
		t.Fatalf("ReadPost(raw-html) error: %v", err)
	}
	if !strings.Contains(string(htmlRes.HTML), "<p>Hello <em>HTML</em></p>") {
		t.Errorf("HTML = %q, want raw HTML preserved", htmlRes.HTML)
	}
}

func TestReadPostSecurityAndErrors(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"2024_01_01-no-title.md":      {Data: []byte("<!--\nTags: go\n-->\n\nBody only\n")},
		"2024_01_02-bad-meta-key.md":  {Data: []byte("<!--\nUnknown: val\n-->\n\n# Title\n")},
		"2024_01_03-bad-meta-line.md": {Data: []byte("<!--\nNoColonHere\n-->\n\n# Title\n")},
	}

	ctx := context.Background()

	if _, err := ReadPost(ctx, nil, "any"); !errors.Is(err, ErrNilFS) {
		t.Errorf("ReadPost(nil) err = %v, want ErrNilFS", err)
	}
	if _, err := ReadPosts(ctx, nil); !errors.Is(err, ErrNilFS) {
		t.Errorf("ReadPosts(nil) err = %v, want ErrNilFS", err)
	}

	for _, id := range []string{"", "../secret", "dir/slug", `dir\slug`, "missing"} {
		if _, err := ReadPost(ctx, fsys, id); !errors.Is(err, ErrBlogPostNotFound) {
			t.Errorf("ReadPost(%q) err = %v, want ErrBlogPostNotFound", id, err)
		}
	}

	for _, id := range []string{"no-title", "bad-meta-key", "bad-meta-line"} {
		if _, err := ReadPost(ctx, fsys, id); err == nil {
			t.Errorf("ReadPost(%q) succeeded, want error", id)
		}
	}
}

func TestHashCodeCoversRenderedInputs(t *testing.T) {
	t.Parallel()

	publishDate := time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)
	const base = "<!--\nTags: go web\nType: markdown\nImage.URL: https://cdn.dusted.codes/a.png\n" +
		"Image.Width: 1200\nImage.Height: 630\nImage.Size: 100\nImage.MimeType: image/png\n-->\n\n" +
		"# Title\n\nBody text.\n"

	hashOf := func(t *testing.T, raw string, date time.Time) string {
		t.Helper()
		post, err := parsePost("slug", date, []byte(raw))
		if err != nil {
			t.Fatalf("parsePost() error: %v", err)
		}
		return post.HashCode
	}

	want := hashOf(t, base, publishDate)
	if again := hashOf(t, base, publishDate); again != want {
		t.Fatalf("HashCode not deterministic: %s vs %s", want, again)
	}

	variants := map[string]struct {
		raw  string
		date time.Time
	}{
		"title":         {strings.Replace(base, "# Title", "# Title2", 1), publishDate},
		"body":          {strings.Replace(base, "Body text.", "Body text!", 1), publishDate},
		"publish date":  {base, publishDate.AddDate(0, 0, 1)},
		"content type":  {strings.Replace(base, "Type: markdown", "Type: html", 1), publishDate},
		"tag order":     {strings.Replace(base, "Tags: go web", "Tags: web go", 1), publishDate},
		"tag boundary":  {strings.Replace(base, "Tags: go web", "Tags: gow eb", 1), publishDate},
		"og image url":  {strings.Replace(base, "a.png", "b.png", 1), publishDate},
		"og image size": {strings.Replace(base, "Image.Size: 100", "Image.Size: 101", 1), publishDate},
		"og image type": {strings.Replace(base, "image/png", "image/webp", 1), publishDate},
		"description":   {strings.Replace(base, "Tags: go web\n", "Tags: go web\nDescription: Summary.\n", 1), publishDate},
	}
	for name, v := range variants {
		if got := hashOf(t, v.raw, v.date); got == want {
			t.Errorf("changing %s did not change HashCode", name)
		}
	}
}

func TestReadPostsSkipsInvalidFiles(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"2024_05_01-valid.md":      {Data: []byte("<!--\nTags: go\n-->\n\n# Valid Post\n\nContent.\n")},
		"notes.txt":                {Data: []byte("ignored")},
		"missing-dash.md":          {Data: []byte("# Invalid name")},
		"nodash.md":                {Data: []byte("# Invalid name")},
		"2024_99_99-bad-date.md":   {Data: []byte("# Bad date")},
		"2024_05_02-no-title.md":   {Data: []byte("<!--\nTags: go\n-->\n\nNo title")},
		"subdir/2024_05_03-sub.md": {Data: []byte("# Subdir")},
	}

	posts, err := ReadPosts(context.Background(), fsys)
	if err != nil {
		t.Fatalf("ReadPosts() error: %v", err)
	}
	if len(posts) != 1 || posts[0].ID != "valid" {
		t.Fatalf("ReadPosts() returned %d posts (%+v), want 1 post with ID 'valid'", len(posts), posts)
	}
}

func TestReadRealArticlesCorpus(t *testing.T) {
	t.Parallel()

	root, err := os.OpenRoot("../../cmd/blog/dist/articles")
	if err != nil {
		t.Fatalf("os.OpenRoot(articles) error: %v", err)
	}
	defer root.Close()

	posts, err := ReadPosts(context.Background(), root.FS())
	if err != nil {
		t.Fatalf("ReadPosts(real corpus) error: %v", err)
	}
	if len(posts) == 0 {
		t.Fatal("ReadPosts(real corpus) returned 0 posts")
	}
	for _, p := range posts {
		if p.ID == "" || p.Title == "" || p.PublishDate.IsZero() || len(p.HashCode) != 64 {
			t.Errorf("invalid parsed post: %+v", p)
		}
		// Every published article must have a search/preview snippet: add a
		// "Description:" metadata line to any post whose opening can't provide one.
		if p.Description == "" || utf8.RuneCountInString(p.Description) > maxDescriptionRunes {
			t.Errorf("post %q has invalid Description %q", p.ID, p.Description)
		}
		// The table of contents lists h2 headings (plus h3 when there is at most one h2)
		// and needs two entries. Only the one-line launch announcement goes without.
		sections := strings.Count(string(p.HTML), "<h2 id=") + strings.Count(string(p.HTML), "<h3 id=")
		if sections < 2 && p.ID != "hello-world" {
			t.Errorf("post %q has %d linkable headings, want at least 2 for its table of contents", p.ID, sections)
		}
	}
}

func FuzzParsePost(f *testing.F) {
	f.Add([]byte("<!--\nTags: go web\nType: markdown\n-->\n\n# Fuzz Title\n\nHello **world**!\n"))
	f.Add([]byte("<!--\nBadLine\n-->\n# T\n"))
	f.Add([]byte(""))
	f.Add([]byte("<!--\nType: html\n-->\n# HTML\n<div>ok</div>\n"))
	f.Add([]byte("<!--\nDescription: Summary\n-->\n# T\n\n<p>text</p>\n"))

	publishDate := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	f.Fuzz(func(_ *testing.T, data []byte) {
		_, _ = parsePost("fuzz-slug", publishDate, data)
	})
}
