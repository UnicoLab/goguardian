#!/usr/bin/env bash
# Install the pinned Linux x64 Pages renderer into an Actions temp directory.
set -euo pipefail
version=0.167.0
dir="$RUNNER_TEMP/hugo-$version"
mkdir -p "$dir"
cd "$dir"
curl --fail --location --retry 3 "https://github.com/gohugoio/hugo/releases/download/v$version/hugo_extended_${version}_linux-amd64.tar.gz" -o hugo.tgz
echo '0163f5c3deddac1f494a1629ddc40c65d18de9d5794facd98f7f96ac2c7d8957  hugo.tgz' | sha256sum --check
tar -xzf hugo.tgz hugo
echo "$dir" >> "$GITHUB_PATH"
./hugo version
