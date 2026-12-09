# Documentation site and release versioning

GoGuardian uses **Hugo + Hextra**, with a small standard-library Go maintainer tool, instead of MkDocs/Mike. The site source is Markdown, Hugo templates and CSS. No Python or Node build runtime is required for the documentation site; Hugo and the Go module toolchain are separate from the installed `guardgo` engine. Hextra is pinned in `site/go.mod` (v0.13.0); CI selects Hugo extended 0.167.0. The first build needs access to the Go module registry/checksum database; review and commit the resulting `site/go.sum` when updating the theme (a local prepared copy can be used to obtain it). The theme's browser search is enabled; its pinned FlexSearch runtime may be loaded from a CDN unless mirrored via Hextra's local asset configuration. No analytics are configured. The offline product reports remain independent of the docs site.

## Local authoring

Install Go 1.23+, Git and Hugo (the pinned extended version is recommended). From the repository root:

```sh
make docs-lint
make docs-test
make docs-prepare DOCS_OUT=.docs-preview
# Prepared site includes the allowed reference Markdown and all navigation.
(cd .docs-preview && go mod download)
hugo server --source .docs-preview --bind 127.0.0.1 --port 1313 --disableFastRender
```

Open `http://localhost:1313/`. Output directories must be new; choose a different `DOCS_OUT` for a fresh preparation. For reference Markdown edits, regenerate the prepared directory; the server watches the prepared copy, not the original repository. `make docs-preview DOCS_OUT=.docs-public` renders the current working tree to static files. `make docs-build DOCS_OUT=.docs-versioned` renders the version catalog; use `DOCS_BASE_URL=https://YOUR-DOCS-HOST/goguardian/` for the actual Pages path. A local preview is labeled as such and is not an immutable version. The source ZIP can prepare and preview using its recorded source identity; the Git bundle is required for complete historical version builds.

## Content organization

- `README.md`: product pitch, first steps, limitations and links to canonical docs.
- `docs/*.md`: canonical detailed reference (usable directly in GitHub); `site/references.json` explicitly selects pages and navigation order.
- `site/content/`: curated onboarding, recipes and product/UX pages.
- `site/static/images/`: product logo and screenshots from the synthetic RC.4 demo only.
- `site/layouts/`, `site/assets/`: Hextra shortcodes and visual customization.
- `tools/docsite/`: Go preparation, immutable version builds, alias generation and tests.

The builder copies only explicit site source trees and reference pages. Relative links to included reference Markdown become Hugo `relref` links. References to other existing repo files become commit-pinned GitHub links (read access may be required). Raw logs, arbitrary project content, signing keys, other local files and generated runtime reports are not automatically copied. The checked-in product screenshots contain only the synthetic sample repository. Review every selected page and image for disclosure before publication.

## Versioning equivalent to Mike

`site/versions.json` is the explicit release catalog; `latest` is a reviewed pointer, not whichever tag sorts last. The version builder resolves each `docs/<version>` tag and requires it to match the explicit `commit` SHA in the manifest, extracts that version's site and Markdown, and builds with its own theme module and base URL. It never rewrites the runtime release tags.

```text
<pages-root>/
  index.html                      # redirects to the selected version
  latest/                         # page-by-page redirects to selected version
  versions.json                   # catalog with exact source commits
  versions/v1.0.0-rc.4/           # immutable documentation snapshot
    index.html
    docs/start/quickstart/
    ...                          # own CSS, search index and images
```

The version dropdown and version index are generated from the same catalog; an old version links to the current catalog at build time. `/latest/docs/.../` redirects to the corresponding existing page in the selected version; deleted or renamed pages need explicit redirects in a later version. Every listed snapshot is rebuilt on deployment so navigation stays current. Source content is pinned, but rendered bytes may vary with the build toolchain; this is not a byte-for-byte archival service.

To add a release, update the docs, add `{"version":"vX.Y.Z","ref":"docs/vX.Y.Z"}` to the manifest and optionally set `latest`. Review and commit the content, tag that commit, and record its full commit SHA in the catalog in a follow-up commit. Never force-move an existing documentation tag:

```sh
# Example after the release and its documentation have been reviewed:
git tag -a docs/vX.Y.Z -m 'Documentation for vX.Y.Z'
git rev-parse 'refs/tags/docs/vX.Y.Z^{commit}'
# Paste the resulting full SHA as the entry's commit field in site/versions.json.
git add site/versions.json
git commit -m 'Pin reviewed documentation version'
git push origin main refs/tags/docs/vX.Y.Z
```

For a documentation correction to an existing version, choose a new documentation revision/version identifier (e.g. `v1.0.0-rc.4-docs.1`) and update the catalog, rather than rewriting the old snapshot. Protect `docs/*` tags with organization rulesets. Retain the old entries. The initial docs tag is separate from the unchanged engine release tag `v1.0.0-rc.4`.

## GitHub Pages: explicit opt-in

The included `.github/workflows/docs.yml` validates a preview on pull requests and main pushes. Publication is **manual only**, from the protected `main` branch, after these maintainer steps:

1. Review the content allowlist, images and repository access. A private repository does **not** make its Pages site private. Private Pages access control requires GitHub Enterprise Cloud; otherwise Pages can be publicly accessible. If documentation must remain confidential, keep deployment disabled and use a local or appropriately access-controlled internal host.
2. In repository Settings → Pages, choose GitHub Actions as the build source. Confirm the actual site visibility and URL. See [GitHub's Pages access-control documentation](https://docs.github.com/en/enterprise-cloud@latest/pages/getting-started-with-github-pages/about-privately-published-github-pages-sites).
3. Set repository Actions variables `DOCS_PUBLISH_ENABLED=true` and `DOCS_BASE_URL` to the actual authorized HTTPS URL, including any project subpath. Configure the `github-pages` environment with appropriate reviewers/protection (subject to plan support). Protect the workflow, version catalog and docs tags. Review/pin action revisions per organization policy.
4. From Actions, run **Documentation** on `main` with `publish=true`. The build reconstructs the explicit catalog, uploads the complete Pages artifact, and a separate deploy job with Pages/OIDC permissions publishes it after any configured environment approvals.

A normal push, release tag or pull request cannot publish documentation through this workflow. No public repository, public license, external registry or Pages publication is created by the local build. Removing the variable prevents future deployments, not access to an already deployed site; use Pages settings to unpublish or change visibility.

## Validation and known limits

`make docs-test` exercises source preparation, catalog validation, URL prefix handling, unsafe archive rejection and version/alias generation. `make docs-lint` validates the allowlisted Markdown and internal `relref` targets. The documentation renderer and theme could not be installed in the offline development environment; the first real Hugo rendering, navigation/search behavior and GitHub Pages deployment must be verified by the supplied CI workflow. The helper does not attest or deploy software releases. Use trusted Git tags and review the content before executing the site build.
