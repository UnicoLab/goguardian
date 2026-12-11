# Architecture and extension strategy

## Follow one finding

A Bookshop rule requires `CONTRIBUTING.md`. Here is how that rule reaches a terminal or Studio report.

| Step | Input | Result |
|---|---|---|
| 📂 Select the snapshot | Working files, staged blobs, or an exact Git commit | A bounded set of repository files. |
| 📋 Load the policy | The selected configuration or approved Git revision | Validated file patterns, layers, standards and exceptions. |
| 🔎 Evaluate | Require a path matching `CONTRIBUTING.md` | `ARCH.REQUIRED_PATH` when the regular file is missing. |
| 🧾 Report | Rule ID, severity, path and fix hint | The same finding can be shown in a CLI report or in Studio. |

## Runtime components

| Component | Responsibility |
|---|---|
| `cmd/guardgo` | CLI, snapshot selection, policy lookup, hooks, reports, read-only MCP and independent acceptance |
| `cmd/guardgo/tui.go`, `ui/` | Keyboard workflow and self-contained browser interfaces. Both use the same guided recipe catalog. |
| `internal/guard/model.go` | Loopback Ollama and OpenAI-compatible chat, model discovery and embeddings |
| `internal/guard/source.go` | Bounded regular-file reads from worktree, index or immutable commit; Git comparisons |
| `internal/guard/policy.go` | Strict policy validation, path globs, layers, static/delta rules, exceptions |
| `internal/guard/engine.go` | Cross-language governance, Go AST/import graph, baselines and diagnostics |
| `internal/guard/index.go`, `adapters/` | Unified native symbol/import index; trusted Python and TS/JS adapter lifecycle; extension protocol |
| `internal/guard/standards.go`, `packs.go` | Scoped API usage, composable standards, built-in packs and generated guidance |
| `internal/guard/components.go` | Per-component structure, content and dependency contracts |
| `internal/guard/discovery.go`, `brain.go` | Deterministic discovery, templates, local model advice and embedding search |
| `internal/guard/validation.go`, `task.go` | External check declarations, bound receipts, task scope and signed evidence verification |
| `internal/guard/ux.go` | Onboarding, policy diff/simulation, Rule Lab, read-only blueprints, HTML and Markdown reports |
| `internal/guard/release.go` | Domain-separated Ed25519 release-manifest signing/verification |

The release compiles a standalone Go executable. The terminal UI uses tcell and YAML import uses go-yaml. Git is required for snapshot enforcement. Generic checks and Go AST analysis are available in the standalone binary. Native Python and TypeScript checks require trusted external parser runtimes. Read [native analysis](NATIVE_ANALYSIS.md) for the actual resolution scope and plugin protocol.

## Evidence pipeline

```text
Approved policy + selected Git snapshot
              |
      structural source facts
              |
   deterministic policy evaluation
              |
  active findings / waivers / pending checks
              |
  approved task + independent signed evidence
              |
          acceptance verdict
```

The working tree and staged snapshot are useful during development. For authoritative validation use the exact candidate commit and immutable trusted policy/task ref. The static engine does not execute application code. The optional external command helper executes code only in an externally isolated runner configured by the operator. The independent signer must authenticate the runner results before signing.

## Advisory intelligence

Repository discovery, architecture templates, reuse search and local-model recommendations consume bounded metadata or explicitly selected code. Suggestions are evidence-checked drafts. The model cannot mutate the approved policy or authorize a merge. [Architecture Brain](BRAIN.md) explains the local-only model API and its limits.

## Extension strategy

Use the normalized index and digest-pinned JSON-lines adapter protocol to extend language support. Type-aware compiler analysis, incremental indexes for large repositories and multi-repository governance are areas for further work. Keep compiler, linter and behavioral checks in the trusted test workflow.

## Documentation architecture

The documentation build is deliberately separate from the engine module. `site/` pins Hugo's Hextra theme; `tools/docsite/` prepares Markdown sources and renders reviewed Git documentation tags into versioned Pages directories. See [documentation deployment](DOCUMENTATION.md).

The security boundary is independent CI and trusted runtime/test/signer control, not a local hook or a green HTML report. See the full [security model](SECURITY.md).
