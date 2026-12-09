---
title: See GoGuardian in action
weight: 2
toc: false
---

The screenshots below come from the actual RC.4 interfaces, using a synthetic Python research-agent repository. They are not a live connected project or a production performance benchmark.

{{< gg-showcase >}}

## What the validator caught

| Problem introduced in the demo | Deterministic response |
|---|---|
| Missing system prompt | `COMP.REQUIRED` |
| Missing tool tests | `COMP.REQUIRED` |
| Standard logging import | `STD.PY_LOGURU` |
| No approved LangGraph construction | `STD.PY_LANGGRAPH` |
| `argparse` and missing Click usage | Two `STD.PY_CLICK_CLI` findings |

**Six errors, zero warnings, three pending independent checks.** Removing the logging rule reduced the finding count on the same commit, not by fixing any code. Policy simulation exposed that weakening. Rule Lab also verified a separate positive and negative fixture.

## Try it locally

From a trusted source checkout with Go, Git and Python:

```bash
make build
./scripts/demo-ux.sh /tmp/goguardian-demo-new
```

The destination must not exist. Open the generated `policy-studio.html` and `validation-cockpit.html` locally. The demonstration does not run Ruff, install models or modify your own repository.

[Policy lifecycle]({{< relref "/docs/guides/policy-lifecycle" >}}) · [Verification report]({{< relref "/docs/maintain/verification" >}})
