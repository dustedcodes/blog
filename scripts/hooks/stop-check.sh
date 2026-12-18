#!/usr/bin/env bash
# Stop (Claude Code and Antigravity): when the working tree has uncommitted Go,
# template, or blog post changes, run cheap checks before finishing and send the
# agent back to fix any failure. The full suite is still ./build.sh.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .continuationActive != null or .terminationReason != null or .hookEventName == "Stop" then "1" else "" end' <<<"$input")

allow_stop() {
  if [[ -n "$is_agy" ]]; then
    printf '{"decision":"stop"}\n'
  fi
  exit 0
}

block_stop() {
  local reason="$1"
  if [[ -n "$is_agy" ]]; then
    jq -n --arg r "$reason" '{decision: "continue", reason: $r}'
  else
    jq -n --arg r "$reason" '{decision: "block", reason: $r}'
  fi
  exit 0
}

# Never block twice in a row, and never override cancellations or errors.
if [[ -n "$is_agy" ]]; then
  [[ $(jq -r '.continuationActive // false' <<<"$input") == "true" ]] && allow_stop
  term=$(jq -r '.terminationReason // "NO_TOOL_CALL"' <<<"$input")
  [[ "$term" == "NO_TOOL_CALL" ]] || allow_stop
else
  [[ $(jq -r '.stop_hook_active // false' <<<"$input") == "true" ]] && allow_stop
fi

root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$root"

if ! go_changed=$(git status --porcelain -- '*.go' go.mod go.sum 2>/dev/null); then
  allow_stop
fi
content_changed=$(git status --porcelain -- cmd/blog/dist/templates cmd/blog/dist/articles 2>/dev/null || true)

[[ -n "$go_changed" || -n "$content_changed" ]] || allow_stop

if [[ -n "$go_changed" ]]; then
  if ! out=$({ go build ./... && go vet ./...; } 2>&1); then
    block_stop "go build/vet failed on the uncommitted changes; fix these before finishing:
$out"
  fi
fi

if [[ -n "$content_changed" ]]; then
  if ! out=$(go test -count=1 ./internal/blog/ ./cmd/blog/ ./cmd/blog/web/ 2>&1); then
    block_stop "template/article verification tests failed on the uncommitted changes; fix these before finishing:
$out"
  fi
fi

allow_stop
