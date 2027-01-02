![Dusted Codes: programming, coffee and indie hacking](cdn/images/general/dusted-codes-london-v3-1280x640.jpg)

# Dusted Codes Blog

Source code of [dusted.codes](https://dusted.codes): a small, security-hardened blog engine written in Go.

Blog posts are written in Markdown (or raw HTML), rendered to static HTML at startup, and served together with RSS/Atom feeds, an XML sitemap, and `robots.txt`. Styling uses Tailwind CSS. The application ships as a minimal Docker image (distroless, non-root, static binary).

Feel free to fork it and create your own nerdy space on the web. Note that the templates, articles, and images are the legal content of dusted.codes; replace them with your own.

## Features

- Markdown posts with syntax highlighting, tags, and per-post Open Graph images
- RSS and Atom feeds, XML sitemap, and `robots.txt`
- SEO metadata on every page: meta descriptions (derived automatically for posts), canonical URLs, and Open Graph/Twitter Card tags
- Strong ETags with `304 Not Modified` revalidation in production, including the RSS/Atom feeds and sitemap, which are rendered once at startup and served from memory
- Security headers (HSTS, minimal CSP, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, COOP/CORP), host allowlist, HTTPS redirect, and request-body limits
- Explicit reverse-proxy trust (forwarded headers are ignored unless the proxy is listed)
- `/livez` and `/readyz` health probes and graceful shutdown with a configurable drain delay
- `/version` endpoint returning the build version, commit, and timestamp as JSON

## Running with Docker

Images are published to the GitHub Container Registry for every release:

```bash
docker run --rm -p 3000:3000 \
  -e ENV_NAME=Development \
  -e BASE_URL=http://localhost:3000 \
  ghcr.io/dustedcodes/blog:<version>
```

Without `ENV_NAME=Development`, the container runs in production mode and only answers requests whose `Host` matches `PUBLIC_HOST`, redirecting plain HTTP to HTTPS.

Every image carries a signed SLSA build provenance attestation, which you can verify with:

```bash
gh attestation verify oci://ghcr.io/dustedcodes/blog:<version> --owner dustedcodes
```

### Environment variables

All settings are optional. Invalid values (for example a malformed port, duration, or CIDR) stop the application at startup instead of being silently ignored. A `.env` file in the working directory (`/app` in the container) is also loaded if present.

| Variable | Default | Description |
|---|---|---|
| `ENV_NAME` | `Production` | Only `Development` (case-insensitive) turns off production hardening. Any other value, including typos, runs in production mode. Development mode turns off HSTS, the host allowlist, the HTTPS redirect, and ETags; sends `Cache-Control: no-store`; reloads templates and articles from disk on each request; serves local `./cdn` media at `/cdn/` (rewriting `CDN` image URLs) when present; enables `/panic`; and logs in colour. |
| `LOG_LEVEL` | `Info` (production), `Debug` (development) | Minimum log level: `Debug`, `Info`, `Warn`, or `Error`. |
| `APP_NAME` | `dustedcodes` | Service name attached to log entries. |
| `HTTP_PORT` | `3000` | TCP port the server listens on (1–65535). |
| `PUBLIC_HOST` | `dusted.codes` | Canonical host name. In production, requests for any other host are rejected and the HTTPS redirect targets this host. |
| `BASE_URL` | `https://dusted.codes` | Absolute base URL used to build links in pages, feeds, the sitemap, and `robots.txt`. No trailing slash. |
| `CDN` | `https://cdn.dusted.codes` | Base URL for static media (article, feed and social preview images). Fonts and page images are served by the site itself from `cmd/blog/dist/assets/`. No trailing slash. In local development mode, URLs with this prefix are rewritten to `/cdn/` and served from the repository's `./cdn` directory when present. |
| `REDIRECT_WWW` | `false` | When `true`, also accepts `www.<PUBLIC_HOST>` and permanently redirects it to `PUBLIC_HOST`. |
| `TRUSTED_PROXIES` | *(empty)* | Comma-separated IPs or CIDRs (e.g. `10.0.0.0/8,192.168.1.1`) of reverse proxies whose `Forwarded` / `X-Forwarded-*` headers are trusted. Empty means no proxy is trusted: forwarding headers are ignored. When TLS ends at a proxy, list it here, or production mode keeps redirecting to HTTPS. |
| `PROXY_COUNT` | `0` | Maximum number of trusted proxies in front of the service, used to find the real client IP in the forwarding headers. Values below `1` are treated as `1`. |
| `MAX_REQUEST_SIZE` | `4096` | Maximum request body size in bytes. Larger bodies are rejected with `413`. |
| `SHUTDOWN_DRAIN_DELAY` | `5s` (production), `0s` (development) | How long to keep serving after `SIGTERM` while `/readyz` returns `503`, so load balancers can remove the instance before shutdown. Go duration syntax (`10s`, `1m`). |
| `APP_VERSION` | Set at image build time | Release version reported by `/version` and in logs. |
| `APP_COMMIT` | Set at image build time | Git commit hash (7–64 hex characters) reported by `/version`. |
| `APP_BUILT_AT` | Set at image build time | Build timestamp (RFC 3339) reported by `/version`. |

`APP_VERSION`, `APP_COMMIT`, and `APP_BUILT_AT` are set by the image build. You normally don't override them at runtime.

### Endpoints for operators

| Path | Purpose |
|---|---|
| `/livez` | Liveness probe. Always returns `200` while the process is up. |
| `/readyz` | Readiness probe. Returns `503` once shutdown has started. |
| `/version` | Build metadata as JSON (`Cache-Control: no-store`). |

## Local development

Requirements: the Go version from `go.mod` and the Node.js version from `.nvmrc` (used for Tailwind CSS).

Create `cmd/blog/.env` (it is ignored by git and Docker):

```bash
ENV_NAME=Development
BASE_URL=http://localhost:3000
```

Install the npm dependencies, then run the server and the Tailwind watcher in two terminals:

```bash
npm ci
cd cmd/blog && go run .
npm run debug-css
```

Open http://localhost:3000.

Run the full verification suite (build, vet, race tests, FIPS 140-only tests, formatting, lint, `govulncheck`, and a check that the committed Tailwind CSS is up to date) before committing:

```bash
./build.sh   # rebuilds output.css and fails if it was stale; commit the result
```

Build the Docker image locally:

```bash
docker build \
  --build-arg version=0.0.0 \
  --build-arg commit=$(git rev-parse HEAD) \
  --build-arg built_at=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t blog .
```

## Writing posts

Posts live in `cmd/blog/dist/articles/` and are named `YYYY_MM_DD-slug.md`. Each file starts with an HTML comment header, followed by the title and the body:

```markdown
<!--
    Tags: go security
    Type: markdown
    Description: A one-sentence summary for search results and link previews.
    Image.URL: https://cdn.example.com/images/cover.png
    Image.Width: 1200
    Image.Height: 630
    Image.Size: 123456
    Image.MimeType: image/png
-->

# My post title

Post body in Markdown...
```

Set `Type: html` to write the body in raw HTML. `Description` is optional: without it, the post's description is the first paragraph of at least 50 characters, cut to 160 characters on a word boundary. Supply all five `Image.*` fields to use a custom image for article previews and feed enclosures. Posts with missing or incomplete image metadata use the café notebook sketch. See the [illustrate skill](.claude/skills/illustrate/SKILL.md) for banner guidance.

## Contributing and security

For changes to the site's appearance, follow the [Dusted Codes design guidelines](docs/DESIGN.md).

Commits follow [Conventional Commits](https://www.conventionalcommits.org/); releases and release notes are generated automatically. See [`AGENTS.md`](AGENTS.md) for the engineering standards.

To report a vulnerability, follow [`SECURITY.md`](SECURITY.md). Please don't open a public issue.

### Agent setup

Claude Code imports the root `AGENTS.md` through `CLAUDE.md`. Antigravity and Codex use `AGENTS.md` directly. All three share the workflows in `.claude/skills/` and the scripts in `scripts/hooks/`. Preserve symlinks when checking out the repository.

Install `jq` for the hooks and local build, and `gopls` for optional Go MCP support. Run `./scripts/hooks/check-harness.sh` to check the wiring and client payloads.

In a trusted Codex checkout, start a fresh session and use `/hooks` to review and trust the four commands. Repeat after hook definitions change. Check `/skills` and `/mcp` for the repository workflows and `gopls`. Codex checks Bash commands and native patches. It denies patches to guardrail files because its pre-tool hook cannot prompt for confirmation. Shell writes and MCP edits do not trigger the patch formatter or path checks. Keep sandbox permissions enabled.

## License

[Apache License 2.0](LICENSE)
