# CLI reference

## First commands

| Task | Command |
|---|---|
| Open the guided browser editor | `guardgo studio --open` |
| Generate the editor on a headless host | `guardgo studio --out studio.html` |
| Open the terminal workspace | `guardgo tui [--out draft.guardgo.json]` |
| List available local models | `guardgo models --provider openai [--endpoint http://127.0.0.1:8000/v1]` |
| Ask a chat model for a reviewed-by-human proposal | `guardgo brain --provider openai --model <id>` |

See [guided workspaces](WORKSPACES.md) and [the oMLX tutorial](LOCAL_MODELS.md). Native Ollama uses the default provider. The provider and endpoint flags also apply to model-backed `similar` and `duplicates`.


The binary is `guardgo`. This reference covers RC.4. Use `guardgo <command> --help` for all command-specific flags.

## Commands

| Command | Purpose |
| --- | --- |
| `guardgo onboard / studio / doctor` | Guided repository discovery, offline policy authoring, tool availability |
| `guardgo policy-diff / simulate` | Review policy changes; compare on the same immutable Git commit |
| `guardgo rule-lab` | Positive/negative fixture tests for configured static rules, optional explicit coverage |
| `guardgo scaffold / explain` | Read-only component blueprint and exact configured rule definition |
| `guardgo review --format html` | Searchable local validation cockpit; also Markdown and SARIF |
| `guardgo inspect [--deep]` | Inventory, frameworks, naming, architecture evidence; deep mode adds AST index and policy draft |
| `guardgo propose [--deep]` | JSON policy candidate (never writes existing policy) |
| `guardgo packs / pack / compose / validate-policy` | List, export, compose and validate reusable rule packs |
| `guardgo standards [--file path]` | Generate agent guidance from approved policy |
| `guardgo validation-plan` | Required external validation checks |
| `guardgo run-checks --isolated-runner ...` | Run trusted commands on exact commit inside externally isolated runner |
| `guardgo templates` | Suggested project organization and layer candidates based on observations |
| `guardgo init --auto [--deep]` | Create reviewed starter policy; refuses overwrite |
| `guardgo check [--changed]` | Worktree validation; `--staged` for Git index; `--head <SHA>` for immutable commit |
| `guardgo map --format json` | Go package graph plus enabled polyglot index |
| `guardgo index` | Native AST index (deep analysis inferred for advice if not configured) |
| `guardgo plan --query 'add price validation'` | Candidate reusable symbols, dependents and approved restrictions |
| `guardgo impact --file src/foo.py` | Transitive reverse dependency search |
| `guardgo similar --query 'price validation'` | Lexical reuse search, optionally local model |
| `guardgo duplicates --min-nodes 45` | Structural duplicate candidates |
| `guardgo advise` | Metadata-only prompt (no model call) |
| `guardgo brain --model qwen3:4b` | Local architecture advisor; model name must already be installed |
| `guardgo preflight --file <path> --policy-ref <SHA>` | Check intended edit against approved restrictions |
| `guardgo mcp --root <repo> --policy-ref <SHA> --base <SHA>` | Read-only MCP stdio service |
| `guardgo accept --task <path> --policy-ref <SHA> --base <SHA> --head <SHA> --evidence <file>` | Scope + full architecture + signed test evidence |
| `guardgo keygen --key /outside/repo/private.key` | Generate Ed25519 key; public value on stdout |
| `guardgo attest ...` | Sign independent runner test results |
| `guardgo release-sign / release-verify ...` | Sign/verify checksum manifest and listed artifacts |

Exit codes for `check`: 0 = configured error-level checks pass, 1 = unsuppressed errors (or warnings with `--warnings-as-errors`), 2 = CLI/configuration error. Analysis failures are reported as error diagnostics, so they cannot silently pass. Advanced advisory commands return 2 for parser/model errors. `accept` requires exact candidate and base refs; it does not execute candidate tests. Use `--help` on each command for options.

## Snapshot and enforcement modes

| Mode | Intended use |
|---|---|
| `--static-only` | Initial audit; skips change-integrity checks. Never use as the final gate. |
| `--changed` | Incremental feedback; not complete acceptance coverage. |
| `--staged` | Read the real Git index. Unstaged corrections do not hide staged violations. |
| `--head <SHA>` | Validate the immutable candidate commit. |
| `--base <SHA>` | Trusted comparison baseline. |
| `--policy-ref <SHA>` | Read approved policy (and optional baseline) from a trusted commit. |
| `--warnings-as-errors` | Fail on unsuppressed warnings as well as errors. |

`review --format html` is a static report unless actual `accept` evidence is verified. For `check` and `review`, exit 0 means configured checks passed, 1 means findings, and 2 means a tool/configuration error. Never ignore a nonzero exit code in enforcement automation.

## Reuse and rule packs

`guardgo packs` lists the embedded presets. `guardgo pack --name <name>` exports a reviewable fragment. `guardgo compose --config <base> --pack builtin:<name>` composes additive packs (repeat `--pack` as needed). Validate and review the result before adopting it.

See the [policy lifecycle](POLICY_LIFECYCLE.md), [engineering standards](ENGINEERING_STANDARDS.md) and [independent acceptance](TASK_ACCEPTANCE.md) guides for complete workflows.
