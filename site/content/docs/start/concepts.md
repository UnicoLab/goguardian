---
title: Read a finding
weight: 40
---

A finding tells you which rule fired, where to look, and what the rule expects. For example, a Bookshop policy that requires a contributor guide can produce this line:

```text
ERROR [ARCH.REQUIRED_PATH] CONTRIBUTING.md:1 — Required repository path is missing.
```

| Part | How to use it |
|---|---|
| `ERROR` | This finding affects the check’s exit status. |
| `ARCH.REQUIRED_PATH` | Look up the diagnostic in the [rule catalog]({{< relref "/docs/reference/rules" >}}). |
| `CONTRIBUTING.md:1` | Start at that path. An expected file can appear here even while missing. |
| Message and fix hint | Restore the file or review the rule with the person who owns the policy. |

## What should I do next?

- **🔴 Error** — Fix the file and rerun the same check.
- **🟡 Warning** — Review the finding. A warning fails a check when `--warnings-as-errors` is active.
- **🕒 Pending check** — The policy requires an external result. Use your trusted runner for [independent acceptance]({{< relref "/docs/guides/task-acceptance" >}}).
- **✅ Pass** — The configured error-level checks passed for the selected files. Continue with the project’s tests.

**Which files were checked?** Studio tests what is on disk when you click **Test draft**. A pull request check can read the exact submitted commit using the target branch’s policy. A saved report reflects the snapshot named in the report.
