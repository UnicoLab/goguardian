# Native language analysis and adapter protocol

## 🔬 What each parser reads

The checker builds an in-memory index of symbols, imports and resolved links for the selected snapshot. `index`, `impact`, `similar`, `duplicates`, `templates` and MCP use this information. Enable languages under `analysis.languages` to apply the corresponding checks.

| Language | Runtime | What the index captures |
|---|---|---|
| Go | Bundled Go parser and AST | Packages, direct imported package aliases, syntax and internal imports under the selected module. Build tags and multiple module variants can affect results. |
| Python | Python 3.11+ and its `ast` module | Functions, classes, imports and selected literal dynamic imports. Set `python_roots` for source layouts beyond the default `.` and `src`. |
| TypeScript, JavaScript and TSX | Node.js and the trusted TypeScript compiler | Syntax, direct imports/exports, literal `require` and imports, functions, JSX and selected usage records. Point `GUARDGO_TYPESCRIPT` at the compiler outside the candidate repository. |

For a Python project with `src/app/catalog.py`, run `guardgo impact --file src/app/catalog.py` to inspect reverse resolved dependencies. The parser consults snapshot files, including supported relative imports and `__init__.py` or stub targets. Namespace packages, arbitrary runtime imports and re-exports can need separate review.

## Read an import link

| Status | Meaning |
|---|---|
| `internal` | A matching repository file was found. Layer and dependency checks can use the edge. |
| `unresolved_local` | A known local prefix could not be resolved. `require_resolved_local_imports` can report it. |
| `external_or_unresolved` | The adapter lacks a confirmed local target. |
| `dynamic` | A recognized import depends on a non-literal value. `forbid_dynamic_imports` can flag it. |

TypeScript resolution covers common file extensions, index files, JS-to-TS mappings and configured prefix aliases. Deep discovery reads simple non-conflicting `paths` from strict JSON `tsconfig.json`. Configure complex references, inherited config, package exports and build aliases separately. Use the language type checker and project tests for type and runtime behavior.

`analysis.forbid_cycles` checks non-Go internal file edges. `go.forbid_cycles` checks Go packages. Directory-based layer rules can use resolved imports. `QUAL.STRUCTURAL_DUPLICATE` compares normalized same-language AST shapes in sufficiently large non-test functions. Optional local embedding search can compare up to 128 functions with explicit code sharing. [Search for reuse](BRAIN.md)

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

## Usage evidence

The embedded parsers emit `usages` entries with `kind` (`import`, `call`, `jsx`), module, member and line. Built-in import evidence is also derived from `imports`. Plugins may supply these optional entries using the same JSON-lines parser protocol; their executable must be trusted and digest-pinned. No general dataflow analysis is implied. Go recognizes direct imported package aliases, Python direct unambiguous module-level import bindings and decorators, TypeScript uses an in-memory local binder for imported aliases and JSX. TypeScript recognizes selected unbound browser globals as `<global>` and intrinsic JSX tags as `<intrinsic>`; Python recognizes direct unshadowed `print` as `<builtin>`. See [engineering standards](ENGINEERING_STANDARDS.md) for precise limitations.
