#!/usr/bin/env bash
# PostToolUse(Write|Edit): rebuild cmd/blog/dist/assets/output.css whenever a
# Tailwind source changes. Sources are cmd/blog/**/*.{html,js,md} plus the CSS
# input (see @source in input.tw.css); CI fails if output.css is stale.
set -euo pipefail

f=$(jq -r '.tool_response.filePath // .tool_input.file_path // empty')
root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"
rel="${f#"$root"/}"

case "$rel" in
  cmd/blog/dist/assets/output.css) exit 0 ;;
  cmd/blog/css/*.css | cmd/blog/*.html | cmd/blog/*.js | cmd/blog/*.md) ;;
  *) exit 0 ;;
esac

cd "$root"

# Hooks run without the interactive shell, so node may not be on PATH yet.
# shellcheck source=../../scripts/use-node.sh
. scripts/use-node.sh || exit 2

if ! out=$(npm run --silent build-css 2>&1); then
  echo "npm run build-css failed after editing $rel:" >&2
  echo "$out" >&2
  exit 2
fi
