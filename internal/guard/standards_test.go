package guard

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func standard(id, lang, path string, required ...EvidencePattern) Standard {
	return Standard{ID: "STD." + id, Instruction: "Use approved framework", Reason: "Engineering contract", Severity: "error", Language: lang, Paths: []string{path}, RequireAny: required, RequireScope: true}
}
func evidence(kind, mod, member string) EvidencePattern {
	return EvidencePattern{Kind: kind, ModuleRegex: mod, MemberRegex: member}
}
func TestPythonFrameworkStandards(t *testing.T) {
	pythonAvailable(t)
	root := t.TempDir()
	p := Policy{Version: 1, Project: "Python standards", Analysis: AnalysisPolicy{Languages: []string{"python"}}, Standards: []Standard{standard("CLICK", "python", "**/cli.py", evidence("call", "^click$", "^command$")), standard("LANGGRAPH", "python", "**/agent.py", evidence("call", "^langgraph.graph$", "^StateGraph$")), {ID: "STD.LOGURU", Severity: "error", Instruction: "Use Loguru", Reason: "Consistent logging", Language: "python", Paths: []string{"**/*.py"}, Forbid: []EvidencePattern{evidence("import", "^logging$", ""), evidence("call", "^<builtin>$", "^print$")}}}}
	put(t, root, "src/cli.py", "import click as c\n@c.command()\ndef main():\n    pass\n")
	put(t, root, "src/agent.py", "from langgraph.graph import StateGraph as Graph\ndef run():\n    return Graph(dict)\n")
	put(t, root, "src/logs.py", "from loguru import logger as log\nlog.info('started')\n")
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 {
		t.Fatal(r.Diagnostics)
	}
	put(t, root, "src/cli.py", "import click as c\n# c.command()\nx='c.command()'\ndef main(c):\n    return c.command()\n")
	put(t, root, "src/agent.py", "from langgraph.graph import StateGraph as Graph\ndef run(Graph):\n    return Graph(dict)\n")
	put(t, root, "src/logs.py", "import logging as log\nlog.info('x')\nprint('x')\n")
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "STD.CLICK", "STD.LANGGRAPH", "STD.LOGURU")
	if len(r.Standards) != 3 || r.Errors != 4 {
		t.Fatalf("unexpected result: %+v %+v", r.Diagnostics, r.Standards)
	}
}
func TestGoFrameworkStandards(t *testing.T) {
	root := t.TempDir()
	p := Policy{Version: 1, Project: "Go", Analysis: AnalysisPolicy{Languages: []string{"go"}}, Standards: []Standard{standard("SLOG", "go", "**/*.go", evidence("call", "^log/slog$", "^Info$"))}}
	put(t, root, "main.go", "package main\nimport s \"log/slog\"\nfunc main(){s.Info(\"hello\")}\n")
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 {
		t.Fatal(r.Diagnostics)
	}
	put(t, root, "main.go", "package main\nimport s \"log/slog\"\nfunc main(){s := struct{Info func(string)}{};s.Info(\"hello\")}\n")
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "STD.SLOG")
}
func TestTypeScriptFrameworkStandards(t *testing.T) {
	tsAvailable(t)
	root := t.TempDir()
	p := Policy{Version: 1, Project: "frontend", Analysis: AnalysisPolicy{Languages: []string{"typescript"}}, Standards: []Standard{standard("QUERY", "typescript", "**/queries.ts", evidence("call", "^@tanstack/react-query$", "^useQuery$")), standard("MUI", "typescript", "**/view.tsx", evidence("jsx", "^@mui/material$", "^Button$")), {ID: "STD.NO_FETCH", Severity: "error", Language: "typescript", Instruction: "Use shared API client", Reason: "Centralized errors", Paths: []string{"**/*.ts", "**/*.tsx"}, Forbid: []EvidencePattern{evidence("call", "^<global>$", "^fetch$"), evidence("jsx", "^<intrinsic>$", "^button$")}}}}
	put(t, root, "src/queries.ts", "import { useQuery as q } from '@tanstack/react-query';\nexport const useData=()=>q({queryKey:['x'],queryFn: async()=>1});")
	put(t, root, "src/view.tsx", "import {Button as B} from '@mui/material';\nexport const View=()=> <B>OK</B>;")
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 {
		t.Fatalf("%+v usages=%+v", r.Diagnostics, r.Index.Usages)
	}
	put(t, root, "src/queries.ts", "import {useQuery as q} from '@tanstack/react-query';\nexport const useData=(q:any)=>q({});\nfetch('/api');")
	put(t, root, "src/view.tsx", "import {Button as B} from '@mui/material';\nexport const View=(B:any)=> <button><B>OK</B></button>;")
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "STD.QUERY", "STD.MUI", "STD.NO_FETCH")
	if r.Errors != 4 {
		t.Fatalf("%+v usages=%+v", r.Diagnostics, r.Index.Usages)
	}
}
func TestStandardScopesConditionsAndStatus(t *testing.T) {
	pythonAvailable(t)
	root := t.TempDir()
	s := standard("CONDITIONAL", "python", "src/**/*.py", evidence("call", "^click$", "^command$"))
	s.WhenAny = []EvidencePattern{evidence("import", "^click$", "")}
	s.Per = "scope"
	s.RequireAll = []EvidencePattern{evidence("import", "^click$", "")}
	p := Policy{Version: 1, Project: "conditional", Analysis: AnalysisPolicy{Languages: []string{"python"}}, Standards: []Standard{s, {ID: "STD.ADVICE", Severity: "advisory", Instruction: "Keep functions simple", Reason: "Maintainability"}}}
	put(t, root, "src/noop.py", "x=1\n")
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 || r.Standards[0].Status != "not_applicable" || r.Standards[1].Status != "advisory" {
		t.Fatal(r.Standards)
	}
	put(t, root, "src/cli.py", "import click\n")
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "STD.CONDITIONAL")
	put(t, root, "src/cli.py", "import click\n@click.command\ndef cli():pass\n")
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 || r.Standards[0].Status != "static_pass" {
		t.Fatal(r.Diagnostics, r.Standards)
	}
	p.Standards[0].Paths = []string{"absent/**"}
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "STD.CONDITIONAL")
}
func TestStandardPolicyValidation(t *testing.T) {
	for _, raw := range []string{`{"version":1,"project":"x","standards":[{"id":"STD.X","instruction":"a","reason":"b","severity":"error","language":"python","paths":["**/*.py"],"require_any":[{"kind":"call","module_regex":"x","member_regex":"y"}]}]}`, `{"version":1,"project":"x","standards":[{"id":"STD.X","instruction":"a","reason":"b","severity":"acceptance","requires_checks":["missing"]}]}`, `{"version":1,"project":"x","standards":[{"id":"STD.X","instruction":"a","reason":"b","severity":"advisory","require_scope":true}]}`, `{"version":1,"project":"x","validation_checks":[{"id":"x","description":"x","command":["python3"],"working_directory":"../outside"}]}`} {
		if _, err := DecodePolicy(strings.NewReader(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
func TestStandardStagedEvidence(t *testing.T) {
	pythonAvailable(t)
	root := repo(t)
	put(t, root, "cli.py", "import click\n@click.command()\ndef main():pass\n")
	ref := commit(t, root)
	p := Policy{Version: 1, Project: "staged", Analysis: AnalysisPolicy{Languages: []string{"python"}}, Standards: []Standard{standard("CLI", "python", "cli.py", evidence("call", "^click$", "^command$"))}}
	put(t, root, "cli.py", "import click\n")
	if _, err := git(root, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	put(t, root, "cli.py", "import click\n@click.command()\ndef main():pass\n")
	r := check(t, p, snapshot(t, root, "staged", "", true), snapshot(t, root, "commit", ref, true), ref, Options{ChangedOnly: true})
	need(t, r, "STD.CLI")
}
func TestRulePackComposition(t *testing.T) {
	base := Policy{Version: 1, Project: "compose", Analysis: AnalysisPolicy{TypeScriptAliases: map[string]string{"@/": "src"}}}
	raw, err := os.ReadFile("presets/python-click.json")
	if err != nil {
		t.Fatal(err)
	}
	pk, err := DecodePack(raw)
	if err != nil {
		t.Fatal(err)
	}
	p, err := ComposePolicy(base, []RulePack{pk})
	if err != nil || len(p.Standards) != 1 || len(base.Standards) != 0 {
		t.Fatal(p, err)
	}
	if _, err = ComposePolicy(base, []RulePack{pk, pk}); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	if _, err = ComposePolicy(base, []RulePack{{Version: 1, Name: "alias", TypeScriptAliases: map[string]string{"@/": "other"}}}); err == nil {
		t.Fatal("alias overwrite accepted")
	}
	if _, err = DecodePack([]byte(`{"version":1,"name":"x","ignore":["**"]}`)); err == nil {
		t.Fatal("weakening pack accepted")
	}
	for _, name := range []string{"python-loguru", "python-langgraph", "nextjs-mui-query", "go-structured-logging", "python-validation", "go-validation", "typescript-validation"} {
		raw, err = os.ReadFile("presets/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		pk, err = DecodePack(raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = ComposePolicy(base, []RulePack{pk}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
}
func TestValidationRunnerExactSnapshot(t *testing.T) {
	pythonAvailable(t)
	root := repo(t)
	put(t, root, "expected.txt", "good")
	ref := commit(t, root)
	put(t, root, "expected.txt", "bad worktree")
	p := Policy{Version: 1, Project: "runner", ValidationChecks: []ValidationCheck{{ID: "first", Description: "Read exact snapshot and mutate private copy", Command: []string{"python3", "-I", "-c", `from pathlib import Path; p=Path('expected.txt'); assert p.read_text()=='good'; p.write_text('mutated')`}, TimeoutSeconds: 10}, {ID: "second", Description: "Fresh copy", Command: []string{"python3", "-I", "-c", `from pathlib import Path; assert Path('expected.txt').read_text()=='good'`}, TimeoutSeconds: 10}, {ID: "fail", Description: "Failing test", Command: []string{"python3", "-I", "-c", "raise SystemExit(4)"}, TimeoutSeconds: 10}}}
	rs, err := RunValidationChecks(context.Background(), p, snapshot(t, root, "commit", ref, true), io.Discard)
	if err != nil || len(rs) != 3 || !rs[0].Passed || !rs[1].Passed || rs[2].Passed {
		t.Fatal(rs, err)
	}
	if _, err = RunValidationChecks(context.Background(), p, snapshot(t, root, "worktree", "", true), io.Discard); err == nil {
		t.Fatal("worktree accepted")
	}
}
func TestValidationRunnerTimeoutAndEnv(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	t.Setenv("GUARDGO_TEST_SECRET", "do not inherit")
	root := repo(t)
	put(t, root, "x.txt", "x")
	ref := commit(t, root)
	p := Policy{Version: 1, Project: "runner", ValidationChecks: []ValidationCheck{{ID: "env", Description: "Environment", Command: []string{"python3", "-c", `import os; assert 'GUARDGO_TEST_SECRET' not in os.environ`}, TimeoutSeconds: 10}, {ID: "timeout", Description: "Timeout", Command: []string{"python3", "-c", `import time; time.sleep(20)`}, TimeoutSeconds: 1}}}
	rs, err := RunValidationChecks(context.Background(), p, snapshot(t, root, "commit", ref, true), io.Discard)
	if err != nil || len(rs) != 2 || !rs[0].Passed || rs[1].Passed {
		t.Fatal(rs, err)
	}
}
func TestPolicyBoundAcceptance(t *testing.T) {
	pub, priv, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	t1 := Task{Version: 1, ID: "T", Description: "test", Allowed: []string{"**"}, RequiredTests: []string{"ruff"}, PublicKey: pub, MaxEvidenceAgeHours: 24}
	raw, _ := json.Marshal(t1)
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	rs := []TestResult{{ID: "ruff", Passed: true, EvidenceSHA256: strings.Repeat("c", 64)}}
	policy := []byte(`{"version":1,"project":"x"}`)
	now := time.Now()
	v, err := SignEvidenceForPolicy(raw, policy, base, head, rs, priv, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = VerifyEvidenceForPolicy(raw, policy, base, head, v, now); err != nil {
		t.Fatal(err)
	}
	if err = VerifyEvidenceForPolicy(raw, []byte(`{"version":1,"project":"y"}`), base, head, v, now); err == nil {
		t.Fatal("policy replay accepted")
	}
	rec, _ := json.Marshal(NewValidationReceipt(policy, base, head, rs))
	if _, err = ReadValidationResults(rec, policy, base, head, true); err != nil {
		t.Fatal(err)
	}
	if _, err = ReadValidationResults(rec, policy, base, base, true); err == nil {
		t.Fatal("receipt replay accepted")
	}
	if _, err = ReadValidationResults([]byte(`[]`), policy, base, head, true); err == nil {
		t.Fatal("unbound receipt accepted")
	}
	p := Policy{Version: 1, Project: "x", ValidationChecks: []ValidationCheck{{ID: "ruff"}, {ID: "pytest"}}}
	if v := RequiredCheckViolations(p, t1); len(v) != 1 || !strings.Contains(v[0], "pytest") {
		t.Fatal(v)
	}
}
