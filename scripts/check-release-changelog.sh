#!/usr/bin/env bash
# Release Please emits two consecutive blank lines between sections.
exec rumdl check --no-cache --deny-config-warnings --config 'MD012.maximum = 2' "$@"
