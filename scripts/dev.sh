#!/bin/sh
set -eu
.tools/tailwindcss -i internal/assets/input.css -o internal/assets/static/app.css --minify --watch=always &
css=$!
.tools/air -c .air.toml &
app=$!
trap 'kill "$css" "$app" 2>/dev/null || true' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
wait "$app"
