#!/usr/bin/env bash
# Generate ./.env for the local-dev stack. Two modes, chosen automatically:
#
#   1. Shared secrets (recommended): if ~/.go-react-skeleton/.env exists, copy
#      it (one real secrets file outside any checkout, shared across worktrees).
#   2. Template render: otherwise read .env.template and substitute each
#      {{VAR}} with the same-named shell env var.
#
# It WARNS but NEVER FAILS: a missing shell var is left as a literal
# {{PLACEHOLDER}} and reported, so a first run always produces a usable .env.
set -uo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

shared="$HOME/.go-react-skeleton/.env"
template=".env.template"
out=".env"

if [[ -f "$shared" ]]; then
  if [[ -f "$out" ]] && cmp -s "$shared" "$out"; then
    echo "✓ .env already up to date with $shared"
  else
    cp "$shared" "$out"
    echo "✓ .env copied from $shared"
  fi
  exit 0
fi

if [[ ! -f "$template" ]]; then
  echo "⚠ no $shared and no $template — nothing to generate" >&2
  exit 0
fi

missing=()
while IFS= read -r line || [[ -n "$line" ]]; do
  # Substitute every {{VAR}} on the line. Unset vars are temporarily marked
  # (bytes \001/\002) so the regex loop terminates, then restored as literals.
  while [[ "$line" =~ \{\{([A-Za-z_][A-Za-z0-9_]*)\}\} ]]; do
    var="${BASH_REMATCH[1]}"
    token="{{${var}}}"
    if [[ -n "${!var:-}" ]]; then
      line="${line//"$token"/${!var}}"
    else
      missing+=("$var")
      line="${line//"$token"/$'\001'${var}$'\002'}"
    fi
  done
  open_br='{{'; close_br='}}'
  line="${line//$'\001'/$open_br}"
  line="${line//$'\002'/$close_br}"
  printf '%s\n' "$line"
done < "$template" > "$out"

echo "✓ .env rendered from $template"
if [[ ${#missing[@]} -gt 0 ]]; then
  uniq_missing="$(printf '%s\n' "${missing[@]}" | sort -u | xargs)"
  echo "⚠ left as literal {{...}} (shell var unset): $uniq_missing" >&2
fi
exit 0
