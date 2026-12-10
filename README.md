<p align="center"><img src="site/static/images/mark.svg" width="64" alt="GoGuardian shield"></p>

# 🛡️ GoGuardian

Give your project a few rules and check them from the terminal or browser. For example, require a contributor guide, keep a package independent, or use your team’s logging library.

[**Try the browser demo**](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) · [**Your first check**](https://unicolab.github.io/goguardian/latest/docs/start/quickstart/) · [**Download v1.1.1**](https://github.com/UnicoLab/goguardian/releases/tag/v1.1.1)

## 🚀 Start in your project folder

[Install a native executable](docs/DISTRIBUTION.md), or install with Go 1.23+:

```sh
go install github.com/UnicoLab/goguardian/cmd/guardgo@v1.1.1
```

Open a terminal in your project and run:

```sh
guardgo check
```

You get findings with file locations and suggested fixes. The first run works without a config file, AI model or CI setup. If your shell can’t find the command, [add the Go bin directory to PATH](docs/DISTRIBUTION.md).

## 🎛️ Create your first rule

Open **`guardgo studio`** in your project. In the guided preview, **Overview → View all rules** shows what your project checks today. Select **Set up a rule**, require `CONTRIBUTING.md`, then choose **Run test**. Create the missing file and test again to see the finding disappear. **Save draft for later** keeps your experiment. **Use for this project** makes it active. [Follow the walkthrough](docs/WORKSPACES.md).

Using the published **v1.1.1**? Choose **Add a rule → Require a file**, then **Add to draft → Test draft**.

**Prefer to draw the layout?** In the local preview, open **Folder structure**. Add folders and files as you would in an IDE, pick existing paths from the project, or start with a template. **Check structure** marks what is present and what is missing. [Try the folder-tree walkthrough](docs/WORKSPACES.md#design-a-folder-structure).

**For other rules**, open **All capabilities** in the local preview. Try a filename on a naming rule, click a cell to allow an import between layers, or pick a finding to make a time-limited exception. [Try the visual editors](docs/WORKSPACES.md#try-the-visual-editors).

**Starting from a fresh Terminal window on Mac?** Type `guardgo studio --root `, drag your project’s folder from Finder into Terminal, then press Return. [See the Mac walkthrough](docs/EVERYDAY.md#open-studio-on-a-mac).

[![Studio Overview showing the rules in use and guided setup in a sample Bookshop project](site/static/images/studio-overview.png)](docs/WORKSPACES.md)

```mermaid
flowchart LR
    A["Add a rule"] --> B["Test on your files"]
    B --> C["Read the finding"]
    C --> B
    B --> D["Save and use your rules"]
```

## 🧭 Everyday commands

| To… | Run |
|---|---|
| Save an HTML report and open it | `guardgo report --open` |
| Create a policy and GitHub Actions checks | `guardgo setup --ci` |
| Import a team policy as a draft | `guardgo import team.yaml` (JSON works too) |
| Compare the saved draft against the active rules on HEAD | `guardgo simulate` |
| Verify a submitted commit, PR and project rules | `guardgo delivery` |
| Use the keyboard-driven terminal editor | `guardgo tui` |

The project policy is **`.guardgo.json`**. Local drafts, reports and backups go in **`.guardgo/local/`**. [Everyday guide](docs/EVERYDAY.md) · [Set up pull request checks](docs/PROJECT_CI.md) · [Explore a sample report](https://unicolab.github.io/goguardian/latest/demo/validation-cockpit.html)

## ⑂ Follow an agent delivery

In Studio, open **Delivery flow**, select a decision and try its Yes and No branches. The simulation explains where a delivery would stop. The GitHub Actions gate independently checks the submitted commit, pull request and project rules. A second job verifies the actual merge. [Build and debug a delivery flow](docs/DELIVERY.md).

## 📚 When you need more

- [Use oMLX or another local OpenAI-compatible endpoint](docs/LOCAL_MODELS.md) for advice and semantic search.
- [Require files and tests per component](docs/COMPONENT_CONTRACTS.md) or [connect your coding agent](docs/INTEGRATION.md).
- [Verify independent test results](docs/TASK_ACCEPTANCE.md) when a project needs evidence beyond a static check.
- [Build and test releases](docs/DOCUMENTATION.md) · [Release notes](docs/RELEASE.md) · [Security model](docs/SECURITY.md)

© UnicoLab. This repository has no open-source license.
