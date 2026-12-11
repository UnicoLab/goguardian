# Contribute to GoGuardian

A small example is a good starting point for a bug report or a new rule. Include the command, the relevant policy fields, the result you expected, and the result you saw. Use synthetic files if your project contains private code.

## Run the project

Clone the repository and work from its root. The release Go version is in `.go-version`. The test suite also uses Git, Python 3.11+, Node.js, and TypeScript. CI pins its tools in [.github/actions/toolchain/action.yml](.github/actions/toolchain/action.yml).

```sh
make build
./bin/guardgo version
make vet test
```

For the TypeScript parser, install TypeScript 5.8.3 outside the checkout and set `GUARDGO_TYPESCRIPT` to the absolute path of its `lib/typescript.js`. For browser changes, install [the Playwright requirements](scripts/requirements-browser.txt) in a virtual environment and run `python -m playwright install chromium --only-shell`. The [CI workflow](.github/workflows/test.yml) lists the Studio scenarios.

## Choose a place to edit

| Change | Start here | Check your work |
|---|---|---|
| Policy or diagnostic | `internal/guard/` | Exercise a passing and a failing example. |
| CLI or Studio | `cmd/guardgo/` | Build and try the command or editor in a disposable project. |
| Tutorial or reference | `site/content/` or `docs/` | Run `make docs-lint docs-test` and follow the [preview guide](docs/DOCUMENTATION.md). |
| Python distribution | `scripts/package-release.py` and `packaging/python/` | Build packages in a fresh checkout and run `python scripts/test-packages.py`. |

Open a pull request against `main`. Describe what a user can do after the change and which checks you ran. Include a screenshot when the interaction changes. [MIT license](LICENSE) · [Project policy](.guardgo.json)
