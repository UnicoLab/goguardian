# Integration guide

## Git hooks

After the policy is committed on a trusted branch, inspect `git config --get core.hooksPath` and existing hooks. Do not overwrite an existing hook or hook manager. Merge the included examples into your setup, or if you have no existing configuration, copy `integrations/git/pre-commit` and optionally `pre-push` to a dedicated trusted hooks directory and set `git config core.hooksPath /absolute/path/to/that/directory`. Make the scripts executable. Set `GUARDGO_BIN` to the independently installed executable, if it is not on PATH. The pre-commit hook reads staged blob objects from the index. The pre-push example requires `GUARDGO_BASE=origin/main` (or another appropriate base) for a new remote branch. It validates net changes between branch snapshots, not each intermediate commit. These hooks are advisory from a security perspective; `--no-verify` and local modifications can bypass them.

## Claude Code and Codex

Merge (do not overwrite) `integrations/claude/settings.fragment.json` into the appropriate Claude Code settings, or `integrations/codex/hooks.fragment.json` into the supported Codex hooks configuration. Prefer a trusted user/managed setting rather than a candidate-editable project file. Review and trust hook definitions as required by the client. If a reviewed baseline is used, append `--baseline .guardgo-baseline.json` to the hook commands. For longer-running branches use a trusted comparison ref `--base origin/main` and `--policy-ref origin/main` instead of local HEAD (use an appropriate up-to-date merge-base for divergent branches). The examples use local HEAD for convenience; it is not an authoritative branch security boundary.

The `agent-hook` command consumes JSON with `cwd`, `hook_event_name`, and `stop_hook_active`. On failure, it prints diagnostics on stderr and returns 2. On success it prints `{}` with exit 0. If an active Stop/SubagentStop retry has already occurred, it avoids an infinite retry and leaves final enforcement to Git and CI. A PostToolUse hook may report feedback after an edit; it does not undo that edit. Hook events and support differ across agent versions; the provided snippets and payload logic have unit tests but were not installed or exercised in actual Claude/Codex clients here.

Reference: [Claude Code hooks documentation](https://code.claude.com/docs/en/hooks), [Codex hooks documentation](https://developers.openai.com/docs/hooks).

Append `integrations/AGENTS.fragment.md` to the repository's existing agent instructions; do not replace them.

## Independent CI

`integrations/github/guardgo.yml` is an example of a read-only `pull_request` workflow. It builds the validator source from the **trusted target branch**, reads policy and optional baseline from that branch, and scans the candidate SHA as data. It does not build or run candidate code. Bootstrap the validator under `tools/guardgo` on the target branch first. Ensure the runner has a suitable Go installation and access to both commits; the example uses the runner's installed toolchain. The check compares the candidate against the merge-base to avoid interpreting unrelated target-branch changes as candidate edits, while loading the policy from the actual target tip. Require branches to be up to date or use a merge queue with an appropriate required-workflow trigger. Do not use this sample unmodified for a merge queue.

A repository-local workflow can be changed by a candidate. For stronger enforcement, have an organization-level required workflow or separately controlled CI publish the required status, restrict write permissions, require human reviews for policy and workflow changes, and disallow ordinary bypass. Use the expected trusted status source if supported. The sample workflow alone does not provide those controls. Configure a separate human-reviewed governance procedure for deliberate policy/validator/baseline upgrades; ordinary code PRs must not be able to authorize their own exceptions. Do not run untrusted code under a privileged `pull_request_target` workflow or provide secrets to tests from untrusted PRs.

Separately run project-specific CI jobs in an isolated environment: `CGO_ENABLED=0 go test ./...`, production builds, `go vet`, golangci-lint, coverage comparison, dependency/security checks, fuzz/property tests, and approved benchmark regression gates. Frontend: run TypeScript compiler checks, ESLint with actual architectural rules, dependency-cruiser, and the application's test suite. GuardGo only provides regex/name heuristics for TS in v0.1.

Reference: [GitHub protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches).

## Hive-specific follow-on (requires actual repository audit)

1. Discover the real module(s), directories, import graph and existing test conventions. Use `guardgo map --format json` plus the actual source and architecture documentation. The sample Hive layer structure is not an assertion about the current code.
2. Establish enforceable boundaries for typed signals, world model, reasoning engine, inference adapters, data access, authorization, actions and audit. Establish clear exception ownership.
3. Write typed analyzers (`go/analysis`, `go/types`, SSA as needed) and independent behavioral tests for specific business invariants: neural proposals cannot reach actionable output without verification; evidence and provenance survive recommendation construction; abstention is possible; simulated actions cannot mutate production; tenant and sovereignty controls cannot be bypassed. Do not claim these invariants are implemented or enforced until tested against the actual code.
4. Protect trusted test fixtures, held-out benchmark inputs, expected results, runner code and evaluation thresholds. Add mutation/differential/property testing, compile-time API constraints, coverage and performance budgets to independent CI. Prevent candidate code from reading holdout answers through isolation, not only path linting.
5. Add more typed analyzers for direct repository accesses, errors, dependency injection, logging and reuse; add TS AST-based ESLint integrations. Expose read-only structural map and policy explanations via MCP only when required. An MCP service or code semantic index is not included in this release.

The current engine is intentionally reusable for other Go repositories: no Hive package names or project-specific business assumptions are embedded in its analyzer.

## 1.0 RC agent/MCP and acceptance

See [integrations/mcp](../integrations/mcp/) for Claude/Codex stdio configurations; pin approved policy/base SHAs at server startup. `guardgo mcp` exposes inspect, architecture index, templates, structural duplicates, plan, reuse, impact and check tools. Agents cannot select another repository or override trusted refs via tool arguments. Install runtimes and environment variables before launching the server. `integrations/claude/pre-edit.fragment.json` illustrates supported file edit events and task-aware path checks. Merge fragments with existing settings rather than replacing them. Agent clients and hosted hook schemas need end-to-end testing in their installed versions. `guardgo accept` uses a protected task contract and independently signed results; see [TASK_ACCEPTANCE.md](TASK_ACCEPTANCE.md). Local hooks never replace independently managed required CI.
