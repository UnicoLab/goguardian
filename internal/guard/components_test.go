package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func countPtr(n int) *int { return &n }
func componentPolicy() Policy {
	return Policy{Version: 1, Project: "agents", Components: []ComponentContract{{ID: "agent", Roots: []string{"agents/*"}, NameRegex: `^[a-z][a-z0-9_]*$`, MinInstances: 1, ProtectInstances: true, Required: []ComponentRequirement{{ID: "entry", AnyOf: []string{"agent.py", "agent.ts"}, Max: countPtr(1), NonEmpty: true}, {ID: "prompt", AnyOf: []string{"prompts/system.md"}, NonEmpty: true}, {ID: "test", AnyOf: []string{"tests/test_*.py", "tests/*.test.ts"}}, {ID: "tool_test", AnyOf: []string{"tests/test_tools.py"}, WhenPresent: []string{"tools/**"}}}, AllowedFiles: []string{"agent.py", "agent.ts", "prompts/**", "tests/**", "tools/**", "README.md"}, ForbiddenFiles: []string{"prompts/*.bak"}, Content: []ComponentContent{{ID: "prompt_sections", Paths: []string{"prompts/system.md"}, RequireRegex: []string{`(?m)^# Role$`}, ForbidRegex: []string{`TODO`}}}}}}
}
func agentFixture(t *testing.T, root, name string) {
	t.Helper()
	put(t, root, "agents/"+name+"/agent.py", "def run():\n    return 1\n")
	put(t, root, "agents/"+name+"/prompts/system.md", "# Role\nYou analyze evidence.\n")
	put(t, root, "agents/"+name+"/tests/test_agent.py", "def test_run():\n    assert True\n")
}
func TestComponentIndependentInstances(t *testing.T) {
	root := t.TempDir()
	agentFixture(t, root, "first")
	agentFixture(t, root, "second")
	p := componentPolicy()
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 {
		t.Fatal(r.Diagnostics)
	}
	if err := os.Remove(filepath.Join(root, "agents/second/prompts/system.md")); err != nil {
		t.Fatal(err)
	}
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{ChangedOnly: true})
	need(t, r, "COMP.REQUIRED")
	for _, d := range r.Diagnostics {
		if d.Path != "agents/second" {
			t.Fatal(d)
		}
	}
}
func TestComponentContentAndPlacement(t *testing.T) {
	root := t.TempDir()
	agentFixture(t, root, "BadName")
	put(t, root, "agents/BadName/prompts/system.md", "TODO\n")
	put(t, root, "agents/BadName/prompts/system.bak", "legacy\n")
	put(t, root, "agents/BadName/agent.ts", "export const a=1;\n")
	put(t, root, "agents/BadName/misplaced.md", "wrong\n")
	put(t, root, "agents/BadName/tools/helper.py", "pass\n")
	r := check(t, componentPolicy(), snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "COMP.NAME", "COMP.CONTENT_REQUIRED", "COMP.CONTENT_FORBIDDEN", "COMP.FORBIDDEN_FILE", "COMP.UNEXPECTED_FILE", "COMP.REQUIRED")
	if r.Errors != 7 {
		t.Fatalf("want 7, got %d: %+v", r.Errors, r.Diagnostics)
	}
}
func TestComponentStagedDeletion(t *testing.T) {
	root := repo(t)
	agentFixture(t, root, "first")
	agentFixture(t, root, "second")
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	if err := os.RemoveAll(filepath.Join(root, "agents/first")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "agents/second/prompts/system.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := git(root, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	agentFixture(t, root, "first")
	agentFixture(t, root, "second")
	r := check(t, componentPolicy(), snapshot(t, root, "staged", "", true), base, ref, Options{ChangedOnly: true})
	need(t, r, "COMP.REMOVED", "COMP.REQUIRED")
}
func TestComponentIgnoredAndEmpty(t *testing.T) {
	root := t.TempDir()
	agentFixture(t, root, "first")
	put(t, root, "agents/first/prompts/system.md", " \n\t")
	p := componentPolicy()
	p.Ignore = []string{"agents/**"}
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "COMP.EMPTY_FILE", "COMP.CONTENT_REQUIRED")
	p.Components[0].ExcludeRoots = []string{"agents/first"}
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "COMP.MIN_INSTANCES")
}
func TestComponentInvalidPolicy(t *testing.T) {
	for _, c := range []string{`{"id":"a","roots":["../bad"]}`, `{"id":"a","roots":["agents/*"],"required":[{"id":"x","any_of":["x"],"min":2,"max":1}]}`, `{"id":"a","roots":["agents/*"],"content":[{"id":"x","paths":["x"],"require_regex":["["]}]}`, `{"id":"a","roots":["agents/*"],"isolate_imports":true}`} {
		if _, err := DecodePolicy(strings.NewReader(`{"version":1,"project":"x","component_contracts":[` + c + `]}`)); err == nil {
			t.Fatalf("accepted %s", c)
		}
	}
}
func TestComponentPythonIsolation(t *testing.T) {
	pythonAvailable(t)
	root := t.TempDir()
	agentFixture(t, root, "first")
	agentFixture(t, root, "second")
	put(t, root, "shared/util.py", "def value(): return 1\n")
	put(t, root, "agents/first/agent.py", "from agents.second import agent\nfrom shared import util\n")
	p := componentPolicy()
	p.Analysis = AnalysisPolicy{Languages: []string{"python"}, PythonRoots: []string{"."}}
	p.Components[0].IsolateImports = true
	p.Components[0].SharedImports = []string{"shared/**"}
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "COMP.IMPORT_BOUNDARY")
	if r.Errors != 1 {
		t.Fatalf("want only sibling import violation: %+v", r.Diagnostics)
	}
	p.Ignore = []string{"agents/first/agent.py"}
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "COMP.ANALYSIS_REQUIRED")
}
func TestComponentSpecialFile(t *testing.T) {
	root := t.TempDir()
	agentFixture(t, root, "first")
	p := componentPolicy()
	s := snapshot(t, root, "worktree", "", false)
	s.Files["agents/first/prompts/system.md"] = Entry{Mode: "120000"}
	r := check(t, p, s, nil, "", Options{})
	need(t, r, "COMP.SPECIAL_FILE", "COMP.REQUIRED")
}

func TestComponentTemplateIsAdvisory(t *testing.T) {
	root := t.TempDir()
	agentFixture(t, root, "first")
	s := snapshot(t, root, "worktree", "", false)
	r := Templates(s, Discover(s), Index{})
	found := false
	for _, v := range r.Templates {
		for _, c := range v.CandidateComponents {
			if len(c.Roots) == 1 && c.Roots[0] == "agents/*" {
				found = true
			}
		}
	}
	if !found || len(r.DraftPolicy.Components) != 0 {
		t.Fatalf("candidate missing or silently enforced: %+v", r)
	}
}
