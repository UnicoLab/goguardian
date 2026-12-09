#!/usr/bin/env bash
# Run only from a reviewed, clean checkout, authenticated with GitHub CLI.
set -euo pipefail
cd "$(dirname "$0")/.."
target=UnicoLab/goguardian
version=v1.0.0-rc.4
command -v gh >/dev/null || { echo 'Install GitHub CLI first.' >&2; exit 2; }
gh auth status
[[ -z $(git status --porcelain) ]] || { echo 'Review and commit local changes first.' >&2; exit 2; }
[[ $(git branch --show-current) == main ]] || { echo 'Expected main branch.' >&2; exit 2; }
git rev-parse --verify "$version^{commit}" >/dev/null
git merge-base --is-ancestor "$version^{commit}" HEAD || { echo 'HEAD must descend from the release tag.' >&2; exit 2; }
git rev-parse --verify "refs/tags/docs/$version^{commit}" >/dev/null
git merge-base --is-ancestor "refs/tags/docs/$version^{commit}" HEAD || { echo 'Documentation tag must be an ancestor of main.' >&2; exit 2; }
if git remote get-url origin >/dev/null 2>&1; then echo 'Origin already exists; review/removal required; refusing overwrite.' >&2; exit 2; fi
if gh repo view "$target" >/dev/null 2>&1; then echo 'Target already exists; refusing overwrite.' >&2; exit 2; fi
gh repo create "$target" --private --source=. --remote=origin --push
git push origin "refs/tags/$version" "refs/tags/docs/$version"
gh repo view "$target" --json nameWithOwner,visibility,url
