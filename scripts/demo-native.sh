#!/usr/bin/env bash
# Disposable real polyglot repo; demonstrates staged snapshots and native rules.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$(pwd -P)
: "${GUARDGO_TYPESCRIPT:?Set GUARDGO_TYPESCRIPT to trusted compiler path}"
if [[ ! -x "$root/bin/guardgo" ]]; then make build; fi
g="$root/bin/guardgo"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q; git config user.name 'GoGuardian demo'; git config user.email demo@example.invalid
mkdir -p internal/{domain,infra} ml/src/{domain,infra} web/src/{domain,infra}
cat > go.mod <<'EOF'
module example.com/demo

go 1.23
EOF
printf 'package domain\nfunc Value() int {return 1}\n' > internal/domain/value.go
printf 'package infra\nfunc Save() int {return 1}\n' > internal/infra/save.go
printf 'def calculate(x):\n    if x > 0:\n        return x * 2\n    return 0\n' > ml/src/domain/calc.py
printf 'def save(): return 1\n' > ml/src/infra/save.py
printf 'export const calculate = (x: number) => x > 0 ? x * 2 : 0;\n' > web/src/domain/calc.ts
printf 'export const save = () => 1;\n' > web/src/infra/save.ts
printf '{"compilerOptions":{"paths":{"@/*":["src/*"]}}}\n' > web/tsconfig.json
cat > .guardgo.json <<'EOF'
{
  "version":1,"project":"polyglot-demo","go_module":"example.com/demo",
  "layers":[{"name":"domain","paths":["internal/domain/**","ml/src/domain/**","web/src/domain/**"],"may_import":[]},{"name":"infra","paths":["internal/infra/**","ml/src/infra/**","web/src/infra/**"],"may_import":["domain"]}],
  "analysis":{"languages":["go","python","typescript"],"python_roots":["ml/src"],"typescript_aliases":{"@/":"web/src"},"require_resolved_local_imports":true,"forbid_dynamic_imports":true,"duplicate_min_nodes":10},
  "protected_paths":[".guardgo.json"],"go":{"forbid_cycles":true,"forbid_cgo":true}
}
EOF
git add . && git commit -qm base
printf '\n=== Clean approved repository ===\n'
"$g" check --policy-ref HEAD
printf '\n=== Repository symbol search ===\n'
"$g" similar --query calculate --policy-ref HEAD
printf '\n=== Stage three forbidden imports, then restore worktree ===\n'
printf 'package domain\nimport "example.com/demo/internal/infra"\nfunc Value() int {return infra.Save()}\n' > internal/domain/value.go
printf 'from infra.save import save\ndef calculate(x): return save()\n' > ml/src/domain/calc.py
printf 'import { save } from "@/infra/save";\nexport const calculate = () => save();\n' > web/src/domain/calc.ts
git add internal/domain/value.go ml/src/domain/calc.py web/src/domain/calc.ts
git restore --source=HEAD --worktree internal/domain/value.go ml/src/domain/calc.py web/src/domain/calc.ts
code=0; "$g" check --staged --policy-ref HEAD --changed || code=$?
[[ $code == 1 ]] || { echo "Expected staged violations, got $code"; exit 2; }
printf '\n=== Worktree is clean but index remains noncompliant ===\n'
"$g" check --policy-ref HEAD
printf '\nDemonstration passed: staged Python, TS and Go violations rejected.\n'
