# Install GoGuardian

Choose one method below. Each installs the `guardgo` command. The Python wheels bundle the native executable.

## 🐍 Python and uv

**In a Python 3.11+ virtual environment**, install with pip.

```sh
python -m pip install goguardian
guardgo version
```

| Where you want the tool | Command | Run a check |
|---|---|---|
| In a uv project’s development dependencies | `uv add --dev goguardian` | `uv run guardgo check` |
| On your PATH with uv | `uv tool install goguardian` | `guardgo check` |
| For a single run with uv | `uvx goguardian version` | `uvx goguardian check` |
| In an isolated pipx environment | `pipx install goguardian` | `guardgo check` |

To reproduce this edition exactly, install `goguardian==1.2.1`. Its wheels target Linux x86-64 and ARM64 (glibc 2.17+ or musl 1.2+), macOS 13+ on Intel or Apple silicon, and Windows x64. Both `goguardian` and `guardgo` launch the checker. [PyPI package and files](https://pypi.org/project/goguardian/1.2.1/)

## 🧰 Go

With Go 1.23 or newer, run:

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.2.1
guardgo version
```

If the shell can't find the command, add the Go binary directory to PATH. On macOS or Linux, run `export PATH="$(go env GOPATH)/bin:$PATH"`. On Windows PowerShell, run `$env:Path += ";$(go env GOPATH)\bin"` for the session.

## 📦 Native downloads

Extract the archive for your machine. Put the directory containing `guardgo` (or `guardgo.exe` on Windows) on PATH.

| System | Architecture | Archive |
|---|---|---|
| macOS 13+ | Apple silicon | [Download tar.gz](https://github.com/UnicoLab/goguardian/releases/download/v1.2.1/guardgo-darwin-arm64.tar.gz) |
| macOS 13+ | Intel | [Download tar.gz](https://github.com/UnicoLab/goguardian/releases/download/v1.2.1/guardgo-darwin-amd64.tar.gz) |
| Windows | x64 | [Download zip](https://github.com/UnicoLab/goguardian/releases/download/v1.2.1/guardgo-windows-amd64.zip) |
| Linux | x86-64 | [Download tar.gz](https://github.com/UnicoLab/goguardian/releases/download/v1.2.1/guardgo-linux-amd64.tar.gz) |
| Linux | ARM64 | [Download tar.gz](https://github.com/UnicoLab/goguardian/releases/download/v1.2.1/guardgo-linux-arm64.tar.gz) |

**Verify a download.** With the GitHub CLI, check the provenance of the archive before running it.

```sh
gh attestation verify guardgo-darwin-arm64.tar.gz --repo UnicoLab/goguardian --source-ref refs/tags/v1.2.1
```

For a complete release, download all assets, verify `SHA256SUMS` with the same command, then run `shasum -a 256 -c SHA256SUMS` in that directory. GitHub provenance identifies the release workflow. The archives have no separate macOS notarization or Windows platform signature.

## Offline installation and Node.js

Download the matching wheel or the npm bundle from the [release files](https://github.com/UnicoLab/goguardian/releases/tag/v1.2.1). For example, on an Apple silicon Mac:

```sh
python -m pip install --no-index ./goguardian-1.2.1-py3-none-macosx_13_0_arm64.whl
```

With Node.js 18+, the npm archive contains all five native binaries.

```sh
npm install --offline --ignore-scripts ./unicolab-goguardian-1.2.1.tgz
npx --no-install guardgo version
```

The release also includes a checksum-pinned Homebrew formula. CI checks the formula’s syntax. Advanced code checks use the [language parser runtimes](NATIVE_ANALYSIS.md).

Open a project folder and run `guardgo check`. [Try a rule in Studio](WORKSPACES.md)
