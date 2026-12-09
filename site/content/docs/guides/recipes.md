---
title: Pick a rule pack
weight: 5
---

A **rule pack** is a set of related rules you can add together. Start with one that matches a tool your team already uses.

1. Run `guardgo studio` in your project and choose **Rule packs**.
2. Find a pack in the table below and click **Add**. Use **Rule composer** to inspect its rules and file patterns.
3. Choose **Test draft**. Review the findings and save the draft when it fits your project.

| Project | Try this pack | What to review |
|---|---|---|
| Python | `python-loguru` | The files where your team expects its logging library. |
| Go | `go-structured-logging` | The packages where you want structured logs. |
| TypeScript or Next.js | Browse packs by framework or language | The aliases and directories used in your application. |

Ruff, ESLint and your project tests keep their usual jobs. GoGuardian can describe those as independent checks. [Read about engineering standards]({{< relref "/docs/guides/engineering-standards" >}}) when you want to write a custom rule.
