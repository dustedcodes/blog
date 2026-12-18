---
name: deps-bump
description: Update this repo's toolchain and dependencies together — Go version in go.mod and the Dockerfile, Node version in .nvmrc and the Dockerfile, digest-pinned base images, Go modules, Tailwind, golangci-lint, and SHA-pinned GitHub Actions — or triage Dependabot PRs. Use when govulncheck reports a vulnerability, a new Go/Node release is out, or the user asks to bump, upgrade, or update dependencies.
---

# Dependency and toolchain bump

Versions are pinned in several places that have to move together. Do one logical bump
per commit.

## Where versions live

| What | Pins to update together |
|---|---|
| Go | `go.mod` `go X.Y.Z`; `Dockerfile` `golang:X.Y.Z-alpine@sha256:…` |
| Node.js | `.nvmrc`; `Dockerfile` `node:X.Y.Z-alpine@sha256:…` |
| Runtime image | `Dockerfile` `gcr.io/distroless/static-debian*:nonroot@sha256:…` |
| golangci-lint | `.github/workflows/build.yml` `version: vX.Y` ↔ local `golangci-lint version` |
| Actions | `.github/workflows/build.yml`: full commit SHA + `# vN` comment, never a tag |
| Go modules | `go get -u ./... && go mod tidy` (watch `github.com/dustedcodes/go-pkg`) |
| Tailwind | `tailwindcss` + `@tailwindcss/cli` together, then `npm run build-css` |

## Steps

1. Find what is out of date:
   - `go list -m -u all`
   - `govulncheck ./...` (stdlib findings → bump Go to the latest patch release promptly)
   - `npm outdated`
   - `gh pr list --author app/dependabot` for open Dependabot PRs
2. Resolve image digests for the new tags without pulling:
   `docker buildx imagetools inspect golang:X.Y.Z-alpine --format '{{json .Manifest.Digest}}'`.
   Keep the `tag@sha256:` form.
3. Resolve an Action's SHA: `gh api repos/<owner>/<repo>/git/ref/tags/<tag> --jq .object.sha`
   (dereference annotated tags with `gh api repos/<owner>/<repo>/git/tags/<sha> --jq .object.sha`).
4. Verify: `./build.sh` (includes govulncheck and the stale-CSS check) and, if the
   Dockerfile changed, the `docker build` command from AGENTS.md §1.
5. Commit types: `build:` for toolchain/images/modules, `ci:` for workflow pins,
   `security:` when it fixes a reported vulnerability (that makes a patch release).
   Update the `Go version` note in AGENTS.md only if the policy changes, not for each bump.

Never edit `RELEASE_NOTES.md` or create tags; Cocogitto does that in CI.
