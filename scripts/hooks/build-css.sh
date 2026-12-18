#!/usr/bin/env bash
# PostToolUse (Write/Edit in Claude Code; write_file/edit_file in Antigravity):
# rebuild cmd/blog/dist/assets/output.css whenever a Tailwind source changes.
# Sources are cmd/blog/**/*.{html,js,md} plus the CSS input (see @source in
# input.tw.css); CI fails if output.css is stale.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .toolCall != null or .hookEventName != null then "1" else "" end' <<<"$input")
f=$(jq -r '.tool_response.filePath // .tool_input.file_path // .toolCall.args.Path // empty' <<<"$input")

finish() {
  if [[ -n "$is_agy" ]]; then
    printf '{}\n'
  fi
}

root="$(cd "$(dirname "$0")/../.." && pwd)"
rel="${f#"$root"/}"

case "$rel" in
  cmd/blog/dist/assets/output.css) finish; exit 0 ;;
  cmd/blog/css/*.css | cmd/blog/*.html | cmd/blog/*.js | cmd/blog/*.md) ;;
  *) finish; exit 0 ;;
esac

cd "$root"

if [[ ! -d node_modules ]]; then
  echo "node_modules is missing; run 'npm ci --ignore-scripts' before rebuilding Tailwind CSS." >&2
  exit 2
fi

# Hooks run without the interactive shell, so node may not be on PATH yet.
# shellcheck source=../use-node.sh
. scripts/use-node.sh >&2 || exit 2

if ! out=$(npm run --silent build-css 2>&1); then
  echo "npm run build-css failed after editing $rel:" >&2
  echo "$out" >&2
  exit 2
fi

finish
