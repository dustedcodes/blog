#!/usr/bin/env bash
# PostToolUse (Write/Edit in Claude Code; write_file/edit_file in Antigravity):
# format an edited Go file with the repo's golangci-lint formatters (gofumpt +
# goimports), so `golangci-lint fmt --diff` in build.sh and CI never fails.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .toolCall != null or .hookEventName != null then "1" else "" end' <<<"$input")
f=$(jq -r '.tool_response.filePath // .tool_input.file_path // .toolCall.args.Path // .toolCall.args.AbsolutePath // .toolCall.args.TargetFile // empty' <<<"$input")

finish() {
  if [[ -n "$is_agy" ]]; then
    printf '{}\n'
  fi
}

if [[ "$f" != *.go || ! -f "$f" ]]; then
  finish
  exit 0
fi

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

# Tolerate mid-edit syntax errors; stop-check.sh and build.sh catch broken code.
if [[ -n "$is_agy" ]]; then
  golangci-lint fmt "$f" >&2 || true
else
  golangci-lint fmt "$f" || true
fi

finish
