# Test a policy change in depth

For everyday editing, use [Studio](WORKSPACES.md). Use this guide when you need repeatable results on a commit, fixture tests, or independent approval.

## Compare a saved draft

```sh
guardgo import team.yaml
guardgo simulate
```

The comparison reads the active policy and the saved draft, then checks the same Git commit twice. Read the introduced and removed findings before using `guardgo apply`. The remaining commands give you explicit control over policy paths and commit identities.

## 2. Review policy changes before adopting them

```sh
# In an existing repository, pin the approved source; the proposal is a local file.
guardgo policy-diff --policy-ref APPROVED_SHA --from .guardgo.json \
  --to /tmp/draft.guardgo.json
guardgo simulate --policy-ref APPROVED_SHA --from .guardgo.json \
  --to /tmp/draft.guardgo.json --head CANDIDATE_SHA
```

`policy-diff` compares all decoded policy sections (not textual whitespace). It lists added, removed and modified IDs in standards, layers, component contracts, validation checks and file/text rules, together with the complete before/after section values. Every changed section requires review. It reports exact source-file hashes; decoded equality is not a claim that different raw policy bytes have identical signing identity. With `--policy-ref`, the old policy is read from the exact selected commit. Without it, both policies are local files and neither is implicitly trusted. For automation, `--fail-on-change` returns 1 for any changed decoded section. Ordinary comparison exits 0 when a report is generated, not when a proposal is approved.

`simulate` requires Git and resolves `--head` once (default HEAD). Both policies run on the same commit, with the same evaluation date, full static scope, no baseline, and no external validation commands or executable plugins. It reports added/removed findings as a multiset including severity and waiver identity; repeated findings are not collapsed. A finding disappearing because a rule was removed is not a code fix. SYS.* diagnostic errors result in exit 2. Simulation is not a comparison of runtime behavior or a proof that a policy is stronger. Approve policies and policy exceptions separately from candidate changes.

## 3. Turn mistakes into repeatable tests of the rules themselves

Maintain small independent fixture repositories/directories for the relevant static rule families. Example in `examples/rule-lab/`:

```sh
guardgo rule-lab --config examples/rule-lab/policy.json \
  --manifest examples/rule-lab/manifest.json
```

A case's `expect` map requires exact counts of active diagnostics by rule ID (including warnings); an empty object expects none. SYS.* diagnostics never count as a successful negative case. `expect_evaluated` asserts minimum evaluated units for named standards, preventing vacuous positive examples. `require_covered_standards` requires an explicitly targeted evaluated positive and negative case for each listed static standard. Both cases must meet their expected counts and evaluation assertions; a nonexistent scope or waived failure does not count as a successful negative. The command exits 1 on mismatches or coverage gaps, 2 on configuration/fixture access errors. Fixture paths must be relative to and contained by the manifest directory. The lab uses static checks only and refuses executable analysis plugins. It does not replace behavioral, change-integrity, or acceptance tests. Keep the fixture policy, manifest and fixture files independently reviewed and outside the agent's control when used as a gate.

## 4. Guide agents before implementation

```sh
guardgo scaffold --policy-ref APPROVED_SHA \
  --contract python-autonomous-agent --component src/agents/new_agent
guardgo explain --policy-ref APPROVED_SHA --rule STD.PY_LANGGRAPH
guardgo plan --policy-ref APPROVED_SHA --query 'Add an autonomous research agent'
```

`scaffold` is a read-only blueprint; it checks the requested literal directory against matching/excluded roots and naming rules, enumerates alternatives, counts, non-empty constraints, conditional requirements, existing matching files, content and allowed/forbidden/import boundaries. It does not create meaningless placeholder files. `explain` returns the exact configured rule/check definition and policy identity as JSON. It covers named custom file/text rules, standards, components and validation checks; built-in diagnostic families remain in `RULES.md`. New read-only MCP tools `explain_rule` and `tool_readiness` use the MCP server's pinned policy. The existing MCP planning tool exposes approved contracts. The new blueprint is a CLI command, not a new MCP tool.

## 5. Review and repair

```sh
# Send the repair brief to the agent; report outside the checkout.
guardgo review --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA \
  > /tmp/repair-brief.md
# Searchable report with severity filtering and print layout.
guardgo review --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA \
  --format html > /tmp/validation.html
# Export code-scanning results (SARIF 2.1.0 JSON).
guardgo check --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA \
  --format sarif > /tmp/guardgo.sarif
```

Report formats preserve the existing check exit code: 0 configured checks pass, 1 active violations (or warnings-as-errors), 2 tool/config error. The report always shows pending independent validation obligations even when the static checks pass. It identifies snapshot kind, policy hash/ref, base, candidate hash for exact commits, static-only/changed-only scope, warning policy, baseline identity if applied and per-standard evaluation details. It groups findings by rule and includes fix hints, fingerprints and waivers. HTML filtering is display-only, not a policy exclusion. SARIF emits result levels, rule IDs, repository-relative artifact paths when meaningful, fingerprints and external suppressions; glob-only findings may have no precise file location. JSON report metadata is additive. Hosted code-scanning upload was not tested.

## 6. Overnight acceptance report

After the existing independent runner and signing workflow, use:

```sh
guardgo accept --policy-ref APPROVED_SHA --head CANDIDATE_SHA --base BASE_SHA \
  --task .guardgo/tasks/research.json --evidence /trusted/evidence.json \
  --format html > /trusted/overnight-review.html
```

`accept` still verifies the exact task, policy, base/candidate and signature, scope, required check IDs and architecture. HTML/Markdown output now renders the actual task verdict, violations, verified evidence digest, issued time and check result hashes. If no required evidence was verified, it explicitly says so. A green report without `accept` is not a task acceptance. A rendered report is not itself a signed attestation; re-run the trusted gate and keep the original signature/receipt. An accepted task means that its *configured* obligations passed, not that every possible defect is ruled out. Keep the independent runner, policies, baseline, signing key, hidden tests and validator outside agent control. External commands can run candidate code; use external OS/container isolation without secrets. Do not execute unreviewed analysis plugins even in ordinary static review.
