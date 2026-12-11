# Engineering standards as code

GoGuardian is the project-specific engineering gate. It complements Ruff, ESLint, TypeScript, Go vet, compilers, security tools and test frameworks. It does not duplicate their general-purpose rules. A project can be Go, Python, TypeScript/JavaScript, a polyglot monorepo or another language. Native Go, Python and TS/JS adapters expose normalized syntactic API usage. Other languages can use generic structure/content/governance checks, external validation commands or a trusted digest-pinned native adapter implementing the usage protocol.

## 🧭 Choose how to verify the standard

| Team expectation | Policy mechanism | Evidence to read |
|---|---|---|
| Explain how contributors should name files | Advisory instruction | Generated guidance or a planning report. |
| Require the team logging library in selected Python files | Static standard with scoped import or call evidence | The matching path, usage and diagnostic in the report. |
| Prove the logging path actually runs | Acceptance standard and an independent test | A signed result for the exact submitted commit. |

For a complete example, run `guardgo validate-policy --config examples/python-agent-standards.guardgo.json` from a source checkout. This verifies the schema. Use the rules against a project to see which scopes actually match.

## Configure a new project

```sh
guardgo inspect --deep
guardgo propose --deep > /tmp/guardgo-base.json
guardgo packs
guardgo pack --name python-langgraph > /tmp/agent-pack.json
# Edit the exported pack for your actual architecture, paths, allowed abstractions.
guardgo compose --config /tmp/guardgo-base.json \
  --pack builtin:python-loguru \
  --pack builtin:python-click \
  --pack /tmp/agent-pack.json \
  --pack builtin:python-validation > /tmp/guardgo-proposed.json
guardgo validate-policy --config /tmp/guardgo-proposed.json
# After human review, copy to .guardgo.json; do not overwrite approved policy blindly.
guardgo check --config /tmp/guardgo-proposed.json --static-only
```

The eight built-in packs are illustrative choices, not universal architecture requirements. Select only the desired packs. The Python examples assume `src/`, the Go examples assume `internal/` and `cmd/`, and the frontend examples assume `src/features/` or `app/`. Adjust the paths, import patterns, root layout and approved abstractions for the project, particularly for monorepos. Customize the validation commands and working directories. An exported pack can be reused across projects. `compose` writes a draft to stdout only. Its schema is additive and rejects duplicate rule/check/component/layer IDs and conflicting alias definitions. It does not support overrides, ignore additions or exceptions; review the new policy and changed analysis coverage before approval. `validate-policy` checks schema and references, not whether a scope has relevant files.

## Rule types

| Field | Meaning |
| --- | --- |
| `id`, `instruction`, `reason` | Stable `STD.*` identifier, what agents should do and why |
| `severity` | `error` blocks; `warning` reports (optionally blocks via `--warnings-as-errors`); `acceptance` requires external checks; `advisory` is guidance only |
| `language` | `go`, `python`, `typescript` (also JS), or approved adapter language |
| `paths`, `except` | Repository-relative glob scope and explicit exclusions |
| `require_scope` | Fail if no enabled, nonignored source file matches |
| `per` | `file` (default) or `scope` (all selected source files as one unit) |
| `when_any` | Apply only if one of these evidence patterns is found in the unit |
| `require_any` | At least one of the alternatives must be present |
| `require_all` | Every listed pattern must be present |
| `forbid` | Reject every matching observed pattern |
| `requires_checks` | Link guidance to independently required validation-check IDs |

Evidence patterns use Go RE2 regex matching, not shell globs. Anchor patterns (`^...$`) where exact matching is intended. `kind` is `import`, `call`, or `jsx`. `module_regex` is required; `member_regex` is required for call/JSX and optional for imports. Multiple rules can overlap. Use component contracts for per-agent/file layout, not a scope-wide existence test for a per-component invariant.

Example: CLI must use Click (or an approved shared CLI abstraction) in every entry point. Merely importing it does not pass:

```json
{
  "id": "STD.PY_CLI",
  "instruction": "Use Click or the approved shared CLI factory.",
  "reason": "Consistent validation and command lifecycle.",
  "severity": "error",
  "language": "python",
  "paths": ["src/**/cli.py"],
  "require_scope": true,
  "require_any": [
    {"kind": "call", "module_regex": "^click$", "member_regex": "^(command|group|Command|Group)$"},
    {"kind": "call", "module_regex": "^shared\\.cli$", "member_regex": "^build_cli$"}
  ],
  "forbid": [{"kind": "import", "module_regex": "^argparse(?:\\.|$)"}]
}
```

Other examples: prohibit the standard Python `logging` import or direct unshadowed `print()` in application files, while allowing a logging bridge or CLI output; require the approved LangGraph `StateGraph` or shared factory call in agent entrypoints; forbid specific provider imports outside the model gateway; reject intrinsic HTML controls (`module_regex: ^<intrinsic>$`) where MUI or shared controls are mandated; require TanStack Query or the shared query abstraction in client query modules; reject direct global fetch (`^<global>$`) in feature modules; forbid `fmt.Print*` or `log` imports in Go service packages. Export the appropriate pack for full examples.

## Scope and evidence limits

Go resolves direct imported package aliases using the AST, not full Go type checking. Python tracks unambiguous module-level import aliases and decorators and conservatively rejects shadowed names; nested imports, wildcard imports, rebinding, assigned aliases and dynamic dispatch are not fully resolved. TS/JS uses an in-memory TypeScript binder for direct imported aliases/calls and JSX without resolving external package types or loading project configuration. Type-only imports do not count as runtime calls. Calls on constructed objects, runtime reflection, local wrapper internals, re-export chains and monkey patching require additional checks. A syntactic call could be unreachable or irrelevant; it is not proof of actual runtime use. Prefer architecture boundaries and independent behavior tests for critical guarantees.

`when_any` is conditional, not a requirement that the trigger exist. A conditional rule with no trigger does not pass a positive obligation. For mandatory usage use unconditional `require_any`/`require_all`, and `require_scope` or per-component required files. Inspect report statuses: `static_pass`, `findings`, `not_applicable`, `not_checked`, `incomplete`, `pending_acceptance`, `advisory`. Findings may be waived by reviewed fingerprint-bound exceptions. Changed-only checks are incremental feedback, not final enforcement. Enabled parser failure is a blocking system error. Static reports list pending external validation checks even when the static exit code is zero.

## Instructions, skills and enforcement

```sh
guardgo standards --policy-ref "$APPROVED_SHA" > /tmp/approved-standards.md
guardgo standards --policy-ref "$APPROVED_SHA" --file src/agents/research/agent.py
guardgo plan --policy-ref "$APPROVED_SHA" --query 'add a research agent'
```

Review generated Markdown and merge into `AGENTS.md`, Claude project instructions or skills. MCP exposes `engineering_standards`, `plan_change`, and the other read-only tools. The policy is the source of authority. Generated instructions communicate rules; they do not enforce them. Code edits, Git hooks and independent CI enforce approved checks. Guidance with no objectively testable criterion belongs in an advisory rule. For functional/semantic obligations specify independent tests and link them with `requires_checks`.

## Mandatory validation checks

`validation_checks` declares globally required external validation obligations. Commands are argument vectors; there is no shell interpolation by the engine. Working directories must be repository-relative. Timeout defaults to 300 seconds (maximum 7200 seconds). All declared IDs must appear in every approved task's `required_tests`; no task can omit them. Add task-specific obligations (e.g. hidden prompt-loading tests, no side effects, tenant isolation, coverage, mutation tests, benchmark regressions) as needed. The task gate rejects failed, missing, expired, wrong-policy or wrong-commit signed evidence.

```json
{
  "validation_checks": [
    {"id":"ruff-lint","description":"Ruff checks","command":["ruff","check","."],"timeout_seconds":120},
    {"id":"ruff-format","description":"No formatting regressions","command":["ruff","format","--check","."],"timeout_seconds":120},
    {"id":"agent-acceptance","description":"Independent prompt loading and agent behavior tests","command":["/trusted/bin/test-agent-contract"],"timeout_seconds":600}
  ],
  "standards": [{
    "id":"STD.AGENT_BEHAVIOR","severity":"acceptance",
    "instruction":"Load the external prompt and stop at approved execution limits.",
    "reason":"Prompt existence alone does not demonstrate behavior.",
    "requires_checks":["agent-acceptance"]
  }]
}
```

The above is a policy fragment; the trusted harness must be supplied by the maintainer. Ruff checks are no-fix checks. Use `ruff`, `pytest`, `mypy`, `pyright`, `go test`, `tsc`, ESLint, browser tests, performance checks, vulnerability scanners, domain-specific tests or trusted executables according to project needs. Tools and configuration must be pinned and protected independently. Never allow the agent to choose its own acceptance commands or edit the acceptance harness.

## Automated acceptance workflow

1. Pin approved policy and task manifest at an immutable trusted Git SHA. Protect rule config, workflows, task/test sources, dependency manifests, compiler/linter/test settings and signing keys.
2. Before work, agent reads `standards` and `plan`, follows approved component contracts, and runs fast `check --changed` feedback.
3. Independent CI checks the exact candidate commit using `check --head HEAD_SHA --base BASE_SHA --policy-ref APPROVED_SHA` (use actual SHA variables, not candidate-controlled names). A full check is required; not `--changed` or `--static-only`.
4. Independent runner runs mandatory project and task tests in a credential-free, network/resource-controlled environment. It preserves logs, actual candidate/policy identity, and results. It must not rely solely on test code the candidate controls.
5. Independent signer authenticates the runner output, verifies the test/runner identities and results, signs evidence with a private key unavailable to the candidate. A protected required status check runs `accept` against the exact task, policy, base, head and evidence. Only that gate can approve the configured acceptance contract.

`guardgo validation-plan --policy-ref "$APPROVED_SHA"` prints the required commands. A trusted operator can optionally use the included `run-checks` helper **inside an externally isolated disposable runner**:

```sh
guardgo run-checks --root /read-only/repo --policy-ref "$APPROVED_SHA" \
  --base "$BASE_SHA" --head "$HEAD_SHA" --isolated-runner > /trusted-output/results.json
```

`run-checks` uses a fresh exact regular-file snapshot per command, external executable resolution, minimal inherited environment, temporary home, timeout, capped displayed logs and full output hash. It returns 1 for failed checks and 2 for setup failure. It does **not** implement OS/container isolation. The acknowledgement flag does not create a sandbox. Child processes can execute candidate code; do not run it in a privileged session or with secrets, signing keys, host sockets or writable trusted code. Use a disposable VM/container with read-only trusted inputs, no network as appropriate, resource limits and a pre-provisioned toolchain. Candidate dependencies, packages, tests and config can be malicious; trusted independent test harnesses and pinned settings are essential. `run-checks` does not install dependencies, follow symlinks, initialize submodules, include Git metadata or handle files above the existing 4 MiB read cap; total snapshot cap is 512 MiB. For large repos, language dependency provisioning or special checkout needs, use your existing independently isolated CI runner instead.

Runner stdout is an **unsigned** receipt with `version`, `base`, `head`, `policy_sha256`, and `results` (`id`, `passed`, `evidence_sha256`). It is not proof of execution or a trusted authorization. The signer may combine results from authenticated independent task-specific runners using the same binding, before invoking `attest`. RC.3 requires a bound receipt for policies with mandatory project checks. Older unbound result arrays remain accepted only when no project validation checks are declared. Newly signed evidence includes the approved policy SHA-256; old RC.2 evidence must be re-attested, not reused. Keep signer and runner separate. See [task acceptance](TASK_ACCEPTANCE.md).

**No linter can guarantee that all code is correct or free from vulnerabilities.** The point is to make the specified expectations executable, visible, repeatable and independently enforceable. A passing gate proves compliance with the configured, actually executed checks, within their known limits. Review the policy, independent behavioral tests, coverage and security requirements, and monitor their effectiveness on real projects.
