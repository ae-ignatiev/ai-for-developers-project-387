#!/usr/bin/env bash
set -euo pipefail

# An alternate destination lets CI compare generated output without rewriting it.
output="${1:-$PWD}"
mkdir -p "$output/api" "$output/web/src"
tsp compile api/main.tsp \
  --option "@typespec/openapi3.emitter-output-dir=$output/api"
openapi-typescript "$output/api/openapi.json" \
  -o "$output/web/src/api.generated.ts"
