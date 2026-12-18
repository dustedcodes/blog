# shellcheck shell=bash
# Sourced (not executed) by build.sh and the Claude Code CSS hook: put the
# .nvmrc Node.js version on PATH when node is not already there, e.g. in a
# non-interactive shell or when nvm is lazy-loaded by the user's shell profile.

if ! command -v node >/dev/null 2>&1; then
  export NVM_DIR="${NVM_DIR:-$HOME/.nvm}"
  for _nvm_sh in "$NVM_DIR/nvm.sh" /opt/homebrew/opt/nvm/nvm.sh /usr/local/opt/nvm/nvm.sh; do
    if [[ -s "$_nvm_sh" ]]; then
      set +u
      # shellcheck disable=SC1090
      . "$_nvm_sh" --no-use
      nvm use --silent >/dev/null
      set -u
      break
    fi
  done
  unset _nvm_sh
fi

if ! command -v npm >/dev/null 2>&1; then
  echo "npm not found: install Node.js $(cat .nvmrc 2>/dev/null) (see .nvmrc)" >&2
  return 1
fi
