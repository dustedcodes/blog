# AGENTS.md

Default context, guiding principles, and engineering standards for agentic work on `github.com/dustedcodes/blog`.

---

## 1. Repository Overview

Static blog engine and personal website for [dusted.codes](https://dusted.codes), written in Go. Renders static HTML pages, RSS/Atom syndication feeds, and XML sitemaps from Markdown or HTML blog posts, styled with Tailwind CSS, and deployed as a Docker container.

- **Module**: `github.com/dustedcodes/blog`
- **Go version**: defined in `go.mod`; keep it on the latest stable patch release (bump it promptly when `govulncheck` reports a standard-library vulnerability).
- **Default branch**: `master`
- **Kind**: application

### Common Commands

```bash
# Full verification suite (tidy, verify, build, vet, race + coverage tests, FIPS 140-only tests,
# fmt diff, lint, govulncheck, hook/config checks, stale Tailwind CSS check); mirrors CI
./build.sh

# Build Tailwind CSS (production)
npm run build-css

# Watch Tailwind CSS for changes (development)
npm run debug-css

# Build Docker image (multi-stage Node.js + Go, distroless non-root runtime)
docker build \
  --build-arg version=0.0.0 \
  --build-arg commit=$(git rev-parse HEAD) \
  --build-arg built_at=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t blog .
```

### Runtime, Content & Agent Harness Notes

- **Configuration**: Loaded via `github.com/dustedcodes/go-pkg/config/dotenv` (`dotenv.LoadOptional(".env")`) and `github.com/dustedcodes/go-pkg/config/env` (see `internal/config/config.go`). `ENV_NAME` defaults to `Production`; local development must opt in with `ENV_NAME=Development` (any other value, including typos, gets production hardening). Keep the `README.md` environment variable table in sync with `internal/config/config.go`.
- **Blog posts**: Stored in `cmd/blog/dist/articles/` as `YYYY_MM_DD-slug.md` with an HTML comment header (`Tags`, `Type`, `Description`, `Image.URL`, `Image.Width`, `Image.Height`, `Image.Size`, `Image.MimeType`) followed by `# Title` and Markdown (or HTML when `Type: html`).
- **Templates**: Stored in `cmd/blog/dist/templates/` and rendered via `github.com/dustedcodes/go-pkg/http/htmlview` with hot-reload in non-production environments.
- **Static assets**: Served and bundled via `github.com/dustedcodes/go-pkg/http/middleware/assets` from `cmd/blog/dist/assets/`. Tailwind CSS **v4** input is `cmd/blog/css/input.tw.css`, compiled to `cmd/blog/dist/assets/output.css` (committed; CI fails if it is stale, so run `npm run build-css` after changing templates or CSS). Fonts (Latin-subset variable WOFF2 in `assets/fonts/`; only ship weights and glyphs in use) and page images (`assets/images/`) are self-hosted, never loaded from the CDN or third parties; they are cached for months, so rename a file when its content changes. Theme, colours, font families, and the custom `xs` breakpoint live in the CSS `@theme` block (no `tailwind.config.js`); sources are limited to `cmd/blog/**/*.{html,js,md}` via `@source`. Use v4 syntax in templates: trailing important (`mt-0!`), opacity modifiers (`bg-ink-0/50`), and left-to-right variant stacking (`hover:[&_svg]:…`). Node.js is pinned via `.nvmrc` (current LTS).
- **Docker**: `Dockerfile` base images are pinned by tag and digest; the runtime is `gcr.io/distroless/static` running as `nonroot` with a static (`CGO_ENABLED=0`, `-trimpath`) binary; `.dockerignore` is an allowlist. Keep build metadata `ARG`/`ENV` at the end of the final stage so earlier layers stay cacheable, and install npm packages with `npm ci --ignore-scripts`.
- **CDN**: Static media in `./cdn` mirrors Cloudflare R2 (`https://cdn.dusted.codes`) and is synced automatically via `.github/workflows/cdn-sync.yml` (`aws s3 sync --delete`) on pushes to `master` touching `cdn/**` (or manually via `workflow_dispatch`). Account ID, bucket name, and credentials live exclusively in GitHub Actions secrets (`R2_ACCOUNT_ID`, `R2_BUCKET_NAME`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`) and are never written into the repo; never run `rclone` or upload directly from local agents.
- **Agent harness & tools**: Shared workflow skills (`add-endpoint`, `new-post`, `illustrate`, `preview`, `deps-bump`, `review`) live in `.claude/skills/` and are registered for Antigravity via `.agents/skills.json` and linked for Codex via `.agents/skills`. Shared lifecycle hooks live in `scripts/hooks/` (wired from `.claude/settings.json`, `.agents/hooks.json` and `.codex/hooks.json`) to auto-format Go edits, rebuild `output.css`, guard generated/sensitive files, and run fast checks before finishing. When the `gopls` MCP server is available (configured in `.mcp.json` for Claude Code, `.codex/config.toml` for Codex and global MCP config for Antigravity), prefer it over text grep for Go symbol navigation (`go_search`, `go_symbol_references`), inspecting `dustedcodes/go-pkg` or internal APIs (`go_package_api`), safe cross-package renames (`go_rename_symbol`), incremental diagnostics (`go_diagnostics`), and quick vulnerability scans (`go_vulncheck`); keep text search for templates, Markdown, CSS, JSON, comments, and string literals. Keep `AGENTS.md` under 24,000 bytes (enforced by `build.sh` and CI) so Antigravity never truncates it.

### Working across agents

- Before editing, check the working tree and read any nested `AGENTS.md` between the repository root and each target directory. Keep shared rules here and limit nested files to local differences.
- When working concurrently, agree on file ownership or use separate Git worktrees. Preserve unrelated changes and review the combined diff before handing off. Run the full build on the integrated tree.
- Use the shared skills when relevant. Keep client-specific registration separate from shared logic. Never read or edit secret environment files or dump the environment. Use `apply_patch` for Codex file edits so the hooks can inspect paths. See README.md for activation and limitations.

---

## 2. Core Guiding Principles

Every change must follow four primary principles:

### A. Security First

Assume all external input (HTTP requests, headers, paths, query strings, config, and `.env` files) is untrusted and potentially adversarial.

- **Fail closed by default**: Empty allowlists deny everything; unknown `ENV_NAME` values fall back to production hardening; untrusted peers cannot spoof proxy headers. An ignored error must never leave a security control disabled.
- **No secrets in logs or errors**: Redact sensitive headers (`Authorization`, `Cookie`, `Set-Cookie`, `Proxy-Authorization`, `X-API-Key`, `X-Auth-Token`) and omit URL query strings by default; never echo `.env` contents or raw credentials into logs or errors.
- **No panics or unbounded allocations on untrusted input**: Validate lengths and bounds before slicing, allocating, or parsing; cap request sizes; stream large I/O instead of buffering unbounded payloads.
- **Prevent path traversal and open redirects**: Confine filesystem access with `os.OpenRoot` / `fs.FS`; build redirects and canonical URLs from validated config (`BASE_URL`, `PUBLIC_HOST`) and normalized paths rather than raw `r.Host` or `r.RequestURI`.
- **FIPS-compatible primitives**: Whenever hashing or randomness is needed, use FIPS-approved standard-library primitives (`crypto/sha256`, `crypto/rand`, `crypto/subtle`).

### B. Misuse-Resistant Interfaces (Make Mistakes Impossible)

Design internal APIs so the **safest path is the default path**, and dangerous mistakes require explicit opt-in.

- **Safe defaults, explicit opt-in for risk**: Trust decisions (e.g. `TRUSTED_PROXIES`) must be configured explicitly, never assumed; omit a component to disable it rather than adding `enable bool` flags.
- **Strong types over raw strings**: Use `netip.Prefix`, `time.Duration`, `slog.Leveler`, and typed structs instead of raw strings or `int` seconds.
- **Return errors instead of panicking**: Constructors and parsers return errors; map/lookup helpers return `(value, ok bool)`.
- **Defensive ownership**: Clone caller-provided slices/maps on construction when retained, and never mutate caller backing arrays.

### C. Minimal External Dependencies (Prefer the Go Standard Library)

- **Prefer the Go standard library**: Use `crypto/*`, `net/netip`, `os.Root`, `slices`, `maps`, `cmp`, `iter`, `log/slog`, `testing/synctest`, etc. instead of third-party packages.
- **Avoid adding new external dependencies**: Treat adding a module to `go.mod` as a last resort — prefer `golang.org/x/*` when the stdlib is insufficient, and drop dependencies when newer Go releases catch up.

### D. Avoid Code Duplication (Single Source of Truth)

- **One owner per responsibility**: Compose existing packages (sibling packages here and `github.com/dustedcodes/go-pkg`) instead of re-implementing behaviour locally (e.g. proxy trust, conditional HTTP caching, digests).
- **Share non-public helpers via `internal/`**: Extract shared parsing, validation, or normalization logic into focused packages under `internal/` rather than copying helpers.

---

## 3. Repository Layout & Package Invariants

Update this section in the same commit that adds a package or changes an invariant.

### `cmd/blog` — Entrypoint, middleware stack & graceful shutdown
- Confine all disk reads via `os.OpenRoot`. In development only, optionally open `../../cdn` via `os.OpenRoot` when present (falling back to the configured `CDN` URL when absent, e.g. in Docker); never open local CDN files in production.
- Mount `/livez` (always `200`) and `/readyz` (`503` once `serve` calls `readiness.StartDraining` at shutdown drain start, covered by `TestServeFlipsReadinessDuringDrain`) ahead of host/HTTPS/logging middleware.
- Production enables HSTS, `firewall.AllowHosts`, and `redirect.ForceHTTPSFromTrusted`; proxy trust is explicit via `TRUSTED_PROXIES` (empty fails closed).
- Every response carries the minimal CSP `base-uri 'self'; object-src 'none'; frame-ancestors 'none'` (keep it free of fetch directives so content changes cannot break the site).
- HTTP server enforces read/header/write/idle timeouts and `MaxHeaderBytes`.

### `cmd/blog/web` — Routing, HTML views, feeds, sitemap, `robots.txt` & `/version`
- Article banners must never depict Dustin. `articleImage` uses the café notebook sketch for posts without complete image metadata in social previews, RSS and Atom. The London portrait is reserved for site pages.
- All routes are read-only (`GET`/`HEAD` only); `/panic` and `/cdn/{path...}` are disabled in production; `Handler` is goroutine-safe. When running in development with a local `cdnFS`, `GET /cdn/{path...}` serves local `./cdn` files (`no-store`, `fs.ValidPath` confined, no directory listings) and `CDN` URLs in templates, posts, Open Graph tags, and feeds are rewritten to `/cdn/...`; production always serves remote `CDN` URLs unchanged.
- `/version` returns `application/json` with `Cache-Control: no-store`; `Content-Type` is always set before `WriteHeader`.
- Production caching: HTML pages and `robots.txt` carry a strong ETag (`conditional.ETagFromFields`) over the build/config seed, rendered year, and (for posts) `HashCode`. Every cache decision goes through `notModified` → `go-pkg/http/conditional.NotModified` (no local `If-None-Match` parsing; matching `If-None-Match` returns `304` with no body). Development and `500` responses are always `no-store` with no ETag.
- Precomputed XML: RSS, Atom, and sitemap render once in `NewHandler` (a render error fails construction) and serve from memory with `public, max-age=3600` and a strong ETag over the document bytes + seed; `HEAD` writes no body; empty post lists never panic. Feeds embed the copyright year and re-render lock-free (`atomic.Pointer` CAS) on year rollover (`TestXMLDocumentsFollowYearRollover`).
- Precomputed lookups: post lookup uses a map and `/blog` + `/tagged/{tag}` read a `model.Archive` built once; `/tagged/{tag}` returns `404` unless at least one post has that tag.
- SEO & metadata: every page renders a non-empty meta/OG/Twitter description; every `200` HTML page carries `<link rel="canonical">` and an absolute `og:url` built solely from `BASE_URL` + escaped request path (never `Host` or query string), while `404` pages declare neither; blog posts use `og:type` `article` with `article:published_time`; no third-party comment system (Disqus was removed).
- Error handling: `htmlview.ErrWriteResponse` never triggers a second error write.

### `cmd/blog/model` — View models & URL builders
- Catalog years and posts are sorted newest-first.
- `Archive` is built once by `NewArchive` (equal dates preserve input order, repeated tags list a post once, nil posts/URLs never panic), is immutable, and shares its slices/maps across view models — templates and handlers must never mutate them.
- `WithOpenGraphImage` only overrides the default OG image when `img.Complete()` is true; `WithDescription` never replaces the default description with an empty string.
- `DocumentTitle` suffixes every page except the home page with ` | Dusted Codes`.

### `internal/blog` — Post parser & Goldmark/Chroma renderer
- Reads exclusively via `fs.FS` (no raw OS path traversal); exact `YYYY_MM_DD-slug.md` slug matching; malformed filenames or metadata never panic; `scanner.Err()` is checked.
- `HashCode` is `go-pkg/security/digest.Fields` over every input that changes the rendered post (title, body, type, date, OG image, description, tags).
- `addHeadingIDs` gives raw HTML headings goldmark-style `id`s; the article table of contents only lists headings with an `id`, and every live article except `hello-world` needs at least two `h2`/`h3` headings (`TestReadRealArticlesCorpus`, `FuzzAddHeadingIDs`).
- `Description` uses the `Description` metadata or falls back to a plain-text excerpt (≤160 runes) of the first paragraph with ≥50 runes; every live article must have one (`TestReadRealArticlesCorpus`; `FuzzDeriveDescription` and `FuzzParsePost` cover malformed markup).

### `internal/config` — Environment loading & validation
- `Load()` returns an error on any malformed value (`LOG_LEVEL`, `HTTP_PORT`, `PROXY_COUNT`, `TRUSTED_PROXIES`, `REDIRECT_WWW`, `MAX_REQUEST_SIZE`, `SHUTDOWN_DRAIN_DELAY`, `APP_BUILT_AT`, `APP_COMMIT`).
- `ENV_NAME` defaults to `Production`; only `Development` (case-insensitive) disables production hardening (fail closed).
- `LOG_LEVEL` defaults to `Info` in production and `Debug` in development; `TRUSTED_PROXIES` defaults to empty (fail closed).
- `ApplicationCommit` (7–64 hex chars, lowercased) and `ApplicationBuiltAt` (UTC RFC 3339) are never empty — `config` owns the `"unknown"` fallback.

---

## 4. Coding, Linting & Concurrency Standards

- **Modern Go idioms**: Use `any` (not `interface{}`), `slices`/`maps`/`cmp`, range-over-func iterators, `strings.SplitSeq`, `WaitGroup.Go`, `slog.DiscardHandler`, and `for range N`. Follow `modernize` suggestions.
- **Logging**: Use `log/slog` with structured attributes (enforced by `sloglint`); never `fmt.Print*` or the `log` package in production code.
- **Linter**: `golangci-lint` **v2** configured via `.golangci.yml` (`version: "2"`). Formatters are `gofumpt` and `goimports` (`golangci-lint fmt`). Any `//nolint` directive must have no space before `nolint`, name exact linter(s), and include a justification (e.g. `//nolint:gosec // reason`). Fix the code rather than suppressing where possible.
- **Errors**: Wrap with `fmt.Errorf("...: %w", err)` and branch with `errors.Is`/`errors.As`, never by matching error strings.
- **Concurrency**: HTTP handlers and constructed long-lived types must be goroutine-safe and verified under `go test -race`. Treat constructed values as immutable; guard runtime-mutable state with a mutex or atomics. Every goroutine must have a clear owner and shutdown path (`context.Context` cancellation).
- **Documentation**: Every package has a package doc comment, and every exported identifier has a godoc comment. Keep `README.md` (and `SECURITY.md` where relevant) in sync with behaviour or config changes.
- **Test coverage**: New or changed code ships with tests covering happy paths, malformed inputs, security boundaries, and concurrency where applicable. Do not reduce existing coverage.

---

## 5. Verification & Testing Requirements

Run the full check suite before concluding any code change:

```bash
./build.sh
```

`build.sh` mirrors CI (Node.js is loaded via `scripts/use-node.sh` using `.nvmrc` when `node` is missing).

Testing expectations:
- **Every package must have tests** covering happy paths, malformed inputs, security boundaries (spoofing, open redirect, path traversal, oversized/nil inputs), and concurrency where applicable.
- **Two-tiered endpoint testing**: Whenever an HTTP endpoint is added or changed, cover it in both tiers:
  1. **Tier 1 (`cmd/blog/web/handler_test.go`)**: Deterministic in-memory fixtures (`fstest.MapFS` + real templates) covering status codes, headers (`Content-Type`, `Cache-Control`, `ETag`), `GET`/`HEAD` vs. `405`, HTML escaping/output, and parsed XML assertions for feeds/sitemaps.
  2. **Tier 2 (`cmd/blog/main_test.go`)**: End-to-end integration tests through `buildHandler` against real `cmd/blog/dist/` assets, templates, and articles, verifying live rendering and the full `go-pkg` middleware/security stack.
- **Test helpers must call `t.Helper()`**.
- **Deterministic time**: Use `testing/synctest` for time-dependent code instead of injecting clocks or sleeping.
- **Fuzz testing**: Parsers and decoders must have native `Fuzz*` targets (`FuzzParsePost`, `FuzzDeriveDescription`, `FuzzAddHeadingIDs`, `FuzzLoadBuildMetadata`). Run modified targets with `go test -fuzz=<Target> -fuzztime=2s <pkg>`.
- **FIPS 140-only mode**: The module must keep passing `GODEBUG=fips140=only go test ./...`.

---

## 6. Commit Messages & Automated Releases

Write every commit message as a [Conventional Commit (v1.0.0)](https://www.conventionalcommits.org/): CI rejects pull requests whose commits fail `cog check`, and Cocogitto derives the next release version from the commit types below.

Format:
```text
<type>[optional scope][!]: <short imperative description>

[optional body]

[optional footer(s), e.g. BREAKING CHANGE: <description>]
```

Allowed types and their automated SemVer release impact:

| Type | SemVer Bump | Purpose |
|---|---|---|
| `feat` | **minor** (`0.X.0`) | New capability or feature |
| `fix` | **patch** (`0.0.X`) | Bug fix |
| `security` | **patch** (`0.0.X`) | Security hardening or vulnerability fix |
| `perf` | **patch** (`0.0.X`) | Performance improvement |
| `revert` | **patch** (`0.0.X`) | Revert of a previous commit |
| `feat!` / `fix!` / `BREAKING CHANGE:` | **major** (`X.0.0`) | Breaking change |
| `docs`, `refactor`, `test`, `ci`, `build`, `chore`, `style` | *(none)* | Non-release maintenance (unless marked breaking with `!`) |

Blog posts: any change to an existing post in `cmd/blog/dist/articles/` (typos, grammar, content, metadata) is a `fix:` commit, never `docs:`.

Release rules:
- Every push/merge to `master` runs the `Release` job in `.github/workflows/build.yml` after `Build & Test`, `Lint & Format`, and `Vulnerability Check` pass.
- **Cocogitto** (`cog.toml`) computes the next SemVer version, updates `RELEASE_NOTES.md`, creates a `[skip ci]` release commit and `vX.Y.Z` tag, and pushes both. Never edit `RELEASE_NOTES.md` or create version tags by hand.
- Pull requests are validated in CI via `cog check`. Locally, run `cog check` or install the git hook with `cog install-hook commit-msg`.

---

## 7. CI/CD & Supply-Chain Rules

- **GitHub Actions** (`.github/workflows/build.yml`, `.github/workflows/cdn-sync.yml`):
  - Keep top-level `permissions: contents: read` and `persist-credentials: false` on all read-only jobs; grant `contents: write` only on `release`, and `packages: write` / `attestations: write` / `id-token: write` / `artifact-metadata: write` only on `deploy` (which pushes the image and a Sigstore-signed SLSA provenance attestation via `actions/attest`).
  - **SHA-pin all GitHub Actions** to exact commit SHAs with trailing version comments (e.g. `# v7`, `# v4.2.0`) so Dependabot can update them safely. Never reference actions by tag or branch alone.
  - Pin `golangci-lint-action` to an explicit minor version (avoid `version: latest`) in step with the local version.
  - Maintain `Build & Test` (`-race`, `GODEBUG=fips140=only`, Tailwind CSS check), `Lint & Format`, `Vulnerability Check` (`govulncheck`), `Commit Conventions` (PRs), `Release` (default-branch pushes), `Deploy` (GHCR push on release tags), and `CDN Sync` (`cdn-sync.yml`, strict mirror of `./cdn` to Cloudflare R2 on `cdn/**` pushes to `master` using pre-installed `aws s3 sync` and secrets-only R2 configuration).
  - Never interpolate untrusted event data (`github.event.*` titles, bodies, branch names) directly into `run:` scripts; pass it through `env:` instead.
- **Repository settings** (GitHub, not in git): rulesets `Default branch integrity` (no deletion, no force-push, linear history; no bypass) and `Immutable release tags` (`v*` cannot be updated or deleted); Actions require SHA-pinned actions (including nested ones in composite actions) and default to a read-only `GITHUB_TOKEN`, so every workflow/job must declare the `permissions:` it needs; merge commits are disabled; secret scanning + push protection, Dependabot alerts/security updates, CodeQL default setup, and private vulnerability reporting are on. The `Release` job pushes to `master` with `GITHUB_TOKEN`, which cannot bypass rulesets — never add rules (required PRs, status checks, signatures) that would block that push without changing the release flow too.
- **Dependabot** (`.github/dependabot.yml`): Keep weekly updates active for `gomod`, `github-actions`, `npm` (with `tailwindcss` and `@tailwindcss/*` grouped), and `docker` (digest-pinned base images).
