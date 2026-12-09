# Documentation verification

Documentation-only update for the unchanged GoGuardian `v1.0.0-rc.4` executable release. The product test report remains the original RC.4 report.

## Verified in the local build environment

- 62 existing product tests and 6 new documentation pipeline tests passed with `go test -race -count=1 -v ./...`; no skipped tests. `go vet ./...` passed.
- `make docs-lint` prepares the actual allowlisted Markdown and checks all internal `relref` targets. All 18 canonical reference pages are included, plus the product overview, tutorials, recipes, demo and generated version page.
- The version test creates two actual tagged Git snapshots, verifies the content comes from those commits rather than the working tree, checks per-version base URLs and deep `latest` aliases, and rejects a moved tag. A stand-in renderer isolates the version orchestration from the unavailable Hugo binary.
- Other tests cover malformed URLs/catalogs, duplicate versions, missing references, non-overwriting output, symlink/traversal archive rejection and real source preparation.
- The product screenshots were generated and tested as part of the RC.4 synthetic demo. They are not screenshots of a rendered Hugo site.

## Still to verify

Hugo is not installed and network access to the theme/module registry is unavailable in this environment. No claim is made that the Hextra theme was rendered, that its browser search/version dropdown has been visually tested or that the Pages workflow ran. The CI workflow performs a real pinned Hugo preview build before publication; maintainers should inspect the first resulting site and confirm search/navigation, mobile layout and release-specific links before enabling deployment.

The GoGuardian engine version, source files in `cmd/guardgo` / `internal/guard`, and runtime release tag are unchanged. GitHub Pages and the proposed private repository have not been published. The separate documentation tag pins the reviewed source snapshot; the manifest pins that tag to its full commit identity.
