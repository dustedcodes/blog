package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/dustedcodes/go-pkg/http/htmlview"
	"github.com/dustedcodes/go-pkg/logging/slogctx"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/internal/blog"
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
		RequestURL:      r.URL.Redacted(),
		BaseURL:         h.config.BaseURL,
		CDN:             h.config.CDN,
		DisqusShortname: h.config.DisqusShortname,
	}
}

func (h *Handler) newBaseModel(r *http.Request) model.Base {
	return model.Base{
		Title:           "Dusted Codes",
		SubTitle:        "Programming, Coffee and Indie Hacking",
		Year:            time.Now().Year(),
		Assets:          h.assets,
		URLs:            h.getURLs(r),
		DisqusShortname: h.config.DisqusShortname,
		OpenGraphImage:  defaultOpenGraphImage,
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

func (h *Handler) setCacheDirective(
	w http.ResponseWriter,
	cacheDuration int,
	eTag string,
) {
	cacheDirective := fmt.Sprintf("public, max-age=%d", cacheDuration)
	w.Header().Set("Cache-Control", cacheDirective)
	w.Header().Set("ETag", fmt.Sprintf("%q", eTag))
}

// Recover logs a recovered panic and writes a generic 500 Internal Server Error response.
func (h *Handler) Recover(w http.ResponseWriter, r *http.Request, recovered any, stack []byte) {
	slogctx.Error(r.Context(),
		"Application panicked.",
		slog.Any("panic", recovered),
		slog.String("stack", string(stack)))
	h.internalError(w, r)
}
