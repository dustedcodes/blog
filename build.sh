#!/usr/bin/env bash
# Local equivalent of the CI checks in .github/workflows/build.yml.
set -euo pipefail
cd "$(dirname "$0")"

go mod tidy
go build ./...
go vet ./...
go test -race -count=1 ./...
GODEBUG=fips140=only go test -count=1 ./...
golangci-lint fmt --diff
golangci-lint run ./...

# Vulnerability check (CI: Vulnerability Check job).
if command -v govulncheck >/dev/null 2>&1; then
  govulncheck ./...
else
  go run golang.org/x/vuln/cmd/govulncheck@latest ./...
fi

# Tailwind CSS must match the templates (CI: "Verify committed CSS is up to date").
# shellcheck source=scripts/use-node.sh
. scripts/use-node.sh
css=cmd/blog/dist/assets/output.css
before=$(shasum -a 256 "$css" 2>/dev/null || true)
npm run --silent build-css >/dev/null 2>&1 || npm run build-css
if [[ "$(shasum -a 256 "$css")" != "$before" ]]; then
  echo "error: $css was stale; it has been rebuilt, commit the result." >&2
  exit 1
fi
