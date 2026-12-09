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
| Release packages | Five platform builds. The release workflow installs native, wheel and npm packages on its three host operating systems and checks the reported version. |
| Documentation | Real Hugo renders the working preview and immutable versions. Source and generated-site checks cover paths, tags, redirects, internal links and assets. |

The tests do not establish large-repository performance, model accuracy, model safety, third-party agent compatibility or general correctness of application behavior. The five native build targets do not each have a native runtime runner. The Docker image, Homebrew installation and platform notarization are outside these tests.

The [security model](SECURITY.md) explains the trust required for policies, parsers, runners and signers. A passing static audit never stands in for independent task evidence.
