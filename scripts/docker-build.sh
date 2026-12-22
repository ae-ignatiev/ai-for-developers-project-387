#!/usr/bin/env bash
set -euo pipefail

image="${1:-registratura:local}"
docker build --tag "$image" .
