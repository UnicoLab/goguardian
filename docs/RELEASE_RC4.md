# GoGuardian 1.0.0-rc.4

Maintainer experience and policy verification. All previous capabilities are preserved.

- `onboard`: conservative repository draft with explicit pack selection and tool-readiness hints.
- `studio`: offline browser editor, built-in pack selection, quick standards fields, complete item/JSON editing and draft export.
- `doctor`: trusted path availability, never executes candidate commands.
- `policy-diff`: structured, full-section review with rule IDs, raw policy identity, optional pinned comparison source and fail-on-change.
- `simulate`: same immutable commit, two policies, multiset finding changes; static-only, no baseline, refuses executable plugins.
- `rule-lab`: exact static diagnostic expectations, evaluated-scope assertions and optional positive/negative fixture coverage.
- `scaffold`: read-only directory contract blueprint, not placeholder code generation.
- `explain`: exact configured rule definition and policy identity; new MCP rule/readiness tools.
- `review`: Markdown remediation brief and local HTML cockpit; `check` also supports SARIF and report context metadata.
- `accept --format html|markdown`: actual task verdict and independently verified evidence identities and check result hashes.

See `POLICY_LIFECYCLE.md` for examples, and `TEST_REPORT.md` for test scope and limitations. The editor does not approve any draft. No task is accepted by a static report alone. All existing commands and checks remain available. No registry publication or public licensing decision.
