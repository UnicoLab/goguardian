# How the site is verified

Pull requests build the proposed content and the full pinned catalog with Hugo Extended. The build checks that each HTML page's internal navigation links, anchors and assets resolve under the intended GitHub Pages prefix. On main, the verified version catalog is uploaded and deployed by the Pages workflow.

`go test ./tools/docsite/...` separately checks reference conversion, version tag drift, source extraction, local previews, project URL handling and deep redirects under `/latest/`. The standalone browser reports have their own Chromium interaction and mobile-layout checks.

See the [build and deployment runbook](DOCUMENTATION.md) and [workflow history](https://github.com/UnicoLab/goguardian/actions/workflows/docs.yml) for reproducible steps and the latest results.
