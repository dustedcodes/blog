#!/usr/bin/env bash
# PostToolUse (Claude Code, Antigravity and Codex):
# format an edited Go file with the repo's golangci-lint formatters (gofumpt +
# goimports), so `golangci-lint fmt --diff` in build.sh and CI never fails.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .toolCall != null or .hookEventName != null then "1" else "" end' <<<"$input")


finish() {
  if [[ -n "$is_agy" ]]; then
    printf '{}\n'
  fi
}

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"
# shellcheck source=scripts/hooks/lib.sh
. "$root/scripts/hooks/lib.sh"

paths=$(edit_paths <<<"$input")
while IFS= read -r f; do
  [[ "$f" == *.go && -f "$f" ]] || continue
  rel=$(canonicalize_rel "$root" "$f")
  [[ "$rel" != /* ]] || continue
  # Tolerate mid-edit syntax errors. Stop and build checks catch broken code.
  golangci-lint fmt "./$rel" >&2 || true
done <<<"$paths"
finish
