---
name: review
description: Pre-PR diff, architecture, and security review checklist for dusted.codes blog — verifies AGENTS.md invariants, security boundaries, ETag/caching rules, two-tier/fuzz testing, Tailwind v4 output.css freshness, Conventional Commit impact, and CI supply-chain rules. Use before committing, opening a PR, or when asked to review changes.
---

# Review changes against `blog` standards

Use this checklist before concluding a substantial change or reviewing a diff/PR.

## 1. Security review (AGENTS.md §2A)

- **Fail closed by default**: empty allowlists deny; unknown `ENV_NAME` values get production hardening; untrusted peers cannot spoof proxy headers; ignored errors never disable a security control.
- **No secret leaks**: `.env` contents, raw credentials, URL query strings, and sensitive headers (`Authorization`, `Cookie`, `Set-Cookie`, `Proxy-Authorization`, `X-API-Key`, `X-Auth-Token`) are never logged, echoed in HTTP responses, or wrapped in error messages.
- **Path confinement & canonical URLs**: disk access uses `os.OpenRoot`/`fs.FS`; redirects, `<link rel="canonical">`, and `og:url` are built solely from validated `BASE_URL`/`PUBLIC_HOST` + escaped request path (never raw `r.Host`/`r.RequestURI`); CSP stays `base-uri 'self'; object-src 'none'; frame-ancestors 'none'`.
- **FIPS primitives**: hashing/randomness uses stdlib FIPS-approved `crypto/*` and passes `GODEBUG=fips140=only go test ./...`.

## 2. Code quality & package invariants (AGENTS.md §2B–§4)

- Prefer `gopls` MCP (`go_diagnostics`, `go_symbol_references`, `go_package_api`) to check callers, unused symbols, and `dustedcodes/go-pkg` APIs.
- Check every touched package against `AGENTS.md` §3 (read-only `GET`/`HEAD` routes, `conditional.NotModified` ETag caching, `no-store` in dev and `500` responses, lock-free XML year rollover, immutable `model.Archive`, `HashCode` inputs, `Description` fallback) and update §3 in the same commit if an invariant changed.
- Modern Go idioms (`any`, `slices`/`maps`/`cmp`, `log/slog` only, `fmt.Errorf("...: %w", err)`, `errors.Is`/`errors.As`), exported godoc comments, goroutine safety under `-race`, and justified specific `//nolint:<linter> // reason` if any.

## 3. Tests & verification (AGENTS.md §5)

- **HTTP routes**: covered in both Tier 1 (`cmd/blog/web/handler_test.go`) and Tier 2 (`cmd/blog/main_test.go`), including `GET`/`HEAD` vs `405`, `Content-Type`, `Cache-Control`, `ETag`, and `500` `no-store`.
- **Parsers/decoders**: native `Fuzz*` targets (`FuzzParsePost`, `FuzzDeriveDescription`, `FuzzLoadBuildMetadata`) updated and run with `-fuzztime=2s` when touched.
- **Hygiene**: test helpers call `t.Helper()`; time-dependent tests use `testing/synctest`.

## 4. Releases, Tailwind, CI & docs (AGENTS.md §6–§7)

- Planned Conventional Commit type matches the intended SemVer release bump; `RELEASE_NOTES.md` was not hand-edited and no tags were created; never invoke `rclone`.
- `cmd/blog/dist/assets/output.css` is rebuilt and committed; `README.md` env var table matches `internal/config/config.go`; `AGENTS.md` stays under 24,000 bytes.
- GitHub Actions changes keep least-privilege `permissions`, `persist-credentials: false`, full commit SHA pins (`# vN`), digest-pinned Docker base images, `npm ci --ignore-scripts`, and pass `github.event.*` via `env:` instead of `run:` interpolation.
- `./build.sh` passes cleanly.
