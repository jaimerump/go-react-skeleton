#!/usr/bin/env bash
# Regenerate the committed OpenAPI spec at api/openapi.json from the Go API.
#   usage: scripts/gen-openapi.sh
#
# Code-first OpenAPI (ADR 0004): the Go code is the source of truth and huma
# generates the spec. This emits it via `go run ./cmd/api -dump-openapi`. Run it
# after changing API routes/types and commit the result; the CI drift check
# (#9) diffs a fresh run against the committed file.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root/api"
go run ./cmd/api -dump-openapi >openapi.json
echo "wrote api/openapi.json" >&2
