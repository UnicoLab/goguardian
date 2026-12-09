# Install and verify GoGuardian

Choose a download from [GoGuardian v1.0.0](https://github.com/UnicoLab/goguardian/releases/tag/v1.0.0). Each format runs the same `guardgo` executable. The native binary includes the browser editor and terminal workspace. Python and TypeScript analysis additionally need [trusted parser runtimes](NATIVE_ANALYSIS.md).

## Native installation

| Platform | Download |
|---|---|
| macOS, Apple Silicon | `guardgo-darwin-arm64.tar.gz` |
| macOS, Intel | `guardgo-darwin-amd64.tar.gz` |
| Linux, x86-64 | `guardgo-linux-amd64.tar.gz` |
| Linux, ARM64 | `guardgo-linux-arm64.tar.gz` |
| Windows, x86-64 | `guardgo-windows-amd64.zip` |

For example, on Apple Silicon with GitHub CLI installed:

```sh
gh release download v1.0.0 -R UnicoLab/goguardian -p guardgo-darwin-arm64.tar.gz
gh attestation verify guardgo-darwin-arm64.tar.gz --repo UnicoLab/goguardian --source-ref refs/tags/v1.0.0
mkdir -p "$HOME/.local/bin"
tar -xzf guardgo-darwin-arm64.tar.gz -C "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
guardgo version
```

On Windows, extract the zip and add the directory containing `guardgo.exe` to PATH. Check the version in a new terminal. GitHub provenance is separate from macOS notarization and Windows platform signing.

## Go installation

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.0.0
export PATH="$(go env GOPATH)/bin:$PATH"
guardgo version
```

Go 1.23+ is required for a source build. The prebuilt binary runs without a Go installation.

## Python, npm and Homebrew

Download the wheel matching your platform. Python 3.11+ can install it locally, for example on Apple Silicon:

```sh
python3 -m pip install --no-index ./goguardian-1.0.0-py3-none-macosx_11_0_arm64.whl
```

For Node 18+, download the npm tarball and run:

```sh
npm install --offline --ignore-scripts ./unicolab-goguardian-1.0.0.tgz
npx --no-install guardgo version
```

Both wrappers expose `guardgo` and `goguardian`. The npm package includes all five binaries and downloads nothing at install time. Wheels use native platform tags. These files are distributed on GitHub Releases. There is no public npm or PyPI registry release.

The downloadable `guardgo.rb` Homebrew formula contains platform-specific URLs and checksums. Its syntax is checked during packaging. A Homebrew tap and a full formula installation are outside the release tests. The Dockerfile is a build recipe for your own image.

## Verify the release

The release workflow verifies `SHA256SUMS`, then creates GitHub artifact attestations for the manifest and every attached package. With an up-to-date GitHub CLI, verify the artifact **before running it**. For a full local copy:

```sh
mkdir goguardian-release && cd goguardian-release
gh release download v1.0.0 --repo UnicoLab/goguardian
gh attestation verify SHA256SUMS --repo UnicoLab/goguardian --source-ref refs/tags/v1.0.0
shasum -a 256 -c SHA256SUMS
```

The CLI also supports `release-sign` and `release-verify` for operators who maintain their own Ed25519 signing keys. The official GitHub release uses the attestation command above. Task acceptance signatures are a separate feature.
