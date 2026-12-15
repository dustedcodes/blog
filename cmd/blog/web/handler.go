// Package web implements the HTTP handlers, routing, and feed generators for the blog.
package web

import (
	"fmt"
	"io/fs"
	"net/http"
	"slices"

	"github.com/dustedcodes/go-pkg/http/htmlview"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
	"github.com/dustedcodes/blog/internal/digest"
)

// Handler serves all blog HTML pages, feeds, sitemap, and utility routes.
type Handler struct {
	config       *config.Config
	assets       *model.Assets
	viewRenderer *htmlview.Renderer
	articlesFS   fs.FS
	blogPosts    []*blog.Post
	mux          *http.ServeMux
	// etagSeed fingerprints every build- and config-level input shared by all
	// responses, so any deployment or configuration change invalidates cached ETags.
	etagSeed string
}

// NewHandler constructs a Handler and pre-parses all HTML views from templatesFS.
func NewHandler(
	cfg *config.Config,
	siteAssets *model.Assets,
	templatesFS fs.FS,
	articlesFS fs.FS,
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

	h := &Handler{
		config:       cfg,
		assets:       &assets,
		viewRenderer: viewRenderer,
		articlesFS:   articlesFS,
		blogPosts:    slices.Clone(blogPosts),
		mux:          http.NewServeMux(),
		etagSeed: digest.Fields(
			cfg.ApplicationVersion,
			cfg.ApplicationCommit,
			cfg.ApplicationBuiltAt,
			cfg.BaseURL,
			cfg.CDN,
			assets.CSSPath,
			assets.JSPath,
		),
	}
	h.registerRoutes()

	return h, nil
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("GET /{$}", h.index)
	h.mux.HandleFunc("GET /version", h.version)
	if !h.config.IsProduction() {
		h.mux.HandleFunc("GET /panic", h.panic)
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
