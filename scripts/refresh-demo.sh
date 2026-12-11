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
"${PYTHON:-python3}" scripts/test-studio-live.py --screenshots "$tmp/demo"
cp "$tmp/demo/rule-composer.png" "$tmp/demo/studio-results.png" "$tmp/demo/delivery-flow.png" site/static/images/
"${PYTHON:-python3}" scripts/test-studio-guide.py --screenshots "$tmp/demo"
cp "$tmp/demo/overview.png" site/static/images/studio-overview.png
cp "$tmp/demo/guided-setup.png" site/static/images/studio-guided-setup.png
"${PYTHON:-python3}" scripts/test-studio-structure.py --screenshots "$tmp/demo"
cp "$tmp/demo/folder-structure.png" site/static/images/studio-folder-structure.png
"${PYTHON:-python3}" scripts/test-studio-workbench.py --screenshots "$tmp/demo"
cp "$tmp/demo/capabilities.png" site/static/images/studio-capabilities.png
cp "$tmp/demo/architecture-matrix.png" site/static/images/studio-architecture-matrix.png
