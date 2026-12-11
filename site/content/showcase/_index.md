---
title: See GoGuardian in action
weight: 2
toc: false
---

## Try an example in your browser

Choose a task below. Each interactive sample opens with synthetic project data. To check your own files, run `guardgo studio` in your project folder.

{{< gg-showcase >}}

## 🔎 Read the Research Agents report

The sample contains six errors and three pending independent checks. Select a rule in the report to see the file and fix hint.

| Finding | What to look for |
|---|---|
| `COMP.REQUIRED` | One agent is missing its system prompt. Another required file is a tool test. |
| `STD.PY_LOGURU` | A source file imports standard logging where the project expects Loguru. |
| `STD.PY_LANGGRAPH` | The expected LangGraph construction is missing in scope. |
| `STD.PY_CLICK_CLI` | An argparse import and missing Click usage produce two findings. |

Remove the logging rule in a draft and compare it on the **same commit**. The report now has fewer findings even though the source file still imports standard logging. [Review policy changes]({{< relref "/docs/guides/policy-lifecycle" >}})

## Reproduce the sample locally

From a source checkout with Go, Git and Python, choose a new output directory.

```sh
make build
./scripts/demo-ux.sh /tmp/goguardian-demo-new
```

Open `policy-studio.html` to edit a sample draft or `validation-cockpit.html` to filter the saved findings. [Read the verification scope]({{< relref "/docs/maintain/verification" >}})
