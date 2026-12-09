# Maintain the documentation and release pipeline

The public site is [GoGuardian documentation](https://unicolab.github.io/goguardian/). Hugo Extended 0.167.0 renders the site with Hextra. The theme is pinned in `site/go.mod` and `site/go.sum`. The published search index, scripts and images are served with the site.

## Preview a documentation change

From the repository root with Git, Go and Hugo Extended installed:

```sh
make docs-lint docs-test
tmp=$(mktemp -d)
make docs-prepare DOCS_OUT="$tmp/site"
hugo server --source "$tmp/site" --bind 127.0.0.1 --port 1313
```

Open `http://localhost:1313/`. Repeat the preparation in a new directory after editing the original source. Reference pages live under `docs/`. Register each public reference in `site/references.json`. Onboarding and navigation live in `site/content/`. Update the demonstration only from the synthetic fixture with `make refresh-demo` after installing the browser-test prerequisites (`python -m pip install -r scripts/requirements-browser.txt` and `python -m playwright install chromium --only-shell`).

## Register a documentation version

The root and every existing `/latest/` HTML page redirect to the release selected in `site/versions.json`. Permanent URLs live under `/versions/<version>/`. The builder resolves each `docs/<version>` tag, checks its commit against the catalog and renders the Markdown and theme at that exact commit. An edited or missing tag fails the build.

1. Commit the reviewed documentation source. Create and push a new annotated documentation tag, for example `git tag -a docs/v1.1.0 -m 'Documentation for v1.1.0'` followed by `git push origin refs/tags/docs/v1.1.0`.
2. Run `git rev-parse 'refs/tags/docs/v1.1.0^{commit}'`. Add an entry with `version`, `ref` and that full `commit` to `site/versions.json`. Set `latest` to the version you want readers to see. Keep older entries.
3. Open a pull request with the catalog update. The Documentation workflow renders the working tree and the pinned catalog, and checks their links and assets under a project URL prefix. Merging to `main` deploys the catalog to the configured GitHub Pages site.

Use a new docs identifier, such as `v1.0.0-docs.1`, for corrections to a published snapshot. Keep the existing tag fixed. A manual run of the Documentation workflow on `main` redeploys the selected catalog. PR builds cannot deploy.

## Cut a CLI release

1. Update the CLI version in `cmd/guardgo/main.go` and the package version in `packaging/npm/package.json`. Update `docs/RELEASE.md`, the download links and the installation examples. Run the tests and merge to `main`.
2. Tag the reviewed commit on main. For example, `git tag -a v1.1.0 -m 'GoGuardian 1.1.0'` followed by `git push origin refs/tags/v1.1.0`.
3. The Release workflow checks that the tag matches both versions and belongs to the history of main. It reruns CI, builds five native targets, assembles the packages, and checks installation of the archive, wheel and npm package on Linux, macOS and Windows.
4. The publication job verifies the manifest, generates GitHub provenance, uploads to a draft release and then publishes it. Release candidates with tags ending in `-rc.N` are marked as prereleases. No long-lived signing secret or public package registry credential is required.
5. Check the [release assets](https://github.com/UnicoLab/goguardian/releases), use the [download verification procedure](DISTRIBUTION.md) and register the docs snapshot for the new version.

A failed build or install job prevents publication. Inspect a draft left by an interrupted upload before continuing. Published releases are never replaced automatically. The CLI's Ed25519 commands remain available for independent distribution channels.

## CI boundaries

PR jobs run with read-only repository access. The Pages deployment has Pages and OIDC permissions. The release publication job receives write and attestation permissions only after the package checks pass. The local-model smoke test is optional and runs only when a maintainer supplies a local endpoint and installed models. The default CI suite uses protocol fixtures.
