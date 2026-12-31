#!/usr/bin/env bash
# Local equivalent of the CI checks in .github/workflows/build.yml.
set -euo pipefail
cd "$(dirname "$0")"

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  export GOFLAGS="${GOFLAGS:+${GOFLAGS} }-buildvcs=false"
fi

go mod tidy
go mod verify
go build ./...
go vet ./...
go test -race -count=1 -cover ./...
GODEBUG=fips140=only go test -count=1 ./...
golangci-lint fmt --diff
golangci-lint run ./...

# Validate shell scripts and agent harness configs.
./scripts/hooks/check-harness.sh

# Vulnerability check (CI: Vulnerability Check job).
if command -v govulncheck >/dev/null 2>&1; then
  govulncheck ./...
else
  go run golang.org/x/vuln/cmd/govulncheck@latest ./...
fi

# Tailwind CSS must match the templates (CI: "Verify committed CSS is up to date").
if [[ ! -d node_modules ]]; then
  echo "error: node_modules is missing; run 'npm ci --ignore-scripts' first." >&2
  exit 1
fi
# shellcheck source=scripts/use-node.sh
. scripts/use-node.sh

sha256_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1"
  else
    sha256sum "$1"
  fi
}

css=cmd/blog/dist/assets/output.css
before=$(sha256_file "$css" 2>/dev/null || true)
npm run --silent build-css >/dev/null 2>&1 || npm run build-css
if [[ "$(sha256_file "$css")" != "$before" ]]; then
  echo "error: $css was stale; it has been rebuilt, commit the result." >&2
  exit 1
fi
