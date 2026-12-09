---
title: Language & project recipes
weight: 5
---

GoGuardian is language-agnostic at the policy level. Its native adapters provide more detailed analysis for Go, Python and TypeScript/JavaScript. Choose only the rules that reflect your project.

## Python autonomous agents

Configure trusted Python 3.11+ for AST analysis. In an existing repository, first export a draft outside the checkout:

```bash
scratch=$(mktemp -d)
guardgo onboard \
  --pack builtin:python-loguru \
  --pack builtin:python-click \
  --pack builtin:python-langgraph \
  --pack builtin:python-validation \
  --out "$scratch/python.guardgo.json"
guardgo studio --config "$scratch/python.guardgo.json" > "$scratch/studio.html"
```

Review the built-in scopes. The LangGraph pack proposes a contract for `src/agents/*`, with entry point, prompt, tests and conditional tool tests. The Loguru pack prohibits competing logging imports and selected unshadowed calls; it does not prove that every log reaches a sink. The Click pack requires an actual recognized CLI call. Replace paths and allowed factory APIs with your own conventions. Ruff still handles coding standards and formatting.

```text
src/agents/research/
  agent.py
  prompts/system.md
  tests/test_agent.py
  tools/search.py
  tests/test_tools.py  # required when tools are present
```

## Go services

```bash
scratch=$(mktemp -d)
guardgo onboard --pack builtin:go-structured-logging \
  --pack builtin:go-validation --out "$scratch/go.guardgo.json"
```

Adjust service/package scopes, approved structured logger and layer rules. Use `go vet` and race-enabled tests as independent validation. Go AST analysis resolves direct imports; compiler-level type checking and all build-tag variants need their own tests.

## Next.js / TypeScript frontend

Install a trusted TypeScript parser outside the candidate checkout and set `GUARDGO_TYPESCRIPT` to its absolute compiler path. See [native analysis]({{< relref "/docs/reference/native-analysis" >}}).

```bash
scratch=$(mktemp -d)
guardgo onboard --pack builtin:nextjs-mui-query \
  --pack builtin:typescript-validation --out "$scratch/web.guardgo.json"
```

Use the suggested MUI control conventions, TanStack Query or approved client-state wrappers, and direct-fetch restrictions only where relevant. Adapt `analysis.typescript_aliases`, React server/client boundaries and shared API-client paths. Keep ESLint, `tsc` and functional/browser tests. Add a component contract for each feature if that is part of your intended architecture.

## Mix languages in a monorepo

Use `guardgo packs` to list built-ins, `guardgo pack --name <name>` to export one, and `guardgo compose` to merge reviewed packs with a base draft. Scope each rule to its subtree; explicitly resolve duplicate IDs and alias conflicts. Make mandatory scopes fail when missing where appropriate. Validate every composed policy before committing it.

See the [complete engineering standards guide]({{< relref "/docs/guides/engineering-standards" >}}) for rule syntax and caveats.
