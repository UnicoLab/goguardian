# Native language analysis and adapter protocol

The Go core emits a common `Index`: parsed-file counts, language counts, `Symbol` (name, kind, path, source lines, complexity, node count, normalized AST shape) and `Link` (source file, raw specifier, optional target, line, resolution status). All reads come from the selected snapshot, including staged Git blobs. The index is computed in memory; no persistent semantic vector database is required. `guardgo index`, `impact`, `similar`, `duplicates`, `templates` and MCP consume the same representation. `check` integrates it when `analysis.languages` or plugins are configured.

- Go: stdlib `go/parser`, `go/ast`. Internal imports resolve from the configured root module to files in the destination package. The package graph is also available in the legacy report. Go call detection is syntactic, not `go/types` or SSA. Build tags and multiple module variants may produce conservative results.
- Python: embedded trusted script uses Python 3.11+ native `ast`; handles `import`, `from`, common literal dynamic imports, functions/classes and complexity. Absolute roots default to `.` and `src`; set `analysis.python_roots` for other layouts. Relative imports and common `__init__.py`/`.py`/`.pyi` targets resolve from snapshot paths. This is not the full Python runtime import resolver; namespace packages, custom import hooks, shadowing, installed distributions and re-export chains require additional review.
- TypeScript/JavaScript: embedded Node script uses trusted TypeScript's `createSourceFile`, `forEachChild`, TSX/JSX, import/export declarations, import type, literal `require`/`import()`, functions/classes/arrow functions, complexity and AST shapes. Set `GUARDGO_TYPESCRIPT` to a trusted absolute compiler path, not a candidate `node_modules`. Resolution covers relative imports, common index files, JS-to-TS extensions and explicitly configured prefix aliases. `propose --deep` recognizes simple non-conflicting `paths` mappings in strict JSON `tsconfig.json`; it does not interpret JSONC, inherited configs, package exports, workspace aliases or arbitrary build plugins. Configure those manually where appropriate. It does not type-check code; use `tsc` and ESLint in independent tests.

Statuses are `internal`, `unresolved_local`, `external_or_unresolved`, `dynamic`. The strict flag `require_resolved_local_imports` applies to known local prefixes, not all external packages. `forbid_dynamic_imports` flags recognized non-literal imports. Indirect/reflection-based imports cannot be proven absent with this analysis alone. `analysis.forbid_cycles` checks non-Go internal file edges; `go.forbid_cycles` checks Go package edges. `layers.paths` and `require_layer_for` apply to directory paths. Enable new strict rules progressively after reviewing existing code.

`QUAL.STRUCTURAL_DUPLICATE` matches normalized AST shape among sufficiently large non-test functions in the same language. Identifiers/literals are partly normalized. Similar shape can be legitimate; use warnings first. `duplicates --model ... --include-code` separately compares local model embeddings across languages, limited to at most 128 functions per scan, with explicit truncation and threshold. No LLM-derived finding blocks a commit.

## Extend to other languages

Use an independently installed parser executable that reads one JSON object per stdin line and emits one JSON object per stdout line. The tool starts it in a temporary directory, with a restricted environment, a timeout and bounded response size. Do not execute source, evaluate build configuration, or import repository code.

Request:

```json
{"path":"src/main.rs","source":"...snapshot source text..."}
```

Response:

```json
{"imports":[{"specifier":"crate::domain","target":"src/domain.rs","line":1}],"symbols":[{"name":"run","kind":"function","line":3,"end_line":20,"complexity":2,"nodes":60,"shape":"normalized-hash"}]}
```

On parser errors return `{"error":"description"}`. `target` is optional and must be an existing safe repository-relative path; the engine independently validates it. Absent targets remain external/unresolved. A plugin's output is trusted only because the operator selected that executable; a digest is identity pinning, not proof of correct analysis. Approve both executable and any interpreter/runtime dependencies. Native Go/Python/TS adapters cannot be overridden by plugins.

Policy example:

```json
{"analysis":{"plugins":[{"language":"rust","extensions":[".rs"],"executable":"/opt/trusted/guardgo-rust-parser","sha256":"REPLACE_WITH_64_HEX_SHA256"}]}}
```

Set `GUARDGO_ENABLE_PLUGINS=1` **only** in a trusted environment. The executable must be outside the candidate repository and match the policy SHA-256. Never let a model generate/approve this path. Other languages receive generic path/dependency/test rules without a parser. A production-quality Rust/Java/etc. semantic parser is not bundled.

## RC.3 usage evidence

The embedded parsers emit `usages` entries with `kind` (`import`, `call`, `jsx`), module, member and line. Built-in import evidence is also derived from `imports`. Plugins may supply these optional entries using the same JSON-lines parser protocol; their executable must be trusted and digest-pinned. No general dataflow analysis is implied. Go recognizes direct imported package aliases, Python direct unambiguous module-level import bindings and decorators, TypeScript uses an in-memory local binder for imported aliases and JSX. TypeScript recognizes selected unbound browser globals as `<global>` and intrinsic JSX tags as `<intrinsic>`; Python recognizes direct unshadowed `print` as `<builtin>`. See [engineering standards](ENGINEERING_STANDARDS.md) for precise limitations.
