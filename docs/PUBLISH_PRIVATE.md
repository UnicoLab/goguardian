# Create the private UnicoLab repository

This package has not been uploaded to GitHub. The GitHub connection has no accessible UnicoLab installation and exposes no repository-creation operation; GitHub CLI credentials are not present in the build environment. Use your own authenticated GitHub CLI with permission to create private repositories in UnicoLab. Confirm organization login and repository availability first. Never make a public repo as a fallback.

From the directory containing the supplied Git bundle:

```sh
git clone --branch main goguardian-v1.0.0-rc.4-docs.bundle goguardian
cd goguardian
git remote remove origin
gh auth status
./scripts/publish-private.sh
```

The script refuses a dirty checkout, missing/non-ancestor release or documentation tag, wrong branch, configured origin or an existing accessible target. It runs `gh repo create UnicoLab/goguardian --private --source=. --remote=origin --push`, pushes the `v1.0.0-rc.4` engine tag and `docs/v1.0.0-rc.4` documentation tag and reports the repository visibility. Requires organization permission/SSO. Do not paste credentials into chat or force-push. Alternatively create the private repository manually then add origin and push main and the reviewed engine/documentation tags. The bundle preserves the original 0.2.0 commit and tag.

After publication:

```sh
gh auth setup-git
GOPRIVATE='github.com/UnicoLab/*' go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.0.0-rc.4
```

Set branch protection/rulesets for independent required checks; configure review owners and the release-signing environment before enabling the release workflow. The module path is `github.com/UnicoLab/goguardian`. If the actual organization differs, update module/import paths, hook URLs, formula and npm metadata before creating a new release. No public license has been assigned; keep private until you choose a license and confirm naming rights.

For the versioned Hugo site, see [Documentation deployment](DOCUMENTATION.md). GitHub Pages publishing remains disabled by default; confirm site visibility separately.
