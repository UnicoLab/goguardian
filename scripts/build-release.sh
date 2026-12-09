#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64; do
  os=${target%/*}; arch=${target#*/}; suffix=""
  if [[ "$os" == windows ]]; then suffix=.exe; fi
  echo "Building ${os}/${arch}"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
    -o "dist/guardgo-${os}-${arch}${suffix}" ./cmd/guardgo
done
(
  cd dist
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum guardgo-* > SHA256SUMS
  else
    shasum -a 256 guardgo-* > SHA256SUMS
  fi
)
