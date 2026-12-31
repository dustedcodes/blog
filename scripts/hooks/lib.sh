# shellcheck shell=bash
# Shared helpers sourced by hook scripts under scripts/hooks/.
# Keep compatible with macOS bash 3.2 and `shellcheck -x`.

# canonicalize_rel <root> <path>
# Resolve symlinks on existing ancestors and collapse ".", "..", and redundant
# slashes (works even when the target file does not exist yet and under bash 3.2).
# Prints a path relative to <root> when inside <root>, or the normalized absolute path.
canonicalize_rel() {
  local root="$1"
  local p="$2"
  [[ -z "$p" ]] && return 0

  if [[ "$p" != /* ]]; then
    p="$root/$p"
  fi

  local dir="$p"
  local tail=""
  while [[ ! -e "$dir" && ! -L "$dir" && "$dir" != "/" ]]; do
    tail="/${dir##*/}${tail}"
    dir="${dir%/*}"
    [[ -z "$dir" ]] && dir="/"
  done

  if [[ -L "$dir" ]] && command -v realpath >/dev/null 2>&1; then
    dir=$(realpath "$dir" 2>/dev/null || printf '%s' "$dir")
  elif [[ -d "$dir" ]]; then
    dir=$(cd -P "$dir" 2>/dev/null && pwd -P || printf '%s' "$dir")
  elif [[ -e "$dir" ]]; then
    local parent="${dir%/*}"
    [[ -z "$parent" ]] && parent="/"
    parent=$(cd -P "$parent" 2>/dev/null && pwd -P || printf '%s' "$parent")
    dir="${parent%/}/${dir##*/}"
  fi

  p="${dir%/}${tail}"

  local -a raw=()
  local -a parts=()
  local seg
  local IFS='/'
  read -r -a raw <<<"$p"
  if ((${#raw[@]} > 0)); then
    for seg in "${raw[@]}"; do
      case "$seg" in
        "" | ".") ;;
        "..")
          if ((${#parts[@]} > 0)); then
            unset 'parts[${#parts[@]}-1]'
          fi
          ;;
        *) parts+=("$seg") ;;
      esac
    done
  fi

  local norm="/"
  if ((${#parts[@]} > 0)); then
    norm="/${parts[*]}"
  fi

  local real_root
  real_root=$(cd -P "$root" && pwd -P)
  if [[ "$norm" == "$real_root" ]]; then
    printf '.'
  elif [[ "$norm" == "$real_root"/* ]]; then
    printf '%s' "${norm#"$real_root"/}"
  else
    printf '%s' "$norm"
  fi
}

# is_env_file <basename>
# Returns 0 for .env, .envrc, and .env.* secret files (excluding template examples).
is_env_file() {
  case "$1" in
    .env.example | .env.sample | .env.template) return 1 ;;
    .env | .envrc | .env.*) return 0 ;;
    *) return 1 ;;
  esac
}

# is_guard_file <repo-relative-path>
# Returns 0 when editing a repository agent guardrail/hook configuration file.
is_guard_file() {
  case "$1" in
    .codex/* | .mcp.json | .agents/skills | .claude/settings.json | .agents/hooks.json | .agents/skills.json | scripts/hooks/*) return 0 ;;
    *) return 1 ;;
  esac
}

# cmd_has_forbidden <cmd> <cmd_regex>
# Matches a forbidden invocation at command start, after shell separators,
# after common wrappers (sudo/command/exec/nohup/nice), or inside sh/bash/zsh -c.
cmd_has_forbidden() {
  local cmd="$1"
  local pattern="$2"
  local prefix='(^|[;&|`(]|&&|\|\||\$[(])[[:space:]]*((sudo|command|exec|nohup|nice)[[:space:]]+)*((ba|z|da)?sh[[:space:]]+-[a-zA-Z]*c[[:space:]]+['"'"'"]?[[:space:]]*)?'
  grep -Eq "${prefix}${pattern}" <<<"$cmd"
}

# cmd_has_env_access <cmd>
# Returns 0 if <cmd> references .env/.envrc/.env.* (excluding .env.example/sample/template)
# or dumps environment variables (bare env/printenv/set, export -p, printenv of secret vars).
cmd_has_env_access() {
  local cmd="$1"
  local sanitized
  sanitized=$(sed -E 's/\.env\.(example|sample|template)([^[:alnum:]_.-]|$)/_ENV_TEMPLATE_\2/g' <<<"$cmd")
  if grep -Eq '(^|[[:space:]'"'"'"<(/=])\.env(\.[^[:space:]'"'"'">;|&)]+|rc)?($|[[:space:]'"'"'">;|&)*?])' <<<"$sanitized"; then
    return 0
  fi
  if cmd_has_forbidden "$cmd" 'env([[:space:]]*($|[;&|)`]))'; then
    return 0
  fi
  if cmd_has_forbidden "$cmd" 'set([[:space:]]*($|[;&|)`]))'; then
    return 0
  fi
  if cmd_has_forbidden "$cmd" '(export|declare|typeset)[[:space:]]+-[a-zA-Z]*p([[:space:]]|$)'; then
    return 0
  fi
  local prefix='(^|[;&|`(]|&&|\|\||\$[(])[[:space:]]*((sudo|command|exec|nohup|nice)[[:space:]]+)*((ba|z|da)?sh[[:space:]]+-[a-zA-Z]*c[[:space:]]+['"'"'"]?[[:space:]]*)?'
  if grep -Eiq "${prefix}printenv([[:space:]]*($|[;&|)\`])|[[:space:]].*(DATABASE_URL|SECRET|TOKEN|PASSWORD|PASSWD|API_KEY|AUTH|COOKIE))" <<<"$cmd"; then
    return 0
  fi
  return 1
}

# sha256_stdin / sha256_file <file>
sha256_stdin() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 | awk '{print $1}'
  else
    sha256sum | awk '{print $1}'
  fi
}

sha256_file() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    sha256sum "$1" | awk '{print $1}'
  fi
}

# stop_cache_fingerprint <root> <git_status_output> <watched_paths...>
# Computes a SHA-256 fingerprint over tracked diffs and untracked file contents
# so stop-check.sh can skip redundant re-runs on an unchanged dirty tree.
stop_cache_fingerprint() {
  local root="$1"
  local status_out="$2"
  shift 2
  {
    printf '%s\n' "$status_out"
    git -C "$root" diff HEAD -- "$@" 2>/dev/null || true
    local line file
    while IFS= read -r line; do
      [[ -z "$line" ]] && continue
      file="${line:3}"
      file="${file##* -> }"
      file="${file%\"}"
      file="${file#\"}"
      if [[ -f "$root/$file" ]]; then
        printf 'FILE:%s\n' "$file"
        sha256_file "$root/$file"
      fi
    done <<<"$status_out"
  } | sha256_stdin
}

# Emit one path per edit. Codex sends the full patch, including rename targets.
edit_paths() {
  jq -r '
    if .tool_name == "apply_patch" then
      .cwd as $cwd | (.tool_input.command // "") | split("\n")[]
      | select(test("^\\s*\\*\\*\\* (Add File|Update File|Delete File|Move to): "))
      | sub("^\\s*\\*\\*\\* [^:]+: "; "") | sub("\r$"; "")
      | if startswith("/") or ($cwd == null) then . else $cwd + "/" + . end
    else
      .tool_response.filePath // .tool_input.file_path // .toolCall.args.Path //
      .toolCall.args.AbsolutePath // .toolCall.args.TargetFile // empty
    end'
}
