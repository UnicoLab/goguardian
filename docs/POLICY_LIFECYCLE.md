# Review a policy change

A policy change can remove findings even when every line of application code stays the same. Compare both policies on one commit, then review what changed before sharing the new rules.

## 📝 Compare a saved draft

```sh
guardgo import team.yaml
guardgo simulate
```

Read the **introduced** and **removed** findings. For example, removing the required-file rule for `CONTRIBUTING.md` clears its missing-file finding. Decide whether the team still wants the requirement. Use `guardgo apply` after review to adopt the draft. [Everyday draft commands](EVERYDAY.md)

## Pin the inputs for review

Use a fresh draft path and substitute the actual approved and candidate commit IDs.

```sh
guardgo policy-diff --policy-ref APPROVED_SHA --from .guardgo.json --to /tmp/draft.guardgo.json
guardgo simulate --policy-ref APPROVED_SHA --from .guardgo.json --to /tmp/draft.guardgo.json --head CANDIDATE_SHA
```

| Tool | What is held fixed | What to read |
|---|---|---|
| `policy-diff` | The approved policy when `--policy-ref` is supplied. Otherwise both inputs are local. | Changed sections, IDs, values and exact file hashes. `--fail-on-change` exits 1 on decoded changes. |
| `simulate` | One resolved Git commit, evaluation date and static scope for both runs. | Added or removed findings, their severity, counts and waiver identities. System diagnostic failures exit 2. |

Simulation excludes baselines, external test commands and executable plugins. An ordinary diff exit of 0 means the tool generated the comparison. Raw policy bytes and decoded equality serve different purposes for signing.

## 🧪 Test the rule itself

From a source checkout, run the supplied example:

```sh
guardgo rule-lab --config examples/rule-lab/policy.json --manifest examples/rule-lab/manifest.json
```

| Fixture setting | What it verifies |
|---|---|
| `expect` | Exact counts of active diagnostics by ID, including warnings. `{}` expects none. |
| `expect_evaluated` | At least the specified number of units were actually checked for a standard. |
| `require_covered_standards` | A targeted positive and negative case both match their expectations for each listed static standard. |

Fixture paths resolve within the manifest directory. The lab rejects system failures as successful negative tests and refuses executable plugins. A mismatch or coverage gap exits 1. An inaccessible or malformed fixture exits 2. Independently review fixture policies and examples when they serve as a gate.

## Give an agent a scoped task

```sh
guardgo scaffold --policy-ref APPROVED_SHA --contract python-autonomous-agent --component src/agents/new_agent
guardgo explain --policy-ref APPROVED_SHA --rule STD.PY_LANGGRAPH
guardgo plan --policy-ref APPROVED_SHA --query 'Add an autonomous research agent'
```

`scaffold` prints a blueprint of paths, alternatives and constraints. `explain` returns the configured definition and policy identity for named custom rules, standards, components and validation checks. Find built-in IDs in the [rule catalog](RULES.md). MCP clients can use `explain_rule` and `tool_readiness` against the pinned policy.

## Share a report

```sh
guardgo review --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA --format html > review.html
guardgo check --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA --format sarif > findings.sarif
```

Markdown is the default review format. HTML lets reviewers filter findings. SARIF carries levels, rule IDs, paths where available, fingerprints and external suppressions. Read the report header for the snapshot, policy, scope, baseline and warning behavior. Pending independent checks are listed even when all static rules pass. The exit status remains available to automation.

For a signed task verdict, run `guardgo accept` with the approved task, base, candidate and independently sourced evidence. Keep the original receipt and signature alongside the report. [Protected task acceptance](TASK_ACCEPTANCE.md)
