# Everyday commands

Run these commands from the project folder or a subdirectory of its Git checkout.

> **A common session** · Run `guardgo check` to find the problem, `guardgo studio` to try a rule, and `guardgo report --open` when you want a snapshot to share.

## ⌨️ Choose a command

| I want to… | Run | What happens |
|---|---|---|
| Check my files | `guardgo check` | Prints findings. Works before setup. |
| Keep the starter rules | `guardgo setup` | Creates `.guardgo.json`. Running it again keeps your edits. |
| Design and test a rule | `guardgo studio` | Opens the local visual editor. |
| Read or share a report | `guardgo report --open` | Writes and opens `.guardgo/local/report.html`. |
| Check pull requests | `guardgo setup --ci` | Creates the policy and a GitHub Actions workflow. |
| Try a teammate’s rules | `guardgo import team.yaml` | Validates the file and saves a draft. JSON works too. |
| Test that draft on disk | `guardgo report --draft` | Writes `.guardgo/local/draft-report.html`. |
| Compare the rules | `guardgo simulate` | Compares the project policy and saved draft on the current Git commit. |
| Verify an agent’s submitted commit and pull request | `guardgo delivery` | Saves the decision trace and code findings to `.guardgo/local/delivery.json`. |
| Use the draft for future checks | `guardgo apply` | Updates the active policy and keeps a copy of the previous one. |

## Open Studio on a Mac

In Terminal, type `guardgo studio --root ` with a space at the end. Drag the project folder from Finder onto Terminal and press Return. Leave that terminal window open while you use Studio. Press **Ctrl+C** there to stop it.

Studio opens a temporary playground when started from your home folder. Click **Test draft** for a sample finding. Playground edits disappear when Studio stops. In a real project, **Source details** shows exactly which folder Studio is using.

If macOS blocks a project on your Desktop or in Documents, you can use a project elsewhere. If you want to use that protected folder, open **System Settings → Privacy & Security → Files & Folders → Terminal** and allow that folder. Full Disk Access is unnecessary.

## Where did my files go?

| File | Who uses it | How it gets there |
|---|---|---|
| `.guardgo.json` | Everyone working on the project | Apply a reviewed draft, then commit the policy. |
| `.guardgo/local/draft.json` | Your local Studio session | Choose **Save draft for later** or import a policy. |
| `.guardgo/local/report.html` | You or a teammate reading the report | Run `guardgo report --open`. Copy it elsewhere to keep a historical snapshot. |
| `.guardgo/local/draft-report.html` | A reviewer comparing a draft | Run `guardgo report --draft`. |

Local drafts, reports and backups are ignored by Git. For automation, `guardgo report --format json` writes `report.json`. Markdown and SARIF are also available. `guardgo check --format json` and `guardgo review --format html` write to standard output.

## YAML or JSON?

Use whichever is convenient for importing. For example, save this as `team.yaml`:

```yaml
version: 1
project: Bookshop
required_paths:
  - CONTRIBUTING.md
```

Run `guardgo import team.yaml`, then `guardgo report --draft`. Your project’s current checks stay the same until you run `guardgo apply`. The active file is always `.guardgo.json`, so your editor, terminal and CI read the same rules. YAML comments are for the source file and do not appear in the JSON draft. Use a single YAML document with simple values.

## Which test should I run?

Use **Test draft** in Studio while changing files. Click it again to read the latest disk contents. Use **Compare with project policy** to see how editing a rule changes the findings. For a repeatable comparison, `guardgo simulate` reads both policies and tests the same immutable Git commit. It needs a saved project policy, a draft and at least one commit.

Both reports and checks exit **0** when configured error-level checks pass, **1** when they find violations, and **2** on command or configuration errors.
