#!/usr/bin/env bash
# PreToolUse (Antigravity, Claude Code and Codex): enforce repository safety guards —
# block edits to generated/release artefacts, .env/.envrc access and env dumps,
# manual release tagging/bumping, and manual CDN rclone uploads; require human
# confirmation before editing agent guardrail configs.
set -euo pipefail

input=$(cat)
is_agy=$(jq -r 'if .toolCall != null or .hookEventName != null then "1" else "" end' <<<"$input")
tool=$(jq -r '.toolCall.name // .tool_name // empty' <<<"$input")
root="$(cd "$(dirname "$0")/../.." && pwd)"

# shellcheck source=scripts/hooks/lib.sh
. "$root/scripts/hooks/lib.sh"

allow() {
  if [[ -n "$is_agy" ]]; then
    printf '{}\n'
  fi
  exit 0
}

deny() {
  if [[ -n "$is_agy" ]]; then
    jq -n --arg r "$1" '{decision: "deny", reason: $r}'
  else
    jq -n --arg r "$1" '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $r}}'
  fi
  exit 0
}

ask() {
  if [[ -n "$is_agy" ]]; then
    jq -n --arg r "$1" '{decision: "force_ask", reason: $r}'
  else
    jq -n --arg r "$1" '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "ask", permissionDecisionReason: $r}}'
  fi
  exit 0
}

extract_path() {
  jq -r '.toolCall.args.Path // .toolCall.args.AbsolutePath // .toolCall.args.TargetFile // .tool_input.file_path // .tool_input.path // empty' <<<"$input"
}

check_secret_path() {
  local path="$1"
  local rel="$2"
  local raw_base="${path##*/}"
  local rel_base="${rel##*/}"
  if is_env_file "$raw_base" || is_env_file "$rel_base"; then
    deny "Accessing $raw_base is blocked by repository policy; infer runtime settings (such as port) from server logs instead."
  fi
}

case "$tool" in
  read_file | view_file | Read | Grep | Glob)
    path=$(extract_path)
    if [[ -n "$path" ]]; then
      rel=$(canonicalize_rel "$root" "$path")
      check_secret_path "$path" "$rel"
    fi
    ;;
  write_file | write_to_file | edit_file | replace_file_content | multi_replace_file_content | Write | Edit | MultiEdit | apply_patch)
    if ! paths=$(edit_paths <<<"$input") || [[ -z "$paths" ]]; then
      deny "Cannot determine edited paths."
    fi
    while IFS= read -r path; do
      rel=$(canonicalize_rel "$root" "$path")
      check_secret_path "$path" "$rel"
      case "$rel" in
        RELEASE_NOTES.md | */RELEASE_NOTES.md)
          deny "RELEASE_NOTES.md is generated automatically by Cocogitto in CI; never edit it by hand."
          ;;
        cmd/blog/dist/assets/output.css)
          deny "Run 'npm run build-css' instead of editing output.css directly."
          ;;
      esac
      if is_guard_file "$rel"; then
        # Codex ignores unsupported ask decisions and proceeds with the edit.
        if [[ "$tool" == apply_patch ]]; then
          deny "Codex cannot request confirmation for guardrail edits ($rel). Request human review."
        fi
        ask "Editing agent guardrail/hook config ($rel); confirm this does not weaken repository protections."
      fi
    done <<<"$paths"
    ;;
  run_command | Bash)
    cmd=$(jq -r '.toolCall.args.CommandLine // .tool_input.command // empty' <<<"$input")
    if cmd_has_forbidden "$cmd" 'git([[:space:]]+-C[[:space:]]+[^[:space:]]+)*[[:space:]]+tag([[:space:]]|$)'; then
      deny "Version tags are created automatically by Cocogitto in CI; never run 'git tag' by hand."
    fi
    if cmd_has_forbidden "$cmd" 'cog[[:space:]]+bump([[:space:]]|$)'; then
      deny "Releases are bumped automatically by Cocogitto in CI; never run 'cog bump' by hand."
    fi
    if cmd_has_forbidden "$cmd" 'rclone([[:space:]]|$)'; then
      deny "CDN uploads to Cloudflare R2 are synced by CI (cdn-sync.yml); never invoke rclone."
    fi
    if cmd_has_env_access "$cmd"; then
      deny "Accessing .env/.envrc or dumping environment variables via shell commands is blocked by repository policy."
    fi
    ;;
esac

allow
