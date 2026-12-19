#!/usr/bin/env bash
# Dual-payload unit tests for scripts/hooks/*.sh (Antigravity + Claude Code).
set -euo pipefail

root="$(cd "$(dirname "$0")/../.." && pwd)"
pre="$root/scripts/hooks/pre-tool-guard.sh"
fmt="$root/scripts/hooks/format-go.sh"
css="$root/scripts/hooks/build-css.sh"
stop="$root/scripts/hooks/stop-check.sh"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

pass=0
fail=0

assert_eq() {
  local name="$1" got="$2" want="$3"
  if [[ "$got" == "$want" ]]; then
    pass=$((pass + 1))
  else
    printf 'FAIL: %s\n  got:  %s\n  want: %s\n' "$name" "$got" "$want" >&2
    fail=$((fail + 1))
  fi
}

agy_pre() {
  local out
  out=$("$pre" <<<"$1")
  jq -r '.decision // "allow"' <<<"$out"
}

cc_pre() {
  local out
  out=$("$pre" <<<"$1")
  if [[ -z "$out" ]]; then
    printf 'allow'
  else
    jq -r '.hookSpecificOutput.permissionDecision // "allow"' <<<"$out"
  fi
}

touch "$tmp/.env"
ln -s "$tmp/.env" "$tmp/benign.txt"

# --- Antigravity PreToolUse ---
assert_eq "agy read .env" "$(agy_pre "$(jq -nc --arg p "$root/.env" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy read .env traversal" "$(agy_pre "$(jq -nc --arg p "$root/cmd/../.env" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy read .env symlink" "$(agy_pre "$(jq -nc --arg p "$tmp/benign.txt" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy read .env.local" "$(agy_pre "$(jq -nc --arg p "$root/.env.local" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy read .envrc" "$(agy_pre "$(jq -nc --arg p "$root/.envrc" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy read .env.example" "$(agy_pre "$(jq -nc --arg p "$root/.env.example" '{toolCall:{name:"read_file",args:{Path:$p}}}')")" "allow"
assert_eq "agy edit RELEASE_NOTES" "$(agy_pre "$(jq -nc --arg p "$root/RELEASE_NOTES.md" '{toolCall:{name:"edit_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy edit output.css" "$(agy_pre "$(jq -nc --arg p "$root/cmd/blog/dist/assets/output.css" '{toolCall:{name:"write_file",args:{Path:$p}}}')")" "deny"
assert_eq "agy edit guardrail asks" "$(agy_pre "$(jq -nc --arg p "$root/.agents/hooks.json" '{toolCall:{name:"edit_file",args:{Path:$p}}}')")" "force_ask"
assert_eq "agy cmd git tag" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"echo ok && git -C . tag v1.0.0"}}}')")" "deny"
assert_eq "agy cmd bash -c cog bump" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"bash -c '\''cog bump --auto'\''"}}}')")" "deny"
assert_eq "agy cmd rclone" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"rclone sync ./cdn r2:b"}}}')")" "deny"
assert_eq "agy cmd cat < .env" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"cat < .env"}}}')")" "deny"
assert_eq "agy cmd env dump" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"env | sort"}}}')")" "deny"
assert_eq "agy cmd printenv SECRET" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"printenv R2_SECRET_ACCESS_KEY"}}}')")" "deny"
assert_eq "agy cmd safe commit msg" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"git commit -m '\''docs: never run git tag or cog bump'\''"}}}')")" "allow"
assert_eq "agy cmd safe env var" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"ENV_NAME=Development go test ./..."}}}')")" "allow"
assert_eq "agy cmd safe .env.example" "$(agy_pre "$(jq -nc '{toolCall:{name:"run_command",args:{CommandLine:"cat .env.example"}}}')")" "allow"

# --- Claude Code PreToolUse ---
assert_eq "cc Read .env" "$(cc_pre "$(jq -nc --arg p "$root/.env" '{tool_name:"Read",tool_input:{file_path:$p}}')")" "deny"
assert_eq "cc Grep .env" "$(cc_pre "$(jq -nc --arg p "$root/.env" '{tool_name:"Grep",tool_input:{pattern:"PORT",path:$p}}')")" "deny"
assert_eq "cc Edit output.css" "$(cc_pre "$(jq -nc --arg p "$root/cmd/blog/../blog/dist/assets/output.css" '{tool_name:"Edit",tool_input:{file_path:$p}}')")" "deny"
assert_eq "cc Edit guardrail asks" "$(cc_pre "$(jq -nc --arg p "$root/.claude/settings.json" '{tool_name:"Edit",tool_input:{file_path:$p}}')")" "ask"
assert_eq "cc Bash compound git tag" "$(cc_pre "$(jq -nc '{tool_name:"Bash",tool_input:{command:"true; git tag v1"}}')")" "deny"
assert_eq "cc Bash safe" "$(cc_pre "$(jq -nc '{tool_name:"Bash",tool_input:{command:"git status"}}')")" "allow"

# --- PostToolUse ---
assert_eq "agy format-go skip" "$("$fmt" <<<"$(jq -nc --arg p "$root/README.md" '{toolCall:{name:"edit_file",args:{Path:$p}}}')")" "{}"
assert_eq "cc format-go skip" "$("$fmt" <<<"$(jq -nc --arg p "$root/README.md" '{tool_name:"Edit",tool_input:{file_path:$p}}')")" ""
assert_eq "agy build-css skip" "$("$css" <<<"$(jq -nc --arg p "$root/README.md" '{toolCall:{name:"edit_file",args:{Path:$p}}}')")" "{}"
assert_eq "cc build-css skip" "$("$css" <<<"$(jq -nc --arg p "$root/README.md" '{tool_name:"Edit",tool_input:{file_path:$p}}')")" ""

# --- Stop loop guards ---
assert_eq "agy stop continuationActive" "$("$stop" <<<'{"hookEventName":"Stop","continuationActive":true,"terminationReason":"NO_TOOL_CALL"}')" '{"decision":"stop"}'
assert_eq "agy stop ERROR" "$("$stop" <<<'{"hookEventName":"Stop","continuationActive":false,"terminationReason":"ERROR"}')" '{"decision":"stop"}'
assert_eq "cc stop_hook_active" "$("$stop" <<<'{"stop_hook_active":true}')" ""

if ((fail > 0)); then
  printf 'hook tests: %d passed, %d failed\n' "$pass" "$fail" >&2
  exit 1
fi
printf 'hook tests: %d passed\n' "$pass"
