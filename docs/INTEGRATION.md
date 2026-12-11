# Integration guide

For a standard GitHub repository, run **`guardgo setup --ci`** and [follow the two-file setup](PROJECT_CI.md). The options below are for teams adding hooks, agent integrations, or separately controlled gates.


## 🧭 Choose an integration

| When you want feedback | Entry point | Source of truth |
|---|---|---|
| While editing | Agent hook or `guardgo preflight` | The approved scope and paths selected by the operator. |
| Before committing | [Pre-commit example](../integrations/git/pre-commit) | The staged Git index. |
| When opening a PR | `guardgo setup --ci` | Target branch policy and exact candidate commit. |
| After a task finishes | `guardgo accept` | Protected manifest and independently signed results. |

## Git hooks

1. Commit the reviewed policy on a trusted branch. Run `git config --get core.hooksPath` and check for an existing hook manager.
2. Merge the [pre-commit](../integrations/git/pre-commit) and optional [pre-push](../integrations/git/pre-push) examples into that setup. For a fresh setup, put executable scripts in a dedicated trusted directory and point `core.hooksPath` at it.
3. If the checker is outside PATH, set `GUARDGO_BIN` to its installed executable. For a new remote branch, set `GUARDGO_BASE` to a trusted base such as `origin/main`.

The commit hook reads the staged blobs. The push hook compares the branch snapshots as a whole. A contributor controls local hooks, so use independent CI for the required decision.

## Claude Code and Codex

Merge (do not overwrite) `integrations/claude/settings.fragment.json` into the appropriate Claude Code settings, or `integrations/codex/hooks.fragment.json` into the supported Codex hooks configuration. Prefer a trusted user/managed setting rather than a candidate-editable project file. Review and trust hook definitions as required by the client. If a reviewed baseline is used, append `--baseline .guardgo-baseline.json` to the hook commands. For longer-running branches use a trusted comparison ref `--base origin/main` and `--policy-ref origin/main` instead of local HEAD (use an appropriate up-to-date merge-base for divergent branches). The examples use local HEAD for convenience; it is not an authoritative branch security boundary.

The `agent-hook` command consumes JSON with `cwd`, `hook_event_name`, and `stop_hook_active`. On failure, it prints diagnostics on stderr and returns 2. On success it prints `{}` with exit 0. If an active Stop/SubagentStop retry has already occurred, it avoids an infinite retry and leaves final enforcement to Git and CI. A PostToolUse hook may report feedback after an edit; it does not undo that edit. Hook events and support differ across agent versions; the provided snippets and payload logic have unit tests but were not installed or exercised in actual Claude/Codex clients here.

Reference: [Claude Code hooks documentation](https://code.claude.com/docs/en/hooks), [Codex hooks documentation](https://developers.openai.com/docs/hooks).

Append `integrations/AGENTS.fragment.md` to the repository's existing agent instructions; do not replace them.

## Independent CI

`integrations/github/guardgo.yml` is an example of a read-only `pull_request` workflow. It builds the validator source from the **trusted target branch**, reads policy and optional baseline from that branch, and scans the candidate SHA as data. It does not build or run candidate code. Bootstrap the validator under `tools/guardgo` on the target branch first. Ensure the runner has a suitable Go installation and access to both commits; the example uses the runner's installed toolchain. The check compares the candidate against the merge-base to avoid interpreting unrelated target-branch changes as candidate edits, while loading the policy from the actual target tip. Require branches to be up to date or use a merge queue with an appropriate required-workflow trigger. Do not use this sample unmodified for a merge queue.

A repository-local workflow can be changed by a candidate. For stronger enforcement, have an organization-level required workflow or separately controlled CI publish the required status, restrict write permissions, require human reviews for policy and workflow changes, and disallow ordinary bypass. Use the expected trusted status source if supported. The sample workflow alone does not provide those controls. Configure a separate human-reviewed governance procedure for deliberate policy/validator/baseline upgrades; ordinary code PRs must not be able to authorize their own exceptions. Do not run untrusted code under a privileged `pull_request_target` workflow or provide secrets to tests from untrusted PRs.

Separately run project-specific CI jobs in an isolated environment: `CGO_ENABLED=0 go test ./...`, production builds, `go vet`, golangci-lint, coverage comparison, dependency/security checks, fuzz/property tests, and approved benchmark regression gates. Frontend: run TypeScript compiler checks, ESLint with actual architectural rules, dependency-cruiser, and the application's test suite. Use the native compiler adapter for project-specific TypeScript rules.

Reference: [GitHub protected branches](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches).

## Agent integration and acceptance

See [integrations/mcp](../integrations/mcp/) for Claude/Codex stdio configurations; pin approved policy/base SHAs at server startup. `guardgo mcp` exposes inspect, architecture index, templates, structural duplicates, plan, reuse, impact and check tools. Agents cannot select another repository or override trusted refs via tool arguments. Install runtimes and environment variables before launching the server. `integrations/claude/pre-edit.fragment.json` illustrates supported file edit events and task-aware path checks. Merge fragments with existing settings rather than replacing them. Agent clients and hosted hook schemas need end-to-end testing in their installed versions. `guardgo accept` uses a protected task contract and independently signed results; see [TASK_ACCEPTANCE.md](TASK_ACCEPTANCE.md). Local hooks never replace independently managed required CI.
