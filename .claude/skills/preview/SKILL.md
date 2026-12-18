---
name: preview
description: Run the blog locally and look at it — start the dev server, rebuild CSS, screenshot pages at mobile and desktop widths, and check for console errors. Use to visually verify template, Tailwind/CSS, layout, or blog post changes, or when the user asks to run, start, preview, or screenshot the site.
---

# Preview the site locally

## Start

The server reads `dist/` relative to its working directory, so start it from `cmd/blog`,
in the background, and stop it (by its process id) when done:

```bash
cd cmd/blog && ENV_NAME=Development go run .
```

- Port: `HTTP_PORT` (default `3000`), but `cmd/blog/.env` may override it. Read the port
  from the `Starting server...` log line (`server.address=http://localhost:<port>`)
  instead of assuming; do not print `.env`.
- Ready when `GET /livez` returns `200`.
- Development mode hot-reloads templates and serves `no-store`, so a browser refresh
  shows template changes without a restart. Go code changes need a restart.
- CSS: the CSS hook rebuilds `output.css` after each edit. For a long styling session,
  run `npm run debug-css` in the background instead (watch mode).

## Look

Check these pages, plus any page the change touches:

| Path | Template |
|---|---|
| `/` | `pages/index.html` |
| `/blog` | `pages/blog.html` |
| `/<slug>` (e.g. `/dotnet-blazor`) | `pages/article.html` |
| `/tagged/<tag>` (e.g. `/tagged/go`) | `pages/tagged.html` |
| `/about`, `/hire`, `/products` | `pages/<name>.html` |
| `/open-source` | `pages/oss.html` |
| `/does-not-exist` | `pages/404.html` |

- Use available browser tools (built-in browser or browser extension) to screenshot each
  page at **375px** (below the custom `xs` breakpoint, 480px), **768px**, and
  **1280px**, and to read console errors.
- Without a browser, `curl -s localhost:<port>/<path>` at least confirms status codes
  and rendered HTML.
- Compare against production (`https://dusted.codes/<path>`) when judging whether a
  change is a regression.

## Finish

Stop the server and any `debug-css` watcher you started, then run `./build.sh`; it fails
if `output.css` is stale.
