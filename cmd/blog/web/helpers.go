package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/http/conditional"
	"github.com/dustedcodes/go-pkg/http/htmlview"
	"github.com/dustedcodes/go-pkg/logging/slogctx"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
)

const (
	maxAgeShort            = time.Hour
	maxAgeMedium           = 4 * time.Hour
	maxAgeLong             = 24 * time.Hour
	defaultOGImagePath     = "/images/general/dusted-codes-london-v3-1280x640.jpg"
	defaultOGImageWidth    = 1280
	defaultOGImageHeight   = 640
	defaultOGImageSize     = 292093
	defaultOGImageMimeType = "image/jpeg"
)

func (h *Handler) useLocalCDN() bool {
	return !h.config.IsProduction() && h.cdnFS != nil
}

func (h *Handler) defaultOpenGraphImage() blog.OpenGraphImage {
	return blog.OpenGraphImage{
		URL:      h.urls.CDN + defaultOGImagePath,
		Width:    defaultOGImageWidth,
		Height:   defaultOGImageHeight,
		Size:     defaultOGImageSize,
		MimeType: defaultOGImageMimeType,
	}
}

func (h *Handler) rewriteCDNURLs(s string) string {
	if !h.useLocalCDN() || h.cdnOrigin == "" {
		return s
	}
	return strings.ReplaceAll(s, h.cdnOrigin+"/", localCDNMountPath+"/")
}

// articleImage keeps the site portrait out of article previews and feed enclosures.
func (h *Handler) articleImage(img blog.OpenGraphImage) blog.OpenGraphImage {
	if !img.Complete() {
		return blog.OpenGraphImage{
			URL:      h.urls.BaseURL + "/images/cafe-notebook-sketch.webp",
			Width:    1000,
			Height:   750,
			Size:     147856,
			MimeType: "image/webp",
		}
	}
	img.URL = h.rewriteCDNURLs(img.URL)
	return img
}

func (h *Handler) rewritePostHTML(content template.HTML) template.HTML {
	if !h.useLocalCDN() || h.cdnOrigin == "" {
		return content
	}
	//nolint:gosec // Content is already trusted rendered post HTML; only the CDN origin prefix is swapped for local dev.
	return template.HTML(h.rewriteCDNURLs(string(content)))
}

// newBaseModel returns the default view model for r. Its canonical URL is built from the
// configured BaseURL and the request's escaped path only, so neither a spoofed Host header
// nor tracking query strings (?ref=…) can change which URL search engines index.
func (h *Handler) newBaseModel(r *http.Request) model.Base {
	return model.Base{
		Title:          model.SiteName,
		Description:    descriptionHome,
		CanonicalURL:   h.config.BaseURL + r.URL.EscapedPath(),
		OpenGraphType:  model.OpenGraphTypeWebsite,
		Year:           time.Now().Year(),
		Assets:         h.assets,
		URLs:           h.urls,
		OpenGraphImage: h.defaultOpenGraphImage(),
	}
}

func (h *Handler) writeText(w http.ResponseWriter, r *http.Request, statusCode int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(statusCode)
	if _, err := fmt.Fprint(w, text); err != nil && !errors.Is(err, http.ErrBodyNotAllowed) {
		slogctx.Error(r.Context(),
			"Failed to write text/plain response.",
			slog.Any("error", err))
	}
}

func (h *Handler) writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	data, err := json.Marshal(v)
	if h.handleErr(w, r, err) {
		return
	}
	data = append(data, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(data); err != nil && !errors.Is(err, http.ErrBodyNotAllowed) {
		slogctx.Error(r.Context(),
			"Failed to write JSON response.",
			slog.Any("error", err))
	}
}

func (h *Handler) writeXML(w http.ResponseWriter, r *http.Request, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(data); err != nil && !errors.Is(err, http.ErrBodyNotAllowed) {
		slogctx.Error(r.Context(),
			"Failed to write XML response.",
			slog.String("content_type", contentType),
			slog.Any("error", err))
	}
}

func (h *Handler) internalError(
	w http.ResponseWriter,
	r *http.Request,
) {
	// A handler may already have set cache validators for the success response;
	// an error must never be cached or revalidated against them.
	w.Header().Del("ETag")
	w.Header().Set("Cache-Control", "no-store")
	h.writeText(w, r,
		http.StatusInternalServerError,
		"Sorry, something went wrong on our end and we couldn't complete your request. "+
			"Please try again in a moment.")
}

func (h *Handler) renderView(
	w http.ResponseWriter,
	r *http.Request,
	statusCode int,
	viewKey string,
	viewModel any,
) {
	err := h.viewRenderer.WriteView(
		w,
		statusCode,
		viewKey,
		viewModel)
	if err != nil {
		slogctx.Error(r.Context(),
			"Failed to write html view response.",
			slog.Any("error", err),
			slog.String("view", viewKey))
		if !errors.Is(err, htmlview.ErrWriteResponse) {
			h.internalError(w, r)
		}
	}
}

func (h *Handler) handleErr(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) bool {
	if err == nil {
		return false
	}
	slogctx.Error(r.Context(),
		"An unexpected error occurred.",
		slog.Any("error", err))
	h.internalError(w, r)
	return true
}

func (h *Handler) notFound(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.renderView(
		w, r,
		http.StatusNotFound,
		"404",
		h.newBaseModel(r).WithTitle("Page not found").WithoutCanonicalURL().Empty())
}

// notModified sets the caching headers for a cacheable GET/HEAD response and reports
// whether it has already answered the request with 304 Not Modified, in which case the
// caller must not write a body.
//
// In production the response is cacheable publicly for maxAge and carries a strong ETag
// derived from the handler's build/config seed plus parts, which must include every
// other input that changes the representation (e.g. the rendered year or a post hash).
// A matching If-None-Match yields 304 (see conditional.NotModified). In development,
// templates and articles hot reload, so responses are marked no-store and carry no
// validator.
func (h *Handler) notModified(
	w http.ResponseWriter,
	r *http.Request,
	maxAge time.Duration,
	parts ...string,
) bool {
	if !h.config.IsProduction() {
		return conditional.NotModified(w, r, conditional.Policy{}, conditional.ETag{})
	}
	policy := conditional.Policy{Scope: conditional.Public, MaxAge: maxAge}
	etag := conditional.ETagFromFields(slices.Concat([]string{h.etagSeed}, parts)...)
	return conditional.NotModified(w, r, policy, etag)
}

// yearPart returns the year rendered into every HTML page footer as an ETag part, so
// cached pages are revalidated when the year rolls over.
func yearPart(base model.Base) string {
	return strconv.Itoa(base.Year)
}

// Recover logs a recovered panic and writes a generic 500 Internal Server Error response.
func (h *Handler) Recover(w http.ResponseWriter, r *http.Request, recovered any, stack []byte) {
	slogctx.Error(r.Context(),
		"Application panicked.",
		slog.Any("panic", recovered),
		slog.String("stack", string(stack)))
	h.internalError(w, r)
}
