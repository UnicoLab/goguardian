<p align="center"><img src="site/static/images/mark.svg" width="64" alt="GoGuardian shield"></p>

# 🛡️ GoGuardian

**Give contributors and coding agents the same project rules. See exactly what a change passes, breaks, or still needs to prove.**

GoGuardian is a local CLI called `guardgo`. Use a guided browser editor or a keyboard-driven terminal to build a policy. Run it against your code and open a report with file locations and suggested repairs. The core workflow works without an AI model.

[**📚 Documentation**](https://unicolab.github.io/goguardian/) · [**🧪 Try Policy Studio**](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) · [**🔎 Explore a sample report**](https://unicolab.github.io/goguardian/latest/demo/validation-cockpit.html) · [**⬇️ Download v1.0.0**](https://github.com/UnicoLab/goguardian/releases/tag/v1.0.0)

## 🚀 Get your first result

**Install with Go 1.23 or newer.** If you do not have Go, download a [native executable for your platform](docs/DISTRIBUTION.md).

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.0.0
export PATH="$(go env GOPATH)/bin:$PATH"
guardgo version
```

**Open your repository and launch the editor.** GoGuardian discovers the project and starts a draft, even if it has no existing configuration.

```sh
cd /path/to/your/repository
guardgo studio --open
```

1. Choose **Require a file**, enter `CONTRIBUTING.md`, and click **Add to draft**.
2. Click **Download draft JSON**. Leave your existing project policy in place.
3. Validate the downloaded file and generate a report. Adjust the download path for your browser.

```sh
draft="$HOME/Downloads/draft.guardgo.json"
guardgo validate-policy --config "$draft"
guardgo review --config "$draft" --static-only --format html > review.html
```

Open `review.html`. If the file is missing, the report shows the finding and the command exits **1**. Add the file and rerun to see the result change. **0** means the configured static gate passed. **2** means the tool could not complete the run. [Follow the full tutorial →](https://unicolab.github.io/goguardian/latest/docs/start/quickstart/)

## 🧭 Choose a starting point

| I want to… | Start here |
|---|---|
| Set up common rules without writing JSON | [Guided browser and terminal walkthrough](docs/WORKSPACES.md) |
| Work in a terminal or over SSH | Run `guardgo tui`. Press **Enter** to choose, **r** to preview findings, **e** to export. |
| Require tests, prompts or docs for every component | [Component contracts](docs/COMPONENT_CONTRACTS.md) |
| Use a small model on my Mac | [oMLX tutorial with real chat and embedding tests](docs/LOCAL_MODELS.md) |
| Connect a coding agent, Git hook or CI job | [Integration guide](docs/INTEGRATION.md) |
| Verify an autonomous task independently | [Task acceptance and signed evidence](docs/TASK_ACCEPTANCE.md) |

## 🗺️ How a change moves through GoGuardian

```mermaid
flowchart LR
    A["Discover repository"] --> B["Draft rules in Studio or TUI"]
    B --> C["Maintainer reviews and approves"]
    C --> D["Check a candidate commit"]
    D --> E["Findings and pending checks"]
    E --> F["Independent tests and signed evidence"]
    F --> G["Task acceptance decision"]
```

A policy describes **what should be true**. A static review shows **what the engine observed**. A task contract and independently signed results establish **which external checks passed for a specific commit**. A passing static report alone cannot accept a task.

<details>
<summary><b>📄 See the smallest useful policy</b></summary>

```json
{
  "version": 1,
  "project": "Example service",
  "required_paths": ["CONTRIBUTING.md"]
}
```

Once reviewed, save the policy as `.guardgo.json` in your repository. Add [scoped standards](docs/ENGINEERING_STANDARDS.md), [architecture boundaries](docs/RULES.md) or [validation commands](docs/TASK_ACCEPTANCE.md) as your team needs them.
</details>

## 🎛️ Two ways to work

| Policy Studio | Validation cockpit |
|---|---|
| [![Policy Studio guided setup](site/static/images/policy-studio-preview.png)](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) | [![Report showing findings, repairs and checks](site/static/images/validation-cockpit-preview.png)](https://unicolab.github.io/goguardian/latest/demo/validation-cockpit.html) |
| Start with a task, answer a few questions, and export a draft. | Filter by severity or rule, open the relevant file location, and inspect pending obligations. |

Both links open a synthetic example you can explore without installing anything. Your own Studio and review files are self-contained and make no network requests.

## 🧠 Optional local models

```sh
guardgo models --provider openai
guardgo brain --provider openai --model YOUR_CHAT_MODEL
guardgo similar --provider openai --model YOUR_EMBEDDING_MODEL --query "calculate a sale price"
```

The OpenAI-compatible provider defaults to oMLX at `http://127.0.0.1:8000/v1`. Ollama remains available through `--provider ollama`. Models supply reviewable advice and similarity candidates. Enforcement and task acceptance run independently. [Setup, tested model IDs and troubleshooting →](docs/LOCAL_MODELS.md)

## 🧰 Developing and verifying releases

```sh
make build
go vet ./...
go test -race -count=1 ./...
make docs-lint docs-test
```

For the full parser suite, install trusted Python, Node and TypeScript as described in [native analysis](docs/NATIVE_ANALYSIS.md). Pull requests exercise the CLI, browser interfaces, terminal workflow and rendered documentation. Release tags additionally build and smoke-test distribution packages.

[Release notes](docs/RELEASE.md) · [Downloads and provenance](docs/DISTRIBUTION.md) · [Release and Pages runbook](docs/DOCUMENTATION.md) · [Verification limits](docs/TEST_REPORT.md) · [Security model](docs/SECURITY.md)

© UnicoLab. This repository has no open-source license.
