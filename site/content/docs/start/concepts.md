---
title: Concepts & trust boundaries
weight: 30
---

## Three different kinds of expectations

| Expectation | Appropriate evidence |
|---|---|
| Every autonomous agent has an externalized system prompt | A component contract requiring a non-empty file |
| An orchestration entry point uses an approved API | Alias-aware syntactic import/call rules |
| The agent loads that prompt and terminates under a budget | Independent behavioral acceptance tests |
| Prefer a simpler design | Guidance or advisory findings, reviewed by a maintainer |

Do not promote subjective advice to a hard gate without an objective criterion. A syntactically valid call may be unreachable; a non-empty file may still contain incorrect content.

## One policy, different consumers

The constitution is the source of authority. `standards` generates agent guidance from it; `scaffold` derives a read-only component blueprint; `plan` and MCP suggest existing abstractions. `check` validates approved static rules. `accept` evaluates task scope and independently signed evidence against pinned identities.

## Snapshot versus policy identity

GoGuardian can read the working tree, Git index or a committed snapshot. Use the actual Git index for staged hooks and a full immutable candidate commit for CI. Read the policy, approved task manifest and any baseline from an independently trusted ref. Avoid letting the candidate branch select or change its own gate.

## Local intelligence is optional

The architecture brain consumes bounded repository evidence and can propose layers and reuse candidates using an already installed local model. It does not approve policies. The deterministic validation path does not require an LLM.

## External tools are complementary

GoGuardian does not replace Ruff, ESLint, type checkers, security scanners or acceptance tests. It can declare mandatory external check IDs and verify their signed evidence. External test execution must be isolated by the operator. Read the [security model]({{< relref "/docs/reference/security" >}}) for the complete trust boundary.
