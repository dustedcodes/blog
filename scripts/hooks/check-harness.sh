#!/usr/bin/env bash
# Shared by local builds, CI and the Stop hook.
set -euo pipefail
cd "$(dirname "$0")/../.."

shell_scripts=(build.sh scripts/use-node.sh scripts/hooks/*.sh)
for script in "${shell_scripts[@]}"; do
  bash -n "$script"
done
if [[ -n "${CI:-}" ]] || command -v shellcheck >/dev/null 2>&1; then
  shellcheck -x "${shell_scripts[@]}"
fi
jq empty .claude/settings.json .agents/skills.json .agents/hooks.json .codex/hooks.json .mcp.json
./scripts/hooks/test-hooks.sh

# Include nested instructions at any depth, even before staging.
while IFS= read -r -d '' file; do
  [[ -f "$file" ]] || continue
  if (( $(wc -c <"$file") > 24000 )); then
    echo "$file exceeds Antigravity's 24,000-byte limit" >&2
    exit 1
  fi
done < <(find . \( -name .git -o -name node_modules \) -prune -o -name AGENTS.md -print0)
