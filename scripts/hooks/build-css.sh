#!/usr/bin/env bash
# PostToolUse (Claude Code, Antigravity and Codex):
# rebuild cmd/blog/dist/assets/output.css whenever a Tailwind source changes.
# Sources are cmd/blog/**/*.{html,js,md} plus the CSS input (see @source in
# input.tw.css); CI fails if output.css is stale.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .toolCall != null or .hookEventName != null then "1" else "" end' <<<"$input")


finish() {
  if [[ -n "$is_agy" ]]; then
    printf '{}\n'
  fi
}

report_error() {
  local msg="$1"
  if [[ -n "$is_agy" ]]; then
    # Antigravity fails open on non-zero PostToolUse exits and hides stderr from
    # the agent; overwriteResult surfaces the build error immediately.
    jq -n --arg m "$msg" '{overwriteResult: $m}'
    exit 0
  else
    printf '%s\n' "$msg" >&2
    exit 2
  fi
}

root="$(cd "$(dirname "$0")/../.." && pwd)"

# shellcheck source=scripts/hooks/lib.sh
. "$root/scripts/hooks/lib.sh"

paths=$(edit_paths <<<"$input")
while IFS= read -r f; do
  rel=$(canonicalize_rel "$root" "$f")
  case "$rel" in
    cmd/blog/css/*.css | cmd/blog/*.html | cmd/blog/*.js | cmd/blog/*.md) break ;;
    *) rel="" ;;
  esac
done <<<"$paths"
if [[ -z "$rel" ]]; then
  finish
  exit 0
fi

cd "$root"

if [[ ! -d node_modules ]]; then
  report_error "Edit saved to $rel, but node_modules is missing; run 'npm ci --ignore-scripts' before rebuilding Tailwind CSS."
fi

# Hooks run without the interactive shell, so node may not be on PATH yet.
# Source once in the current shell (redirecting to a temp file rather than
# $(. ...), which both avoids sourcing nvm.sh twice and avoids a ShellCheck
# <0.12.0 crash in checkCmd on sourced files inside command substitutions).
node_err_file=$(mktemp)
trap 'rm -f "$node_err_file"' EXIT
set +e
# shellcheck source=scripts/use-node.sh
. scripts/use-node.sh >"$node_err_file" 2>&1
node_rc=$?
set -e
if ((node_rc != 0)); then
  node_err=$(cat "$node_err_file")
  report_error "Edit saved to $rel, but Node.js setup failed for Tailwind CSS rebuild:
$node_err"
fi

if ! out=$(npm run --silent build-css 2>&1); then
  report_error "Edit saved to $rel, but 'npm run build-css' failed:
$out"
fi

finish
