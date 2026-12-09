<p align="center"><img src="site/static/images/mark.svg" width="80" alt="GoGuardian shield"></p>

# GoGuardian — Let agents code. Keep control.

**The programmable engineering control plane for autonomous software development.**

Define what good engineering means for your project. Guide every human and AI coding agent. Independently verify every change before accepting it.

`v1.0.0-rc.4` release candidate · Go-powered · Local-first · One engine, any repository · CLI: `guardgo`

[Get started](#get-started) · [Capabilities](#what-makes-goguardian-different) · [Policy Studio](docs/POLICY_LIFECYCLE.md) · [Configuration](docs/ENGINEERING_STANDARDS.md) · [Documentation site](docs/DOCUMENTATION.md)

---

## Your agents can write code faster than you can review it.

A coding agent can produce compilable code and still introduce the wrong dependency, duplicate an existing service, ignore your framework choices, misplace a prompt or weaken a test. Another paragraph in `AGENTS.md` won't make these problems independently verifiable.

**GoGuardian turns your engineering expectations into a versioned, executable project constitution.** It works with your existing repositories, linters, tests and coding agents — not instead of them.

| Without an independent gate | With GoGuardian |
|---|---|
| Conventions live in scattered instructions | One approved policy generates guidance and enforceable checks |
| Agents rediscover the architecture for every task | Repository intelligence, reusable symbols and component blueprints |
| A test pass may hide missing requirements | Static findings, pending checks and independently verified acceptance are distinct |
| Agents can weaken their own validation | Pinned policies, protected paths, exact Git snapshots and signed evidence |
| Rules become harder to maintain over time | Rule Lab, policy simulation and reviewed exceptions |

## What makes GoGuardian different

**Discover → Design → Verify → Guide → Enforce → Review → Evolve**

| Capability | What it gives you |
|---|---|
| **Repository discovery** | Detect languages, frameworks, conventions and potential architecture without executing the project. |
| **Policy Studio** | Compose and customize standards in a local browser. Export a reviewable draft; never silently approve it. |
| **Engineering standards as code** | Enforce preferred libraries, API usage, naming, imports and architectural boundaries with scoped, composable rules. |
| **Component contracts** | Require each agent, feature or service to contain the right files, prompts, tests and approved dependencies. |
| **Rule Lab & policy simulation** | Verify positive/negative policy fixtures; compare policy changes on the exact same candidate commit. |
| **Architecture Brain** | Optional local model advice, reusable implementation search and structural/embedding duplicate candidates. |
| **Agent integration** | CLI, generated guidance, component blueprints, read-only MCP and hooks that fit existing workflows. |
| **Independent acceptance** | Pin approved policy and task scope, check the exact candidate and verify signed external test evidence. |
| **Validation cockpit** | See blockers, waivers, applicability, pending obligations and verified evidence. Export Markdown or SARIF for agents and CI. |

### See the actual product

<table>
<tr><td width="50%"><strong>Policy Studio</strong><br><img src="site/static/images/policy-studio-preview.png" alt="GoGuardian's local Policy Studio showing draft standards and rule packs"><br><sub>Customize a draft without touching the approved policy.</sub></td><td width="50%"><strong>Validation cockpit</strong><br><img src="site/static/images/validation-cockpit-preview.png" alt="GoGuardian's validation cockpit showing blocking findings and pending checks"><br><sub>Review findings and distinguish static checks from acceptance.</sub></td></tr>
</table>

Actual RC.4 UI screenshots from the synthetic research-agent demo: **6 blocking findings, 3 pending independent checks.** No production code, customer data or performance claims. [Reproduce the demo](docs/POLICY_LIFECYCLE.md) · [Verification report](docs/TEST_REPORT.md).

## One engine, any project

GoGuardian is written in Go, not limited to Go. The policy and governance layer is language-independent. Native adapters add deeper syntactic analysis where available.

| Go | Python | TypeScript / JavaScript | Other languages |
|---|---|---|---|
| Native Go AST, imports, cycles, complexity, structured logging | Native Python AST, Loguru, Click, LangGraph, component contracts | Compiler AST, MUI, TanStack Query, approved API clients | Generic rules, trusted external adapters and validation commands |
| Go vet and race tests | Ruff, mypy/Pyright, pytest | ESLint, tsc, browser tests | Existing ecosystem tools |

**Keep your existing linters.** Ruff owns Python linting; GoGuardian owns your project-specific engineering constitution and acceptance obligations. Native Python and TS/JS analysis needs independently trusted parser runtimes. Compiler-level type resolution and behavioral correctness still require the appropriate tools and tests.

## Get started

### 1. Install

From the trusted source checkout (Go 1.23+):

```bash
make install
export PATH="$(go env GOPATH)/bin:$PATH"
guardgo version
```

Or install your platform's native archive, private Python wheel or npm package. See [installation and distribution](docs/DISTRIBUTION.md). The engine has zero third-party Go module dependencies; its Python/TS adapters have runtime prerequisites. The repository and package registries are not yet published.

### 2. Discover and customize

From your target repository:

```bash
scratch=$(mktemp -d)
guardgo inspect
guardgo packs
guardgo onboard --deep=false --out "$scratch/draft.guardgo.json"
guardgo studio --config "$scratch/draft.guardgo.json" > "$scratch/studio.html"
```

Open `studio.html` locally. Add relevant packs and tailor the scopes, architecture and component contracts. For native Python/TypeScript rules, configure [trusted adapters](docs/NATIVE_ANALYSIS.md) first. Export the draft and run `guardgo validate-policy --config /path/to/exported.json` and `guardgo doctor --config /path/to/exported.json`.

### 3. Check and review

```bash
guardgo review --config /path/to/exported.json --static-only \
  --format html > "$scratch/review.html"
```

Review the resulting report even if the command exits 1 because violations were found. This is an onboarding audit, not a merge gate. Approve the draft independently, commit `.guardgo.json` and protect it. Use [Git and agent integrations](docs/INTEGRATION.md) for fast feedback.

### 4. Enforce independently

```bash
# Run from independently controlled CI with exact immutable commit SHAs.
guardgo check --head "$HEAD_SHA" --base "$BASE_SHA" \
  --policy-ref "$APPROVED_SHA"
```

For autonomous tasks, define an approved task contract and have an isolated runner execute the mandatory checks. An independent signer authenticates the results; `guardgo accept` verifies the task, policy, scope, candidate and evidence. See [independent acceptance](docs/TASK_ACCEPTANCE.md). Local hooks and agent self-reports are not the enforcement boundary.

## Engineering standards as code

For example, require LangGraph or an approved shared orchestration factory in every selected agent entry point:

```json
{
  "id": "STD.AGENT_ORCHESTRATION",
  "instruction": "Use LangGraph or our shared agent factory.",
  "reason": "Maintain a consistent execution lifecycle.",
  "severity": "error",
  "language": "python",
  "paths": ["src/agents/*/agent.py"],
  "require_scope": true,
  "require_any": [
    {"kind": "call", "module_regex": "^langgraph.graph$", "member_regex": "^StateGraph$"},
    {"kind": "call", "module_regex": "^shared.orchestration$", "member_regex": "^build_agent$"}
  ]
}
```

This is a rule fragment, not a complete policy. GoGuardian checks recognized syntax and imported aliases rather than looking for words in comments. Independent behavior tests are still necessary to prove correct orchestration.

Define the structure too: a `component_contracts` rule can require `agent.py`, exactly one external system prompt, dedicated tests, and tool tests whenever tool implementations exist. Allow alternative files and approved shared dependencies; make rules warnings, blocking errors, advisory guidance or acceptance obligations as appropriate.

[Full rule syntax](docs/ENGINEERING_STANDARDS.md) · [Component contracts](docs/COMPONENT_CONTRACTS.md) · [Example Python policy](examples/python-agent-standards.guardgo.json) · [Go policy example](examples/hive.guardgo.json) · [Next.js example](examples/nextjs.guardgo.json)

## Make the policy the single source of truth

| Before coding | During coding | Before acceptance |
|---|---|---|
| `standards` — generated guidance | `check --changed` — incremental feedback | `check --head ... --policy-ref ...` — full pinned gate |
| `plan` — reuse existing code | `preflight` — intended file edits | Independent Ruff / compiler / tests / benchmarks |
| `scaffold` — approved component blueprint | `review` — actionable repairs | `accept` — scope and signed evidence |
| `mcp` — read-only repository intelligence | `check --staged` — actual Git index | HTML/Markdown evidence report |

Learn from mistakes: create a new rule, test it with `rule-lab`, use `simulate` to see its impact on the same commit, independently approve it, and prevent recurrence. Optional local LLM/SLM advice never decides acceptance or changes approved policies.

[CLI reference](docs/CLI.md) · [Rule catalog](docs/RULES.md) · [Architecture Brain](docs/BRAIN.md) · [Security model](docs/SECURITY.md)

## Built and verified, not a promise of perfect code

The RC.4 release verification recorded **62 passing Go tests with race detection**, 8 built-in rule packs, 5 native build targets, working offline Linux wheel/npm installs and tested local browser interfaces. See the [complete verification report](docs/TEST_REPORT.md) for reproducibility and scope. No production benchmark or customer deployment is claimed.

No tool can guarantee all generated software is correct. GoGuardian verifies the rules and evidence you actually configure. Static analysis cannot prove arbitrary runtime behavior. The external runner helper is not a sandbox, and signed evidence depends on trusted runner/signer identity. Real model inference, production agent sessions, Ruff execution and large-repository performance remain unverified in the RC.4 report. Protect CI, task contracts, policy, tests, parser runtimes and signing keys independently of the candidate branch.

## Documentation & development

The documentation uses **Hugo + Hextra**, with version snapshots and a `/latest/` alias generated by a Go maintainer tool. Markdown references remain readable in GitHub. No Python or Node documentation build runtime is required.

```bash
make docs-lint
make docs-test
make docs-prepare DOCS_OUT=.docs-preview
(cd .docs-preview && go mod download)
hugo server --source .docs-preview --bind 127.0.0.1 --port 1313
```

Open `http://localhost:1313/`. Install the pinned Hugo version first; see the [documentation authoring and versioned Pages deployment guide](docs/DOCUMENTATION.md). The actual Hugo render remains to be verified in CI; the local source/version pipeline has its own tests.

```bash
make build
export GUARDGO_TYPESCRIPT="$(npm root -g)/typescript/lib/typescript.js"
go test -race -count=1 ./...
go vet ./...
make packages
```

[Release notes](docs/RELEASE_RC4.md) · [Engine architecture](docs/ARCHITECTURE.md) · [Private publishing](docs/PUBLISH_PRIVATE.md)

**UnicoLab · private release candidate.** No public software license has been assigned. Publishing the private repository, registries or Pages requires explicit maintainer approval. A private GitHub repo does not automatically make its Pages site private.
