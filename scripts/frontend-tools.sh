#!/bin/sh
set -eu
mkdir -p .tools internal/assets/static
case "$(uname -s)" in Darwin) os=macos;; Linux) os=linux;; *) echo 'Unsupported operating system' >&2; exit 1;; esac
case "$(uname -m)" in arm64|aarch64) arch=arm64;; x86_64) arch=x64;; *) echo 'Unsupported architecture' >&2; exit 1;; esac
curl -fsSL --retry 3 "https://github.com/tailwindlabs/tailwindcss/releases/download/v4.3.5/tailwindcss-$os-$arch" -o .tools/tailwindcss
chmod +x .tools/tailwindcss
curl -fsSL --retry 3 https://raw.githubusercontent.com/bigskysoftware/htmx/v4.0.2/dist/htmx.min.js -o internal/assets/static/htmx.min.js
curl -fsSL --retry 3 https://raw.githubusercontent.com/bigskysoftware/htmx/v4.0.2/LICENSE -o internal/assets/static/htmx.LICENSE
curl -fsSL --retry 3 https://raw.githubusercontent.com/tailwindlabs/tailwindcss/v4.3.5/LICENSE -o internal/assets/static/tailwind.LICENSE
