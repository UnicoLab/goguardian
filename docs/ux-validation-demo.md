# GoGuardian · Research Agents — sample project

**Blocked**

Configured mandatory checks did not pass. Fix the active findings before acceptance.

| Errors | Warnings | Waived | Files | Changed |
|---:|---:|---:|---:|---:|
| 6 | 0 | 0 | 9 | 0 |

- Scope: Full selected snapshot (commit)
- Policy: Pinned policy: b11a42717c0c46f339e4e00f760efbce52415fc1
- Policy SHA-256: `02d05328f80aefafe416aed218cb560ebcb0643857b38e62d440f9e6be22afe7`
- Candidate: `b11a42717c0c46f339e4e00f760efbce52415fc1`
- Base: `b11a42717c0c46f339e4e00f760efbce52415fc1`
- Generated: 2026-12-09T18:31:26Z · v1.0.0-rc.4

## Independent validation obligations (not verified by static checks)

- ruff-lint
- ruff-format
- pytest

## Prioritized findings

| Rule | Errors | Warnings | Waived |
|---|---:|---:|---:|
| COMP.REQUIRED | 2 | 0 | 0 |
| STD.PY\_CLICK\_CLI | 2 | 0 | 0 |
| STD.PY\_LANGGRAPH | 1 | 0 | 0 |
| STD.PY\_LOGURU | 1 | 0 | 0 |

## Remediation

- **ERROR · COMP.REQUIRED** — src/agents/research:1 — \[python-autonomous-agent\] Requirement tool-tests: found 0 regular files; expected at least 1 matching tests/test\_tools.py.
  - Fix: Create or move files into required locations.
- **ERROR · COMP.REQUIRED** — src/agents/research:1 — \[python-autonomous-agent\] Requirement prompt: found 0 regular files; expected 1–1 matching prompts/system.md or prompts/system.txt.
  - Fix: Create or move files into required locations.
- **ERROR · STD.PY\_LANGGRAPH** — src/agents/research/agent.py:1 — Missing one of the required syntax patterns. Reuse a common orchestration lifecycle.
  - Fix: Build agent orchestration with LangGraph or the approved shared factory.
- **ERROR · STD.PY\_LOGURU** — src/agents/research/agent.py:1 — Forbidden import: logging . Keep application logs consistent and structured.
  - Fix: Use Loguru for application logging; do not use standard logging or print.
- **ERROR · STD.PY\_CLICK\_CLI** — src/cli/cli.py:1 — Forbidden import: argparse . Provide consistent command groups and argument validation.
  - Fix: Use Click for CLI entry points.
- **ERROR · STD.PY\_CLICK\_CLI** — src/cli/cli.py:1 — Missing one of the required syntax patterns. Provide consistent command groups and argument validation.
  - Fix: Use Click for CLI entry points.

## Standards evidence

| Standard | Status | Selected files | Evaluated units | Findings |
|---|---|---:|---:|---:|
| STD.PY\_LOGURU | findings | 5 | 5 | 1 |
| STD.PY\_LOGGING\_ENTRY | not\_applicable | 0 | 0 | 0 |
| STD.PY\_CLICK\_CLI | findings | 1 | 1 | 2 |
| STD.PY\_LANGGRAPH | findings | 2 | 2 | 1 |
| STD.PY\_ACCEPTANCE | pending\_acceptance | 0 | 0 | 0 |
