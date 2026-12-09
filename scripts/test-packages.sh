#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root=$(pwd -P)
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
version=$(./bin/guardgo version)
python3 -m venv "$tmp/venv"
"$tmp/venv/bin/python" -m pip install --no-index --no-deps "$root"/dist/*-linux_x86_64.whl
[[ $("$tmp/venv/bin/guardgo" version) == "$version" ]]
[[ $("$tmp/venv/bin/goguardian" version) == "$version" ]]
mkdir "$tmp/npm"
(
  cd "$tmp/npm"
  npm install --offline --ignore-scripts --no-audit --no-fund "$root"/dist/unicolab-goguardian-*.tgz
  [[ $(./node_modules/.bin/guardgo version) == "$version" ]]
  [[ $(./node_modules/.bin/goguardian version) == "$version" ]]
)
if command -v ruby >/dev/null; then ruby -c dist/guardgo.rb; fi
printf 'Wheel and npm offline install verified: %s\n' "$version"
