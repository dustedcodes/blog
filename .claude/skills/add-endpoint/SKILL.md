---
name: add-endpoint
description: Workflow for adding or changing an HTTP route, page, or feed in cmd/blog/web — where the code goes, which rules apply, and the mandatory two-tier tests. Use whenever a change touches cmd/blog/web handlers, registerRoutes, templates for a new page, robots.txt, feeds, or the sitemap.
---

# Add or change an endpoint

The rules live in AGENTS.md, not here: the `cmd/blog/web` and `cmd/blog/model` subsections
of §3 (caching/ETag, SEO tags, read-only routes, ...) and the two-tier testing requirement
in §5. Re-read both before starting. This skill only gives the order of work.

1. **Route**: register it in `registerRoutes` (`cmd/blog/web/handler.go`) as a `GET` pattern,
   before the catch-all `GET /{slug}`. Development-only routes go inside
   `if !h.config.IsProduction()`, like `/panic`.
2. **Handler**: write responses only through the helpers in `cmd/blog/web/helpers.go`
   (`renderView`, `writeText`, `writeJSON`, `writeXML`, `notModified`, `notFound`,
   `internalError`), which already enforce the header and caching rules. Precomputed XML
   documents follow the pattern in `documents.go`.
3. **Page**: add `cmd/blog/dist/templates/pages/<name>.html`, a view model in
   `cmd/blog/model`, and decide whether the page belongs in the sitemap.
4. **Tests**: extend the existing table tests in `cmd/blog/web/handler_test.go` (tier 1)
   and `cmd/blog/main_test.go` (tier 2) rather than writing parallel ones.
5. **Look at it**: use the `preview` skill for any visible page.
6. **Docs**: update the AGENTS.md §3 invariants in the same commit if an invariant changed,
   and README.md for user-visible behaviour or environment variables.
7. **Verify**: run `./build.sh`, then review the diff against the AGENTS.md invariants
   (and perform a security review for anything touching headers, redirects, or middleware).
