package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dustedcodes/go-pkg/http/atom"
	"github.com/dustedcodes/go-pkg/http/rss"
	"github.com/dustedcodes/go-pkg/http/sitemap"
	"github.com/dustedcodes/go-pkg/logging/handler/logfmt"

	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
)

var cssHrefPattern = regexp.MustCompile(`<link rel="stylesheet" href="(/[^"]+\.css)">`)

func newTestApp(t *testing.T, cfg *config.Config) http.Handler {
	t.Helper()
	return newTestAppWithReadyCheck(t, cfg, nil)
}

func newTestAppWithReadyCheck(
	t *testing.T,
	cfg *config.Config,
	readyCheck func(context.Context) error,
) http.Handler {
	t.Helper()

	assetsRoot, err := os.OpenRoot("dist/assets")
	if err != nil {
		t.Fatalf("os.OpenRoot(assets) error: %v", err)
	}
	t.Cleanup(func() { _ = assetsRoot.Close() })

	templatesRoot, err := os.OpenRoot("dist/templates")
	if err != nil {
		t.Fatalf("os.OpenRoot(templates) error: %v", err)
	}
	t.Cleanup(func() { _ = templatesRoot.Close() })

	articlesRoot, err := os.OpenRoot("dist/articles")
	if err != nil {
		t.Fatalf("os.OpenRoot(articles) error: %v", err)
	}
	t.Cleanup(func() { _ = articlesRoot.Close() })

	var cdnFS fs.FS
	if !cfg.IsProduction() {
		cdnRoot, cdnErr := os.OpenRoot(defaultLocalCDNPath)
		if cdnErr != nil {
			t.Fatalf("os.OpenRoot(cdn) error: %v", cdnErr)
		}
		t.Cleanup(func() { _ = cdnRoot.Close() })
		cdnFS = cdnRoot.FS()
	}

	logHandler := logfmt.NewHandler(logfmt.Options{
		Writer: io.Discard,
		Level:  slog.LevelError,
	})
	logger := slog.New(logHandler)

	app, err := buildHandler(
		context.Background(),
		cfg,
		logHandler,
		logger,
		assetsRoot.FS(),
		templatesRoot.FS(),
		articlesRoot.FS(),
		cdnFS,
		readyCheck,
	)
	if err != nil {
		t.Fatalf("buildHandler() error: %v", err)
	}
	return app
}

func newProdConfig() *config.Config {
	return &config.Config{
		EnvironmentName:    "Production",
		LogLevel:           slog.LevelInfo,
		ApplicationName:    "dustedcodes",
		ApplicationVersion: "4.4.0",
		ApplicationCommit:  "0123456789abcdef0123456789abcdef01234567",
		ApplicationBuiltAt: "2026-12-15T12:00:00Z",
		HTTPPort:           8080,
		ProxyCount:         1,
		TrustedProxies:     []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
		PublicHost:         "dusted.codes",
		BaseURL:            "https://dusted.codes",
		RedirectWWW:        true,
		CDN:                "https://cdn.dusted.codes",
		MaxRequestSize:     4096,
	}
}

func newTrustedProdRequest(method, rawURL string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, rawURL, body)
	req.RemoteAddr = "10.0.0.5:12345"
	req.Header.Set("X-Forwarded-Proto", "https")
	return req
}

func TestLiveContentCorpusRegression(t *testing.T) {
	t.Parallel()

	articlesRoot, err := os.OpenRoot("dist/articles")
	if err != nil {
		t.Fatalf("os.OpenRoot(articles) error: %v", err)
	}
	t.Cleanup(func() { _ = articlesRoot.Close() })

	posts, err := blog.ReadPosts(context.Background(), articlesRoot.FS())
	if err != nil {
		t.Fatalf("ReadPosts() error: %v", err)
	}
	if len(posts) == 0 {
		t.Fatal("expected live blog posts in dist/articles")
	}

	app := newTestApp(t, newProdConfig())

	// 1. Every live blog post renders cleanly with 200 OK.
	uniqueTags := map[string]struct{}{}
	for _, post := range posts {
		for _, tag := range post.Tags {
			uniqueTags[tag] = struct{}{}
		}
		rec := httptest.NewRecorder()
		req := newTrustedProdRequest(http.MethodGet, "http://dusted.codes/"+post.ID, nil)
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET /%s status = %d, want 200", post.ID, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
			t.Errorf("GET /%s Content-Type = %q, want text/html; charset=utf-8", post.ID, ct)
		}
		if rec.Body.Len() == 0 {
			t.Errorf("GET /%s rendered empty body", post.ID)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`<link rel="canonical" href="https://dusted.codes/` + post.ID + `">`,
			`<meta property="og:type" content="article" />`,
			`<main id="post-body">`,
			`<nav id="contents" aria-label="On this page" hidden>`,
			`<meta property="article:published_time" content="`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET /%s missing SEO tag %q", post.ID, want)
			}
		}
		escapedPermalink := url.QueryEscape("https://dusted.codes/" + post.ID)
		for _, want := range []string{
			`href="https://x.com/intent/post?url=` + strings.ToLower(escapedPermalink),
			`href="https://teams.microsoft.com/share?href=` + strings.ToLower(escapedPermalink),
			`href="https://bsky.app/intent/compose?text=`,
			`title="Share on Slack"`,
			`aria-label="Share this article"`,
			`href="#top"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET /%s missing share link %q", post.ID, want)
			}
		}
		if post.Description == "" {
			t.Errorf("post %q has no description", post.ID)
		}
	}

	// 1b. Canonical URLs come from BASE_URL + path only: tracking query strings never
	// leak into them, so every variant of a page points search engines at one URL.
	for _, path := range []string{"/about?ref=nav", "/hire?utm_source=x&utm_medium=y", "/blog?page=2"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil))
		body := rec.Body.String()
		wantCanonical := `<link rel="canonical" href="https://dusted.codes` + strings.SplitN(path, "?", 2)[0] + `">`
		if rec.Code != http.StatusOK || !strings.Contains(body, wantCanonical) {
			t.Errorf("GET %s status = %d, want 200 with %q", path, rec.Code, wantCanonical)
		}
		if strings.Contains(body, "utm_") || strings.Contains(body, "ref=nav") || strings.Contains(body, "page=2") {
			t.Errorf("GET %s reflected its query string into the page", path)
		}
	}

	// 2. Every live tag renders cleanly with 200 OK.
	tags := make([]string, 0, len(uniqueTags))
	for tag := range uniqueTags {
		tags = append(tags, tag)
	}
	slices.Sort(tags)
	for _, tag := range tags {
		rec := httptest.NewRecorder()
		req := newTrustedProdRequest(http.MethodGet, "http://dusted.codes/tagged/"+url.PathEscape(tag), nil)
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET /tagged/%s status = %d, want 200", tag, rec.Code)
		}
	}

	archive := httptest.NewRecorder()
	app.ServeHTTP(archive, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/blog", nil))
	if !strings.Contains(archive.Body.String(), "<title>Articles | Dusted Codes</title>") {
		t.Error("missing Articles archive title")
	}
	if got := strings.Count(archive.Body.String(), "<time "); got != len(posts) {
		t.Errorf("archive rendered %d dated posts, want %d", got, len(posts))
	}

	home := httptest.NewRecorder()
	app.ServeHTTP(home, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/", nil))
	for _, want := range []string{`href="/blog" class="link">Articles</a>`, "Featured products", `href="/products#msgdrop"`, `href="/products#ketchup"`} {
		if !strings.Contains(home.Body.String(), want) {
			t.Errorf("home missing %q", want)
		}
	}
	if got := strings.Count(home.Body.String(), "<time "); got != min(3, len(posts)) {
		t.Errorf("home rendered %d recent posts", got)
	}

	// 2b. Live pages carry no Disqus remnants.
	for _, path := range []string{"/", "/blog", "/" + posts[0].ID} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil))
		if strings.Contains(strings.ToLower(rec.Body.String()), "disqus") {
			t.Errorf("GET %s still references Disqus", path)
		}
	}

	// 2c. Production always serves article images from the official CDN URL, page images from the site itself, and never mounts /cdn/.
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/", `src="/images/dustin-desk-sketch-v4.webp"`},
		{"/", `content="https://cdn.dusted.codes/images/general/dusted-codes-london-v3-1280x640.jpg"`},
		{"/hello-world", `content="https://dusted.codes/images/cafe-notebook-sketch.webp"`},
		{"/universities-are-already-dead", `content="https://cdn.dusted.codes/images/blog-posts/2026-12-31/diploma-plane.jpg"`},
		{"/blog", `src="/images/cafe-notebook-sketch.webp"`},
		{"/about", `src="/images/dustin-london-sketch-v2.webp"`},
		{"/hire", `src="/images/dustin-board-sketch.webp"`},
		{"/products", `src="/images/dustin-products-sketch.webp"`},
		{"/open-source", `src="/images/giraffe-octocat-sketch.webp"`},
		{"/we-planned-an-air-to-water-heat-pump-then-chose-air-to-air-instead", `src="https://cdn.dusted.codes/images/blog-posts/2026-12-22/banner.jpg"`},
	} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+tc.path, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, tc.want) {
			t.Errorf("prod GET %s = %d, want 200 containing %q", tc.path, rec.Code, tc.want)
		}
		if strings.Contains(body, "/cdn/images/") {
			t.Errorf("prod GET %s leaked local /cdn/ path", tc.path)
		}
	}
	cdnRec := httptest.NewRecorder()
	app.ServeHTTP(cdnRec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/cdn/images/blog-posts/2026-12-22/banner.jpg", nil))
	if cdnRec.Code != http.StatusNotFound {
		t.Errorf("prod GET /cdn/images/blog-posts/2026-12-22/banner.jpg status = %d, want 404", cdnRec.Code)
	}

	// 3. Live RSS feed encodes all posts cleanly.
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/feed/rss", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /feed/rss status = %d, want 200", rec.Code)
	}
	var rssFeed rss.Feed
	if err := xml.Unmarshal(rec.Body.Bytes(), &rssFeed); err != nil {
		t.Fatalf("xml.Unmarshal(live rss) error: %v", err)
	}
	if rssFeed.Channel == nil || len(rssFeed.Channel.Items) != len(posts) {
		t.Errorf("live RSS item count = %d, want %d", len(rssFeed.Channel.Items), len(posts))
	}

	// 4. Live Atom feed encodes all posts cleanly.
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/feed/atom", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /feed/atom status = %d, want 200", rec.Code)
	}
	var atomFeed atom.Feed
	if err := xml.Unmarshal(rec.Body.Bytes(), &atomFeed); err != nil {
		t.Fatalf("xml.Unmarshal(live atom) error: %v", err)
	}
	if len(atomFeed.Entries) != len(posts) {
		t.Errorf("live Atom entry count = %d, want %d", len(atomFeed.Entries), len(posts))
	}

	// 5. Live Sitemap encodes 5 static pages + all live posts.
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/sitemap.xml", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /sitemap.xml status = %d, want 200", rec.Code)
	}
	var urlset sitemap.URLSet
	if err := xml.Unmarshal(rec.Body.Bytes(), &urlset); err != nil {
		t.Fatalf("xml.Unmarshal(live sitemap) error: %v", err)
	}
	wantSitemapURLs := 5 + len(posts)
	if len(urlset.URLs) != wantSitemapURLs {
		t.Errorf("live sitemap URL count = %d, want %d", len(urlset.URLs), wantSitemapURLs)
	}

	// 5b. Live feeds and sitemap revalidate through the full middleware stack, so feed
	// readers polling with If-None-Match get an empty 304 instead of the whole feed.
	for _, path := range []string{"/feed/rss", "/feed/atom", "/sitemap.xml"} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=3600" {
			t.Errorf("GET %s Cache-Control = %q, want public, max-age=3600", path, cc)
		}
		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatalf("GET %s missing ETag header", path)
		}

		condReq := newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil)
		condReq.Header.Set("If-None-Match", etag)
		condRec := httptest.NewRecorder()
		app.ServeHTTP(condRec, condReq)
		if condRec.Code != http.StatusNotModified || condRec.Body.Len() != 0 {
			t.Errorf("conditional GET %s = %d with %d body bytes, want empty 304", path, condRec.Code, condRec.Body.Len())
		}
	}

	// 6. Bundled CSS asset referenced by homepage is served with immutable cache & supports 304.
	indexRec := httptest.NewRecorder()
	app.ServeHTTP(indexRec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/", nil))
	if indexRec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", indexRec.Code)
	}
	matches := cssHrefPattern.FindStringSubmatch(indexRec.Body.String())
	if len(matches) != 2 {
		t.Fatalf("could not find bundled CSS link in homepage HTML")
	}
	cssPath := matches[1]

	cssRec := httptest.NewRecorder()
	app.ServeHTTP(cssRec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+cssPath, nil))
	if cssRec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", cssPath, cssRec.Code)
	}
	if ct := cssRec.Header().Get("Content-Type"); !strings.Contains(ct, "text/css") {
		t.Errorf("GET %s Content-Type = %q, want text/css", cssPath, ct)
	}
	if cc := cssRec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("GET %s Cache-Control = %q, want immutable", cssPath, cc)
	}
	cssETag := cssRec.Header().Get("ETag")
	if cssETag == "" {
		t.Fatalf("GET %s missing ETag header", cssPath)
	}

	condReq := newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+cssPath, nil)
	condReq.Header.Set("If-None-Match", cssETag)
	condRec := httptest.NewRecorder()
	app.ServeHTTP(condRec, condReq)
	if condRec.Code != http.StatusNotModified {
		t.Errorf("conditional GET %s status = %d, want 304", cssPath, condRec.Code)
	}
}

func TestProductionMiddlewareSecurityBoundaries(t *testing.T) {
	t.Parallel()

	app := newTestApp(t, newProdConfig())

	t.Run("livez liveness probe allows GET and HEAD and rejects POST", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/livez", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("GET /livez = %d %q, want 200 ok", rec.Code, rec.Body.String())
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("GET /livez Content-Type = %q, want text/plain; charset=utf-8", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET /livez Cache-Control = %q, want no-store", cc)
		}

		headRec := httptest.NewRecorder()
		app.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "http://127.0.0.1:8080/livez", nil))
		if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 {
			t.Errorf("HEAD /livez = %d len=%d, want 200 empty body", headRec.Code, headRec.Body.Len())
		}

		postRec := httptest.NewRecorder()
		app.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/livez", nil))
		if postRec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /livez status = %d, want 405", postRec.Code)
		}
		if allow := postRec.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("POST /livez Allow = %q, want GET, HEAD", allow)
		}
	})

	t.Run("readyz readiness probe reports 200 when ready and 503 while draining", func(t *testing.T) {
		t.Parallel()
		// Use the same readiness type that run() wires up, so this test fails if the
		// shutdown path stops flipping readiness.
		var ready readiness
		drainApp := newTestAppWithReadyCheck(t, newProdConfig(), ready.Check)

		rec := httptest.NewRecorder()
		drainApp.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/readyz", nil))
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("GET /readyz (ready) = %d %q, want 200 ok", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET /readyz Cache-Control = %q, want no-store", cc)
		}

		postRec := httptest.NewRecorder()
		drainApp.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/readyz", nil))
		if postRec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /readyz status = %d, want 405", postRec.Code)
		}

		ready.StartDraining()

		drainingRec := httptest.NewRecorder()
		drainApp.ServeHTTP(drainingRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/readyz", nil))
		if drainingRec.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET /readyz (draining) status = %d, want 503", drainingRec.Code)
		}
		if cc := drainingRec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET /readyz (draining) Cache-Control = %q, want no-store", cc)
		}
		if strings.Contains(drainingRec.Body.String(), errShuttingDown.Error()) {
			t.Error("GET /readyz (draining) must not leak internal check error message")
		}

		// Liveness probe must stay healthy while draining.
		liveRec := httptest.NewRecorder()
		drainApp.ServeHTTP(liveRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/livez", nil))
		if liveRec.Code != http.StatusOK || liveRec.Body.String() != "ok" {
			t.Errorf("GET /livez (draining) = %d %q, want 200 ok", liveRec.Code, liveRec.Body.String())
		}
	})

	t.Run("removed /ping endpoint returns 404", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/ping", nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /ping status = %d, want 404", rec.Code)
		}
	})

	t.Run("version endpoint returns JSON build metadata with security headers", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/version", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /version status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("GET /version Content-Type = %q, want application/json; charset=utf-8", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("GET /version Cache-Control = %q, want no-store", cc)
		}

		var payload struct {
			Version string `json:"version"`
			Commit  string `json:"commit"`
			BuiltAt string `json:"built_at"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("json.Unmarshal(/version) error: %v", err)
		}
		if payload.Version != "4.4.0" ||
			payload.Commit != "0123456789abcdef0123456789abcdef01234567" ||
			payload.BuiltAt != "2026-12-15T12:00:00Z" {
			t.Errorf("GET /version payload = %+v, want configured metadata", payload)
		}

		postRec := httptest.NewRecorder()
		app.ServeHTTP(postRec, newTrustedProdRequest(http.MethodPost, "http://dusted.codes/version", nil))
		if postRec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /version status = %d, want 405", postRec.Code)
		}
	})

	t.Run("security headers applied on production responses", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET / status = %d, want 200", rec.Code)
		}
		for header, want := range map[string]string{
			"Strict-Transport-Security":    "max-age=63072000; includeSubDomains",
			"X-Content-Type-Options":       "nosniff",
			"X-Frame-Options":              "DENY",
			"Referrer-Policy":              "strict-origin-when-cross-origin",
			"Permissions-Policy":           permissionsPolicy,
			"Cross-Origin-Opener-Policy":   "same-origin",
			"Cross-Origin-Resource-Policy": "same-site",
			"Content-Security-Policy":      "base-uri 'self'; object-src 'none'; frame-ancestors 'none'",
		} {
			if got := rec.Header().Get(header); got != want {
				t.Errorf("header %s = %q, want %q", header, got, want)
			}
		}
	})

	t.Run("HTML pages and robots.txt revalidate with 304 through the full stack", func(t *testing.T) {
		t.Parallel()
		for _, path := range []string{"/", "/blog", "/about", "/tagged/dotnet", "/robots.txt"} {
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
			}
			etag := rec.Header().Get("ETag")
			if etag == "" || !strings.HasPrefix(rec.Header().Get("Cache-Control"), "public, max-age=") {
				t.Fatalf("GET %s ETag = %q Cache-Control = %q, want validator and public caching",
					path, etag, rec.Header().Get("Cache-Control"))
			}

			condReq := newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil)
			condReq.Header.Set("If-None-Match", etag)
			condRec := httptest.NewRecorder()
			app.ServeHTTP(condRec, condReq)
			if condRec.Code != http.StatusNotModified || condRec.Body.Len() != 0 {
				t.Errorf("conditional GET %s = %d len=%d, want 304 with empty body", path, condRec.Code, condRec.Body.Len())
			}
			if got := condRec.Header().Get("Strict-Transport-Security"); got == "" {
				t.Errorf("conditional GET %s missing security headers on 304", path)
			}
		}
	})

	t.Run("unknown tag returns 404", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/tagged/no-such-tag-anywhere", nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /tagged/no-such-tag-anywhere status = %d, want 404", rec.Code)
		}
	})

	t.Run("firewall rejects unknown Host header", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://evil.example/", nil))
		if rec.Code != http.StatusMisdirectedRequest {
			t.Errorf("unknown host status = %d, want 421", rec.Code)
		}
	})

	t.Run("untrusted peer cannot spoof X-Forwarded-Proto", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "http://dusted.codes/blog?page=2", nil)
		req.RemoteAddr = "203.0.113.10:5555"
		req.Header.Set("X-Forwarded-Proto", "https")
		app.ServeHTTP(rec, req)
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "https://dusted.codes/blog?page=2" {
			t.Errorf("untrusted peer HTTPS spoof = %d %q, want 301 https://dusted.codes/blog?page=2", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("www redirect preserves path and query", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://www.dusted.codes/about?ref=nav", nil))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "https://dusted.codes/about?ref=nav" {
			t.Errorf("www redirect = %d %q, want 301 https://dusted.codes/about?ref=nav", rec.Code, rec.Header().Get("Location"))
		}
	})

	t.Run("trailing slash redirect blocks protocol-relative open redirects", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/blog/", nil))
		if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/blog" {
			t.Errorf("trailing slash redirect = %d %q, want 301 /blog", rec.Code, rec.Header().Get("Location"))
		}

		openRec := httptest.NewRecorder()
		openReq := newTrustedProdRequest(http.MethodGet, "http://dusted.codes/", nil)
		openReq.URL.Path = "//evil.com/"
		app.ServeHTTP(openRec, openReq)
		loc := openRec.Header().Get("Location")
		if openRec.Code != http.StatusMovedPermanently || strings.HasPrefix(loc, "//") || strings.Contains(loc, "://") {
			t.Errorf("protocol-relative redirect = %d %q, want safe relative path", openRec.Code, loc)
		}
	})

	t.Run("firewall rejects oversized request body with 413", func(t *testing.T) {
		t.Parallel()
		oversized := strings.NewReader(strings.Repeat("a", 5000))
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodPost, "http://dusted.codes/", oversized))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("oversized POST status = %d, want 413", rec.Code)
		}
	})

	t.Run("static asset served with ETag and rejects POST", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes/favicon.ico", nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/x-icon" {
			t.Fatalf("GET /favicon.ico = %d %q, want 200 image/x-icon", rec.Code, rec.Header().Get("Content-Type"))
		}
		etag := rec.Header().Get("ETag")
		if etag == "" {
			t.Fatal("GET /favicon.ico missing ETag")
		}

		condReq := newTrustedProdRequest(http.MethodGet, "http://dusted.codes/favicon.ico", nil)
		condReq.Header.Set("If-None-Match", etag)
		condRec := httptest.NewRecorder()
		app.ServeHTTP(condRec, condReq)
		if condRec.Code != http.StatusNotModified {
			t.Errorf("conditional GET /favicon.ico status = %d, want 304", condRec.Code)
		}

		postRec := httptest.NewRecorder()
		app.ServeHTTP(postRec, newTrustedProdRequest(http.MethodPost, "http://dusted.codes/favicon.ico", nil))
		if postRec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /favicon.ico status = %d, want 405", postRec.Code)
		}
	})
}

// TestPageAssetsAreSelfHosted guards against fonts and page images that are missing or
// loaded from another origin (cross-origin fonts are blocked without CORS headers).
func TestPageAssetsAreSelfHosted(t *testing.T) {
	t.Parallel()

	app := newTestApp(t, newProdConfig())
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, newTrustedProdRequest(http.MethodGet, "http://dusted.codes"+path, nil))
		return rec
	}

	home := get("/").Body.String()
	cssPath := regexp.MustCompile(`<link rel="stylesheet" href="([^"]+)"`).FindStringSubmatch(home)
	if cssPath == nil {
		t.Fatal("home page has no stylesheet link")
	}
	css := get(cssPath[1]).Body.String()

	fonts := map[string]bool{}
	for _, m := range regexp.MustCompile(`url\(["']?([^"')]+)["']?\)\s*format`).FindAllStringSubmatch(css, -1) {
		fonts[m[1]] = true
		rec := get(m[1])
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "font/woff2" {
			t.Errorf("GET %s = %d %q, want 200 font/woff2", m[1], rec.Code, rec.Header().Get("Content-Type"))
		}
	}
	if len(fonts) == 0 {
		t.Fatal("stylesheet declares no web fonts")
	}

	preloads := regexp.MustCompile(`<link rel="preload" href="([^"]+)" as="font"`).FindAllStringSubmatch(home, -1)
	if len(preloads) == 0 {
		t.Error("home page preloads no fonts")
	}
	for _, m := range preloads {
		if !fonts[m[1]] {
			t.Errorf("preloaded font %s is not used by the stylesheet", m[1])
		}
	}

	imgSrc := regexp.MustCompile(`<img[^>]* src="([^"]+)"`)
	for _, page := range []string{"/", "/blog", "/about", "/hire", "/products", "/open-source"} {
		images := imgSrc.FindAllStringSubmatch(get(page).Body.String(), -1)
		if len(images) == 0 {
			t.Errorf("GET %s rendered no images", page)
		}
		for _, m := range images {
			if !strings.HasPrefix(m[1], "/images/") {
				t.Errorf("GET %s loads image from %s, want /images/...", page, m[1])
				continue
			}
			rec := get(m[1])
			if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "image/") {
				t.Errorf("GET %s = %d %q, want 200 image/*", m[1], rec.Code, rec.Header().Get("Content-Type"))
			}
		}
	}
}

func TestBuildHandlerRejectsInvalidProductionHost(t *testing.T) {
	t.Parallel()

	assetsRoot, err := os.OpenRoot("dist/assets")
	if err != nil {
		t.Fatalf("os.OpenRoot(assets) error: %v", err)
	}
	t.Cleanup(func() { _ = assetsRoot.Close() })

	templatesRoot, err := os.OpenRoot("dist/templates")
	if err != nil {
		t.Fatalf("os.OpenRoot(templates) error: %v", err)
	}
	t.Cleanup(func() { _ = templatesRoot.Close() })

	articlesRoot, err := os.OpenRoot("dist/articles")
	if err != nil {
		t.Fatalf("os.OpenRoot(articles) error: %v", err)
	}
	t.Cleanup(func() { _ = articlesRoot.Close() })

	cfg := newProdConfig()
	cfg.PublicHost = "https://invalid-host-with-scheme"

	logHandler := logfmt.NewHandler(logfmt.Options{Writer: io.Discard, Level: slog.LevelError})
	if _, err := buildHandler(
		context.Background(),
		cfg,
		logHandler,
		slog.New(logHandler),
		assetsRoot.FS(),
		templatesRoot.FS(),
		articlesRoot.FS(),
		nil,
		nil,
	); err == nil {
		t.Fatal("buildHandler() with invalid PublicHost succeeded, want error")
	}
}

func TestDevModeMiddlewareStack(t *testing.T) {
	t.Parallel()

	cfg := &config.Config{
		EnvironmentName:    "Development",
		LogLevel:           slog.LevelDebug,
		ApplicationName:    "dustedcodes",
		ApplicationVersion: "0.1.0",
		HTTPPort:           3000,
		PublicHost:         "dusted.codes",
		BaseURL:            "http://localhost:3000",
		CDN:                "https://cdn.dusted.codes",
		MaxRequestSize:     4096,
	}

	app := newTestApp(t, cfg)

	// Dev mode omits HSTS.
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:3000/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("dev GET / status = %d, want 200", rec.Code)
	}
	if hsts := rec.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Errorf("dev HSTS = %q, want empty", hsts)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("dev GET / Cache-Control = %q, want no-store (hot reload)", cc)
	}
	if etag := rec.Header().Get("ETag"); etag != "" {
		t.Errorf("dev GET / ETag = %q, want none", etag)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); csp != contentSecurityPolicy {
		t.Errorf("dev Content-Security-Policy = %q, want %q", csp, contentSecurityPolicy)
	}

	// Dev mode CSS bundle served at /output.dev.css with no-cache.
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:3000/output.dev.css", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("dev GET /output.dev.css = %d %q, want 200 text/css", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("dev CSS Cache-Control = %q, want no-cache", cc)
	}

	// Panic recovery middleware catches /panic and returns 500 without leaking panic details.
	rec = httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:3000/panic", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("dev GET /panic status = %d, want 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "boom crash burn") || strings.Contains(rec.Body.String(), "goroutine") {
		t.Error("dev GET /panic leaked panic message or stack trace in response body")
	}

	// Dev mode rewrites CDN image URLs to local /cdn/... paths and serves them from ../../cdn.
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/", `src="/images/dustin-desk-sketch-v4.webp"`},
		{"/hello-world", `content="http://localhost:3000/images/cafe-notebook-sketch.webp"`},
		{"/universities-are-already-dead", `src="/cdn/images/blog-posts/2026-12-31/diploma-plane.jpg"`},
		{"/about", `src="/images/dustin-london-sketch-v2.webp"`},
		{"/we-planned-an-air-to-water-heat-pump-then-chose-air-to-air-instead", `src="/cdn/images/blog-posts/2026-12-22/banner.jpg"`},
	} {
		rec = httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost:3000"+tc.path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("dev GET %s status = %d, want 200", tc.path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("dev GET %s missing %q", tc.path, tc.want)
		}
		if strings.Contains(rec.Body.String(), "https://cdn.dusted.codes/images/") {
			t.Errorf("dev GET %s still references remote CDN image URL", tc.path)
		}
	}

	bannerRec := httptest.NewRecorder()
	app.ServeHTTP(bannerRec, httptest.NewRequest(http.MethodGet, "http://localhost:3000/cdn/images/blog-posts/2026-12-22/banner.jpg", nil))
	if bannerRec.Code != http.StatusOK || bannerRec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("dev GET /cdn/.../banner.jpg = %d %q, want 200 image/jpeg", bannerRec.Code, bannerRec.Header().Get("Content-Type"))
	}
	if cc := bannerRec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("dev GET /cdn/.../banner.jpg Cache-Control = %q, want no-store", cc)
	}
	if bannerRec.Body.Len() == 0 {
		t.Error("dev GET /cdn/.../banner.jpg returned empty body")
	}

	postCDNRec := httptest.NewRecorder()
	app.ServeHTTP(postCDNRec, httptest.NewRequest(http.MethodPost, "http://localhost:3000/cdn/images/blog-posts/2026-12-22/banner.jpg", nil))
	if postCDNRec.Code != http.StatusMethodNotAllowed {
		t.Errorf("dev POST /cdn/.../banner.jpg status = %d, want 405", postCDNRec.Code)
	}

	dirCDNRec := httptest.NewRecorder()
	app.ServeHTTP(dirCDNRec, httptest.NewRequest(http.MethodGet, "http://localhost:3000/cdn/images", nil))
	if dirCDNRec.Code != http.StatusNotFound {
		t.Errorf("dev GET /cdn/images status = %d, want 404 (no directory listing)", dirCDNRec.Code)
	}
}

func TestOpenLocalCDNRoot(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)

	// Existing directory opens as a confined root.
	root, ok, err := openLocalCDNRoot(logger, defaultLocalCDNPath, "https://cdn.dusted.codes")
	if err != nil || !ok || root == nil {
		t.Fatalf("openLocalCDNRoot(existing) = (%v, %v, %v), want non-nil root", root, ok, err)
	}
	closeRoot(logger, defaultLocalCDNPath, root)

	// Missing directory falls back cleanly without error.
	missing, ok, err := openLocalCDNRoot(logger, t.TempDir()+"/does-not-exist", "https://cdn.dusted.codes")
	if err != nil || ok || missing != nil {
		t.Fatalf("openLocalCDNRoot(missing) = (%v, %v, %v), want (nil, false, nil)", missing, ok, err)
	}

	// Non-directory path returns an error instead of silently falling back.
	filePath := t.TempDir() + "/not-a-dir"
	if writeErr := os.WriteFile(filePath, []byte("x"), 0o600); writeErr != nil {
		t.Fatalf("os.WriteFile() error: %v", writeErr)
	}
	if _, _, err := openLocalCDNRoot(logger, filePath, "https://cdn.dusted.codes"); err == nil {
		t.Fatal("openLocalCDNRoot(file) succeeded, want error")
	}
}
