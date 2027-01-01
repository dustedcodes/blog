package web

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/http/atom"
	"github.com/dustedcodes/go-pkg/http/rss"
	"github.com/dustedcodes/go-pkg/http/sitemap"
	"github.com/dustedcodes/go-pkg/logging/slogctx"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
)

func (h *Handler) cdn(
	w http.ResponseWriter,
	r *http.Request,
) {
	name := strings.TrimPrefix(r.PathValue("path"), "/")
	if name == "" || !fs.ValidPath(name) {
		h.notFound(w, r)
		return
	}

	f, err := h.cdnFS.Open(name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			h.notFound(w, r)
			return
		}
		h.handleErr(w, r, err)
		return
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			slogctx.Warn(r.Context(), "Failed to close local CDN file.",
				slog.String("path", name),
				slog.Any("error", closeErr))
		}
	}()

	info, err := f.Stat()
	if err != nil {
		h.handleErr(w, r, err)
		return
	}
	if info.IsDir() {
		h.notFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	if rs, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, info.Name(), time.Time{}, rs)
		return
	}
	data, err := io.ReadAll(f)
	if h.handleErr(w, r, err) {
		return
	}
	http.ServeContent(w, r, info.Name(), time.Time{}, bytes.NewReader(data))
}

func (h *Handler) panic(
	_ http.ResponseWriter,
	_ *http.Request,
) {
	panic("boom crash burn")
}

type versionResponse struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"built_at"`
}

// version reports build metadata. Defaulting of missing values is owned by
// config.Load, so the handler serializes the configured values verbatim.
func (h *Handler) version(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Cache-Control", "no-store")
	h.writeJSON(w, r, versionResponse{
		Version: h.config.ApplicationVersion,
		Commit:  h.config.ApplicationCommit,
		BuiltAt: h.config.ApplicationBuiltAt,
	})
}

func (h *Handler) index(
	w http.ResponseWriter,
	r *http.Request,
) {
	base := h.newBaseModel(r)
	// The homepage lists recent articles, so it must not outlive the archive in caches.
	if h.notModified(w, r, maxAgeShort, yearPart(base)) {
		return
	}
	h.renderView(w, r, http.StatusOK, "index", base.Blog(h.archive))
}

func (h *Handler) blog(
	w http.ResponseWriter,
	r *http.Request,
) {
	base := h.newBaseModel(r)
	if h.notModified(w, r, maxAgeShort, yearPart(base)) {
		return
	}
	h.renderView(w, r, http.StatusOK, "blog", base.WithTitle("Articles").WithDescription(descriptionBlog).Blog(h.archive))
}

func (h *Handler) tagged(
	w http.ResponseWriter,
	r *http.Request,
) {
	tagName := r.PathValue("tag")
	tagged, ok := h.archive.TaggedWith(tagName)
	// Only tags used by at least one post exist; anything else is a real 404 so
	// crawlers and caches don't accumulate unbounded empty "soft 404" pages.
	if !ok {
		h.notFound(w, r)
		return
	}
	base := h.newBaseModel(r)
	if h.notModified(w, r, maxAgeMedium, yearPart(base)) {
		return
	}
	viewModel := base.
		WithTitle(fmt.Sprintf("Articles tagged with '%s'", tagName)).
		WithDescription(fmt.Sprintf("Articles tagged with '%s' on %s by Dustin Moris Gorski.", tagName, model.SiteName)).
		Tagged(tagged)
	h.renderView(w, r, http.StatusOK, "tagged", viewModel)
}

func (h *Handler) renderBlogPost(
	w http.ResponseWriter,
	r *http.Request,
	blogPost *blog.Post,
) {
	base := h.newBaseModel(r)
	if h.notModified(w, r, maxAgeMedium, yearPart(base), blogPost.HashCode) {
		return
	}
	viewModel := base.
		WithTitle(blogPost.Title).
		WithDescription(blogPost.Description).
		WithOpenGraphImage(h.rewriteOpenGraphImage(blogPost.OpenGraphImage)).
		BlogPost(blogPost.ID, h.rewritePostHTML(blogPost.HTML), blogPost.PublishDate, blogPost.Tags)
	h.renderView(w, r, http.StatusOK, "blogPost", viewModel)
}

func (h *Handler) blogPost(
	w http.ResponseWriter,
	r *http.Request,
) {
	blogPostID := r.PathValue("slug")

	if !h.config.IsProduction() && h.articlesFS != nil {
		blogPost, err := blog.ReadPost(r.Context(), h.articlesFS, blogPostID)
		if errors.Is(err, blog.ErrBlogPostNotFound) {
			h.notFound(w, r)
			return
		}

		if h.handleErr(w, r, err) {
			return
		}
		if blogPost != nil {
			h.renderBlogPost(w, r, blogPost)
			return
		}
	}

	if blogPost, ok := h.postsByID[blogPostID]; ok {
		h.renderBlogPost(w, r, blogPost)
		return
	}

	h.notFound(w, r)
}

func (h *Handler) products(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.renderStaticPage(w, r, "products", "Products", descriptionProducts)
}

func (h *Handler) oss(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.renderStaticPage(w, r, "oss", "Open Source", descriptionOpenSource)
}

func (h *Handler) hire(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.renderStaticPage(w, r, "hire", "Hire", descriptionHire)
}

func (h *Handler) about(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.renderStaticPage(w, r, "about", "About", descriptionAbout)
}

// renderStaticPage renders a page whose content only changes with a deployment.
func (h *Handler) renderStaticPage(
	w http.ResponseWriter,
	r *http.Request,
	viewKey string,
	title string,
	description string,
) {
	base := h.newBaseModel(r)
	if h.notModified(w, r, maxAgeLong, yearPart(base)) {
		return
	}
	h.renderView(w, r, http.StatusOK, viewKey, base.WithTitle(title).WithDescription(description).Empty())
}

func (h *Handler) rss(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.serveYearlyDocument(w, r, &h.rssFeed, rss.ContentType)
}

// renderRSS renders the RSS feed of all blog posts, with year in its copyright notice.
func (h *Handler) renderRSS(year int) ([]byte, error) {
	urls := h.urls
	channel := rss.NewChannel(
		"Dusted Codes",
		urls.BaseURL,
		"Programming, Coffee and Indie Hacking").
		SetLanguage("en-gb").
		SetWebMaster("dustin@dusted.codes", "Dustin Moris Gorski").
		SetManagingEditor("dustin@dusted.codes", "Dustin Moris Gorski").
		SetCopyright(fmt.Sprintf("Copyright %d, Dustin Moris Gorski", year)).
		SetImage(rss.NewImage(urls.Logo(), "Dusted Codes", urls.BaseURL))

	if len(h.blogPosts) > 0 {
		latestDate := h.blogPosts[0].PublishDate.UTC()
		channel.
			SetLastBuildDate(latestDate).
			SetPubDate(latestDate)
	}

	rssFeed := rss.NewFeed(channel)

	for _, blogPost := range h.blogPosts {
		permalink := urls.BlogPostURL(blogPost.ID)
		ogImage := h.defaultOpenGraphImage()
		if blogPost.OpenGraphImage.Complete() {
			ogImage = h.rewriteOpenGraphImage(blogPost.OpenGraphImage)
		}

		rssItem := rss.NewItem(blogPost.Title, string(h.rewritePostHTML(blogPost.HTML))).
			SetLink(permalink).
			SetGUID(permalink, true).
			SetPubDate(blogPost.PublishDate.UTC()).
			SetAuthor("dustin@dusted.codes", "Dustin Moris Gorski").
			SetEnclosure(ogImage.URL, int64(ogImage.Size), ogImage.MimeType)
		for _, tag := range blogPost.Tags {
			rssItem.AddCategory(tag, urls.TagURL(tag))
		}
		rssFeed.Channel.AddItem(rssItem)
	}

	data, err := rssFeed.ToXML(rss.XMLOptions{Indent: true})
	if err != nil {
		return nil, fmt.Errorf("failed to render RSS feed: %w", err)
	}
	return data, nil
}

func (h *Handler) atom(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.serveYearlyDocument(w, r, &h.atomFeed, atom.ContentType)
}

// renderAtom renders the Atom feed of all blog posts, with year in its rights notice.
// Without posts, the feed's updated time is the time it was rendered.
func (h *Handler) renderAtom(year int) ([]byte, error) {
	urls := h.urls
	updated := time.Now().UTC()
	if len(h.blogPosts) > 0 {
		updated = h.blogPosts[0].PublishDate.UTC()
	}

	author := atom.NewPerson(
		"Dustin Moris Gorski").
		SetEmail("dustin@dusted.codes").
		SetURI(urls.BaseURL)
	atomFeed := atom.NewFeed(
		urls.BaseURL,
		atom.NewText("Dusted Codes"),
		updated).
		SetSubtitle(atom.NewText("Programming, Coffee and Indie Hacking")).
		SetIcon(urls.Logo()).
		SetAuthor(author).
		AddLink(atom.NewLink(urls.AtomFeed()).SetRel(atom.RelSelf)).
		AddLink(atom.NewLink(urls.BaseURL).SetRel(atom.RelAlternate)).
		SetRights(
			atom.NewText(
				fmt.Sprintf("Copyright © %d, Dusted Codes Limited", year)))

	for _, blogPost := range h.blogPosts {
		permalink := urls.BlogPostURL(blogPost.ID)
		ogImage := h.defaultOpenGraphImage()
		if blogPost.OpenGraphImage.Complete() {
			ogImage = h.rewriteOpenGraphImage(blogPost.OpenGraphImage)
		}
		entry := atom.NewEntry(
			permalink,
			atom.NewText(blogPost.Title),
			blogPost.PublishDate.UTC()).
			SetAuthor(author).
			AddLink(atom.NewLink(permalink).SetRel(atom.RelAlternate)).
			AddLink(atom.NewLink(ogImage.URL).SetRel(atom.RelEnclosure).SetLength(int64(ogImage.Size))).
			SetPublished(blogPost.PublishDate.UTC()).
			SetContent(atom.NewHTML(string(h.rewritePostHTML(blogPost.HTML))))

		for _, tag := range blogPost.Tags {
			entry.AddCategory(atom.NewCategory(tag).
				SetLabel(tag).
				SetScheme(urls.TagURL(tag)))
		}
		atomFeed.AddEntry(entry)
	}

	data, err := atomFeed.ToXML(atom.XMLOptions{Indent: true})
	if err != nil {
		return nil, fmt.Errorf("failed to render Atom feed: %w", err)
	}
	return data, nil
}

func (h *Handler) sitemap(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.serveXMLDocument(w, r, h.sitemapXML, sitemap.ContentType)
}

// renderSitemap renders the XML sitemap of all pages and blog posts.
func (h *Handler) renderSitemap() ([]byte, error) {
	urls := h.urls
	urlset := sitemap.NewURLSet().
		AddURL(
			sitemap.
				NewURL(urls.BaseURL).
				SetPriority(1.0).
				SetChangeFreq(sitemap.ChangeFreqMonthly)).
		AddURL(
			sitemap.
				NewURL(urls.Products()).
				SetPriority(0.9).
				SetChangeFreq(sitemap.ChangeFreqMonthly)).
		AddURL(
			sitemap.
				NewURL(urls.OpenSource()).
				SetPriority(0.9).
				SetChangeFreq(sitemap.ChangeFreqMonthly)).
		AddURL(
			sitemap.
				NewURL(urls.Hire()).
				SetPriority(0.9).
				SetChangeFreq(sitemap.ChangeFreqMonthly)).
		AddURL(
			sitemap.
				NewURL(urls.About()).
				SetPriority(0.9).
				SetChangeFreq(sitemap.ChangeFreqMonthly))

	for _, blogPost := range h.blogPosts {
		urlset.AddURL(
			sitemap.
				NewURL(urls.BlogPostURL(blogPost.ID)).
				SetPriority(0.9).
				SetChangeFreq(sitemap.ChangeFreqMonthly).
				SetLastMod(blogPost.PublishDate.UTC()))
	}

	data, err := urlset.ToXML(sitemap.XMLOptions{Indent: true})
	if err != nil {
		return nil, fmt.Errorf("failed to render sitemap: %w", err)
	}
	return data, nil
}

func (h *Handler) robots(
	w http.ResponseWriter,
	r *http.Request,
) {
	if h.notModified(w, r, maxAgeLong) {
		return
	}
	contents := fmt.Sprintf("Sitemap: %s/sitemap.xml\n", h.config.BaseURL)
	h.writeText(
		w, r,
		http.StatusOK,
		contents)
}
