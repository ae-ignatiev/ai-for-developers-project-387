#!/usr/bin/env bash
set -euo pipefail

# Keep local experiments out of the existing tracked-file gates.
files="$(mktemp)"
trap 'rm -f -- "$files"' EXIT
git ls-files -z > "$files"
hk check --files0-from "$files"
