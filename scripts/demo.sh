#!/bin/sh
# End-to-end test of the CLI using a disposable repository. No existing project is modified.
set -eu
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
GUARDGO=${GUARDGO_BIN:-guardgo}
case "$GUARDGO" in /*) ;; */*) GUARDGO="$(pwd)/$GUARDGO" ;; esac
ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT HUP INT TERM
git -C "$ROOT" init -q
git -C "$ROOT" config user.name 'GuardGo Demo'
git -C "$ROOT" config user.email 'guardgo@example.invalid'
mkdir -p "$ROOT/internal/domain" "$ROOT/internal/infra"
cat > "$ROOT/.guardgo.json" <<'POLICY'
{
  "version": 1,
  "project": "Demo",
  "go_module": "example.com/demo",
  "protected_paths": [".guardgo.json"],
  "dependency_files": ["go.mod"],
  "layers": [
    {"name":"domain","paths":["internal/domain/**"],"may_import":[]},
    {"name":"infrastructure","paths":["internal/infra/**"],"may_import":["domain"]}
  ],
  "go": {"forbid_cgo":true,"protect_existing_tests":true,"forbid_test_skips":true}
}
POLICY
printf 'module example.com/demo\n\ngo 1.23\n' > "$ROOT/go.mod"
printf 'package domain\nfunc Value() int {return 1}\n' > "$ROOT/internal/domain/value.go"
printf 'package infra\nconst Default = 1\n' > "$ROOT/internal/infra/storage.go"
cat > "$ROOT/internal/domain/value_test.go" <<'TEST'
package domain
import "testing"
func TestValue(t *testing.T) { if Value()!=1 { t.Fatal("incorrect value") } }
TEST
git -C "$ROOT" add -A
git -C "$ROOT" commit -qm 'trusted bootstrap'
printf '\n--- Compliant repository ---\n'
"$GUARDGO" check --root "$ROOT" --policy-ref HEAD
printf '\n--- Agent introduces forbidden import and weakens test ---\n'
cat > "$ROOT/internal/domain/value.go" <<'GO'
package domain
import "example.com/demo/internal/infra"
func Value() int { return infra.Default }
GO
printf 'package domain\nimport "testing"\nfunc TestValue(t *testing.T) { t.Skip("later") }\n' > "$ROOT/internal/domain/value_test.go"
set +e
"$GUARDGO" check --root "$ROOT" --changed --policy-ref HEAD
code=$?
set -e
[ "$code" -eq 1 ] || { echo "Expected violation exit 1, got $code"; exit 1; }
printf '\n--- Staging violations, then restoring only the working tree ---\n'
git -C "$ROOT" add -A
git -C "$ROOT" restore --source=HEAD --worktree -- internal/domain
"$GUARDGO" check --root "$ROOT" --changed --policy-ref HEAD
set +e
"$GUARDGO" check --root "$ROOT" --staged --policy-ref HEAD --changed
code=$?
set -e
[ "$code" -eq 1 ] || { echo "Expected staged violation exit 1, got $code"; exit 1; }
printf '\n--- Actual Git pre-commit hook rejects staged violations ---\n'
mkdir -p "$ROOT/.git/guardgo-hooks"
cp "$SCRIPT_DIR/../integrations/git/pre-commit" "$ROOT/.git/guardgo-hooks/pre-commit"
chmod +x "$ROOT/.git/guardgo-hooks/pre-commit"
git -C "$ROOT" config core.hooksPath "$ROOT/.git/guardgo-hooks"
set +e
GUARDGO_BIN="$GUARDGO" git -C "$ROOT" commit -qm 'must be blocked'
code=$?
set -e
[ "$code" -ne 0 ] || { echo "Expected pre-commit rejection"; exit 1; }
printf '\nDemo verified: clean worktree passes; violating staged snapshot and actual Git commit fail.\n' 
