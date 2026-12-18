#!/usr/bin/env bash
# Source ./.env and exec a command with it in the environment.
#   usage: scripts/run-with-env.sh <command> [args...]
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [[ $# -eq 0 ]]; then
  echo "usage: $0 <command> [args...]" >&2
  exit 2
fi

if [[ -f "$repo_root/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$repo_root/.env"
  set +a
else
  echo "⚠ $repo_root/.env not found — run scripts/generate-env.sh first" >&2
fi

exec "$@"
