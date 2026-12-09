# GoGuardian 1.1.1

The delivery map now scrolls inside its own panel on phones. The editor and surrounding controls stay within the screen width. Opening a link to the flow also works when the same editor is already open. Regression tests exercise both live Studio and the offline example at 320, 375 and 430 pixels.

## Included from v1.1.0


This release shortens the path from opening a folder to seeing a useful result.

- Run `guardgo check` without configuration. `guardgo setup` saves the discovered defaults.
- Run `guardgo studio` for a local visual rule composer. Connect layers, edit rules, test against current files, compare findings, and save or reload a draft in the same window.
- Run `guardgo report --open` for a named HTML report. Reports, drafts and backups live under `.guardgo/local/`.
- Import a YAML or JSON policy with `guardgo import`. Use `guardgo simulate` to compare with the current policy on HEAD and `guardgo apply` to adopt a reviewed draft.
- Design an agent delivery flow with connected Yes/No decisions in Studio. Try sample cases, then use `guardgo delivery` to verify an actual GitHub commit, PR and project rules. After-merge audits record the resulting SHA and merger.
- Generate a pinned GitHub Actions pull request check with `guardgo setup --ci`.
- The new [first-check tutorial](https://unicolab.github.io/goguardian/latest/docs/start/quickstart/) needs one command to start. Advanced workflows have separate guides.

Existing JSON policies and stdout-based automation remain supported. `studio --out studio.html` still produces a portable offline editor. The project’s active file remains `.guardgo.json`.

[Install](https://unicolab.github.io/goguardian/latest/docs/start/installation/) · [Try the editor](https://unicolab.github.io/goguardian/latest/demo/policy-studio.html) · [Previous release](https://github.com/UnicoLab/goguardian/releases/tag/v1.1.0)
