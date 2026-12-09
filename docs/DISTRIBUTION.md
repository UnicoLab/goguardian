# Install GoGuardian

You need one program, named `guardgo`. Choose the instructions that match your machine.

## If you have Go 1.23 or newer

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.1.1
guardgo version
```

You should see **1.1.1**. If your terminal says “command not found”, add the Go bin directory to PATH. On macOS or Linux, run `export PATH="$(go env GOPATH)/bin:$PATH"`. On Windows PowerShell, run `$env:Path += ";$(go env GOPATH)\bin"` for this session.

## If you don’t have Go

Download the archive for your machine. Extract it and put the directory containing `guardgo` (on Windows, `guardgo.exe`) on your PATH.

| Your machine | Download |
|---|---|
| Mac with Apple silicon | [macOS ARM64](https://github.com/UnicoLab/goguardian/releases/download/v1.1.1/guardgo-darwin-arm64.tar.gz) |
| Mac with Intel | [macOS Intel](https://github.com/UnicoLab/goguardian/releases/download/v1.1.1/guardgo-darwin-amd64.tar.gz) |
| Windows with Intel or AMD | [Windows x64](https://github.com/UnicoLab/goguardian/releases/download/v1.1.1/guardgo-windows-amd64.zip) |
| Linux with Intel or AMD | [Linux x64](https://github.com/UnicoLab/goguardian/releases/download/v1.1.1/guardgo-linux-amd64.tar.gz) |
| Linux on ARM64 | [Linux ARM64](https://github.com/UnicoLab/goguardian/releases/download/v1.1.1/guardgo-linux-arm64.tar.gz) |

**Ready?** Open a terminal in your project and run `guardgo check`.

## Verify a download

With the GitHub CLI installed, verify the release provenance before running the binary. For the Apple silicon archive:

```sh
gh attestation verify guardgo-darwin-arm64.tar.gz --repo UnicoLab/goguardian --source-ref refs/tags/v1.1.1
```

For all files, download the [complete release](https://github.com/UnicoLab/goguardian/releases/tag/v1.1.1) into one directory, verify `SHA256SUMS` with the same command, then run `shasum -a 256 -c SHA256SUMS`. GitHub provenance is separate from macOS notarization and Windows platform signing.

## Other package formats

The same release contains Python 3.11+ wheels, an npm bundle for Node 18+, and a Homebrew formula. These are downloadable files on GitHub. For example, after downloading the matching file:

```sh
python3 -m pip install --no-index ./goguardian-1.1.1-py3-none-macosx_11_0_arm64.whl
```

```sh
npm install --offline --ignore-scripts ./unicolab-goguardian-1.1.1.tgz
npx --no-install guardgo version
```

Both wrappers expose `guardgo` and `goguardian`. The npm bundle contains all five native binaries. The Homebrew formula is syntax-checked. A public tap, registry release, and full Homebrew installation are outside these tests.

Advanced Python and TypeScript rules may need [parser runtimes](NATIVE_ANALYSIS.md). You can do your first file check without them.
