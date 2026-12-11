# 🛡️ GoGuardian

Check the rules your team expects every project to follow. Require a contributor guide, keep a code layer independent, or make sure each Python feature ships with a test. Use the same policy in your terminal, in Studio, and on pull requests.

[Try the browser demo](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) · [Read the documentation](https://unicolab.github.io/goguardian/latest/docs/) · [PyPI package](https://pypi.org/project/goguardian/) · [Native downloads](https://github.com/UnicoLab/goguardian/releases/latest)

## 📦 Install

In a Python 3.11+ virtual environment, run:

```sh
python -m pip install goguardian
guardgo version
```

| If you use… | Install with |
|---|---|
| uv, in one project | `uv add --dev goguardian`, then `uv run guardgo check` |
| uv, as a standalone tool | `uv tool install goguardian` |
| Go 1.23+ | `go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.2.1` |
| A native executable | [Choose your operating system and architecture](docs/DISTRIBUTION.md) |

## 🧪 Try one rule

Run `guardgo studio` in your project folder. On **Overview**, select **Set up a rule → Require a file**. Enter `CONTRIBUTING.md`, continue to the test, and run it.

| What you see | What to do |
|---|---|
| 🔎 The file is missing | Create `CONTRIBUTING.md` and explain how to run your tests. Test again. |
| ✅ The rule passes | Choose **Use for this project**. Commit `.guardgo.json` so teammates can run `guardgo check`. |
| 📝 You want to experiment | Choose **Save draft for later**. Reopen Studio to pick up where you left off. |

[![Studio overview showing active rules and guided setup in a Bookshop project](site/static/images/studio-overview.png)](https://unicolab.github.io/goguardian/latest/docs/start/quickstart/)

## 🧭 Pick your next task

| Goal | Try | Walkthrough |
|---|---|---|
| Draw required folders or files | `guardgo studio --view structure` | [Folder tree](docs/WORKSPACES.md#design-a-folder-structure) |
| Try a filename or edit import boundaries | `guardgo studio --view workbench` | [Visual rule editors](https://unicolab.github.io/goguardian/latest/docs/start/visual-editors/) |
| Check a Python project alongside Ruff | `ruff check .` and `guardgo check` | [Python example](https://unicolab.github.io/goguardian/latest/docs/guides/python/) |
| Open a report with findings and fixes | `guardgo report --open` | [Everyday commands](docs/EVERYDAY.md) |
| Put the check on pull requests | `guardgo setup --ci` | [GitHub Actions](docs/PROJECT_CI.md) |
| Verify a commit, pull request and merge | `guardgo delivery` | [Agent delivery](docs/DELIVERY.md) |

For a keyboard-driven editor, use `guardgo tui`. To import a team's rules, start with `guardgo import team.yaml` and [compare the draft](docs/POLICY_LIFECYCLE.md). [Local model setup](docs/LOCAL_MODELS.md) covers optional advice and code search.

## 🤝 Contribute

Build the CLI, run the tests, or improve a walkthrough. [Contributor guide](CONTRIBUTING.md) · [Release notes](docs/RELEASE.md) · [Security model](docs/SECURITY.md)

© 2026 UnicoLab. GoGuardian is licensed under the [MIT License](LICENSE). Bundled dependencies carry their [own notices](packaging/THIRD_PARTY_NOTICES.txt).
