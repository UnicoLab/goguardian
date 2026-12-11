# Component contracts

A component is a directory containing tracked files, such as an agent, feature, service, ML pipeline or plugin. Every directory matched by a `roots` glob is validated independently. This is a language-agnostic policy capability: it is not a Python linter.

## 📁 Read a folder as a contract

Suppose each agent needs a prompt. An agent that has tools also needs tool tests.

```text
src/agents/
  research/
    prompts/system.md
    tools/search.py
    tests/test_tools.py
  planner/
    prompts/system.md
```

With the contract below, removing `research/tests/test_tools.py` produces `COMP.REQUIRED` for the research agent. The planner has no matching tool, so the conditional test requirement stays inactive there.

## Quick start

1. Run `guardgo templates` to inspect candidate layouts. Agent collections named `agents/` with source-bearing subdirectories receive an advisory component-contract candidate; no such candidate is silently added to the active policy.
2. Adapt `examples/agents.guardgo.json` or add `component_contracts` to the existing policy. Keep existing protected paths and tests. The example uses `src/agents/*`, `src/shared/**`, Python AST, and a specific Markdown prompt format: change these choices to match your project.
3. Run `guardgo check --static-only` and review diagnostics. Commit the reviewed policy independently before enabling the hooks.
4. Install Ruff in your trusted development environment and merge `integrations/pre-commit.python.yaml` into your pre-commit configuration. Run the independent CI gate against a pinned policy and exact candidate commit. Ruff checks Python formatting/style; GoGuardian checks the component contract, dependency/test integrity and policy protection.

## Configuration

| Field | Semantics |
| --- | --- |
| `id` | Unique stable contract ID. |
| `roots` | Required repository-relative directory globs; `src/agents/*` matches each direct child directory. |
| `exclude_roots` | Explicit repository-relative exclusions for roots, e.g. shared utilities. |
| `severity` | `error` (default) or `warning`. Use separate contracts for different severities. |
| `name_regex` | Optional RE2 regex on the component's directory basename. Anchor it if a full match is wanted. |
| `min_instances` | Minimum number of matched directories (default 0). |
| `protect_instances` | Reject removal/move of entire component relative to base snapshot, unless waived by trusted review. Requires comparison; not active in static audit. |
| `required` | Independent groups of file patterns; each group is checked within each component. |
| `allowed_files` | Optional exhaustive relative file allowlist. Omit for open layouts. |
| `forbidden_files` | Relative patterns that must not exist, even if otherwise allowed. |
| `content` | Required/forbidden RE2 regexes for each matching file. Pair with a required group if the file must exist. |
| `isolate_imports` | Disallow resolved repository-local imports outside this component except approved shared paths. Requires native analysis. |
| `shared_imports` | Repository-relative allowed import targets when isolation is enabled. |

A required group has a unique `id`, `any_of` relative glob patterns, optional `min` (default 1), `max` (default unlimited), `non_empty` (trimmed content must not be empty), and `when_present` (only active if any matching path exists inside the component). Counts are unique regular files, not pattern matches. `min: 0, max: 1` expresses optional alternatives; `max: 0, min: 0` forbids matching files. The content rule's `paths` match relative files, and all `require_regex` expressions must match while none of `forbid_regex` may match. Requirements and content rules have distinct IDs within a contract.

For example:

```json
{
  "id": "agent",
  "roots": ["src/agents/*"],
  "required": [
    {"id": "prompt", "any_of": ["prompts/system.md", "prompts/system.txt"], "max": 1, "non_empty": true},
    {"id": "tool-tests", "when_present": ["tools/**/*.py"], "any_of": ["tests/test_tools.py"]}
  ],
  "isolate_imports": true,
  "shared_imports": ["src/shared/**"]
}
```

This snippet belongs inside `component_contracts` and requires an enabled language adapter and correct source roots/aliases. If you have conventional rather than isolated components, omit isolation. Use multiple contracts for different component types or overlays (e.g. strict layout, warning-only prompt heuristics). Overlapping root matches apply cumulatively.

## Diagnostics and enforcement

`COMP.REQUIRED`, `COMP.EMPTY_FILE`, `COMP.NAME`, `COMP.UNEXPECTED_FILE`, `COMP.FORBIDDEN_FILE`, `COMP.CONTENT_REQUIRED`, `COMP.CONTENT_FORBIDDEN`, `COMP.MIN_INSTANCES`, `COMP.REMOVED`, `COMP.SPECIAL_FILE`, `COMP.IMPORT_BOUNDARY`, `COMP.ANALYSIS_REQUIRED` identify the contract and offending component/file. These rules are not baseline-eligible. Existing reviewed fingerprint-bound exceptions remain available; use them sparingly. A malformed contract fails policy decoding. All component contracts run on the whole selected snapshot even with `--changed`, including deletions. The existing MCP `check_changes` and task acceptance command use the same engine; `plan` returns approved component contracts.

Contracts look at all paths visible to the snapshot, including globally ignored *tracked* paths, to avoid using `ignore` to hide missing or misplaced component files. Git-ignored untracked paths and empty directories are not in Git snapshots and are not enforceable. A component containing only a symlink or submodule does not satisfy regular file requirements. For isolation, known source types inside a component must use enabled, non-ignored analyzers. Resolution remains bounded by the adapters: dynamic, ambiguous/external-or-unresolved imports and indirect runtime dependencies are not proved absent. Use the existing dynamic/unresolved checks as appropriate, plus independent tests. Unknown languages need trusted adapters for semantic isolation.

Prompt rules verify path, content patterns and non-emptiness, not prompt quality, actual runtime use, or all possible inline string constructions. The example inline prompt rule is intentionally warning-only and lexical. To prove runtime use of a designated prompt, add a protected acceptance test that exercises the production prompt loader and checks its observed output. Do not treat a file-presence rule as equivalent to a behavioral guarantee.

## Use with Ruff

GoGuardian does not run Ruff internally or interpret Ruff diagnostics. In pre-commit, Ruff operates on staged Python files via the pre-commit framework; GoGuardian reads the Git index directly. In independent CI, pin the tool binaries/configuration outside the candidate checkout and run both against the same candidate revision. Run `ruff check .` and `ruff format --check .` in the clean candidate checkout with a trusted, approved Ruff config, then run `guardgo check --head <candidate> --base <base> --policy-ref <approved-policy>`. Keep dependency/config changes separately approved. The included sample hook is a template, not an installed hook. Do not allow the agent to edit the gate, trusted config, or required test workflow to make itself pass.
