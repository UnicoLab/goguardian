# GoGuardian 1.0.0-rc.1 verification report

## Build and test environment

- Linux AMD64 build host; Go 1.23.2, Python 3.13.5, Node 22.16.0, TypeScript 5.8.3.
- `CGO_ENABLED=0` for release builds. Go module has no third-party Go dependencies.
- Python and TypeScript native AST adapters actually invoked their installed runtimes/compiler. No model or parser service from the candidate project was loaded.

## Results

| Check | Result |
| --- | --- |
| `go test -race -count=1 -v ./...` with trusted compiler path | **33 passed, 0 failed, 0 skipped** |
| `go vet ./...` | Passed |
| Existing v0.2 regression tests | All 19 passed |
| New native/brain/task/MCP/release tests | All 14 passed |
| Synthetic Go + Python + TS repo | Approved architecture passed; all 3 staged layer violations blocked while corrected worktree passed |
| Python AST | Real parser, relative imports, scope, cycles, duplicate shape and complexity |
| TypeScript AST | Real compiler parser, TSX, import alias/extension resolution, dynamic import and impact |
| Plugin protocol | Tested trusted opt-in parser fixture, digest mismatch and disabled execution |
| Local model chat/embed APIs | Tested actual local HTTP client against controlled mock server, evidence-path rejection, remote endpoint rejection, ranking and duplicate pairs |
| Task acceptance | Tested missing evidence, scope, signed evidence, commit replay, tamper, expiration, and architecture failure |
| MCP | In-process JSON-RPC initialize, list, plan, invalid args, check |
| Preflight | Approved edit passes; protected policy and path escape rejected |
| Release signing | Ed25519 test vectors and real asset manifest signed/verified with ephemeral build-session key; tamper/traversal tests |
| Binary builds | Five successful cross-builds: Darwin arm64/amd64, Linux arm64/amd64, Windows amd64 |
| Python wheel | Linux AMD64 wheel installed offline in clean venv; both CLI names returned expected version |
| npm tarball | Installed offline in clean directory; both CLI names returned expected version |
| Homebrew formula | Ruby syntax check passed, not actual Homebrew installation |
| Artifact checksums | All 17 listed files verified |
| Scripts | Python syntax, Node syntax, shell syntax and `git diff --check` checks |

## Reproduction

```sh
export GUARDGO_TYPESCRIPT="$(npm root -g)/typescript/lib/typescript.js"
go test -race -count=1 -v ./...
go vet ./...
make build
./scripts/demo-native.sh
make packages
./scripts/test-packages.sh
(cd dist && sha256sum -c SHA256SUMS)
```

Full demo output: [native-demo-output.txt](native-demo-output.txt).

The downloadable release assets have a detached signature over `SHA256SUMS`, verified using `BUILD_SESSION_PUBLIC_KEY`. This is a one-off build-session key, not UnicoLab's identity or production signing key; the private key is not included. Verify production releases with a separately pinned UnicoLab public key. Build-session signing demonstrates the workflow and integrity, not organizational publisher authentication.

## Not validated here

Actual SLM inference/model quality (Ollama not installed), semantic equivalence, large-repository performance, real Hive architecture, complete type resolution, production security audit, actual external language implementation other than the protocol fixture, hosted GitHub Actions, live Claude/Codex sessions, pre-commit framework installation, Docker build/run or isolated runner, actual Homebrew installation, native runtime on macOS/Windows/ARM Linux, private repo/registry publication. These are release-candidate limitations, not completed production validations. No public licensing decision.

## RC.2 component-contract update

The complete suite was rerun on Linux AMD64 with Python 3 and the installed global TypeScript compiler. `go test -race -count=1 -v ./...`: 41 passed, zero skipped; `go vet ./...` passed. Eight new tests cover per-instance requirements, file placement and content, staged removal, ignored tracked files, malformed policy, Python import isolation, special files and advisory template generation. A CLI demonstration using the supplied Python agent policy accepts a compliant layout and rejects a misplaced/empty prompt. See `component-test-output.txt` and `component-demo-output.txt`.

Ruff is not installed in this build environment. The provided pre-commit composition is a configuration template, not an end-to-end Ruff run. No project repository has been modified and no remote publication has occurred. Previous RC.1 package verification applies to RC.1, not newly rebuilt RC.2 distribution packages. RC.2 is supplied as source, Git bundle and a cross-built macOS ARM64 archive; other registry installers can be regenerated with the release scripts.

## RC.3 engineering standards and independent validation update

**53 tests passed, zero failed, zero skipped** (`go test -race -count=1 -v ./...`); `go vet ./...` and `git diff --check` passed. This includes all 41 RC.2 regression tests and 12 new tests covering Python/Go/TypeScript API usage, imported aliases and shadowing, scope/condition/status behavior, invalid policy, staged snapshots, additive pack composition, exact-commit execution, fresh snapshots, command failure/timeout, environment filtering, receipt/policy binding and the complete CLI composition/acceptance path. See [raw test output](standards-test-output.txt).

The worked static demo composes four packs for Python agent projects. A compliant layout passes static checks while correctly reporting Ruff and pytest as **pending**; a noncompliant snapshot is rejected with five findings covering missing prompt location, absent LangGraph use, forbidden logging import, absent Click use and forbidden argparse import. See [demo output](standards-demo-output.txt), [complete composed policy](../examples/python-agent-standards.guardgo.json) and [generated agent instructions](standards-generated-guidance.md).

All five native targets built, 17 release assets were regenerated and verified against SHA-256 checksums. Linux x86_64 wheel and npm tarball installed offline in clean environments; both CLI names returned RC.3. Homebrew formula passed Ruby syntax validation. Non-Linux-AMD64 binaries remain cross-builds, not runtime tests. Release assets have checksums only; no authenticated organizational release signature was created.

The validation runner was tested with installed Python and deterministic fixture commands; Ruff was not installed, and actual application test environments were not provisioned. The runner helper is not an OS sandbox, and the tests do not demonstrate containment of malicious code. No real Hive repository, Ollama inference, remote CI/agent sessions, or private repository publication was performed. The prior release-candidate limitations still apply. The actual configured rules and independently controlled tests determine acceptance coverage; a passing result is not proof of total correctness.

## RC.4 policy lifecycle and maintainer UX update

**62 top-level automated Go tests passed, zero failed, zero skipped**, including all 53 RC.3 regression tests and 9 new tests. The complete suite ran with `go test -race -v -count=1 ./...`, Python and the global TypeScript compiler enabled; `go vet ./...` and `git diff --check` passed. Additional assertions in the pre-existing acceptance integration test verified HTML and Markdown output of actual signed evidence. New tests cover policy section/ID diffs, multiset finding deltas including severity/waivers, immutable commit simulation despite worktree changes, pinned approved policy diff with fail-on-change, fixture expectation and non-vacuous positive/negative rule coverage, read-only component blueprints, safe tool-path probes, onboarding/no overwrite, HTML escaping, JSON/SARIF/Markdown report output and pending checks.

Chromium browser verification used the actual generated HTML inserted in a fresh browser document (the build environment blocks direct `file://` navigation). It passed standard editing, unsaved-edit protection, pack addition and duplicate rejection, malformed JSON rejection and discard, JSON download followed by authoritative Go CLI validation, report search/severity filtering and layout without horizontal overflow at 390px. No outbound HTTP(S) requests or browser page errors were observed during this test. The browser test is optional (`scripts/test-ux-browser.py`, requires Playwright and Chromium); it is not a dependency of the Go engine. Only Chromium was tested. The editor's built-in checks are not a replacement for full policy schema validation. The reports are display artifacts, not signed attestations.

The reproducible demo (`scripts/demo-ux.sh NEW_OUTPUT_DIR`) creates a disposable Python agent repository. Its real full-snapshot check reported 6 errors (two missing component requirements, one forbidden logging import, one missing LangGraph call, two Click/argparse findings), 0 warnings, 0 waived, and 3 pending independent checks. Removing the Loguru rule from a draft made 1 finding disappear on the identical commit, while the policy diff identified the removed rule and simulation explicitly warned that this was not a code fix. The rule-lab demo passed both independent fixtures with positive/negative evaluated coverage for `STD.USE_SLOG`.

All 5 release targets compiled with `CGO_ENABLED=0`, all 17 release assets passed SHA-256 verification, the Linux AMD64 wheel and npm package installed offline in clean environments, and the Homebrew formula passed Ruby syntax validation. No UnicoLab signing identity is configured; this distribution provides checksums (no authenticated signature). Real Ruff execution, external runner isolation, real model inference, full compiler semantic resolution, large-repository performance, hosted GitHub CI/code scanning, live agent sessions, non-Linux runtime validation, Docker and actual Homebrew installation remain unverified. No UnicoLab repository or public registry was created or modified. No private repository was audited.

Reproduce:

```sh
export GUARDGO_TYPESCRIPT="$(npm root -g)/typescript/lib/typescript.js"
go test -race -v -count=1 ./...
go vet ./...
make build
./scripts/demo-ux.sh /tmp/gg-demo-new
# Optional development dependency only; use a Chromium installation you trust.
python3 scripts/test-ux-browser.py /tmp/gg-demo-new --chromium /path/to/chromium
make packages
./scripts/test-packages.sh
(cd dist && sha256sum -c SHA256SUMS)
```
