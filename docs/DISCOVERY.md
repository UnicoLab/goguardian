# Discover a project's existing conventions

Run discovery before writing rules for an unfamiliar repository. Start with what the checker can observe, then decide which patterns the team wants to keep.

## 🔍 Inspect → propose → review

| Step | Run | Read the result |
|---|---|---|
| Inspect files | `guardgo inspect` | JSON lists languages, manifests, test paths and framework hints. |
| Inspect imports and symbols | `guardgo inspect --deep` | A syntax index adds resolved links and candidate architecture evidence. |
| Suggest rules | `guardgo propose --deep > proposed.json` | Review suggested protections, parser roots and scoped rules in the new file. |
| Test the proposal | `guardgo check --config proposed.json --static-only` | Read each finding before adopting the policy. |

Run these commands in the project directory, or pass `--root /path/to/project`. Save proposals to a fresh draft filename. For a first installation, `guardgo init --auto` creates `.guardgo.json` when that file is absent. Commit the reviewed policy before using it for change checks. [Review the policy lifecycle](POLICY_LIFECYCLE.md)

## 🧩 From observation to a rule

| The inventory shows | A rule to discuss | Evidence you still need |
|---|---|---|
| `src/domain/` and `src/infrastructure/` | A layer boundary | Which direction the team permits imports. |
| Most Python files use `snake_case` | A filename convention | Which paths and exceptions belong in scope. |
| Ruff and pytest in a manifest | Independent CI checks | The project's real commands and trusted runner. |
| Prompt files and tool tests under each agent | A repeated component contract | Which files each agent genuinely needs. |

Discovery uses file extensions, directory patterns, selected JSON dependency keys and Python manifest hints. It caps context and excludes common generated paths. Nested Go modules are detected and need separate enforcement scopes. The basic Go import inventory covers a root module. Deep discovery uses the selected [native adapters](NATIVE_ANALYSIS.md) for Go, Python and TypeScript. Generated text heuristics for suppressions and test skips can warrant a warning and human review.

## 💬 Optional advice

`guardgo advise` prints a prompt with inventory metadata and the deterministic policy. Review the paths and module names before sending the prompt to a model. Local Ollama users can save the output and supply it to an installed model.

```sh
guardgo advise > advice-prompt.txt
ollama run qwen3:4b < advice-prompt.txt
```

Keep any suggested JSON in a separate draft and run a static check against it. [Ask for local advice or embeddings](LOCAL_MODELS.md) · [Search for code to reuse](BRAIN.md)
