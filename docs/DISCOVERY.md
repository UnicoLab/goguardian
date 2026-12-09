# Repository discovery and advisory brain

## Supported workflow

1. `guardgo inspect --root /path/to/repo > /tmp/guardgo-inventory.json` inventories a working tree without requiring a policy. `--staged` and `--head <commit>` can select an immutable Git snapshot. `inspect` always emits JSON.
2. Review file counts by language, framework hints, manifest and tool-config paths, source directories, observed naming styles, candidate architecture roles, test paths and Go import edges (one root Go module only). Architecture roles inferred from names are hypotheses. No source body or arbitrary configuration values are exported in this inventory.
3. `guardgo propose` emits a schema-validated starter constitution to stdout. This is intentionally a draft. It selects common manifest/test protections, explicit source-file quality scopes and new-suppression rules appropriate for detected languages. It does **not** make up directory dependencies or automatically enforce inferred naming styles. Edit `layers` manually for Go after reviewing the dependency graph. Enable the native Python and TypeScript adapters for supported import-boundary checks; keep language-specific type checkers for full compiler semantics.
4. `guardgo init --auto` writes the proposed `.guardgo.json` if absent. It never replaces existing policy. Alternatively save `guardgo propose` output into a temporary file for review. Avoid redirecting into the live policy; shell redirection can overwrite it.
5. Run `guardgo check --static-only`, tune rules, review the optional debt baseline, then approve and commit the constitution before enforcing change-integrity checks against HEAD. Protect the validator, policy and CI independently.

## Optional SLM/LLM advice (local-first)

```sh
guardgo advise > /tmp/guardgo-advice-prompt.txt
# Substitute an already installed local model. This command is optional.
ollama run qwen3:4b < /tmp/guardgo-advice-prompt.txt > /tmp/guardgo-advice.md
```

The `advise` command itself performs no inference, sends no network requests and writes no files. It emits an advisory prompt containing selected inventory metadata and the deterministic policy. The external command above requires a local Ollama installation and model. The context is truncated for a smaller model (directory, manifest and edge counts capped; very long paths may still create a large context). Source bodies are not included. Internal module names, directory names, and manifest path names can still be confidential. Review the prompt before sharing it with a remote provider. Do not use a model with network or file tools enabled on untrusted repository data.

The suggested review should cover: evidence-based architecture; naming and directory conventions; dependency boundaries; test and CI protection; reuse opportunities; explicit unknowns; candidate JSON rules. Model output is **not trusted or installed automatically**. If it proposes policy, save that JSON separately and run `guardgo check --config /path/to/draft.json --static-only` to validate it. A human must approve changes through the independent governance path. The validator does not require the model at runtime.

## Examples of what is observed vs inferred

| Evidence | Possible suggestion | Enforcement |
|---|---|---|
| `src/domain/` and `src/infrastructure/` exist | A domain/infrastructure boundary may be appropriate | Go layer rule after review; other languages need a semantic import analyzer |
| Predominantly `snake_case` Python filenames | Document this convention and consider a filename rule | Generic `file_rules`, once reviewed |
| `package.json` declares Next.js, MUI and TanStack Query | Use existing UI components and query/client conventions | Regex hints and external ESLint/TypeScript rules; no semantic proof here |
| `pyproject.toml` mentions Ruff/pytest | Integrate the existing toolchain in CI | Independent Ruff/pytest gates |
| Existing test files | Protect test integrity, then add new tests in new files | Staged/commit comparison and reviewed exceptions |

## Limits and safety

Discovery uses file extensions, common directory/file patterns, selected JSON manifest dependency keys and textual Python manifest hints (not a TOML dependency resolver). Nested Go modules are detected but not jointly resolved. Generic static rules work independently of source language; only Go has a native AST/dependency graph. Python/JS/TS suppression and skip detection are lexical heuristics, not semantic parsers. They default to warnings in the generated draft; promote only after review. Common generated/cache directories are excluded; inspect the `ignore` list for legitimate source locations. Git-ignored untracked files are not visible; exact commit scans see tracked data. Discovery never runs candidate scripts, build steps, package installers or test runners. A model can misunderstand architecture or be influenced by adversarial path names; its proposals never change trusted enforcement.

## Deep discovery and integrated models (1.0 RC)

Use `inspect --deep`, `propose --deep`, `init --auto --deep`, `templates`, `index`, `brain --model <installed-model>`, `similar` and `duplicates`. These implement the first native index, local model and architecture template capabilities that were previously planned. See [NATIVE_ANALYSIS.md](NATIVE_ANALYSIS.md) and [BRAIN.md](BRAIN.md). Review every policy; model inference is opt-in and never required by enforcement.
