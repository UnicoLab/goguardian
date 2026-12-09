package guard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPolicyDiffDetectsChangedGovernance(t *testing.T) {
	a := Policy{Version: 1, Project: "demo", Go: GoRules{ForbidCGO: true}, Standards: []Standard{{ID: "STD.X", Severity: "advisory", Instruction: "Use shared code", Reason: "Consistency"}}, ValidationChecks: []ValidationCheck{{ID: "tests", Description: "Test", Command: []string{"go", "test", "./..."}}}}
	raw, _ := json.Marshal(a)
	var b Policy
	_ = json.Unmarshal(raw, &b)
	b.Ignore = []string{"src/**"}
	b.Go.ForbidCGO = false
	b.Standards[0].Instruction = "Do anything"
	b.ValidationChecks = nil
	d := PolicyDiff(a, b)
	m := map[string]PolicyDelta{}
	for _, v := range d {
		m[v.Section] = v
		if !v.ReviewRequired {
			t.Fatal(v)
		}
	}
	if len(d) != 4 || m["standards"].Modified[0] != "STD.X" || m["validation_checks"].Removed[0] != "tests" || m["ignore"].Section != "ignore" || m["go"].Section != "go" {
		t.Fatal(d)
	}
	if len(PolicyDiff(a, a)) != 0 {
		t.Fatal("identical policies differ")
	}
}
func TestCompareFindingsMultisetAndWaivers(t *testing.T) {
	x := Diagnostic{Rule: "R", Path: "a", Severity: "error", Fingerprint: "f", Message: "bad"}
	y := x
	y.Suppressed = "reviewed"
	z := x
	z.Severity = "warning"
	d := CompareFindings([]Diagnostic{x, x, y}, []Diagnostic{x, z})
	if d.Unchanged != 1 || len(d.Introduced) != 1 || len(d.Resolved) != 2 || d.Introduced[0].Severity != "warning" {
		t.Fatal(d)
	}
}
func TestScaffoldContractReadOnly(t *testing.T) {
	root := t.TempDir()
	p := Policy{Version: 1, Project: "demo", Components: []ComponentContract{{ID: "agent", Roots: []string{"agents/*"}, ExcludeRoots: []string{"agents/shared"}, NameRegex: "^[a-z_]+$", Required: []ComponentRequirement{{ID: "prompt", AnyOf: []string{"prompts/system.md", "prompts/system.txt"}, NonEmpty: true}, {ID: "tool-tests", AnyOf: []string{"tests/test_tools.py"}, WhenPresent: []string{"tools/**/*.py"}}}}}}
	put(t, root, "agents/research/prompts/system.md", " \n")
	put(t, root, "agents/research/tools/search.py", "x=1")
	s := snapshot(t, root, "worktree", "", false)
	defer s.Close()
	r, e := Scaffold(p, s, "agent", "agents/research")
	if e != nil || !r.NameOK || len(r.Requirements[0].Existing) != 0 || !r.Requirements[1].ConditionMet {
		t.Fatal(r, e)
	}
	r, e = Scaffold(p, s, "agent", "agents/new")
	if e != nil || !r.NameOK || r.Requirements[1].ConditionMet {
		t.Fatal(r, e)
	}
	if _, e = os.Stat(filepath.Join(root, "agents/new")); !os.IsNotExist(e) {
		t.Fatal("scaffold wrote a directory")
	}
	if _, e = Scaffold(p, s, "agent", "agents/shared"); e == nil {
		t.Fatal("accepted excluded root")
	}
	if _, e = Scaffold(p, s, "agent", "../escape"); e == nil {
		t.Fatal("accepted escape")
	}
	r, e = Scaffold(p, s, "agent", "agents/Bad")
	if e != nil || r.NameOK {
		t.Fatal(r, e)
	}
}
func TestRuleLabCoverageNonVacuous(t *testing.T) {
	root := t.TempDir()
	put(t, root, "good/main.go", "package main\nimport s \"log/slog\"\nfunc main(){s.Info(\"hello\")}\n")
	put(t, root, "bad/main.go", "package main\nfunc main(){}\n")
	put(t, root, "empty/readme.md", "no code")
	p := Policy{Version: 1, Project: "lab", Analysis: AnalysisPolicy{Languages: []string{"go"}}, Standards: []Standard{standard("SLOG", "go", "**/*.go", evidence("call", "^log/slog$", "^Info$"))}}
	manifest := `{"version":1,"require_covered_standards":["STD.SLOG"],"cases":[{"name":"good","fixture":"good","expect":{},"expect_evaluated":{"STD.SLOG":1}},{"name":"bad","fixture":"bad","expect":{"STD.SLOG":1},"expect_evaluated":{"STD.SLOG":1}}]}`
	m, e := DecodeLab([]byte(manifest))
	if e != nil {
		t.Fatal(e)
	}
	r, e := RunLab(root, p, m)
	if e != nil || !r[0].Passed || !r[1].Passed {
		t.Fatal(r, e)
	}
	cov := EvaluateLabCoverage(m, r)
	if len(cov) != 1 || !cov[0].Covered {
		t.Fatal(cov)
	}
	m.Cases[0].Fixture = "empty"
	m.Cases[0].Expect = map[string]int{"STD.SLOG": 1}
	r, e = RunLab(root, p, m)
	if e != nil || r[0].Passed || EvaluateLabCoverage(m, r)[0].Covered {
		t.Fatal(r, e)
	}
	if _, e = DecodeLab([]byte(strings.Replace(manifest, `"fixture":"good"`, `"fixture":"../good"`, 1))); e == nil {
		t.Fatal("accepted escaped fixture")
	}
}
func TestReadinessNeverExecutesCandidateTool(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "test-tool")
	if e := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0700); e != nil {
		t.Fatal(e)
	}
	p := Policy{Version: 1, Project: "probe", ValidationChecks: []ValidationCheck{{ID: "candidate", Description: "Should not execute", Command: []string{bin}}, {ID: "missing", Description: "Should not execute", Command: []string{"guardgo-definitely-no-such-command"}}}}
	r := Readiness(root, p)
	if len(r) != 3 || !r[0].Ready || r[1].Ready || r[2].Ready {
		t.Fatal(r)
	}
}

func TestReadinessWithCheckoutAlias(t *testing.T) {
	root := t.TempDir()
	alias := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	candidate := filepath.Join(root, "tool")
	if err := os.WriteFile(candidate, []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := outsideRepository(alias, candidate); err == nil {
		t.Fatal("candidate tool was classified as external")
	}
}
