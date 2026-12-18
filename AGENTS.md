# AGENTS.md

Default context, guiding principles, and engineering standards for agentic work on `github.com/dustedcodes/blog`.

---

## 1. Repository Overview

Static blog engine and personal website for [dusted.codes](https://dusted.codes), written in Go. Renders static HTML pages, RSS/Atom syndication feeds, and XML sitemaps from Markdown or HTML blog posts, styled with Tailwind CSS, and deployed as a Docker container.

- **Module**: `github.com/dustedcodes/blog`
- **Go version**: defined in `go.mod`; keep it on the latest stable patch release (bump it promptly when `govulncheck` reports a standard-library vulnerability).
- **Default branch**: `master`
- **Kind**: application <!-- "library" (imported by other modules) or "application" (binary/service). Section 5 applies to libraries only. -->

### Common Commands

```bash
# Full verification suite (tidy, build, vet, race tests, FIPS 140-only tests, fmt diff, lint,
# govulncheck, stale Tailwind CSS check); mirrors CI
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

### Runtime & Content Notes

- **Configuration**: Loaded via `github.com/dustedcodes/go-pkg/config/dotenv` (`dotenv.LoadOptional(".env")`) and `github.com/dustedcodes/go-pkg/config/env`. Key variables include `ENV_NAME`, `LOG_LEVEL`, `APP_NAME`, `APP_VERSION`, `APP_COMMIT`, `APP_BUILT_AT`, `HTTP_PORT`, `PROXY_COUNT`, `TRUSTED_PROXIES`, `PUBLIC_HOST`, `BASE_URL`, `REDIRECT_WWW`, `CDN`, `MAX_REQUEST_SIZE`, and `SHUTDOWN_DRAIN_DELAY` (see `internal/config/config.go`). `ENV_NAME` defaults to `Production`; local development must opt in with `ENV_NAME=Development` (any other value, including typos, gets production hardening).
- **Blog posts**: Stored in `cmd/blog/dist/articles/` as `YYYY_MM_DD-slug.md` with an HTML comment header (`Tags`, `Type`, `Description`, `Image.URL`, `Image.Width`, `Image.Height`, `Image.Size`, `Image.MimeType`) followed by `# Title` and Markdown (or HTML when `Type: html`).
- **Templates**: Stored in `cmd/blog/dist/templates/` and rendered via `github.com/dustedcodes/go-pkg/http/htmlview` with hot-reload in non-production environments.
- **Static assets**: Served and bundled via `github.com/dustedcodes/go-pkg/http/middleware/assets` from `cmd/blog/dist/assets/`. Tailwind CSS **v4** input is `cmd/blog/css/input.tw.css`, compiled to `cmd/blog/dist/assets/output.css` (committed; CI fails if it is stale, so run `npm run build-css` after changing templates or CSS). Theme, colours, fonts, and the custom `xs` breakpoint live in the CSS `@theme` block (there is no `tailwind.config.js`); sources are limited to `cmd/blog/**/*.{html,js,md}` via `@source`. Use v4 syntax in templates: trailing important (`mt-0!`), opacity modifiers (`bg-ink-0/50`), and left-to-right variant stacking (`hover:[&_svg]:…`). Node.js is pinned via `.nvmrc` (current LTS).
- **Docker**: `Dockerfile` base images are pinned by tag and digest; the runtime is `gcr.io/distroless/static` running as `nonroot` with a static (`CGO_ENABLED=0`, `-trimpath`) binary; `.dockerignore` is an allowlist. Keep build metadata `ARG`/`ENV` at the end of the final stage so earlier layers stay cacheable, and install npm packages with `npm ci --ignore-scripts`.
- **CDN**: Static media in `./cdn` mirrors Cloudflare R2 (`https://cdn.dusted.codes`) and is uploaded manually with `rclone` by the maintainer (bucket and remote names are kept out of the repo).
- **README**: `README.md` is for outsiders (features, Docker usage, every runtime environment variable, local development, post format). Keep its environment variable table in sync with `internal/config/config.go`.

---

## 2. Core Guiding Principles

Every change — new package, refactor, bug fix, or API addition — must follow four primary principles:

### A. Security First

Assume all external input (HTTP requests, headers, paths, query strings, uploads, tokens, ciphertexts, stored hashes, config and `.env` files) is untrusted and potentially adversarial.

- **Fail closed by default**: Empty allowlists deny everything; unknown key IDs, expired tokens, and invalid signatures are rejected; untrusted peers cannot spoof proxy headers. An ignored error must never leave a security control disabled.
- **No secrets in logs or errors**: Redact sensitive headers (`Authorization`, `Cookie`, `Set-Cookie`, `Proxy-Authorization`, `X-API-Key`, `X-Auth-Token`) and omit URL query strings by default; never echo raw input lines, credentials, keys, or password hashes into log or error messages.
- **Modern cryptography & constant-time checks**:
  - Use authenticated encryption (**AES-GCM AEAD**, e.g. `cipher.NewGCMWithRandomNonce`) rather than unauthenticated modes.
  - Use `crypto/subtle.ConstantTimeCompare` and `crypto/hmac.Equal` for all secret/MAC comparisons — never hand-roll equality loops.
  - Use strong memory-hard password hashing (**Argon2id**) with bounded parameter validation, so crafted stored hashes cannot cause CPU/memory DoS.
  - Generate randomness with `crypto/rand`, never `math/rand`, for anything security-relevant.
  - Use `base64.RawURLEncoding.Strict()` when decoding security tokens to prevent trailing-bit malleability.
- **No panics or unbounded allocations on untrusted input**: Validate lengths, bounds, and divisors before slicing, allocating, or invoking crypto/parser primitives; cap input sizes; stream large I/O (`io.Copy`) instead of loading whole payloads into memory.
- **Prevent path traversal and open redirects**: Confine filesystem access with `os.OpenInRoot` / `os.Root` (or an `fs.FS`); build redirects with `url.URL` or normalized relative paths (collapsing leading `//` and backslashes) rather than interpolating raw `r.Host` or `r.RequestURI`.

### B. Misuse-Resistant Interfaces (Make Mistakes Impossible)

Design APIs so that the **safest path is the easiest and default path**, and dangerous mistakes are either prevented at compile time or require explicit, self-documenting opt-in.

- **Safe defaults, explicit opt-in for risk**: Sensitive data stays redacted unless the caller explicitly enables it; trust decisions (e.g. trusted proxy CIDRs) must be configured explicitly, never assumed.
- **Strong types over raw strings**: Use `netip.Addr`/`netip.AddrPort`/`netip.Prefix`, `time.Duration`, `slog.Leveler`, typed enum strings, and typed option structs instead of loosely typed strings, raw `int` seconds, or `any`.
- **Consistent API shapes**:
  - Options structs are passed **by value** and their zero value means safe defaults.
  - No `enable bool` parameters: callers omit a component to disable it.
  - Context and map-style lookups return `(value, ok bool)`.
  - Report failures with `error` values, not `(ok bool, message string)` pairs; verification functions return `nil` only on success.
  - Function types are defined types (`type CheckFunc func(...)`), not aliases, unless an alias is needed for interoperability with the standard library (e.g. `func(http.Handler) http.Handler`).
  - Prefer one constructor with explicit arguments over several `NewXWithY` variants.
- **Return errors instead of panicking**: Constructors and decoders return errors; `panic` is reserved for true programmer bugs that cannot be expressed in the type system.
- **Defensive ownership**: Clone caller-provided slices/maps (especially cryptographic keys and allowlists) on construction so caller mutation cannot corrupt internal state, and never mutate caller backing arrays.
- **Design for rotation and migration**: Version wire formats (e.g. `v1.<kid>.<payload>`) and support upgrade signalling (e.g. `needsUpgrade` on password verification, key IDs for key rotation) so keys and algorithms can be rotated with zero downtime.

### C. Minimal External Dependencies (Prefer the Go Standard Library)

Keep external dependencies as few as possible to minimize supply-chain risk, maintenance burden, and transitive dependency bloat.

- **Prefer the official Go standard library**: Use `crypto/*`, `net/netip`, `os.Root`, `slices`, `maps`, `cmp`, `iter`, `log/slog`, `testing/slogtest`, `testing/synctest`, etc. instead of third-party packages.
- **Avoid adding new external dependencies**: Treat adding a module to `go.mod` as a last resort — only when the capability cannot be safely and reasonably built on the standard library and the dependency is well-maintained and trustworthy. `golang.org/x/*` modules are preferred over other third-party modules.
- **Drop dependencies when the standard library catches up**: When a newer Go release provides an equivalent, migrate to it and remove the external dependency.

### D. Avoid Code Duplication (Single Source of Truth)

Avoid duplicating logic across packages or within a package so bugs, security fixes, and edge cases only have to be solved once and behaviour never drifts.

- **One owner per responsibility**: Compose existing packages instead of re-implementing their behaviour elsewhere (e.g. one package owns all reverse-proxy header parsing and trust checks; everything else delegates to it).
- **Share non-public helpers via `internal/`**: When several packages need the same low-level parsing, validation, or normalization logic that does not belong in a public API, extract it into a focused package under `internal/` rather than copying helpers.
- **Reuse existing packages**: Prefer sibling packages in this repository and `github.com/dustedcodes/go-pkg` over duplicating local utilities.

---

## 3. Repository Layout & Package Invariants

Record every package here with its purpose and the invariants that must not regress. Update this table in the same commit that adds a package or changes an invariant.

| Directory | Purpose | Key Invariants (Do Not Regress) |
|---|---|---|
| `cmd/blog` | Application entrypoint, `os.Root` confinement, `go-pkg` middleware stack, graceful shutdown | All disk reads confined via `os.OpenRoot`; `/livez` (liveness, always `200`) and `/readyz` (readiness, returning `503` once `serve` calls `readiness.StartDraining` at the start of the shutdown drain, covered end-to-end by `TestServeFlipsReadinessDuringDrain`) run ahead of host/HTTPS/logging middleware; production enables HSTS, `firewall.AllowHosts`, and `redirect.ForceHTTPSFromTrusted`; every response carries the minimal CSP `base-uri 'self'; object-src 'none'; frame-ancestors 'none'` (keep it free of fetch directives so content changes can't break the site); proxy trust is explicit via `TRUSTED_PROXIES` (empty fails closed); HTTP server enforces read/write/idle timeouts and `MaxHeaderBytes`. |
| `cmd/blog/web` | HTTP route dispatching, HTML view rendering, RSS/Atom feeds, XML sitemap, robots.txt, JSON `/version` | All routes are read-only (`GET`/`HEAD` only); `/panic` is disabled in production; `/version` returns `application/json` with `Cache-Control: no-store`; `Content-Type` is always set before `WriteHeader`; in production, HTML pages and `robots.txt` carry a strong ETag (`conditional.ETagFromFields`) over the build/config seed, the rendered year, and (for posts) the post `HashCode`, and every cache decision goes through `notModified`, which delegates to `go-pkg/http/conditional.NotModified` (no local `If-None-Match` parsing): a matching `If-None-Match` (RFC 9110 weak comparison, `*` only as the whole value, malformed members never match) returns `304` with no body; RSS, Atom, and the sitemap are rendered once in `NewHandler` (a render error fails construction) and served from memory with `public, max-age=3600` and a strong ETag over the document bytes plus the seed; the feeds embed the year, so they re-render lock-free (`atomic.Pointer` compare-and-swap) on the first request after the year rolls over (covered by `TestXMLDocumentsFollowYearRollover`), and `HEAD` writes no body; post lookup is a map and `/blog` and `/tagged/{tag}` read a `model.Archive` built once, so no listing is rebuilt per request; development responses are `no-store` with no ETag; 500 responses are always `no-store` with no ETag; `/tagged/{tag}` returns `404` unless at least one post has that tag; every page renders a non-empty meta/OG/Twitter description, and every `200` HTML page carries `<link rel="canonical">` and an absolute `og:url` built only from `BASE_URL` + the escaped request path (never `Host` or the query string), while 404 pages declare neither; blog posts use `og:type` `article` with `article:published_time`; no third-party comment system (Disqus was removed); `htmlview.ErrWriteResponse` never triggers a second error write; empty post lists never panic feed handlers; `Handler` is goroutine-safe. |
| `cmd/blog/model` | View models and URL builders for HTML templates and feeds | Catalog years and posts are sorted newest-first; `Archive` is built once by `NewArchive` (equal dates keep input order, a repeated tag lists a post once, nil posts and URLs never panic), is immutable, and shares its slices/maps with every view model, so templates and handlers must never modify them; `WithOpenGraphImage` only overrides default OG image when `img.Complete()` is true; `WithDescription` never replaces the default description with an empty one; `DocumentTitle` suffixes every page except the home page with ` | Dusted Codes`. |
| `internal/blog` | Markdown/HTML blog post parser and Goldmark/Chroma renderer | Reads exclusively via `fs.FS` (no raw OS path traversal); exact `YYYY_MM_DD-slug.md` slug matching; malformed filenames or metadata never panic; cache `HashCode` is `go-pkg/security/digest.Fields` over every input that changes the rendered post (title, body, type, date, OG image, description, tags); `Description` is the `Description` metadata or else a plain-text excerpt (≤160 runes) of the first paragraph with ≥50 runes, and every live article must have one (pinned by `TestReadRealArticlesCorpus`; `FuzzDeriveDescription` covers malformed markup); `scanner.Err()` is checked. |
| `internal/config` | Environment variable loading and validation | `Load()` returns an error on any malformed value (`LOG_LEVEL`, `HTTP_PORT`, `PROXY_COUNT`, `TRUSTED_PROXIES`, `REDIRECT_WWW`, `MAX_REQUEST_SIZE`, `SHUTDOWN_DRAIN_DELAY`, `APP_BUILT_AT`, `APP_COMMIT`); `ENV_NAME` defaults to `Production` and only `Development` (case-insensitive) disables production hardening (fail closed); `LOG_LEVEL` defaults to `Info` in production and `Debug` in development; `TRUSTED_PROXIES` defaults to empty (fail closed); `ApplicationCommit` (7–64 hex chars, lowercased) and `ApplicationBuiltAt` (UTC RFC 3339) are never empty — `config` is the single owner of the `"unknown"` fallback. |

---

## 4. Coding, Linting & Concurrency Standards

- **Modern Go idioms**: Use `any` (not `interface{}`), `slices`/`maps`/`cmp`, range-over-func iterators, `strings.SplitSeq`, `WaitGroup.Go`, `slog.DiscardHandler`, and `for range N` where appropriate. Follow `modernize` suggestions.
- **Logging**: Use `log/slog` with structured attributes (enforced by `sloglint`); never `fmt.Print*` or the `log` package in production code.
- **Linter**: `golangci-lint` **v2** configured via `.golangci.yml` (`version: "2"`).
  - Enabled linters include `gosec` (audit mode), `govet` (all except `fieldalignment`), `errcheck` (`check-type-assertions` + `check-blank`), `errorlint`, `forcetypeassert`, `modernize`, `gocritic`, `revive`, `sloglint`, `spancheck`, `thelper`, `nolintlint`.
  - Formatters: `gofumpt` and `goimports` via `golangci-lint fmt`.
  - Any `//nolint` directive must have no space before `nolint`, name the exact linter(s), and include a justification (e.g. `//nolint:gosec // reason`). Fix the code rather than suppressing where possible.
- **Errors**: Wrap with `fmt.Errorf("...: %w", err)` and branch with `errors.Is`/`errors.As`, never by matching error strings.
- **Concurrency**: HTTP handlers/middleware, `slog.Handler` implementations, and constructed long-lived types must be goroutine-safe and verified under `go test -race`. Treat constructed values as immutable; any state that must change at runtime is guarded by a mutex and exposed only through lock-safe accessors. Every goroutine must have a clear owner and shutdown path (`context.Context` cancellation).
- **Documentation**: Every package has a package doc comment, and every exported type, function, method, and constant has a godoc comment. Keep `README.md` (and `SECURITY.md` where relevant) up to date when public APIs, defaults, or behaviour change.
- **Good test coverage is mandatory for every change**: New or changed code ships with tests covering happy paths, error and malformed inputs, security boundaries, and concurrency where applicable (see Section 6). Do not reduce existing coverage.

---

## 5. Library-Specific Rules

Apply this section when the module is a library imported by other modules. Applications may adopt it selectively.

- **Sentinel errors**: Every package that can fail exports sentinel errors (`var ErrX = errors.New("<pkg>: ...")`), and returned errors wrap them (`fmt.Errorf("...: %w", ErrX)`) so callers can branch with `errors.Is`. Packages under `internal/` are the exception: they export no sentinels, their messages carry no package prefix, and public packages wrap their errors under their own sentinel.
- **Guard nil/zero-value receivers**: Exported methods on types that require a constructor must never panic on a `nil` or zero-value receiver; return an `ErrUninitialized` sentinel (or `false` for boolean checks such as `Verify`) instead. Types with safe zero values must still guard `nil` receivers.
- **Security-enforcing constructors fail closed**: When a constructor of a security control returns an error, it also returns a deny-all value, so a caller that ignores the error does not silently lose the control.
- **Minimal exported surface**: Export only what callers need; keep helpers unexported or in `internal/`.
- **Testable examples**: Provide `Example*` functions for the main entry points so usage examples compile and appear on pkg.go.dev.
- **Semantic import versioning**: Once on `v1+`, a breaking change that cuts `v2.0.0+` must also update the module path in `go.mod` and all internal imports to `/v2`.

---

## 6. Verification & Testing Requirements

Run the full check suite before concluding any code change:

```bash
./build.sh
```

Which executes:
```bash
go mod tidy
go build ./...
go vet ./...
go test -race -count=1 ./...
GODEBUG=fips140=only go test -count=1 ./...
golangci-lint fmt --diff
golangci-lint run ./...
govulncheck ./...                     # falls back to `go run golang.org/x/vuln/cmd/govulncheck@latest`
npm run build-css                     # fails if cmd/blog/dist/assets/output.css was stale
```

Node.js is put on `PATH` via `scripts/use-node.sh` (loads nvm and `.nvmrc` when `node` is missing).

Testing expectations:
- **Every package must have tests** covering happy paths, error/malformed inputs, security boundaries (spoofing, tampering, open redirect, path traversal, oversized input, nil inputs), and concurrency where applicable.
- **Two-tiered endpoint testing**: Whenever an HTTP endpoint is added or changed, always cover it in both tiers of the test suite:
  1. **Tier 1 (`cmd/blog/web/handler_test.go`)**: Deterministic in-memory fixture tests (`fstest.MapFS` + real templates) covering happy and unhappy paths, status codes, headers (`Content-Type`, `Cache-Control`, `ETag`), `GET`/`HEAD` vs. `405` method enforcement, HTML escaping/rendered output, and parsed XML content assertions for feeds/sitemaps.
  2. **Tier 2 (`cmd/blog/main_test.go`)**: End-to-end integration tests through `buildHandler` against the real `cmd/blog/dist/` assets, templates, and articles, verifying live-content rendering and the full `go-pkg` middleware and security boundary stack.
- **Test helpers must call `t.Helper()`**.
- **Deterministic time**: Use `testing/synctest` for time-dependent code instead of injecting clocks or sleeping.
- **Known-answer tests**: Pin cryptographic constructions and wire formats with known-answer test vectors (RFC vectors where available).
- **Fuzz testing**: Parsers, decoders, and cryptographic verification paths must have native `Fuzz*` targets. Run modified targets with `go test -fuzz=<Target> -fuzztime=2s <pkg>`.
- **FIPS 140-only mode**: The module must keep passing `GODEBUG=fips140=only go test ./...` (use FIPS-approved constructions such as `crypto/sha256` and `cipher.NewGCMWithRandomNonce`). Only drop this step if a required dependency makes it impossible, and document why here.

---

## 7. Commit Messages & Automated Releases

Write every commit message as a [Conventional Commit (v1.0.0)](https://www.conventionalcommits.org/): CI rejects pull requests whose commits fail `cog verify`, and Cocogitto derives the next release version from the commit types below.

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

Release rules:
- Every push/merge to the default branch runs the `Release` job in `.github/workflows/build.yml` after `Build & Test`, `Lint & Format`, and `Vulnerability Check` pass.
- **Cocogitto** (configured in `cog.toml`) determines the next SemVer version from Conventional Commits since the previous tag, updates `RELEASE_NOTES.md`, creates a `[skip ci]` release commit and `vX.Y.Z` tag, and pushes both. Never edit `RELEASE_NOTES.md` or create version tags by hand.
- Pull requests are validated in CI (`Commit Conventions` job) via `cog verify`. Locally, run `cog check` or install the hook with `cog install-hook commit-msg`.

---

## 8. CI/CD & Supply-Chain Rules

- **GitHub Actions** (`.github/workflows/build.yml`):
  - Keep top-level `permissions: contents: read` and `persist-credentials: false` on all read-only jobs; grant `contents: write` only on the `release` job and `packages: write` / `attestations: write` / `id-token: write` / `artifact-metadata: write` only on the `deploy` job, which uses them to push the image and a Sigstore-signed SLSA provenance attestation (`actions/attest`) for its digest.
  - **SHA-pin all GitHub Actions** to exact commit SHAs with trailing version comments (e.g. `# v7`, `# v4.2.0`) so Dependabot can update them safely. Never reference actions by tag or branch alone.
  - Pin `golangci-lint-action` to an explicit minor version (avoid `version: latest`), and keep it in step with the version used locally.
  - Maintain the `Build & Test` (`-race`, `GODEBUG=fips140=only`, and Tailwind CSS build), `Lint & Format`, `Vulnerability Check` (`govulncheck`), `Commit Conventions` (PRs), `Release` (default-branch pushes), and `Deploy` (Docker image push to GHCR on release tags) jobs.
  - Never interpolate untrusted event data (`github.event.*` titles, bodies, branch names) directly into `run:` scripts; pass it through `env:` instead.
- **Dependabot** (`.github/dependabot.yml`): Keep weekly updates active for `gomod`, `github-actions`, `npm` (with `tailwindcss` and `@tailwindcss/*` grouped so they move together), and `docker` (digest-pinned base images).
