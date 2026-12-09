package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnboardingAndStudioNoActivation(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pyproject.toml", "[project]\ndependencies=['loguru','click','langgraph','ruff','pytest']\n")
	put(t, root, "main.py", "x=1\n")
	c, o, e := invoke(t, "onboard", "--root", root, "--format", "json", "--pack", "builtin:python-loguru", "--out", "draft.json")
	if c != 0 || !strings.Contains(o, "python-langgraph") || !strings.Contains(o, `"approved": false`) {
		t.Fatal(c, o, e)
	}
	if _, e := os.Stat(filepath.Join(root, ".guardgo.json")); !os.IsNotExist(e) {
		t.Fatal("onboard activated policy")
	}
	c, _, e = invoke(t, "onboard", "--root", root, "--out", "draft.json")
	if c != 2 {
		t.Fatal("overwrote draft", e)
	}
	c, o, e = invoke(t, "studio", "--root", root, "--config", "draft.json")
	if c != 0 || !strings.Contains(o, "Policy Studio") || !strings.Contains(o, "STD.PY_LOGURU") {
		t.Fatal(c, e)
	}
	c, o, e = invoke(t, "explain", "--root", root, "--config", "draft.json", "--rule", "STD.PY_LOGURU")
	if c != 0 || !strings.Contains(o, "policy_sha256") {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, "doctor", "--root", root, "--config", "draft.json", "--format", "json")
	if c == 2 || !strings.Contains(o, "not executed") {
		t.Fatal(c, o, e)
	}
}
func TestReviewFormatsAndEscaping(t *testing.T) {
	root := t.TempDir()
	put(t, root, ".guardgo.json", `{"version":1,"project":"</script><img src=x onerror=alert(1)>","go":{"forbid_cgo":true},"validation_checks":[{"id":"tests","description":"Tests","command":["go","test","./..."]}]}`)
	put(t, root, "main.go", "package main\nimport \"C\"\n")
	for _, format := range []string{"html", "markdown", "sarif", "json"} {
		c, o, e := invoke(t, "review", "--root", root, "--static-only", "--format", format)
		if c != 1 || !strings.Contains(o, "GO.CGO") {
			t.Fatal(format, c, o, e)
		}
		if format == "html" || format == "markdown" {
			if strings.Contains(o, "<img src=x") || !strings.Contains(o, "tests") {
				t.Fatal("injection or lost pending tests", format)
			}
		}
		if format == "json" {
			var r ReviewData
			if err := json.Unmarshal([]byte(o), &r); err != nil || len(r.Context.PolicySHA) != 64 || !r.Context.StaticOnly {
				t.Fatal(o, err)
			}
		}
		if format == "sarif" {
			var m map[string]any
			if err := json.Unmarshal([]byte(o), &m); err != nil || m["version"] != "2.1.0" {
				t.Fatal(o, err)
			}
		}
	}
	c, o, e := invoke(t, "studio", "--root", root)
	if c != 0 || strings.Contains(o, "</script><img src=x") {
		t.Fatal(c, e, "unsafe studio data")
	}
	put(t, root, "main.go", "package main\n")
	c, o, e = invoke(t, "review", "--root", root, "--static-only")
	if c != 0 || !strings.Contains(o, "Independent checks pending") || strings.Contains(o, "Accepted for this task") {
		t.Fatal(c, o, e)
	}
}
func TestPolicySimulationPinnedCommit(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	put(t, root, "main.go", "package main\nimport \"C\"\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "base")
	put(t, root, "main.go", "package main\n")
	old := `{"version":1,"project":"test","go":{"forbid_cgo":true},"validation_checks":[{"id":"test","description":"Required tests","command":["go","test","./..."]}]}`
	newPolicy := `{"version":1,"project":"test","go":{"forbid_cgo":false}}`
	put(t, root, "old.json", old)
	put(t, root, "new.json", newPolicy)
	c, o, e := invoke(t, "simulate", "--root", root, "--from", "old.json", "--to", "new.json", "--head", "HEAD")
	if c != 0 || !strings.Contains(o, "Before: 1 errors") || !strings.Contains(o, "After:  0 errors") || !strings.Contains(o, "NOT code fixes") || !strings.Contains(o, "Removed: test") {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, "policy-diff", "--root", root, "--from", "old.json", "--to", "new.json", "--format", "json")
	if c != 0 || !strings.Contains(o, `"review_required": true`) {
		t.Fatal(c, o, e)
	}
	gitRun(t, root, "add", "old.json")
	gitRun(t, root, "commit", "-qm", "approved policy")
	put(t, root, "old.json", newPolicy)
	c, o, e = invoke(t, "policy-diff", "--root", root, "--policy-ref", "HEAD", "--from", "old.json", "--to", "new.json", "--fail-on-change", "--format", "json")
	if c != 1 || !strings.Contains(o, `"from_policy_ref"`) || !strings.Contains(o, `"removed_ids"`) {
		t.Fatal(c, o, e)
	}
}
func TestScaffoldAndLabCLI(t *testing.T) {
	root := t.TempDir()
	put(t, root, ".guardgo.json", `{"version":1,"project":"test","go":{"forbid_cgo":true},"component_contracts":[{"id":"agent","roots":["agents/*"],"required":[{"id":"prompt","any_of":["prompts/system.md"],"non_empty":true}]}]}`)
	c, o, e := invoke(t, "scaffold", "--root", root, "--contract", "agent", "--component", "agents/research")
	if c != 0 || !strings.Contains(o, "MISSING prompt") {
		t.Fatal(c, o, e)
	}
	for _, dir := range []string{"good", "bad"} {
		if e := os.MkdirAll(filepath.Join(root, dir), 0700); e != nil {
			t.Fatal(e)
		}
	}
	put(t, root, "good/main.go", "package main\n")
	put(t, root, "bad/main.go", "package main\nimport \"C\"\n")
	put(t, root, "lab.json", `{"version":1,"cases":[{"name":"good","fixture":"good","expect":{}},{"name":"bad","fixture":"bad","expect":{"GO.CGO":1}}]}`)
	c, o, e = invoke(t, "rule-lab", "--root", root, "--manifest", "lab.json")
	if c != 0 || !strings.Contains(o, "PASS good") || !strings.Contains(o, "PASS bad") {
		t.Fatal(c, o, e)
	}
	put(t, root, "bad/main.go", "package main\n")
	c, o, e = invoke(t, "rule-lab", "--root", root, "--manifest", "lab.json")
	if c != 1 || !strings.Contains(o, "FAIL bad") {
		t.Fatal(c, o, e)
	}
}
