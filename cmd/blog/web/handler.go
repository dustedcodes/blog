// Package web implements the HTTP handlers, routing, and feed generators for the blog.
package web

import (
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/http/htmlview"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
	"github.com/dustedcodes/go-pkg/security/digest"
)

// localCDNMountPath is the URL prefix where local ./cdn media is served in development.
const localCDNMountPath = "/cdn"

// Handler serves all blog HTML pages, feeds, sitemap, and utility routes.
type Handler struct {
	config       *config.Config
	assets       *model.Assets
	viewRenderer *htmlview.Renderer
	articlesFS   fs.FS
	cdnFS        fs.FS
	cdnOrigin    string
	blogPosts    []*blog.Post
	mux          *http.ServeMux
	urls         *model.URLs

	// postsByID, archive, and the XML documents are derived from blogPosts once at
	// construction, so requests only look them up. They are never modified afterwards
	// (the feeds are only re-rendered when the calendar year changes).
	postsByID  map[string]*blog.Post
	archive    *model.Archive
	rssFeed    yearlyDocument
	atomFeed   yearlyDocument
	sitemapXML *xmlDocument

	// etagSeed fingerprints every build- and config-level input shared by all
	// responses, so any deployment or configuration change invalidates cached ETags.
	etagSeed string
}

// NewHandler constructs a Handler and pre-parses all HTML views from templatesFS.
// When running in development mode with a non-nil cdnFS, CDN media is served locally
// under /cdn/ and CDN URLs in templates, posts, Open Graph tags, and feeds are rewritten
// to point there; in production cdnFS is ignored.
func NewHandler(
	cfg *config.Config,
	siteAssets *model.Assets,
	templatesFS fs.FS,
	articlesFS fs.FS,
	cdnFS fs.FS,
	blogPosts []*blog.Post,
) (*Handler, error) {
	masterFiles := []string{
		"components/branding.html",
		"components/nav.html",
		"components/footer.html",
		"pages/_master.html",
		"svgs/logos/buymeacoffee.svg",
		"svgs/logos/github.svg",
		"svgs/logos/instagram.svg",
		"svgs/logos/linkedin.svg",
		"svgs/logos/paypal.svg",
		"svgs/logos/rssfeed.svg",
		"svgs/logos/x.svg",
		"svgs/logos/youtube.svg",
		"svgs/logos/logo.svg",
	}

	templateFiles := map[string][]string{
		"index": slices.Concat(masterFiles, []string{
			"svgs/illustrations/dustin-tshirt.svg",
			"pages/index.html",
		}),
		"blog": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"svgs/illustrations/blogging.svg",
			"pages/blog.html",
		}),
		"tagged": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"pages/tagged.html",
			"components/tags.html",
		}),
		"404": slices.Concat(masterFiles, []string{
			"svgs/illustrations/404.svg",
			"pages/404.html",
		}),
		"blogPost": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"pages/article.html",
			"components/tags.html",
		}),
		"products": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"svgs/illustrations/link.svg",
			"svgs/logos/msgdrop.svg",
			"svgs/logos/dotnet-ketchup.svg",
			"pages/products.html",
		}),
		"oss": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"svgs/illustrations/link.svg",
			"pages/oss.html",
		}),
		"hire": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"svgs/illustrations/dustin-macbook.svg",
			"svgs/illustrations/collaboration.svg",
			"svgs/illustrations/devops.svg",
			"svgs/illustrations/opensource.svg",
			"svgs/illustrations/security.svg",
			"svgs/illustrations/tea.svg",
			"svgs/illustrations/training.svg",
			"pages/hire.html",
		}),
		"about": slices.Concat(masterFiles, []string{
			"pages/_page.html",
			"pages/about.html",
		}),
	}

	viewRenderer, err := htmlview.New(htmlview.Options{
		FS:            templatesFS,
		HotReload:     cfg.HotReload(),
		LayoutName:    "layout",
		TemplateFiles: templateFiles,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize HTML view renderer: %w", err)
	}

	assets := model.Assets{}
	if siteAssets != nil {
		assets = *siteAssets
	}

	cdnOrigin := strings.TrimRight(cfg.CDN, "/")
	cdnBaseURL := cdnOrigin
	if !cfg.IsProduction() && cdnFS != nil {
		cdnBaseURL = localCDNMountPath
	}

	urls := &model.URLs{
		BaseURL: cfg.BaseURL,
		CDN:     cdnBaseURL,
	}
	posts := slices.DeleteFunc(slices.Clone(blogPosts), func(p *blog.Post) bool { return p == nil })
	postsByID := make(map[string]*blog.Post, len(posts))
	for _, post := range posts {
		// Keep the first post for a duplicate ID, matching the previous linear lookup.
		if _, ok := postsByID[post.ID]; !ok {
			postsByID[post.ID] = post
		}
	}

	h := &Handler{
		config:       cfg,
		assets:       &assets,
		viewRenderer: viewRenderer,
		articlesFS:   articlesFS,
		cdnFS:        cdnFS,
		cdnOrigin:    cdnOrigin,
		blogPosts:    posts,
		mux:          http.NewServeMux(),
		urls:         urls,
		postsByID:    postsByID,
		archive:      model.NewArchive(urls, posts),
		etagSeed: digest.Fields(
			cfg.ApplicationVersion,
			cfg.ApplicationCommit,
			cfg.ApplicationBuiltAt,
			cfg.BaseURL,
			cdnBaseURL,
			assets.CSSPath,
			assets.JSPath,
		),
	}
	h.rssFeed.render = h.renderRSS
	h.atomFeed.render = h.renderAtom

	// Render the XML documents up front so a broken feed fails startup instead of
	// requests, and the first requests don't pay for rendering.
	year := time.Now().Year()
	if _, err = h.rssFeed.get(year); err != nil {
		return nil, err
	}
	if _, err = h.atomFeed.get(year); err != nil {
		return nil, err
	}
	sitemapData, err := h.renderSitemap()
	if err != nil {
		return nil, err
	}
	h.sitemapXML = newXMLDocument(0, sitemapData)

	h.registerRoutes()

	return h, nil
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("GET /{$}", h.index)
	h.mux.HandleFunc("GET /version", h.version)
	if !h.config.IsProduction() {
		h.mux.HandleFunc("GET /panic", h.panic)
		if h.cdnFS != nil {
			h.mux.HandleFunc("GET "+localCDNMountPath+"/{path...}", h.cdn)
		}
	}
	h.mux.HandleFunc("GET /blog", h.blog)
	h.mux.HandleFunc("GET /products", h.products)
	h.mux.HandleFunc("GET /open-source", h.oss)
	h.mux.HandleFunc("GET /hire", h.hire)
	h.mux.HandleFunc("GET /about", h.about)
	h.mux.HandleFunc("GET /feed/rss", h.rss)
	h.mux.HandleFunc("GET /feed/atom", h.atom)
	h.mux.HandleFunc("GET /sitemap.xml", h.sitemap)
	h.mux.HandleFunc("GET /robots.txt", h.robots)
	h.mux.HandleFunc("GET /tagged/{tag}", h.tagged)

	// Support for legacy URLs:
	h.mux.Handle(
		"GET /demystifying-aspnet-mvc-5-error-pages",
		http.RedirectHandler(
			"/demystifying-aspnet-mvc-5-error-pages-and-error-logging",
			http.StatusMovedPermanently),
	)

	h.mux.HandleFunc("GET /{slug}", h.blogPost)
	h.mux.HandleFunc("GET /", h.notFound)
}

// ServeHTTP dispatches incoming HTTP requests via the configured http.ServeMux.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}
