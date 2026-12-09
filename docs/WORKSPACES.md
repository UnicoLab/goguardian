# Build a draft in the browser or terminal

Start from the repository you want to configure. Both interfaces open the existing policy if present or discover a starting draft if it is missing. Your first exercise is to require a contributor guide. It works in any language and needs no parser setup.

## Browser walkthrough

1. Run `guardgo studio --open`. For a headless machine, run `guardgo studio --out studio.html` and open that file in a browser. The output path must be new.
2. Under **Start here**, choose **Require a file**. Replace the sample path with `CONTRIBUTING.md` and choose **Add to draft**.
3. In **File rules**, check the new entry. To undo it, use **Remove** next to that path.
4. Choose **Rule packs** to find language presets. A suggestion means GoGuardian observed a relevant tool or framework. Add the pack only if the convention matches your team.
5. Under **Standards**, select a rule to edit its instruction, rationale, language or enforcement level. Choose **Apply edit** or **Discard edit** before switching sections. Expand **Advanced definition** to see its complete JSON representation.
6. Choose **Download draft JSON**. The browser does not write your approved policy. Run the CLI validator on the downloaded file.

```sh
draft="$HOME/Downloads/draft.guardgo.json"
guardgo validate-policy --config "$draft"
guardgo review --config "$draft" --static-only --format html > review.html
```

Open the report. Choose **Errors** to focus the queue, click a rule under **Priority by rule** to isolate it, or search for a filename. Open **Evidence fingerprint** when comparing two findings. A missing required file is an expected result in this exercise.

## What the guided actions make

| Action | Try this | Effect |
|---|---|---|
| Require a file | `CONTRIBUTING.md` | Report a missing file during a scan. |
| Protect a path | `.github/workflows/**` | Flag changes when comparing against a trusted base. A static-only audit cannot evaluate change integrity. |
| Add team guidance | “Add a test for changed behavior.” | Include an advisory instruction in generated guidance. |
| Block an import | Go, `log`, files `**`, severity `warning` | Enable Go analysis and match that import literally. Python and TypeScript need their trusted parser runtimes. |
| Define a component | Folders `src/features/*`, file `README.md` | Require that file to have content in each matching component. |
| Add a validation check | Executable `go`, arguments `test, ./...` | Record an independent test obligation. The form never executes the command. |
| Define a layer | `domain`, directories `internal/domain/**` | Add an architecture boundary. Reference existing layer names when allowing imports. |

## Terminal walkthrough

```sh
guardgo tui --out ./draft.guardgo.json
```

Choose **Require a file** with Enter. Type `CONTRIBUTING.md` to replace the suggested value, then press Enter again. Press **3** to inspect the draft, **r** to run its static preview, and **e**, then Enter to validate and export it. Export refuses existing files. An active terminal is required.

| Key | Action |
|---|---|
| 1 through 5, Tab, Shift+Tab | Switch among setup, packs, draft, readiness and findings |
| ↑ / ↓ or k / j | Select an item and read its detail |
| Enter | Open the selected action, add a pack or advance a field |
| ← / → inside a choice field | Cycle through supported values |
| Type / Ctrl+U / Shift+Tab | Replace a default, clear a field or revisit the previous form field |
| / then Enter | Filter the current list |
| Esc | Cancel a form or clear a filter |
| r / u / e | Run a static preview, undo a change or export a validated draft |
| q | Exit, with confirmation if changes have not been exported |

Readiness checks locate tools without executing them. Static preview runs configured built-in parsers and refuses external analysis plugins. Validation commands require a separate runner. Restart the TUI to discover files created since opening the workspace.

## Approve a change

In an existing project, run `guardgo policy-diff --from .guardgo.json --to draft.guardgo.json`. Review enforcement, exemptions and external checks before a maintainer commits the approved policy. See [policy simulation and Rule Lab](POLICY_LIFECYCLE.md) for a same-commit comparison.
