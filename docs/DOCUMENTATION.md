# Maintain the documentation and release pipeline

## 🗺️ Where to edit

| Change | Source |
|---|---|
| Homepage, tutorial, section navigation | `site/content/` and `site/layouts/_shortcodes/` |
| Guides shared by GitHub and the documentation site | `docs/`. Register the source, public path and title in `site/references.json`. |
| Product screenshots and interactive samples | `site/static/`. Regenerate from the synthetic fixtures with `make refresh-demo`. |
| Published editions and the `latest` alias | `site/versions.json` and the annotated `docs/<version>` tags. |

The site uses Hugo Extended 0.167.0 with Hextra pinned in `site/go.mod`. The search index, images, scripts and sample editor are served with the [documentation](https://unicolab.github.io/goguardian/).

## Preview a documentation change

From the repository root with Git, Go and the pinned Hugo Extended installed:

```sh
make docs-lint docs-test
tmp=$(mktemp -d)
make docs-prepare DOCS_OUT="$tmp/site"
hugo server --source "$tmp/site" --bind 127.0.0.1 --port 1313
```

Open `http://localhost:1313/`. Prepare a fresh directory after editing the original source. Links to other guides are rewritten to the matching edition. Reference screenshots under `site/static/images/` resolve to the image shipped in that edition.

For the generated examples and browser checks, install `scripts/requirements-browser.txt` into a virtual environment and run `python -m playwright install chromium --only-shell`. [What the documentation checks cover](DOCS_TEST_REPORT.md)

## Register a documentation version

1. **Commit the reviewed docs.** Create an annotated tag on that commit, for example `git tag -a docs/vX.Y.Z -m 'Documentation for vX.Y.Z'`. Push that documentation tag.
2. **Pin the source.** Run `git rev-parse 'refs/tags/docs/vX.Y.Z^{commit}'`. Add the version, ref and full commit to `site/versions.json` and set `latest` to the new edition.
3. **Merge the catalog PR.** CI renders both the proposed content and the full pinned catalog. Merging to `main` deploys the site. Check the versioned URL and a deep link under `/latest/`.

Replace `X.Y.Z` with the real release number. Published versions have permanent URLs under `/versions/<version>/`. Corrections to a published snapshot need a new documentation identifier, such as `v1.2.1-docs.1`. The builder checks tags against their recorded commits.

## Cut a CLI release

| Stage | What to do or verify |
|---|---|
| Prepare | Update `cmd/guardgo/main.go`, `packaging/npm/package.json`, release notes, download links and installation examples. Run the tests and merge to `main`. |
| Tag | Create an annotated `vX.Y.Z` tag on the reviewed merge commit and push it. |
| Build and install | The Release workflow verifies version parity and ancestry, reruns CI and assembles the five native targets. Installation jobs cover the native archive, wheel and npm bundle. |
| Publish to GitHub | The publish job verifies SHA-256 checksums, generates provenance, uploads to a draft and publishes the release with its notes. `-rc.N` tags produce prereleases. |
| Publish to PyPI | A separate job uploads the verified wheels to `goguardian` using the repository Actions secret `PYPI_TOKEN`. It checks every public filename and digest against the GitHub release. |
| Verify as a user | In a clean environment install `goguardian==X.Y.Z` from PyPI, run `guardgo version`, and follow the [download verification procedure](DISTRIBUTION.md). |

The release job needs a PyPI token authorized for the project. Its value belongs in GitHub Actions secrets. For an interrupted PyPI upload, rerun the failed job on the original release run. It uses the original artifacts, skips already uploaded filenames, and verifies the entire set of hashes. Inspect any draft left by an interrupted GitHub upload before continuing.

PR builds run with read-only repository access. The tag publication job holds GitHub release and attestation permissions. The separate PyPI step receives the package publishing token. The local-model smoke test runs against a maintainer-supplied loopback endpoint and installed models. Default CI uses protocol fixtures.
