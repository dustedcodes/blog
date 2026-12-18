---
name: add-endpoint
description: Checklist for adding or changing an HTTP route, page, or feed in cmd/blog/web — routing, caching/ETag rules, SEO tags, and the mandatory two-tier tests. Use whenever a change touches cmd/blog/web handlers, registerRoutes, templates for a new page, robots.txt, feeds, or the sitemap.
---

# Add or change an endpoint

The invariants are in AGENTS.md §3 (`cmd/blog/web` row). This is the order to work in.

## 1. Route

- Register in `registerRoutes` (`cmd/blog/web/handler.go`) with a method pattern:
  `h.mux.HandleFunc("GET /path", h.handler)`. `GET` patterns also match `HEAD`; never
  register other methods (all routes are read-only). Fixed routes must come before
  `GET /{slug}`.
- Development-only routes go inside `if !h.config.IsProduction()` (like `/panic`).
- New page: add `cmd/blog/dist/templates/pages/<name>.html` and a view model in
  `cmd/blog/model` (godoc on exported types). Should the page be in `sitemap.xml`?

## 2. Response rules

- Set `Content-Type` before `WriteHeader`; use the helpers in `helpers.go`
  (`renderView`, `writeText`, `writeJSON`, `writeXML`, `notFound`, `internalError`).
- Caching: production HTML gets a strong ETag from `conditional.ETagFromFields` over the
  seed + rendered year (+ post `HashCode`), and every cache decision goes through
  `h.notModified`. Never parse `If-None-Match` yourself. Development is `no-store` with no
  ETag; 500s are always `no-store` with no ETag.
- Precomputed documents (feeds, sitemap) are built once in `NewHandler` and served via
  `serveXMLDocument`; anything containing the year must follow the rollover pattern.
- SEO: every page has a non-empty description; `200` HTML pages get `<link rel="canonical">`
  and an absolute `og:url` from `BASE_URL` + the escaped path (never `Host` or the query
  string); 404 pages have neither.
- Never build URLs or redirects from raw `r.Host` / `r.RequestURI`.

## 3. Tests (both tiers are required)

1. **Tier 1, `cmd/blog/web/handler_test.go`**: `fstest.MapFS` fixtures + real templates.
   Cover status, `Content-Type`, `Cache-Control`, `ETag` + `304` on a matching
   `If-None-Match`, `HEAD` (no body), `405` for `POST`, HTML escaping of user-controlled
   path segments, and parsed XML for feeds. Add to the existing table tests
   (`TestStaticAndUtilityEndpoints`, `TestLegacyRedirectsAndMethodEnforcement`, ...)
   rather than creating parallel ones.
2. **Tier 2, `cmd/blog/main_test.go`**: through `buildHandler` against real
   `cmd/blog/dist/` (`TestLiveContentCorpusRegression`,
   `TestProductionMiddlewareSecurityBoundaries`).

Helpers call `t.Helper()`; time-dependent behaviour uses `testing/synctest`.

## 4. Finish

- Update the AGENTS.md §3 row if an invariant changed, and README.md if user-visible
  behaviour or env vars changed.
- `./build.sh` must pass.
- Then run `/code-review` (it also checks the AGENTS.md rules) and, for anything that
  touches headers, redirects, or the middleware stack, `/security-review`.
