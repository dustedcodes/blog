# syntax=docker/dockerfile:1

# Base images are pinned by tag *and* digest for reproducible, tamper-evident builds.
# Dependabot's docker ecosystem keeps both up to date (see .github/dependabot.yml).

# ---------------------------------------------------------------------------
# Tailwind CSS
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM node:26.15.0-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS build-css
WORKDIR /src
COPY package.json package-lock.json ./
# --ignore-scripts: no dependency lifecycle scripts run during install (supply-chain hardening).
RUN --mount=type=cache,target=/root/.npm \
    npm ci --ignore-scripts --no-audit --no-fund
# Tailwind scans templates, articles and scripts under cmd/blog for class names.
COPY cmd/blog/css ./cmd/blog/css
COPY cmd/blog/dist ./cmd/blog/dist
RUN npm run build-css

# ---------------------------------------------------------------------------
# Go binary (static, cross-compiled on the build platform)
# ---------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build-go
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/blog ./cmd/blog

# ---------------------------------------------------------------------------
# Runtime: distroless static (no shell, no package manager), non-root
# ---------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
WORKDIR /app
COPY --from=build-go /out/blog ./blog
COPY cmd/blog/dist ./dist
COPY --from=build-css /src/cmd/blog/dist/assets/output.css ./dist/assets/output.css
USER nonroot:nonroot
EXPOSE 3000

# Build metadata changes on every build, so it is declared last to keep the layers
# above cacheable and identical across builds of the same source.
ARG version=0.0.0
ARG commit=""
ARG built_at=""
ENV APP_VERSION=$version \
    APP_COMMIT=$commit \
    APP_BUILT_AT=$built_at

ENTRYPOINT ["/app/blog"]
