#!/usr/bin/env bash
set -euo pipefail

outputs=(api/openapi.json web/src/api.generated.ts)
for file in "${outputs[@]}"; do
  if ! git ls-files --error-unmatch -- "$file" >/dev/null 2>&1; then
    echo "Generated output must be tracked: $file. Run mise run generate, then git add." >&2
    exit 1
  fi
done

temporary="$(mktemp -d)"
trap 'rm -rf -- "$temporary"' EXIT
bash scripts/generate.sh "$temporary"
for file in "${outputs[@]}"; do
  if ! diff -u "$file" "$temporary/$file"; then
    echo "Stale generated output: $file. Run mise run generate." >&2
    exit 1
  fi
done
