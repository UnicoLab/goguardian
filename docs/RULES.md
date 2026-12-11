# Policy reference and rule catalog

## 🧪 Read a rule alongside its finding

```json
{"version": 1, "project": "Bookshop", "required_paths": ["docs/README.md"]}
```

If the file is absent, `guardgo check` emits `ARCH.REQUIRED_PATH` for `docs/README.md`. Restore that path and rerun the check. Custom rules use your own `CUSTOM.*` IDs.

### Which paths does a pattern match?

| Pattern | Example | Scope |
|---|---|---|
| `docs/README.md` | One file at the project root’s `docs` directory | Exact path. |
| `src/*.py` | `src/price.py` | One segment. `*` and `?` stop at a slash. |
| `src/**/*.py` | `src/app/catalog.py` and `src/price.py` | `**` spans zero or more whole segments. |

Use forward slashes and repository-relative paths. Layer patterns and `require_package_tests` match directories. Protected paths, dependency files, custom rules and scoped Go rules match files. A layer may import itself. List other permitted layers in `may_import` and use `require_layer_for` to flag unclassified packages. Give each Go module its own enforcement scope.

## Fields

| Field | Type / behavior |
|---|---|
| `version`, `project` | Required: `1` and nonempty label. |
| `go_module` | Module import path; required for layer or cycle checks. |
| `ignore` | Globs excluded from static analysis. Governance and existing protected-test checks still evaluate changed ignored paths. |
| `protected_paths` | File globs; any added, modified, mode-changed, renamed or removed file is blocked when compared against the base. |
| `dependency_files` | Manifest/lockfile globs; any change needs an explicit approved fingerprint exception. |
| `protected_test_paths` | Additional file globs (e.g. TS tests); existing file modifications/removals are blocked. |
| `layers` | Objects `{name, paths, may_import}`; define mutually exclusive directory assignments. |
| `require_layer_for` | Package directory globs required to be classified. |
| `required_paths` | Each glob must match at least one regular, nonignored file. |
| `go.forbid_cgo` | Disallow `import "C"`. Does not prove dependencies are pure Go; use `CGO_ENABLED=0 go build` as well. |
| `go.forbidden_imports` | Objects `{import, paths?, except?, reason}`. Import is a glob, scope/except are file globs. |
| `go.forbidden_calls` | Objects `{symbol, paths?, except?, reason}`. Symbol is package import path plus function name, e.g. `net/http.Get`. Syntactic detection of direct package-qualified calls, including explicit aliases. |
| `go.require_package_tests` | Directory globs. Requires at least one syntactically nonempty top-level `Test*` function accepting a selector named `T` by pointer. Not a guarantee that it is a valid/running Go test. |
| `go.protect_existing_tests` | Compare complete contents of existing `*_test.go` files against the base; additions as new files allowed. |
| `go.forbid_test_skips` | Flag new direct selector calls named `Skip`, `Skipf` or `SkipNow` in Go test files. |
| `go.forbid_new_suppressions` | Flag newly introduced Go comments containing `nolint`, `lint:ignore`, `lint:file-ignore`, `go:build`, `+build`. |
| `go.forbid_cycles` | Detect possible cycles in the internal Go import graph (non-test sources). |
| `quality` | `max_file_lines`, `max_function_lines`, `max_complexity`, `severity` (`warning` or `error`, default warning), `paths` (optional file scopes). Limit 0 disables the metric. For non-Go files, only file lines are checked and explicit nonempty `paths` are required. Function/complexity checks are Go-only. |
| `file_rules` | `{id,paths,name_regex,severity,message}`; error/warn when basename does not match regex. |
| `text_rules` | `{id,paths,regex,severity,message}`; error/warn for every matching text span. Uses Go RE2 regex, not language parsing. |
| `new_text_rules` | Same schema as `text_rules`; only newly introduced occurrences in changed files, counted against the base snapshot. Disabled by `--static-only`. Lexical match/count comparison is not a semantic diff. IDs must be unique across both rule families. |
| `exceptions` | `{rule,path,fingerprint,reason,expires}`; exact path, SHA-256 from diagnostic, nonempty reason, date `YYYY-MM-DD` inclusive UTC. |

Custom IDs must be unique and match `CUSTOM.[A-Z0-9_]+`. JSON unknown fields, invalid globs, references to unknown layers and invalid regexes are rejected. Rules are optional unless required above. Files selected for parsing or text inspection over 4 MiB fail closed; binary assets not selected for analysis are not read. Symbolic links, submodules and other special files are rejected unless excluded from static scope. For local checks, Git-ignored untracked files are not visible; commit checks inspect tracked Git blobs. GuardGo does not run code generation or resolve external modules.

## Built-in diagnostics

| Rule ID | Default severity | Meaning |
|---|---|---|
| `ARCH.LAYER_IMPORT` | error | Dependency crosses a forbidden layer boundary. |
| `ARCH.UNCLASSIFIED` | error | Required package directory or import target lacks a layer. |
| `ARCH.AMBIGUOUS_LAYER` | error | A package matches multiple layers. |
| `ARCH.CYCLE` | error | Potential cycle in internal production imports. |
| `ARCH.REQUIRED_PATH` | error | Required regular path missing. |
| `GO.CGO` | error | Explicit cgo import. |
| `GO.FORBIDDEN_IMPORT` | error | Configured import violation. |
| `GO.FORBIDDEN_CALL` | error | Configured package-qualified call violation. |
| `GO.SUPPRESSION` | error | Newly introduced Go lint/build directive. |
| `QUAL.FILE_LINES` | configured | File over limit. |
| `QUAL.FUNC_LINES` | configured | Function or method over limit. |
| `QUAL.COMPLEXITY` | configured | Approximate cyclomatic score over limit (branches, loops, nondefault cases, short-circuit operators). |
| `TEST.MISSING` | error | Governed package has no syntactically nonempty test function. |
| `TEST.MODIFIED` | error | Existing protected test file edited or removed. |
| `TEST.SKIP` | error | Newly introduced test skip call. |
| `GOV.PROTECTED` | error | Protected path changed. Non-waivable inside candidate validation. |
| `GOV.DEPENDENCY` | error | Dependency file changed. |
| `SYS.READ`, `SYS.GO_PARSE`, `SYS.BASE_PARSE`, `SYS.SPECIAL_FILE` | error | Analyzer could not safely read/parse supported inputs. Non-waivable. |

Complexity is a syntactic approximation, not runtime complexity. Static findings cannot infer business semantics. For example, an import restriction can protect the boundary of a verifier, but not prove that every invocation validates all possible proposals.

## Baselines and exceptions

Baseline creation records only `QUAL.*`, `ARCH.LAYER_IMPORT`, and `ARCH.UNCLASSIFIED` findings. It uses a fingerprint plus occurrence count, not line numbers; new occurrences beyond the recorded count fail. Changing a metric count changes its fingerprint. Baselines do not waive governance, test integrity, cgo, custom/security rules, or analyzer failures. They are intentionally coarse: if a violation disappears and another identical one appears in the same file, a stale fingerprint can still cover it. Review and shrink baselines regularly; never allow an agent to regenerate the approved baseline itself.

A maintainer may use a narrowly scoped exception for a necessary change (e.g. a legitimate test refactor). Example (replace with actual output):

```json
{
  "rule": "TEST.MODIFIED",
  "path": "internal/catalog/item_test.go",
  "fingerprint": "REPLACE_WITH_EXACT_64_CHARACTER_SHA256",
  "reason": "Approved test refactor, review ticket ENG-42",
  "expires": "2027-01-15"
}
```

For dependency/test-content changes the fingerprint binds the old and new content (and dependency modes), making it specific to the proposed change. Static rule fingerprints are rule/path/anchor based, and identical matches in a file share a fingerprint; an exception can waive identical findings in that file. `GOV.PROTECTED` and all `SYS.*` are non-waivable. An expired exception does not suppress the diagnostic. Store exceptions only in the independently reviewed trusted policy; changing it in a candidate branch never grants authority. A legitimate governance change needs a separate maintainer-controlled approval and validation process, not a broad permanent bypass.

## Native polyglot analysis

Configure the `analysis` policy object: `languages` (`go`, `python`, `typescript`), `python_roots`, `typescript_aliases`, `forbidden_imports` (same scoped rule shape as Go imports), `require_resolved_local_imports`, `forbid_dynamic_imports`, `forbid_cycles`, `duplicate_min_nodes`, `duplicate_severity`, and opt-in `plugins`. See [NATIVE_ANALYSIS.md](NATIVE_ANALYSIS.md).

| Diagnostic | Meaning |
| --- | --- |
| SYS.ADAPTER | A selected parser is unavailable, invalid, timed out or failed to parse a file; error, non-waivable |
| ARCH.FORBIDDEN_IMPORT | Scoped forbidden raw import specifier |
| ARCH.DYNAMIC_IMPORT | Recognized non-literal import when forbidden |
| ARCH.UNRESOLVED_IMPORT | Known local import could not be resolved when required |
| ARCH.POLYGLOT_CYCLE | Cycle in resolved non-Go file imports |
| ARCH.LAYER_IMPORT / ARCH.UNCLASSIFIED / ARCH.AMBIGUOUS_LAYER | Directory-layer restrictions for selected native adapters |
| QUAL.FUNC_LINES / QUAL.COMPLEXITY | Function size/estimated complexity for native adapters |
| QUAL.STRUCTURAL_DUPLICATE | Same normalized AST shape; reuse candidate only, warning by default |

Optional local embedding findings are never static error diagnostics. Task-level acceptance returns a separate JSON contract report; signed evidence is validated independently of this rule list. See [TASK_ACCEPTANCE.md](TASK_ACCEPTANCE.md).

## Component contracts

See [Component contracts](COMPONENT_CONTRACTS.md) for all `COMP.*` rules, per-directory requirements, conditional files, naming, content and import isolation. These apply to every selected snapshot and are not baseline-eligible.

## Engineering standards

`standards` introduces `STD.*` rules, per-file or scope-wide usage evidence, explicit applicability, required/forbidden patterns and advisory/acceptance-only guidance. `validation_checks` creates mandatory external task evidence obligations. `guardgo compose` supports additive rule packs. See the [complete configuration and workflow reference](ENGINEERING_STANDARDS.md).
