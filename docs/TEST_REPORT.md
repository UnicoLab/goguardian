# Verification scope

Use the [CI runs](https://github.com/UnicoLab/goguardian/actions/workflows/test.yml), [tag release runs](https://github.com/UnicoLab/goguardian/actions/workflows/release.yml) and [documentation deployments](https://github.com/UnicoLab/goguardian/actions/workflows/docs.yml) for results tied to an exact commit.

| Area | How it is checked |
|---|---|
| CLI, policy evaluation and evidence | Go vet and race-enabled tests on Linux and macOS, with a separate minimum-Go compatibility job. |
| Guided setup | Seven form defaults compose valid policies. Chromium adds them, tests invalid input and pack conflicts, downloads a draft, then passes it to the real CLI validator. |
| Live Studio | Chromium connects to the actual local server, adds and edits nodes, connects layers, compares findings, imports YAML, saves, reloads and activates a policy. It tests stale-file handling and mobile sizing. |
| Agent delivery | Git fixtures and HTTP provider tests verify exact commit and PR matching, actor fields, pre/post-merge decisions, trusted rules, policy weakening, missing metadata and API errors. Chromium edits an actual decision graph and exercises both outcomes. |
| Everyday CLI | Temporary repositories cover zero-config checks, named reports, reuse from a subdirectory, repeatable setup, protected writes and base-branch CI enforcement. |
| Browser report | The controlled sample produces six findings. Tests filter by rule and severity, exercise the empty state, check phone-width overflow and detect outbound network requests. |
| Terminal | A simulated terminal drives form entry, filtering, undo, validation, draft-only export, overwrite refusal and exit confirmation. |
| Model providers | Loopback HTTP tests exercise discovery, auth, structured chat, fallback and numeric embeddings. [The live oMLX tutorial](LOCAL_MODELS.md) records two chat models and one embedding model exercised on a synthetic repository. |
| Release packages | Five native targets. Installation jobs exercise the archive, wheel and npm package on Linux x86-64 and ARM64, macOS and Windows. Alpine also installs each Linux wheel. The publish job compares the PyPI files to the release. |
| Documentation | Hugo renders the working tree and pinned versions. A link checker verifies internal anchors, links and assets. Chromium follows the tutorial, checks guide screenshots, searches and uses the mobile demo. |

## Reproduce a check

| If you changed… | Start with |
|---|---|
| A rule or command | `go test -race -count=1 ./...` with the [contributor toolchain](https://github.com/UnicoLab/goguardian/blob/v1.2.1/CONTRIBUTING.md). |
| Studio | `make build`, then the matching `scripts/test-studio-*.py` browser scenario. |
| Packaging | `make packages` in a clean checkout, then `python scripts/test-packages.py` on a supported host. |
| A guide | The [documentation checks](DOCS_TEST_REPORT.md). |

Coverage is scoped to the exercised fixtures and host platforms. Large-repository performance, model accuracy, third-party agent compatibility, full Homebrew installation and platform notarization require separate verification.

The [security model](SECURITY.md) explains the trust required for policies, parsers, runners and signers. A passing static audit never stands in for independent task evidence.
