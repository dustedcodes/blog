package web_test

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/dustedcodes/go-pkg/http/atom"
	"github.com/dustedcodes/go-pkg/http/rss"
	"github.com/dustedcodes/go-pkg/http/sitemap"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/cmd/blog/web"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
)

const (
	fixturePostNewest = "<!--\n" +
		"Tags: go testing web\n" +
		"Type: markdown\n" +
		"Image.URL: https://cdn.dusted.codes/images/custom-og.png\n" +
		"Image.Width: 1200\n" +
		"Image.Height: 630\n" +
		"Image.Size: 98765\n" +
		"Image.MimeType: image/png\n" +
		"Description: How to <test> Go web apps & handlers.\n" +
		"-->\n\n" +
		"# Testing Go Web Apps\n\n" +
		"Write **deterministic** tests with ~~sleep~~ `httptest`.\n\n" +
		"```go\npackage main\n```\n"

	fixturePostMiddle = "<!--\n" +
		"Tags: html web\n" +
		"Type: html\n" +
		"-->\n\n" +
		"# Raw HTML Article\n\n" +
		"<p>Direct <em>HTML</em> body.</p>\n"

	fixturePostOldest = "<!--\n" +
		"Tags: go c#\n" +
		"Type: markdown\n" +
		"Image.URL: https://cdn.dusted.codes/images/incomplete.png\n" +
		"-->\n\n" +
		"# Earlier Go Notes\n\n" +
		"An older post from 2023.\n"
)

func fixtureArticlesFS() fstest.MapFS {
	return fstest.MapFS{
		"2025_03_15-testing-go-web-apps.md": {Data: []byte(fixturePostNewest)},
		"2025_01_10-raw-html-article.md":    {Data: []byte(fixturePostMiddle)},
		"2023_11_02-earlier-go-notes.md":    {Data: []byte(fixturePostOldest)},
	}
}

func openTemplatesFS(t *testing.T) fs.FS {
	t.Helper()
	templatesRoot, err := os.OpenRoot("../dist/templates")
	if err != nil {
		t.Fatalf("os.OpenRoot(templates) error: %v", err)
	}
	t.Cleanup(func() { _ = templatesRoot.Close() })
	return templatesRoot.FS()
}

func fixtureConfig(envName string) *config.Config {
	return &config.Config{
		EnvironmentName:    envName,
		ApplicationName:    "dustedcodes",
		ApplicationVersion: "4.4.0",
		ApplicationCommit:  "0123456789abcdef0123456789abcdef01234567",
		ApplicationBuiltAt: "2026-12-15T12:00:00Z",
		PublicHost:         "dusted.codes",
		BaseURL:            "https://dusted.codes",
		CDN:                "https://cdn.dusted.codes",
	}
}

func newFixtureHandler(t *testing.T, envName string, articlesFS fs.FS) (*web.Handler, []*blog.Post) {
	t.Helper()
	return newFixtureHandlerWithConfig(t, fixtureConfig(envName), openTemplatesFS(t), articlesFS)
}

func newFixtureHandlerWithConfig(
	t *testing.T,
	cfg *config.Config,
	templatesFS fs.FS,
	articlesFS fs.FS,
) (*web.Handler, []*blog.Post) {
	t.Helper()
	return newFixtureHandlerWithCDN(t, cfg, templatesFS, articlesFS, nil)
}

func newFixtureHandlerWithCDN(
	t *testing.T,
	cfg *config.Config,
	templatesFS fs.FS,
	articlesFS fs.FS,
	cdnFS fs.FS,
) (*web.Handler, []*blog.Post) {
	t.Helper()

	var posts []*blog.Post
	if articlesFS != nil {
		var err error
		posts, err = blog.ReadPosts(context.Background(), articlesFS)
		if err != nil {
			t.Fatalf("ReadPosts() error: %v", err)
		}
		slices.SortFunc(posts, func(a, b *blog.Post) int {
			return b.PublishDate.Compare(a.PublishDate)
		})
	}

	siteAssets := &model.Assets{
		CSSPath: "/abc123.css",
		JSPath:  "",
	}

	h, err := web.NewHandler(cfg, siteAssets, templatesFS, articlesFS, cdnFS, posts)
	if err != nil {
		t.Fatalf("NewHandler() error: %v", err)
	}
	return h, posts
}

func TestStaticAndUtilityEndpoints(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	tests := []struct {
		name             string
		path             string
		wantContentType  string
		wantCacheControl string
		wantETag         bool
		wantSubstrings   []string
	}{
		{
			name:             "index",
			path:             "/",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=3600",
			wantETag:         true,
			wantSubstrings:   []string{"Recent articles", "Featured products", `href="/products#msgdrop"`, `href="/products#ketchup"`, "Testing Go Web Apps", "Earlier Go Notes", "<title>Dusted Codes</title>", `<link rel="canonical" href="https://dusted.codes/">`, `<meta name="description" content="Dusted Codes is the personal website of Dustin Moris Gorski`, `<meta property="og:type" content="website" />`, `href="/abc123.css"`, "https://dusted.codes/feed/rss", "https://dusted.codes/feed/atom"},
		},
		{
			name:             "blog archive",
			path:             "/blog",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=3600",
			wantETag:         true,
			wantSubstrings:   []string{"<title>Articles | Dusted Codes</title>", `<link rel="canonical" href="https://dusted.codes/blog">`, `<meta name="description" content="In-depth articles on Go`, "2025", "2023", "Testing Go Web Apps", "Raw HTML Article", "Earlier Go Notes"},
		},
		{
			name:             "products",
			path:             "/products",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=86400",
			wantETag:         true,
			wantSubstrings:   []string{"<title>Products | Dusted Codes</title>", `id="msgdrop"`, `id="ketchup"`, `fill="#e5aa06"`, `fill:#d1423c`, `<link rel="canonical" href="https://dusted.codes/products">`, `<meta name="description" content="Products built and run by Dusted Codes Limited`},
		},
		{
			name:             "open-source",
			path:             "/open-source",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=86400",
			wantETag:         true,
			wantSubstrings:   []string{"<title>Open Source | Dusted Codes</title>", `<link rel="canonical" href="https://dusted.codes/open-source">`, `<meta name="description" content="Open source projects by Dustin Moris Gorski`, `href="https://github.com/dustedcodes" target="_blank"`},
		},
		{
			name:             "hire",
			path:             "/hire",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=86400",
			wantETag:         true,
			wantSubstrings:   []string{"<title>Hire | Dusted Codes</title>", `<link rel="canonical" href="https://dusted.codes/hire">`, `<meta name="description" content="Hire Dustin Moris Gorski`},
		},
		{
			name:             "about",
			path:             "/about",
			wantContentType:  "text/html; charset=utf-8",
			wantCacheControl: "public, max-age=86400",
			wantETag:         true,
			wantSubstrings:   []string{"<title>About | Dusted Codes</title>", `<link rel="canonical" href="https://dusted.codes/about">`, `<meta name="description" content="Dustin Moris Gorski is a software engineer`},
		},
		{
			name:             "version",
			path:             "/version",
			wantContentType:  "application/json; charset=utf-8",
			wantCacheControl: "no-store",
			wantSubstrings:   []string{`"version":"4.4.0"`, `"commit":"0123456789abcdef0123456789abcdef01234567"`, `"built_at":"2026-12-15T12:00:00Z"`},
		},
		{
			name:             "robots.txt",
			path:             "/robots.txt",
			wantContentType:  "text/plain; charset=utf-8",
			wantCacheControl: "public, max-age=86400",
			wantETag:         true,
			wantSubstrings:   []string{"Sitemap: https://dusted.codes/sitemap.xml\n"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// GET
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != tc.wantContentType {
				t.Errorf("GET %s Content-Type = %q, want %q", tc.path, got, tc.wantContentType)
			}
			if tc.wantCacheControl != "" {
				if got := rec.Header().Get("Cache-Control"); got != tc.wantCacheControl {
					t.Errorf("GET %s Cache-Control = %q, want %q", tc.path, got, tc.wantCacheControl)
				}
			}
			etag := rec.Header().Get("ETag")
			if tc.wantETag && !isStrongSHA256ETag(etag) {
				t.Errorf("GET %s ETag = %q, want quoted SHA-256 hex", tc.path, etag)
			}
			if !tc.wantETag && etag != "" {
				t.Errorf("GET %s ETag = %q, want none", tc.path, etag)
			}
			body := rec.Body.String()
			for _, sub := range tc.wantSubstrings {
				if !strings.Contains(body, sub) {
					t.Errorf("GET %s body missing %q", tc.path, sub)
				}
			}

			// HEAD
			headRec := httptest.NewRecorder()
			h.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, tc.path, nil))
			if headRec.Code != http.StatusOK {
				t.Errorf("HEAD %s status = %d, want 200", tc.path, headRec.Code)
			}
			if got := headRec.Header().Get("Content-Type"); got != tc.wantContentType {
				t.Errorf("HEAD %s Content-Type = %q, want %q", tc.path, got, tc.wantContentType)
			}
		})
	}

	// Verify newest-first year and post ordering on /blog.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/blog", nil))
	body := rec.Body.String()
	for _, want := range []string{`href="#year-2025"`, `href="#year-2023"`, `datetime="2025-03-15">15 Mar 2025</time>`} {
		if !strings.Contains(body, want) {
			t.Errorf("blog archive missing %q", want)
		}
	}
	idx2025 := strings.Index(body, `id="year-2025"`)
	idx2023 := strings.Index(body, `id="year-2023"`)
	idxNewest := strings.Index(body, "Testing Go Web Apps")
	idxMiddle := strings.Index(body, "Raw HTML Article")
	if idx2025 == -1 || idx2023 == -1 || idx2025 >= idx2023 {
		t.Errorf("expected 2025 (%d) before 2023 (%d) on /blog", idx2025, idx2023)
	}
	if idxNewest == -1 || idxMiddle == -1 || idxNewest >= idxMiddle {
		t.Errorf("expected newest post (%d) before middle post (%d) in 2025", idxNewest, idxMiddle)
	}
}

func TestVersionEndpoint(t *testing.T) {
	t.Parallel()

	t.Run("returns configured JSON metadata", func(t *testing.T) {
		t.Parallel()
		h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/version", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /version status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Errorf("Content-Type = %q, want application/json; charset=utf-8", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", got)
		}

		var got map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal(/version) error: %v", err)
		}
		want := map[string]string{
			"version":  "4.4.0",
			"commit":   "0123456789abcdef0123456789abcdef01234567",
			"built_at": "2026-12-15T12:00:00Z",
		}
		if len(got) != len(want) {
			t.Fatalf("JSON key count = %d (%v), want %d (%v)", len(got), got, len(want), want)
		}
		for k, wantVal := range want {
			if got[k] != wantVal {
				t.Errorf("JSON[%q] = %q, want %q", k, got[k], wantVal)
			}
		}

		headRec := httptest.NewRecorder()
		h.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "/version", nil))
		if headRec.Code != http.StatusOK {
			t.Errorf("HEAD /version status = %d, want 200", headRec.Code)
		}
		if headRec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Errorf("HEAD /version Content-Type = %q", headRec.Header().Get("Content-Type"))
		}
		if headRec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("HEAD /version Cache-Control = %q", headRec.Header().Get("Cache-Control"))
		}
		if headRec.Body.Len() != 0 {
			t.Errorf("HEAD /version body length = %d, want 0", headRec.Body.Len())
		}
	})
}

func TestDynamicBlogPostEndpoints(t *testing.T) {
	t.Parallel()

	h, posts := newFixtureHandler(t, "Production", fixtureArticlesFS())
	postByID := make(map[string]*blog.Post, len(posts))
	for _, p := range posts {
		postByID[p.ID] = p
	}

	t.Run("markdown post with custom OG image", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/testing-go-web-apps", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=14400" {
			t.Errorf("Cache-Control = %q, want public, max-age=14400", got)
		}
		etag := rec.Header().Get("ETag")
		if !isStrongSHA256ETag(etag) {
			t.Errorf("ETag = %q, want quoted SHA-256 hex", etag)
		}
		if strings.Contains(etag, postByID["testing-go-web-apps"].HashCode) {
			t.Error("ETag must be derived from build seed + post hash, not the bare post hash")
		}
		otherRec := httptest.NewRecorder()
		h.ServeHTTP(otherRec, httptest.NewRequest(http.MethodGet, "/earlier-go-notes", nil))
		if otherETag := otherRec.Header().Get("ETag"); otherETag == etag {
			t.Errorf("different posts share ETag %q", etag)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"<title>Testing Go Web Apps | Dusted Codes</title>",
			`<meta property="og:title" content="Testing Go Web Apps" />`,
			`<link rel="canonical" href="https://dusted.codes/testing-go-web-apps">`,
			`<meta property="og:url" content="https://dusted.codes/testing-go-web-apps" />`,
			`<meta property="og:type" content="article" />`,
			`<meta name="description" content="How to &lt;test&gt; Go web apps &amp; handlers.">`,
			`<meta property="og:description" content="How to &lt;test&gt; Go web apps &amp; handlers." />`,
			`<main id="post-body">`,
			`<nav id="contents" aria-label="On this page" hidden>`,
			`<meta property="article:published_time" content="2025-03-15T00:00:00Z" />`,
			`<meta property="article:tag" content="testing" />`,
			"<strong>deterministic</strong>",
			"<del>sleep</del>",
			`content="https://cdn.dusted.codes/images/custom-og.png"`,
			`content="image/png"`,
			"https://dusted.codes/tagged/go",
			`Published <time datetime="2025-03-15T00:00:00">15 Mar 2025</time>`,
			`aria-label="Share this article"`,
			`href="#top"`,
			// Share links: the permalink and title are URL-escaped into each query string.
			`href="https://x.com/intent/post?url=https%3a%2f%2fdusted.codes%2ftesting-go-web-apps&amp;text=Testing%20Go%20Web%20Apps&amp;via=dustedcodes"`,
			`href="https://teams.microsoft.com/share?href=https%3a%2f%2fdusted.codes%2ftesting-go-web-apps&amp;msgText=Testing%20Go%20Web%20Apps&amp;preview=true"`,
			`href="https://bsky.app/intent/compose?text=Testing%20Go%20Web%20Apps%20https%3a%2f%2fdusted.codes%2ftesting-go-web-apps"`,
			// Slack has no share intent: the link copies the permalink (JS-escaped) and opens Slack.
			`href="https://app.slack.com/client" target="_blank" rel="nofollow, noopener" title="Share on Slack" onclick="navigator.clipboard &amp;&amp; navigator.clipboard.writeText(&#34;https://dusted.codes/testing-go-web-apps&#34;);"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("body missing %q", want)
			}
		}
		for _, unwanted := range []string{"twitter.com/intent", "yammer.com", "tumblr.com", "Share on Twitter", "Share on Yammer", "Share on Tumblr"} {
			if strings.Contains(body, unwanted) {
				t.Errorf("body contains retired share link %q", unwanted)
			}
		}
	})

	t.Run("raw html post falls back to the article image", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/raw-html-article", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "<p>Direct <em>HTML</em> body.</p>") {
			t.Error("expected raw HTML body to be preserved")
		}
		// Too short to derive a snippet from, so the site-wide description is used.
		if !strings.Contains(body, `<meta name="description" content="Dusted Codes is the personal website of Dustin Moris Gorski`) {
			t.Error("expected site-wide fallback description")
		}
		if !strings.Contains(body, `content="https://dusted.codes/images/cafe-notebook-sketch.webp"`) {
			t.Error("expected the article fallback image")
		}
		if !strings.Contains(body, `<meta property="og:image:width" content="1000" />`) ||
			!strings.Contains(body, `<meta property="og:image:height" content="750" />`) {
			t.Error("expected article fallback OG image dimensions 1000x750")
		}
	})

	t.Run("incomplete OG metadata falls back to the article image", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/earlier-go-notes", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "incomplete.png") {
			t.Error("incomplete OG image should not be rendered")
		}
		if !strings.Contains(body, `content="https://dusted.codes/images/cafe-notebook-sketch.webp"`) {
			t.Error("expected the article fallback image")
		}
	})

	t.Run("unhappy post paths return styled 404", func(t *testing.T) {
		t.Parallel()
		for _, badPath := range []string{
			"/does-not-exist",
			"/ping",     // removed in favor of /livez and /readyz middleware
			"/web-apps", // suffix of testing-go-web-apps must NOT match
			"/nested/unknown/path",
			"/tagged", // missing tag segment
			"/tagged/go/extra",
			"/panic", // disabled in production
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, badPath, nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want 404", badPath, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Errorf("GET %s Content-Type = %q, want text/html; charset=utf-8", badPath, ct)
			}
			if !strings.Contains(rec.Body.String(), "Page not found") {
				t.Errorf("GET %s expected custom 404 HTML page", badPath)
			}
			// A 404 served at an arbitrary path must never claim that path as canonical.
			if body := rec.Body.String(); strings.Contains(body, `rel="canonical"`) || strings.Contains(body, `property="og:url"`) {
				t.Errorf("GET %s 404 page declares a canonical URL", badPath)
			}
		}
	})
}

func TestDynamicTagEndpoints(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	t.Run("matching tag returns only tagged posts newest first", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tagged/go", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=14400" {
			t.Errorf("Cache-Control = %q, want public, max-age=14400", got)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Articles tagged with &#39;go&#39;") {
			t.Error("expected escaped title for tag 'go'")
		}
		if !strings.Contains(body, `<meta name="description" content="Articles tagged with &#39;go&#39; on Dusted Codes`) {
			t.Error("expected tag-specific description")
		}
		for _, want := range []string{"<main>", `<h1 class="page-title`, `datetime="2025-03-15">15 Mar 2025</time>`, `<p class="tags">`} {
			if !strings.Contains(body, want) {
				t.Errorf("tag page missing %q", want)
			}
		}
		if !strings.Contains(body, `<link rel="canonical" href="https://dusted.codes/tagged/go">`) {
			t.Error("expected canonical URL for tag page")
		}
		idxNewest := strings.Index(body, "Testing Go Web Apps")
		idxOldest := strings.Index(body, "Earlier Go Notes")
		if idxNewest == -1 || idxOldest == -1 || idxNewest >= idxOldest {
			t.Errorf("expected newest (%d) before oldest (%d) for tag 'go'", idxNewest, idxOldest)
		}
		if strings.Contains(body, "Raw HTML Article") {
			t.Error("untagged post 'Raw HTML Article' must not appear under /tagged/go")
		}
	})

	t.Run("url-encoded special character tag", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tagged/c%23", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "Earlier Go Notes") {
			t.Error("expected post tagged 'c#' to match /tagged/c%23")
		}
		if strings.Contains(body, "Testing Go Web Apps") {
			t.Error("post without 'c#' tag must not appear under /tagged/c%23")
		}
	})

	t.Run("unknown tag returns styled 404 without cache validators", func(t *testing.T) {
		t.Parallel()
		for _, path := range []string{
			"/tagged/nonexistent",
			"/tagged/Go", // tags match case-sensitively
			"/tagged/g",  // prefix of an existing tag must not match
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s status = %d, want 404", path, rec.Code)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
				t.Errorf("GET %s Content-Type = %q, want text/html; charset=utf-8", path, ct)
			}
			body := rec.Body.String()
			if !strings.Contains(body, "Page not found") {
				t.Errorf("GET %s expected custom 404 HTML page", path)
			}
			for _, want := range []string{`<nav aria-label="Main">`, "<main>", "<footer"} {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s 404 page missing shared layout element %q", path, want)
				}
			}
			for _, title := range []string{"Testing Go Web Apps", "Raw HTML Article", "Earlier Go Notes"} {
				if strings.Contains(body, title) {
					t.Errorf("GET %s unexpectedly contained post %q", path, title)
				}
			}
			if etag := rec.Header().Get("ETag"); etag != "" {
				t.Errorf("GET %s ETag = %q, want none on 404", path, etag)
			}
			if cc := rec.Header().Get("Cache-Control"); strings.Contains(cc, "public") {
				t.Errorf("GET %s Cache-Control = %q, must not be publicly cacheable", path, cc)
			}
		}
	})

	t.Run("xss payload in tag name is html-escaped", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tagged/%3Cscript%3Ealert(1)%3C%2Fscript%3E", nil))

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "<script>alert(1)</script>") {
			t.Fatal("raw <script> payload was not HTML-escaped")
		}
	})
}

func TestDynamicFeedAndSitemapContents(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	t.Run("rss feed contents", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/feed/rss", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /feed/rss status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != rss.ContentType {
			t.Errorf("Content-Type = %q, want %q", ct, rss.ContentType)
		}

		var feed rss.Feed
		if err := xml.Unmarshal(rec.Body.Bytes(), &feed); err != nil {
			t.Fatalf("xml.Unmarshal(rss) error: %v", err)
		}
		if feed.Channel == nil {
			t.Fatal("RSS channel is nil")
		}
		if feed.Channel.Title != "Dusted Codes" || feed.Channel.Link != "https://dusted.codes" {
			t.Errorf("unexpected channel title/link: %q / %q", feed.Channel.Title, feed.Channel.Link)
		}
		wantLatest := time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC)
		if !feed.Channel.PubDate.Equal(wantLatest) || !feed.Channel.LastBuildDate.Equal(wantLatest) {
			t.Errorf("channel dates = (%v, %v), want %v", feed.Channel.PubDate, feed.Channel.LastBuildDate, wantLatest)
		}
		if len(feed.Channel.Items) != 3 {
			t.Fatalf("len(Items) = %d, want 3", len(feed.Channel.Items))
		}

		first := feed.Channel.Items[0]
		if first.Title != "Testing Go Web Apps" {
			t.Errorf("first item Title = %q, want Testing Go Web Apps", first.Title)
		}
		if first.Link != "https://dusted.codes/testing-go-web-apps" {
			t.Errorf("first item Link = %q", first.Link)
		}
		if first.GUID == nil || !first.GUID.IsPermaLink || first.GUID.Value != first.Link {
			t.Errorf("first item GUID = %+v", first.GUID)
		}
		if first.Comments != "" {
			t.Errorf("first item Comments = %q, want empty (comments removed)", first.Comments)
		}
		if first.Enclosure == nil || first.Enclosure.URL != "https://cdn.dusted.codes/images/custom-og.png" || first.Enclosure.Length != 98765 || first.Enclosure.MIMEType != "image/png" {
			t.Errorf("first item Enclosure = %+v, want custom OG image", first.Enclosure)
		}
		if len(first.Categories) != 3 {
			t.Errorf("first item Categories = %+v, want 3 categories", first.Categories)
		}

		// The second item has no image and uses the article fallback.
		second := feed.Channel.Items[1]
		if second.Enclosure == nil ||
			second.Enclosure.URL != "https://dusted.codes/images/cafe-notebook-sketch.webp" ||
			second.Enclosure.Length != 147856 ||
			second.Enclosure.MIMEType != "image/webp" {
			t.Errorf("second item Enclosure = %+v, want article fallback", second.Enclosure)
		}
	})

	t.Run("atom feed contents", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/feed/atom", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /feed/atom status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != atom.ContentType {
			t.Errorf("Content-Type = %q, want %q", ct, atom.ContentType)
		}

		var feed atom.Feed
		if err := xml.Unmarshal(rec.Body.Bytes(), &feed); err != nil {
			t.Fatalf("xml.Unmarshal(atom) error: %v", err)
		}
		if feed.ID != "https://dusted.codes" || feed.Title == nil || feed.Title.Body != "Dusted Codes" {
			t.Errorf("unexpected atom feed metadata: ID=%q Title=%+v", feed.ID, feed.Title)
		}
		wantUpdated := time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC)
		if !feed.Updated.Equal(wantUpdated) {
			t.Errorf("feed.Updated = %v, want %v", feed.Updated, wantUpdated)
		}
		if len(feed.Entries) != 3 {
			t.Fatalf("len(Entries) = %d, want 3", len(feed.Entries))
		}
		first := feed.Entries[0]
		if first.ID != "https://dusted.codes/testing-go-web-apps" || first.Title.Body != "Testing Go Web Apps" {
			t.Errorf("unexpected first atom entry: %+v", first)
		}
		if first.Content == nil || first.Content.Type != atom.TypeHTML || !strings.Contains(first.Content.Body, "<strong>deterministic</strong>") {
			t.Errorf("unexpected first atom entry content: %+v", first.Content)
		}
		if len(first.Categories) != 3 {
			t.Errorf("len(first.Categories) = %d, want 3", len(first.Categories))
		}
		if !slices.ContainsFunc(feed.Entries[1].Links, func(link *atom.Link) bool {
			return link.Rel == atom.RelEnclosure && link.Href == "https://dusted.codes/images/cafe-notebook-sketch.webp" && link.Length == 147856
		}) {
			t.Error("second Atom entry missing article fallback enclosure")
		}
	})

	t.Run("sitemap contents", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("GET /sitemap.xml status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != sitemap.ContentType {
			t.Errorf("Content-Type = %q, want %q", ct, sitemap.ContentType)
		}

		var urlset sitemap.URLSet
		if err := xml.Unmarshal(rec.Body.Bytes(), &urlset); err != nil {
			t.Fatalf("xml.Unmarshal(sitemap) error: %v", err)
		}
		// 5 static pages + 3 fixture blog posts.
		if len(urlset.URLs) != 8 {
			t.Fatalf("len(URLs) = %d, want 8", len(urlset.URLs))
		}
		locs := make(map[string]*sitemap.URL, len(urlset.URLs))
		for _, u := range urlset.URLs {
			locs[u.Loc] = u
		}
		for _, wantLoc := range []string{
			"https://dusted.codes",
			"https://dusted.codes/products",
			"https://dusted.codes/open-source",
			"https://dusted.codes/hire",
			"https://dusted.codes/about",
			"https://dusted.codes/testing-go-web-apps",
			"https://dusted.codes/raw-html-article",
			"https://dusted.codes/earlier-go-notes",
		} {
			if _, ok := locs[wantLoc]; !ok {
				t.Errorf("sitemap missing URL %q", wantLoc)
			}
		}
		if postEntry := locs["https://dusted.codes/testing-go-web-apps"]; postEntry.LastMod == nil || postEntry.LastMod.Year() != 2025 {
			t.Errorf("unexpected LastMod on blog post sitemap entry: %+v", postEntry)
		}
	})
}

func TestLegacyRedirectsAndMethodEnforcement(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/demystifying-aspnet-mvc-5-error-pages", nil))
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("legacy redirect status = %d, want 301", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/demystifying-aspnet-mvc-5-error-pages-and-error-logging" {
		t.Errorf("legacy redirect Location = %q", got)
	}

	routes := []string{
		"/",
		"/version",
		"/blog",
		"/tagged/go",
		"/testing-go-web-apps",
		"/feed/rss",
		"/feed/atom",
		"/sitemap.xml",
		"/robots.txt",
		"/does-not-exist",
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		for _, route := range routes {
			req := httptest.NewRequest(method, route, nil)
			mRec := httptest.NewRecorder()
			h.ServeHTTP(mRec, req)
			if mRec.Code != http.StatusMethodNotAllowed {
				t.Errorf("%s %s status = %d, want 405", method, route, mRec.Code)
			}
			if allow := mRec.Header().Get("Allow"); !strings.Contains(allow, "GET") {
				t.Errorf("%s %s Allow = %q, want GET included", method, route, allow)
			}
		}
	}
}

func TestEmptyBlogPostsEndpointsDoNotPanic(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fstest.MapFS{})

	for _, tc := range []struct {
		path            string
		wantStatus      int
		wantContentType string
	}{
		{"/blog", http.StatusOK, "text/html; charset=utf-8"},
		{"/tagged/go", http.StatusNotFound, "text/html; charset=utf-8"},
		{"/feed/rss", http.StatusOK, rss.ContentType},
		{"/feed/atom", http.StatusOK, atom.ContentType},
		{"/sitemap.xml", http.StatusOK, sitemap.ContentType},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.wantStatus {
			t.Errorf("GET %s with empty posts status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
		}
		if ct := rec.Header().Get("Content-Type"); ct != tc.wantContentType {
			t.Errorf("GET %s Content-Type = %q, want %q", tc.path, ct, tc.wantContentType)
		}
	}
}

func TestDevModeHotReloadAndErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	articlePath := filepath.Join(dir, "2025_04_01-live-draft.md")
	initial := "<!--\nTags: go\n-->\n\n# Draft v1\n\nFirst body.\n"
	if err := os.WriteFile(articlePath, []byte(initial), 0o600); err != nil {
		t.Fatalf("WriteFile(initial) error: %v", err)
	}

	articlesRoot, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("os.OpenRoot(tempdir) error: %v", err)
	}
	t.Cleanup(func() { _ = articlesRoot.Close() })

	h, _ := newFixtureHandler(t, "Development", articlesRoot.FS())

	// Initial render shows Draft v1.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/live-draft", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Draft v1") {
		t.Fatalf("initial dev GET = %d, want 200 with Draft v1", rec.Code)
	}

	// Update file on disk and confirm hot reload reflects Draft v2 without restarting handler.
	updated := "<!--\nTags: go\n-->\n\n# Draft v2\n\nUpdated body.\n"
	if err := os.WriteFile(articlePath, []byte(updated), 0o600); err != nil {
		t.Fatalf("WriteFile(updated) error: %v", err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/live-draft", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Draft v2") {
		t.Fatalf("hot-reloaded dev GET = %d, want 200 with Draft v2", rec.Code)
	}

	// Corrupt article returns 500 without leaking raw error details to client.
	if err := os.WriteFile(articlePath, []byte("<!--\nBadKey: boom\n-->\n\n# Broken\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(broken) error: %v", err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/live-draft", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("broken dev post status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "BadKey") {
		t.Error("500 response body must not leak internal parse error details")
	}

	// Missing article in dev mode returns 404.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/missing-dev-post", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing dev post status = %d, want 404", rec.Code)
	}

	// /panic panics in dev mode (to be caught by recoverer middleware).
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/panic", nil))
	}()
	if !panicked {
		t.Error("GET /panic in development mode did not panic")
	}
}

type failingResponseWriter struct {
	header       http.Header
	statusCodes  []int
	writeErr     error
	writeAttempt int
}

func (f *failingResponseWriter) Header() http.Header { return f.header }

func (f *failingResponseWriter) WriteHeader(code int) {
	f.statusCodes = append(f.statusCodes, code)
}

func (f *failingResponseWriter) Write([]byte) (int, error) {
	f.writeAttempt++
	return 0, f.writeErr
}

func TestWriteErrorDoesNotDoubleWriteStatus(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())
	for _, path := range []string{"/", "/raw-html-article", "/feed/rss", "/feed/atom"} {
		fw := &failingResponseWriter{
			header:   make(http.Header),
			writeErr: errors.New("connection reset by peer"),
		}
		h.ServeHTTP(fw, httptest.NewRequest(http.MethodGet, path, nil))
		if len(fw.statusCodes) != 1 || fw.statusCodes[0] != http.StatusOK || fw.writeAttempt != 1 {
			t.Errorf("GET %s statuses = %v, write attempts = %d, want one 200 and one write", path, fw.statusCodes, fw.writeAttempt)
		}
	}
}

func TestRecoverHandler(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())
	rec := httptest.NewRecorder()
	h.Recover(rec, httptest.NewRequest(http.MethodGet, "/panic", nil), "secret internal panic", []byte("goroutine 1"))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("Recover() status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "secret internal panic") || strings.Contains(rec.Body.String(), "goroutine") {
		t.Error("Recover() response must not leak panic message or stack trace")
	}
}

func TestNewHandlerInvalidTemplatesFails(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{EnvironmentName: "Production"}
	if _, err := web.NewHandler(cfg, &model.Assets{}, fstest.MapFS{}, fstest.MapFS{}, nil, nil); err == nil {
		t.Fatal("NewHandler() with empty templates FS succeeded, want error")
	}
}

func TestHandlerConcurrency(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())
	paths := []string{
		"/",
		"/version",
		"/blog",
		"/tagged/go",
		"/testing-go-web-apps",
		"/feed/rss",
		"/feed/atom",
		"/sitemap.xml",
		"/robots.txt",
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for _, p := range paths {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
				if rec.Code != http.StatusOK {
					t.Errorf("concurrent GET %s status = %d, want 200", p, rec.Code)
				}
			}
		})
	}
	wg.Wait()
}

func isStrongSHA256ETag(etag string) bool {
	if len(etag) != 66 || etag[0] != '"' || etag[65] != '"' {
		return false
	}
	for _, c := range etag[1:65] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func TestConditionalRequestsReturnNotModified(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	for _, path := range []string{
		"/",
		"/blog",
		"/products",
		"/open-source",
		"/hire",
		"/about",
		"/tagged/go",
		"/testing-go-web-apps",
		"/robots.txt",
		"/feed/rss",
		"/feed/atom",
		"/sitemap.xml",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			etag := rec.Header().Get("ETag")
			cacheControl := rec.Header().Get("Cache-Control")
			if !isStrongSHA256ETag(etag) {
				t.Fatalf("GET %s ETag = %q, want quoted SHA-256 hex", path, etag)
			}

			// A repeated request yields the same validator.
			again := httptest.NewRecorder()
			h.ServeHTTP(again, httptest.NewRequest(http.MethodGet, path, nil))
			if got := again.Header().Get("ETag"); got != etag {
				t.Fatalf("GET %s ETag not stable: %q then %q", path, etag, got)
			}

			for _, tc := range []struct {
				name        string
				method      string
				ifNoneMatch []string
				wantStatus  int
			}{
				{"exact match", http.MethodGet, []string{etag}, http.StatusNotModified},
				{"exact match HEAD", http.MethodHead, []string{etag}, http.StatusNotModified},
				{"weak comparison", http.MethodGet, []string{"W/" + etag}, http.StatusNotModified},
				{"match within list", http.MethodGet, []string{`"stale", ` + etag + ` , W/"other"`}, http.StatusNotModified},
				{"match in repeated header", http.MethodGet, []string{`"stale"`, etag}, http.StatusNotModified},
				{"wildcard", http.MethodGet, []string{"*"}, http.StatusNotModified},
				{"stale etag", http.MethodGet, []string{`"4.4.0"`}, http.StatusOK},
				{"unquoted etag", http.MethodGet, []string{strings.Trim(etag, `"`)}, http.StatusOK},
				{"empty header", http.MethodGet, []string{""}, http.StatusOK},
				{"garbage", http.MethodGet, []string{`,,, W/ "`}, http.StatusOK},
				{"malformed member stops the scan", http.MethodGet, []string{`junk, ` + etag}, http.StatusOK},
				{"wildcard inside list is malformed", http.MethodGet, []string{etag[:len(etag)-1] + `x", *`}, http.StatusOK},
			} {
				req := httptest.NewRequest(tc.method, path, nil)
				for _, v := range tc.ifNoneMatch {
					req.Header.Add("If-None-Match", v)
				}
				condRec := httptest.NewRecorder()
				h.ServeHTTP(condRec, req)

				if condRec.Code != tc.wantStatus {
					t.Errorf("%s: %s %s status = %d, want %d", tc.name, tc.method, path, condRec.Code, tc.wantStatus)
					continue
				}
				if got := condRec.Header().Get("ETag"); got != etag {
					t.Errorf("%s: ETag = %q, want %q", tc.name, got, etag)
				}
				if got := condRec.Header().Get("Cache-Control"); got != cacheControl {
					t.Errorf("%s: Cache-Control = %q, want %q", tc.name, got, cacheControl)
				}
				if tc.wantStatus == http.StatusNotModified && condRec.Body.Len() != 0 {
					t.Errorf("%s: 304 body length = %d, want 0", tc.name, condRec.Body.Len())
				}
			}
		})
	}
}

func TestETagChangesWithBuildAndConfig(t *testing.T) {
	t.Parallel()

	templatesFS := openTemplatesFS(t)
	etagFor := func(t *testing.T, cfg *config.Config, path string) string {
		t.Helper()
		h, _ := newFixtureHandlerWithConfig(t, cfg, templatesFS, fixtureArticlesFS())
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		return rec.Header().Get("ETag")
	}

	for _, path := range []string{"/", "/testing-go-web-apps", "/robots.txt", "/feed/rss", "/feed/atom", "/sitemap.xml"} {
		baseline := etagFor(t, fixtureConfig("Production"), path)

		for name, mutate := range map[string]func(*config.Config){
			"version":  func(c *config.Config) { c.ApplicationVersion = "4.4.1" },
			"commit":   func(c *config.Config) { c.ApplicationCommit = "fedcba9" },
			"built at": func(c *config.Config) { c.ApplicationBuiltAt = "2026-12-16T12:00:00Z" },
			"base URL": func(c *config.Config) { c.BaseURL = "https://example.com" },
			"CDN":      func(c *config.Config) { c.CDN = "https://cdn.example.com" },
		} {
			cfg := fixtureConfig("Production")
			mutate(cfg)
			if got := etagFor(t, cfg, path); got == baseline {
				t.Errorf("GET %s: changing %s did not change ETag %q", path, name, got)
			}
		}
	}
}

func TestETagChangesWhenYearRollsOver(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

		get := func(ifNoneMatch string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if ifNoneMatch != "" {
				req.Header.Set("If-None-Match", ifNoneMatch)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			return rec
		}

		first := get("")
		etag := first.Header().Get("ETag")
		year := time.Now().Year()
		if !strings.Contains(first.Body.String(), "Copyright © "+strconv.Itoa(year)) {
			t.Fatalf("GET / body missing current year %d", year)
		}

		// Advance the fake clock into the next year.
		time.Sleep(time.Until(time.Date(year+1, time.January, 1, 12, 0, 0, 0, time.Local)))

		second := get(etag)
		if second.Code != http.StatusOK {
			t.Fatalf("GET / after year rollover with old ETag status = %d, want 200", second.Code)
		}
		if got := second.Header().Get("ETag"); got == etag {
			t.Errorf("ETag %q unchanged after year rollover", got)
		}
		if !strings.Contains(second.Body.String(), "Copyright © "+strconv.Itoa(year+1)) {
			t.Errorf("GET / body missing new year %d", year+1)
		}
	})
}

func TestXMLDocumentsFollowYearRollover(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

		get := func(path string) *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			return rec
		}

		documents := []struct {
			path      string
			copyright string // fmt verb for the year, or "" when the document has no year
		}{
			{"/feed/rss", "Copyright %d, Dustin Moris Gorski"},
			{"/feed/atom", "Copyright © %d, Dusted Codes Limited"},
			{"/sitemap.xml", ""},
		}

		year := time.Now().Year()
		etags := map[string]string{}
		for _, doc := range documents {
			rec := get(doc.path)
			etags[doc.path] = rec.Header().Get("ETag")
			if doc.copyright != "" && !strings.Contains(rec.Body.String(), fmt.Sprintf(doc.copyright, year)) {
				t.Fatalf("GET %s body missing current year %d", doc.path, year)
			}
		}

		// Advance the fake clock into the next year.
		time.Sleep(time.Until(time.Date(year+1, time.January, 1, 12, 0, 0, 0, time.Local)))

		// Concurrent first requests after the rollover all see the new year's document.
		var wg sync.WaitGroup
		bodies := make([]string, 8)
		for i := range bodies {
			wg.Go(func() {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/feed/rss", nil))
				bodies[i] = rec.Body.String()
			})
		}
		wg.Wait()
		for i, body := range bodies {
			if body != bodies[0] || !strings.Contains(body, fmt.Sprintf("Copyright %d,", year+1)) {
				t.Errorf("concurrent GET /feed/rss #%d after rollover returned a stale or inconsistent feed", i)
			}
		}

		for _, doc := range documents {
			rec := get(doc.path)
			etag := rec.Header().Get("ETag")
			if doc.copyright == "" {
				if etag != etags[doc.path] {
					t.Errorf("GET %s ETag changed after year rollover: %q -> %q", doc.path, etags[doc.path], etag)
				}
				continue
			}
			if etag == etags[doc.path] {
				t.Errorf("GET %s ETag %q unchanged after year rollover", doc.path, etag)
			}
			if !strings.Contains(rec.Body.String(), fmt.Sprintf(doc.copyright, year+1)) {
				t.Errorf("GET %s body missing new year %d", doc.path, year+1)
			}
		}
	})
}

func TestXMLDocumentsCachingAndHead(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Production", fixtureArticlesFS())

	for _, tc := range []struct {
		path            string
		wantContentType string
	}{
		{"/feed/rss", rss.ContentType},
		{"/feed/atom", atom.ContentType},
		{"/sitemap.xml", sitemap.ContentType},
	} {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()

			first := httptest.NewRecorder()
			h.ServeHTTP(first, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if first.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", tc.path, first.Code)
			}
			if got := first.Header().Get("Cache-Control"); got != "public, max-age=3600" {
				t.Errorf("GET %s Cache-Control = %q, want public, max-age=3600", tc.path, got)
			}
			etag := first.Header().Get("ETag")
			if !isStrongSHA256ETag(etag) {
				t.Errorf("GET %s ETag = %q, want quoted SHA-256 hex", tc.path, etag)
			}

			// The document is served from cache: repeated requests are byte-identical.
			second := httptest.NewRecorder()
			h.ServeHTTP(second, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if second.Body.String() != first.Body.String() {
				t.Errorf("GET %s body differs between requests", tc.path)
			}

			head := httptest.NewRecorder()
			h.ServeHTTP(head, httptest.NewRequest(http.MethodHead, tc.path, nil))
			if head.Code != http.StatusOK {
				t.Errorf("HEAD %s status = %d, want 200", tc.path, head.Code)
			}
			if got := head.Header().Get("Content-Type"); got != tc.wantContentType {
				t.Errorf("HEAD %s Content-Type = %q, want %q", tc.path, got, tc.wantContentType)
			}
			if got := head.Header().Get("ETag"); got != etag {
				t.Errorf("HEAD %s ETag = %q, want %q", tc.path, got, etag)
			}
			if head.Body.Len() != 0 {
				t.Errorf("HEAD %s body length = %d, want 0", tc.path, head.Body.Len())
			}

			post := httptest.NewRecorder()
			h.ServeHTTP(post, httptest.NewRequest(http.MethodPost, tc.path, nil))
			if post.Code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s status = %d, want 405", tc.path, post.Code)
			}
		})
	}
}

func TestDevModeDisablesHTTPCaching(t *testing.T) {
	t.Parallel()

	h, _ := newFixtureHandler(t, "Development", fixtureArticlesFS())

	for _, path := range []string{"/", "/blog", "/about", "/tagged/go", "/testing-go-web-apps", "/robots.txt", "/feed/rss", "/feed/atom", "/sitemap.xml"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("If-None-Match", "*")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("dev GET %s with If-None-Match: * status = %d, want 200", path, rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("dev GET %s Cache-Control = %q, want no-store", path, cc)
		}
		if etag := rec.Header().Get("ETag"); etag != "" {
			t.Errorf("dev GET %s ETag = %q, want none", path, etag)
		}
	}
}

func TestRenderErrorIsNeverCached(t *testing.T) {
	t.Parallel()

	// Copy the real templates and break the About page so it fails at execution time,
	// after the handler has already set cache validators for a 200 response.
	templates := fstest.MapFS{}
	realTemplates := openTemplatesFS(t)
	err := fs.WalkDir(realTemplates, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		data, readErr := fs.ReadFile(realTemplates, path)
		if readErr != nil {
			return readErr
		}
		templates[path] = &fstest.MapFile{Data: data}
		return nil
	})
	if err != nil {
		t.Fatalf("copy templates: %v", err)
	}
	templates["pages/about.html"] = &fstest.MapFile{
		Data: []byte(`{{ define "header" }}{{ end }}{{ define "main" }}{{ index .Base.Title 99 }}{{ end }}`),
	}

	h, _ := newFixtureHandlerWithConfig(t, fixtureConfig("Production"), templates, fixtureArticlesFS())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/about", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("GET /about with broken template status = %d, want 500", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("500 Cache-Control = %q, want no-store", cc)
	}
	if etag := rec.Header().Get("ETag"); etag != "" {
		t.Errorf("500 ETag = %q, want none", etag)
	}
}

func TestLocalCDNServingAndURLRewriting(t *testing.T) {
	t.Parallel()

	const pngBytes = "\x89PNG\r\n\x1a\nfake-png-payload"
	articles := fstest.MapFS{
		"2026_12_22-markdown-with-cdn.md": {Data: []byte(
			"<!--\n" +
				"Tags: go\n" +
				"Image.URL: https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png\n" +
				"Image.Width: 1200\n" +
				"Image.Height: 630\n" +
				"Image.Size: 12345\n" +
				"Image.MimeType: image/png\n" +
				"Description: Markdown post with CDN image.\n" +
				"-->\n\n" +
				"# Markdown With CDN\n\n" +
				"![Banner](https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png)\n" +
				"External lookalike: https://cdn.dusted.codes.example.org/other.png\n",
		)},
		"2026_12_21-html-with-cdn.md": {Data: []byte(
			"<!--\n" +
				"Tags: html\n" +
				"Type: html\n" +
				"Description: Raw HTML post with CDN image.\n" +
				"-->\n\n" +
				"# HTML With CDN\n\n" +
				`<p><img src="https://cdn.dusted.codes/images/blog-posts/2026-12-21/photo.jpg" alt="Photo"></p>` + "\n",
		)},
	}
	cdnFS := fstest.MapFS{
		"images/blog-posts/2026-12-22/banner.png": {Data: []byte(pngBytes)},
	}

	t.Run("development with local cdnFS serves files and rewrites CDN URLs", func(t *testing.T) {
		t.Parallel()

		cfg := fixtureConfig("Development")
		cfg.CDN = "https://cdn.dusted.codes/" // trailing slash must be normalized
		h, _ := newFixtureHandlerWithCDN(t, cfg, openTemplatesFS(t), articles, cdnFS)

		// Serve local CDN file via GET.
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/cdn/images/blog-posts/2026-12-22/banner.png", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /cdn/... status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "image/png" {
			t.Errorf("GET /cdn/... Content-Type = %q, want image/png", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET /cdn/... Cache-Control = %q, want no-store", got)
		}
		if rec.Body.String() != pngBytes {
			t.Errorf("GET /cdn/... body = %q, want %q", rec.Body.String(), pngBytes)
		}

		// HEAD succeeds with no body; POST is rejected with 405.
		headRec := httptest.NewRecorder()
		h.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "/cdn/images/blog-posts/2026-12-22/banner.png", nil))
		if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 {
			t.Errorf("HEAD /cdn/... = %d (len %d), want 200 empty", headRec.Code, headRec.Body.Len())
		}
		postRec := httptest.NewRecorder()
		h.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "/cdn/images/blog-posts/2026-12-22/banner.png", nil))
		if postRec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /cdn/... status = %d, want 405", postRec.Code)
		}

		// Directories, missing files, and traversal paths must never leak or list files.
		for _, badPath := range []string{
			"/cdn/",
			"/cdn/images",
			"/cdn/images/",
			"/cdn/images/does-not-exist.png",
			"/cdn/..%2F..%2Fsecret.txt",
		} {
			badRec := httptest.NewRecorder()
			h.ServeHTTP(badRec, httptest.NewRequest(http.MethodGet, badPath, nil))
			if badRec.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want 404", badPath, badRec.Code)
			}
		}

		// Templates, posts (Markdown & raw HTML), OG tags, and feeds all use /cdn/...
		pageChecks := []struct {
			path         string
			wantContains []string
			wantAbsent   []string
		}{
			{
				path: "/",
				wantContains: []string{
					`src="/images/dustin-desk-sketch-v4.webp"`,
					`content="/cdn/images/general/dusted-codes-london-v3-1280x640.jpg"`,
					`<meta property="og:image:width" content="1280" />`,
					`<meta property="og:image:height" content="640" />`,
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
			{
				path: "/about",
				wantContains: []string{
					`src="/images/dustin-london-sketch-v2.webp"`,
					`content="/cdn/images/general/dusted-codes-london-v3-1280x640.jpg"`,
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
			{
				path: "/markdown-with-cdn",
				wantContains: []string{
					`src="/cdn/images/blog-posts/2026-12-22/banner.png"`,
					`content="/cdn/images/blog-posts/2026-12-22/banner.png"`,
					"https://cdn.dusted.codes.example.org/other.png",
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
			{
				path: "/html-with-cdn",
				wantContains: []string{
					`src="/cdn/images/blog-posts/2026-12-21/photo.jpg"`,
					`content="https://dusted.codes/images/cafe-notebook-sketch.webp"`,
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
			{
				path: "/feed/rss",
				wantContains: []string{
					"/cdn/images/general/logo.png",
					"/cdn/images/blog-posts/2026-12-22/banner.png",
					"/cdn/images/blog-posts/2026-12-21/photo.jpg",
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
			{
				path: "/feed/atom",
				wantContains: []string{
					"/cdn/images/general/logo.png",
					"/cdn/images/blog-posts/2026-12-22/banner.png",
					"/cdn/images/blog-posts/2026-12-21/photo.jpg",
				},
				wantAbsent: []string{"https://cdn.dusted.codes/"},
			},
		}
		for _, tc := range pageChecks {
			pageRec := httptest.NewRecorder()
			h.ServeHTTP(pageRec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if pageRec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", tc.path, pageRec.Code)
			}
			body := pageRec.Body.String()
			for _, want := range tc.wantContains {
				if !strings.Contains(body, want) {
					t.Errorf("GET %s body missing %q", tc.path, want)
				}
			}
			for _, absent := range tc.wantAbsent {
				if strings.Contains(body, absent) {
					t.Errorf("GET %s body unexpectedly contains %q", tc.path, absent)
				}
			}
		}
	})

	t.Run("development without local cdnFS keeps remote CDN URLs", func(t *testing.T) {
		t.Parallel()

		h, _ := newFixtureHandlerWithCDN(t, fixtureConfig("Development"), openTemplatesFS(t), articles, nil)

		cdnRec := httptest.NewRecorder()
		h.ServeHTTP(cdnRec, httptest.NewRequest(http.MethodGet, "/cdn/images/blog-posts/2026-12-22/banner.png", nil))
		if cdnRec.Code != http.StatusNotFound {
			t.Errorf("GET /cdn/... without cdnFS status = %d, want 404", cdnRec.Code)
		}

		postRec := httptest.NewRecorder()
		h.ServeHTTP(postRec, httptest.NewRequest(http.MethodGet, "/markdown-with-cdn", nil))
		if postRec.Code != http.StatusOK {
			t.Fatalf("GET /markdown-with-cdn status = %d, want 200", postRec.Code)
		}
		if !strings.Contains(postRec.Body.String(), `src="https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png"`) {
			t.Error("dev without cdnFS rewrote CDN URL unexpectedly")
		}
	})

	t.Run("production fails closed even when cdnFS is provided", func(t *testing.T) {
		t.Parallel()

		h, _ := newFixtureHandlerWithCDN(t, fixtureConfig("Production"), openTemplatesFS(t), articles, cdnFS)

		cdnRec := httptest.NewRecorder()
		h.ServeHTTP(cdnRec, httptest.NewRequest(http.MethodGet, "/cdn/images/blog-posts/2026-12-22/banner.png", nil))
		if cdnRec.Code != http.StatusNotFound {
			t.Errorf("prod GET /cdn/... status = %d, want 404", cdnRec.Code)
		}

		for _, tc := range []struct {
			path string
			want string
		}{
			{"/", `src="/images/dustin-desk-sketch-v4.webp"`},
			{"/blog", `src="/images/cafe-notebook-sketch.webp"`},
			{"/about", `src="/images/dustin-london-sketch-v2.webp"`},
			{"/hire", `src="/images/dustin-board-sketch.webp"`},
			{"/products", `src="/images/dustin-products-sketch.webp"`},
			{"/open-source", `src="/images/giraffe-octocat-sketch.webp"`},
			{"/markdown-with-cdn", `src="https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png"`},
			{"/html-with-cdn", `src="https://cdn.dusted.codes/images/blog-posts/2026-12-21/photo.jpg"`},
			{"/feed/rss", "https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png"},
			{"/feed/atom", "https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.png"},
		} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("prod GET %s status = %d, want 200", tc.path, rec.Code)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tc.want) {
				t.Errorf("prod GET %s missing %q", tc.path, tc.want)
			}
			if strings.Contains(body, "/cdn/images/") {
				t.Errorf("prod GET %s unexpectedly rewrote CDN URL to local /cdn/ path", tc.path)
			}
		}
	})

	t.Run("local CDN handles non-seeking files and unexpected FS errors", func(t *testing.T) {
		t.Parallel()

		streamFS := fakeCDNFS{
			files: map[string]fs.File{
				"images/stream.png": &nonSeekingFile{
					name: "stream.png",
					r:    bytes.NewReader([]byte(pngBytes)),
					size: int64(len(pngBytes)),
				},
				"images/stat-err.png": &nonSeekingFile{
					name:    "stat-err.png",
					statErr: errors.New("stat failed"),
				},
				"images/read-err.png": &nonSeekingFile{
					name:    "read-err.png",
					readErr: errors.New("read failed"),
				},
				"images/close-err.png": &nonSeekingFile{
					name:     "close-err.png",
					r:        bytes.NewReader([]byte(pngBytes)),
					size:     int64(len(pngBytes)),
					closeErr: errors.New("close failed"),
				},
			},
			openErr: map[string]error{
				"images/open-err.png": errors.New("permission denied"),
			},
		}

		h, _ := newFixtureHandlerWithCDN(t, fixtureConfig("Development"), openTemplatesFS(t), articles, streamFS)

		okRec := httptest.NewRecorder()
		h.ServeHTTP(okRec, httptest.NewRequest(http.MethodGet, "/cdn/images/stream.png", nil))
		if okRec.Code != http.StatusOK || okRec.Body.String() != pngBytes {
			t.Errorf("GET /cdn/images/stream.png = %d %q, want 200 %q", okRec.Code, okRec.Body.String(), pngBytes)
		}

		closeErrRec := httptest.NewRecorder()
		h.ServeHTTP(closeErrRec, httptest.NewRequest(http.MethodGet, "/cdn/images/close-err.png", nil))
		if closeErrRec.Code != http.StatusOK {
			t.Errorf("GET /cdn/images/close-err.png status = %d, want 200", closeErrRec.Code)
		}

		for _, errPath := range []string{"/cdn/images/open-err.png", "/cdn/images/stat-err.png", "/cdn/images/read-err.png"} {
			errRec := httptest.NewRecorder()
			h.ServeHTTP(errRec, httptest.NewRequest(http.MethodGet, errPath, nil))
			if errRec.Code != http.StatusInternalServerError {
				t.Errorf("GET %s status = %d, want 500", errPath, errRec.Code)
			}
		}
	})
}

type fakeCDNFS struct {
	files   map[string]fs.File
	openErr map[string]error
}

func (f fakeCDNFS) Open(name string) (fs.File, error) {
	if err, ok := f.openErr[name]; ok {
		return nil, err
	}
	if file, ok := f.files[name]; ok {
		return file, nil
	}
	return nil, fs.ErrNotExist
}

type nonSeekingFile struct {
	name     string
	r        io.Reader
	size     int64
	statErr  error
	readErr  error
	closeErr error
}

func (f *nonSeekingFile) Stat() (fs.FileInfo, error) {
	if f.statErr != nil {
		return nil, f.statErr
	}
	return fakeFileInfo{name: f.name, size: f.size}, nil
}

func (f *nonSeekingFile) Read(p []byte) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	return f.r.Read(p)
}

func (f *nonSeekingFile) Close() error { return f.closeErr }

type fakeFileInfo struct {
	name string
	size int64
}

func (fi fakeFileInfo) Name() string       { return fi.name }
func (fi fakeFileInfo) Size() int64        { return fi.size }
func (fi fakeFileInfo) Mode() fs.FileMode  { return 0o644 }
func (fi fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (fi fakeFileInfo) IsDir() bool        { return false }
func (fi fakeFileInfo) Sys() any           { return nil }
