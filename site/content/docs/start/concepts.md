---
title: What the results mean
weight: 40
---

A **policy** is your project’s list of rules. A **draft** lets you try different rules before changing that list.

| You see | What it means | What to do |
|---|---|---|
| Error | A configured rule found a problem | Open the file named in the finding and read the suggested fix. |
| Warning | Something deserves a closer look | Review it with your team. By default a warning alone passes the check. |
| Pending check | The policy asks for an external test | Run it with your independent test runner if you need that evidence. |
| Pass | The configured error-level rules passed | Continue your normal tests and review. |

Studio tests the current files when you click **Test draft**. A pull request check can use the rules already on the target branch. That lets your team review proposed rule changes separately.

If a task needs signed test results for a particular commit, see [independent acceptance]({{< relref "/docs/guides/task-acceptance" >}}). You can leave that out of a local setup.
