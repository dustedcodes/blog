package web

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/dustedcodes/go-pkg/security/digest"
)

// xmlDocument is a pre-rendered XML response (feed or sitemap). It is immutable after
// construction and shared by every request that serves it.
type xmlDocument struct {
	// year is the calendar year the document was rendered for. Feeds embed it in their
	// copyright notice, so a document for another year is stale.
	year int
	data []byte
	// fingerprint is the digest of data, used as the response's ETag part so the
	// validator changes whenever the bytes do.
	fingerprint string
}

func newXMLDocument(year int, data []byte) *xmlDocument {
	return &xmlDocument{
		year:        year,
		data:        data,
		fingerprint: digest.Fields(string(data)),
	}
}

// yearlyDocumentFunc renders an XML document for the given calendar year.
type yearlyDocumentFunc func(year int) ([]byte, error)

// yearlyDocument is a lock-free cache of an XML document that only changes when the
// calendar year does (all other inputs are fixed for the Handler's lifetime).
type yearlyDocument struct {
	current atomic.Pointer[xmlDocument]
	render  yearlyDocumentFunc
}

// get returns the document for year, rendering and caching it when the cached one was
// rendered for another year. Concurrent callers at a year rollover may render the
// document more than once; that is harmless because rendering is deterministic, and the
// compare-and-swap keeps a slow caller from replacing a newer document with its own.
func (d *yearlyDocument) get(year int) (*xmlDocument, error) {
	cached := d.current.Load()
	if cached != nil && cached.year == year {
		return cached, nil
	}
	data, err := d.render(year)
	if err != nil {
		return nil, err
	}
	doc := newXMLDocument(year, data)
	d.current.CompareAndSwap(cached, doc)
	return doc, nil
}

// serveYearlyDocument serves the current year's version of doc.
func (h *Handler) serveYearlyDocument(
	w http.ResponseWriter,
	r *http.Request,
	doc *yearlyDocument,
	contentType string,
) {
	current, err := doc.get(time.Now().Year())
	if h.handleErr(w, r, err) {
		return
	}
	h.serveXMLDocument(w, r, current, contentType)
}

// serveXMLDocument writes doc with production cache validators, answering a matching
// If-None-Match with 304 Not Modified.
func (h *Handler) serveXMLDocument(
	w http.ResponseWriter,
	r *http.Request,
	doc *xmlDocument,
	contentType string,
) {
	if h.notModified(w, r, maxAgeShort, doc.fingerprint) {
		return
	}
	h.writeXML(w, r, contentType, doc.data)
}
