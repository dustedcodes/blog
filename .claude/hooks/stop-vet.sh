#!/usr/bin/env bash
# Stop: when the working tree has uncommitted Go changes, run `go build` and
# `go vet` before Claude finishes, and send it back to fix any failure.
# Cheap on purpose; the full suite is still ./build.sh.
set -euo pipefail

input=$(cat)
# Never block twice in a row, so a failure Claude cannot fix cannot loop.
[[ $(jq -r '.stop_hook_active // false' <<<"$input") == "true" ]] && exit 0

cd "${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"
[[ -n $(git status --porcelain -- '*.go' go.mod go.sum) ]] || exit 0

if ! out=$({ go build ./... && go vet ./...; } 2>&1); then
  jq -n --arg r "go build/vet failed on the uncommitted changes; fix these before finishing:
$out" '{decision: "block", reason: $r}'
fi
exit 0
