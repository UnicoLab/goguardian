---
title: Pick a rule pack
weight: 5
---

A rule pack adds a related group of checks to a policy. Pick one convention your team already uses. You can try it on a draft before committing it.

| If your project uses… | Try | Look for |
|---|---|---|
| Python with Loguru | `python-loguru` | Logging imports in the files covered by the pack. |
| Python with Click | `python-click` | The API used for CLI definitions. |
| Go structured logging | `go-structured-logging` | The packages where your team expects structured logs. |
| Next.js, MUI and TanStack Query | `nextjs-mui-query` | Paths and aliases that match your application. |

## 🎛️ Try a pack in Studio

1. Run `guardgo studio` and open **Ready-made rule sets** to see the available packs.
2. Add a pack to the draft. Inspect its rules and file patterns in the rule composer.
3. Select **Test draft**. Open a finding and check that the rule applies to the intended file.
4. Save the draft to revisit it or apply it to the project.

## ⌨️ Inspect the same pack in the terminal

```sh
guardgo packs
guardgo pack --name python-loguru
```

The second command prints the pack for review. [Write a custom engineering standard]({{< relref "/docs/guides/engineering-standards" >}}) · [Use GoGuardian with Ruff]({{< relref "/docs/guides/python" >}})
