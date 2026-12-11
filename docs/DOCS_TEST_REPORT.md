# Verify the documentation

| Check | What it catches | Where it runs |
|---|---|---|
| 🧭 Content and catalog | Missing references, invalid catalog entries and moved documentation tags. | `make docs-lint docs-test` |
| 🔗 Rendered links | Missing pages, anchors, screenshots or assets under the real Pages prefix. | Hugo preview and full pinned catalog, followed by `scripts/check-site.py` |
| 📱 Browser interaction | Navigation, search, mobile width, loaded guide images and the interactive Studio example. | `scripts/test-docs-browser.py` against the preview |
| 🚀 Deployment | Publishes the verified catalog on a merge to `main`. | [Documentation workflow](https://github.com/UnicoLab/goguardian/actions/workflows/docs.yml) |

To investigate a missing screenshot, open its guide under the versioned URL and inspect the image request. It should resolve inside that edition’s `images/` directory. For a broken link, the generated-site checker reports the source page and target.

[Preview a change and register a version](DOCUMENTATION.md)
