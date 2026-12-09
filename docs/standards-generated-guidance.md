# Engineering standards — Reviewable Python agent example

Source: selected GoGuardian policy. Static checks do not prove runtime behavior. Run project tests and independent acceptance checks.

## STD.PY_LOGURU (error)

Use Loguru for application logging; do not use standard logging or print.

Why: Keep application logs consistent and structured.

Scope: `src/**/*.py`

Excluded: `src/**/cli.py`, `src/**/logging_bridge.py`

Forbid per file: `[{"kind":"import","module_regex":"^logging(?:\\.|$)"},{"kind":"call","module_regex":"^\u003cbuiltin\u003e$","member_regex":"^print$"}]`

## STD.PY_LOGGING_ENTRY (error)

Configure the approved Loguru logging pipeline.

Why: Centralize logging configuration.

Scope: `src/**/logging_setup.py`

Require any per file: `[{"kind":"call","module_regex":"^loguru$","member_regex":"^(?:logger\\.)?(?:add|configure)$"}]`

## STD.PY_CLICK_CLI (error)

Use Click for CLI entry points.

Why: Provide consistent command groups and argument validation.

Scope: `src/**/cli.py`

Require any per file: `[{"kind":"call","module_regex":"^click$","member_regex":"^(?:command|group|Command|Group)$"}]`

Forbid per file: `[{"kind":"import","module_regex":"^argparse(?:\\.|$)"}]`

## STD.PY_LANGGRAPH (error)

Build agent orchestration with LangGraph or the approved shared factory.

Why: Reuse a common orchestration lifecycle.

Scope: `src/agents/*/agent.py`

Require any per file: `[{"kind":"call","module_regex":"^langgraph(?:\\.graph)?$","member_regex":"^(?:graph\\.)?StateGraph$"},{"kind":"call","module_regex":"^shared\\.orchestration$","member_regex":"^build_agent$"}]`

Forbid per file: `[{"kind":"import","module_regex":"^langchain\\.agents(?:\\.|$)"}]`

## STD.PY_ACCEPTANCE (acceptance)

All configured lint, formatting and Python tests must pass before acceptance.

Why: Static architecture checks do not prove behavior.

Independent acceptance checks: `ruff-lint`, `ruff-format`, `pytest`

Enforced by independent acceptance evidence, not by static syntax checks.

## Component contracts

Consult the approved contracts before creating components. `guardgo plan --query ...` returns full definitions.

### python-autonomous-agent (error)

Roots: `src/agents/*`

- `entrypoint`: `{"id":"entrypoint","any_of":["agent.py"],"non_empty":true}`
- `prompt`: `{"id":"prompt","any_of":["prompts/system.md","prompts/system.txt"],"max":1,"non_empty":true}`
- `tests`: `{"id":"tests","any_of":["tests/**/test_*.py"],"non_empty":true}`
- `tool-tests`: `{"id":"tool-tests","any_of":["tests/test_tools.py"],"when_present":["tools/**/*.py"],"non_empty":true}`

Component imports restricted to the component and approved shared paths: `src/shared/**`.
- Content `prompt-role`: `{"id":"prompt-role","paths":["prompts/system.md"],"require_regex":["(?m)^# Role\\s*$"],"forbid_regex":["(?m)^\\s*(?:TODO|TBD)\\s*$"]}`

## Mandatory external validation

These checks require independent execution; a static check alone is not task acceptance.

- **ruff-lint**: Ruff linting (no automatic fixes). — `["ruff","check","."]`
- **ruff-format**: Ruff formatting validation. — `["ruff","format","--check","."]`
- **pytest**: Run project tests in isolated environment. — `["python3","-m","pytest","-q"]`

## Completion requirements

Use guardgo plan before implementation, then check the candidate against the independently approved policy. Do not edit the policy, protected tests or acceptance evidence to obtain a pass. A local static pass is not approval; the independent acceptance gate must succeed.
