package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/http/htmlview"
	"github.com/dustedcodes/go-pkg/logging/slogctx"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/digest"
)

const (
	maxAgeShort  = time.Hour
	maxAgeMedium = 4 * time.Hour
	maxAgeLong   = 24 * time.Hour
)

var defaultOpenGraphImage = blog.OpenGraphImage{
	URL:      "https://cdn.dusted.codes/images/general/dusted-codes-banner.jpg",
	Width:    1200,
	Height:   630,
	Size:     1200 * 630,
	MimeType: "image/jpeg",
}

func (h *Handler) getURLs(r *http.Request) *model.URLs {
	return &model.URLs{
		RequestURL: r.URL.Redacted(),
		BaseURL:    h.config.BaseURL,
		CDN:        h.config.CDN,
	}
}

func (h *Handler) newBaseModel(r *http.Request) model.Base {
	return model.Base{
		Title:          "Dusted Codes",
		SubTitle:       "Programming, Coffee and Indie Hacking",
		Year:           time.Now().Year(),
		Assets:         h.assets,
		URLs:           h.getURLs(r),
		OpenGraphImage: defaultOpenGraphImage,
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
		"Oops, something went wrong. The server encountered an internal error "+
			"or misconfiguration and was unable to complete your request.")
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
		h.newBaseModel(r).WithTitle("Page not found").Empty())
}

// notModified sets the caching headers for a cacheable GET/HEAD response and reports
// whether it has already answered the request with 304 Not Modified, in which case the
// caller must not write a body.
//
// In production the response is cacheable publicly for maxAge and carries a strong ETag
// derived from the handler's build/config seed plus parts, which must include every
// other input that changes the representation (e.g. the rendered year or a post hash).
// A matching If-None-Match yields 304. In development, templates and articles hot reload,
// so responses are marked no-store and carry no validator.
func (h *Handler) notModified(
	w http.ResponseWriter,
	r *http.Request,
	maxAge time.Duration,
	parts ...string,
) bool {
	if !h.config.IsProduction() {
		w.Header().Set("Cache-Control", "no-store")
		return false
	}

	etag := `"` + digest.Fields(slices.Concat([]string{h.etagSeed}, parts)...) + `"`
	w.Header().Set("Cache-Control", "public, max-age="+strconv.FormatInt(int64(maxAge/time.Second), 10))
	w.Header().Set("ETag", etag)

	if !etagMatches(r.Header.Values("If-None-Match"), etag) {
		return false
	}
	w.WriteHeader(http.StatusNotModified)
	return true
}

// etagMatches implements the If-None-Match weak comparison of RFC 9110 section 13.1.2:
// "*" matches any current representation, and a W/ prefix on a listed tag is ignored.
// etag must be a quoted strong entity tag. Header size is bounded by the server's
// MaxHeaderBytes, so the scan is bounded too.
func etagMatches(ifNoneMatch []string, etag string) bool {
	for _, value := range ifNoneMatch {
		for candidate := range strings.SplitSeq(value, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" || strings.TrimPrefix(candidate, "W/") == etag {
				return true
			}
		}
	}
	return false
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
