#!/usr/bin/env bash
# Publish only the two controlled synthetic HTML examples and their screenshots.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
make build
./scripts/demo-ux.sh "$tmp/demo"
"${PYTHON:-python3}" scripts/test-ux-browser.py "$tmp/demo"
for example in policy-studio validation-cockpit; do
  cp "$tmp/demo/$example.html" site/static/demo/
  cp "$tmp/demo/$example-preview.png" site/static/images/
done
