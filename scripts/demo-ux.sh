#!/usr/bin/env bash
# Generate a deliberately non-compliant Python agent project and local UX demo.
set -euo pipefail
cd "$(dirname "$0")/.."
engine=$(pwd -P)/bin/guardgo
[[ -x "$engine" ]] || { echo 'Run make build first.' >&2; exit 2; }
if [[ $# -ne 1 ]]; then echo 'Usage: scripts/demo-ux.sh NEW_OUTPUT_DIR' >&2; exit 2; fi
mkdir "$1"
out=$(cd "$1" && pwd -P)
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
repo=$tmp/research-agents
mkdir -p "$repo/src/agents/research/tools" "$repo/src/agents/research/tests" "$repo/src/agents/planner/prompts" "$repo/src/agents/planner/tests" "$repo/src/cli"
cat > "$repo/pyproject.toml" <<'PYPROJECT'
[project]
name = "research-agents"
version = "0.1.0"
dependencies = ["loguru", "click", "langgraph", "pytest", "ruff"]
PYPROJECT
cat > "$repo/src/agents/research/agent.py" <<'PYTHON'
import logging

def run():
    logging.info("Starting agent")
    return {"result": "research"}
PYTHON
printf 'def search(query: str) -> str:\n    return query\n' > "$repo/src/agents/research/tools/search.py"
printf 'def test_placeholder():\n    assert True\n' > "$repo/src/agents/research/tests/test_agent.py"
printf 'from langgraph.graph import StateGraph\n\ndef build():\n    return StateGraph(dict)\n' > "$repo/src/agents/planner/agent.py"
printf '# Role\nPlan research tasks.\n' > "$repo/src/agents/planner/prompts/system.md"
printf 'def test_sample():\n    assert 1 + 1 == 2\n' > "$repo/src/agents/planner/tests/test_agent.py"
printf 'import argparse\n\ndef cli():\n    return argparse.ArgumentParser()\n' > "$repo/src/cli/cli.py"
"$engine" onboard --root "$repo" --pack builtin:python-loguru --pack builtin:python-click --pack builtin:python-langgraph --pack builtin:python-validation --out .guardgo.json > "$out/onboarding-demo.txt"
python3 - "$repo/.guardgo.json" <<'PY'
import json
import sys
from pathlib import Path
policy_path = Path(sys.argv[1])
policy = json.loads(policy_path.read_text())
policy["project"] = "Research Agents — sample project"
policy_path.write_text(json.dumps(policy, indent=2) + "\n")
PY
(cd "$repo"; git init -q; git config user.name 'GoGuardian demo'; git config user.email demo@example.invalid; git add -A; git commit -qm 'Example deliberately noncompliant snapshot')
"$engine" studio --with-results --root "$repo" --policy-ref HEAD --head HEAD > "$out/policy-studio.html"
for ext in html markdown sarif; do
  case $ext in html) file=validation-cockpit.html;; markdown) file=validation-cockpit.md;; sarif) file=demo.sarif;; esac
  result=0
  "$engine" review --root "$repo" --policy-ref HEAD --head HEAD --base HEAD --format "$ext" > "$out/$file" || result=$?
  [[ $result == 1 ]] || { echo "Expected blocked demonstration, got $result" >&2; exit 2; }
done
"$engine" scaffold --root "$repo" --policy-ref HEAD --contract python-autonomous-agent --component src/agents/new_agent > "$out/component-blueprint.txt"
cp "$repo/.guardgo.json" "$out/demo.guardgo.json"
# Deliberately weaken the policy: the comparison must expose the removed rule.
python3 - "$repo/.guardgo.json" "$tmp/weakened.json" <<'PY'
import json
import sys
from pathlib import Path
p = json.loads(Path(sys.argv[1]).read_text())
p["standards"] = [s for s in p["standards"] if s["id"] != "STD.PY_LOGURU"]
Path(sys.argv[2]).write_text(json.dumps(p, indent=2) + "\n")
PY
"$engine" simulate --root "$repo" --policy-ref HEAD --from .guardgo.json --to "$tmp/weakened.json" --head HEAD > "$out/policy-simulation.txt"
"$engine" rule-lab --config examples/rule-lab/policy.json --manifest examples/rule-lab/manifest.json > "$out/rule-lab-demo.txt"
printf 'Demo written to %s\n' "$out"
