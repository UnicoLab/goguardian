# Installation and distribution

The executable is `guardgo`; the Python and npm distributions also expose `goguardian`. All wrappers run the same Go engine. Native adapters for Python and TypeScript still require trusted Python/Node/TypeScript installations; the binary itself does not require Go or a model for ordinary checks.

## Source and native binaries

From the updated documentation Git bundle: `git clone --branch main goguardian-v1.0.0-rc.4-docs.bundle goguardian`, then `cd goguardian && make install`. Add `$(go env GOPATH)/bin` to PATH. For Apple Silicon macOS use `guardgo-darwin-arm64.tar.gz`:

```sh
mkdir -p "$HOME/.local/bin"
tar -xzf guardgo-darwin-arm64.tar.gz -C "$HOME/.local/bin"
chmod +x "$HOME/.local/bin/guardgo"
export PATH="$HOME/.local/bin:$PATH"
guardgo version
```

For other supported platforms choose darwin/amd64, linux/amd64, linux/arm64 or windows/amd64. On Windows extract the zip and add the folder to PATH. Cross-compiled binaries are not runtime-tested here outside Linux AMD64. macOS Gatekeeper may require your organization's own notarization/signing policy; Ed25519 artifact signatures are not platform code signing.

## Private GitHub / Go / pre-commit

After creating the private repo and tag (see [PUBLISH_PRIVATE.md](PUBLISH_PRIVATE.md)):

```sh
gh auth setup-git
GOPRIVATE='github.com/UnicoLab/*' go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.0.0-rc.4
```

Pre-commit configuration (requires repo authentication and committed policy):

```yaml
repos:
  - repo: https://github.com/UnicoLab/goguardian
    rev: v1.0.0-rc.4
    hooks:
      - id: guardgo
```

The hook manifest uses a Go hook environment and evaluates staged files with the policy from HEAD. For a pinned independent gate use CI with immutable SHAs. For binary-only installation use `integrations/pre-commit.local.yaml` and the installed command.

## Python (`pip`, `uv`)

Choose the correct platform wheel, e.g. Apple Silicon:

```sh
uv tool install ./goguardian-1.0.0rc4-py3-none-macosx_11_0_arm64.whl
# or pip install in a virtualenv
python -m pip install ./goguardian-1.0.0rc4-py3-none-macosx_11_0_arm64.whl
guardgo version
```

Five wheels built with standard metadata, platform tags and RECORD hashes, no runtime Python package dependencies. Local pip installation tested on Linux AMD64. Private package index uploads are a separate authorized operation; no public PyPI release exists. The Linux tags are native platform tags, not an audited manylinux portability claim.

## npm

```sh
npm install -D ./unicolab-goguardian-1.0.0-rc.4.tgz
npx --no-install guardgo version
# or a global install from the same private tarball
npm install -g ./unicolab-goguardian-1.0.0-rc.4.tgz
```

The npm tarball bundles five binaries, with a JS launcher choosing OS/architecture. No postinstall downloads/scripts. Local npm installation tested offline on Linux AMD64. Package scope `@unicolab/goguardian`, restricted publish config. Private registry publication requires owner authentication and name availability; no automatic publication.

## Homebrew

`dist/guardgo.rb` is a generated formula with per-platform archive hashes. The default URLs point to the proposed private GitHub release. Private GitHub assets may require a separate authenticated download strategy. To use local release assets, regenerate the formula from a release checkout and its complete `dist` artifacts:

```sh
python3 scripts/package-release.py --asset-base "file://$(pwd)/dist"
brew install --formula ./dist/guardgo.rb
```

Formula syntax tested with Ruby only; actual `brew` install not exercised. A private tap and appropriate artifact access are needed for `brew install unicolab/tap/guardgo`.

## Docker

The multi-stage `Dockerfile` builds the Go binary and includes Git, Python and pinned TypeScript. It uses a nonroot runtime; review base image versions/digests and permissions before production. It is a recipe, not a published/tested container image.

```sh
docker build -t goguardian:1.0.0-rc.4 .
docker run --rm --network none --read-only --tmpfs /tmp:rw,nosuid,nodev \
  -v /absolute/path/to/repo:/workspace:ro goguardian:1.0.0-rc.4 inspect --deep
```

For private repo `.git` metadata or linked worktrees, mount only a safe complete clone with readable files. Use `--head` and trusted policy SHA for CI. Do not give the guard Docker socket or credentials for ordinary analysis. Container isolation is not a substitute for trusted parser selection.

## Signed private releases

`make packages` builds release artifacts and a `SHA256SUMS` manifest. All listed files must be present in the selected directory for full verification. The signer needs an independent key stored outside candidate control; use a different key from task acceptance.

```sh
guardgo keygen --key /secure/release-private.key > /secure/release-public.key
guardgo release-sign --dir dist --key /secure/release-private.key
guardgo release-verify --dir dist --key /secure/release-public.key
```

Verify the public key through an independent trusted channel, and use an already trusted verifier. A signature distributed with an untrusted public key is not publisher authentication. Manifest signatures are domain-separated; verification checks every listed artifact hash and rejects traversal, symlinks, duplicate names, tampering and missing assets. Only consume assets listed in the signed manifest. Pin the expected version/tag to prevent rollback. No OS-level code-signing certificate is included.

The manually dispatched GitHub release workflow builds/tests the protected tag, uploads artifacts to a separate protected `release-signing` job, signs with `RELEASE_ED25519_PRIVATE_KEY` (secret) and verifies using `RELEASE_ED25519_PUBLIC_KEY` (variable), then creates a **draft** release. Configure environment reviewers and tag rules, pin action versions/digests and review workflow source before enabling. Never expose signing credentials to PR jobs or candidate code. The workflow is not deployed or exercised here; public registry publishing is deliberately not automatic.
