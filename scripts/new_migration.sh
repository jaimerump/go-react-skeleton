#!/usr/bin/env bash
# Create a new sequential goose SQL migration in api/migrations/.
#   usage: scripts/new_migration.sh "<message>"
#
# Wraps `goose -s create "<message>" sql` (the -s flag picks the next sequential
# NNNNN number). goose only sees migrations already on disk, so re-check the
# number before merging (see docs/processes/github-hygiene.md).
set -euo pipefail

# Keep this in sync with the goose version installed in the Dockerfile.
GOOSE_VERSION="${GOOSE_VERSION:-v3.30.2}"

if [[ $# -lt 1 || -z "${1// }" ]]; then
  echo "usage: $0 \"<message>\"" >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

go run "github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}" \
  -s -dir "$repo_root/api/migrations" create "$1" sql
