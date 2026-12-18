#!/usr/bin/env bash
# PostToolUse(Write|Edit): format an edited Go file with the repo's
# golangci-lint formatters (gofumpt + goimports), so `golangci-lint fmt --diff`
# in build.sh and CI never fails on formatting.
set -euo pipefail

f=$(jq -r '.tool_response.filePath // .tool_input.file_path // empty')
[[ "$f" == *.go && -f "$f" ]] || exit 0

cd "${CLAUDE_PROJECT_DIR:-$(git -C "$(dirname "$f")" rev-parse --show-toplevel)}"
golangci-lint fmt "$f"
