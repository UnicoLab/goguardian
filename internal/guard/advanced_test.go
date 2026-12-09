package guard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func pythonAvailable(t *testing.T) {
	t.Helper()
	if _, e := exec.LookPath("python3"); e != nil {
		t.Skip("Python 3.11+ required")
	}
}
func tsAvailable(t *testing.T) {
	t.Helper()
	if _, e := exec.LookPath("node"); e != nil {
		t.Skip("Node required")
	}
	if os.Getenv("GUARDGO_TYPESCRIPT") == "" {
		t.Skip("GUARDGO_TYPESCRIPT required")
	}
}
func TestPythonASTAndLayers(t *testing.T) {
	pythonAvailable(t)
	root := t.TempDir()
	put(t, root, "src/domain/a.py", `# import ignored
text = "from infra import fake"
from infra import db
from . import helper
import importlib
x=importlib.import_module(target)
def compute(x):
    if x > 2:
        return x * 2
    return x
`)
	put(t, root, "src/domain/helper.py", `from domain import a
`)
	put(t, root, "src/infra/db.py", `def duplicate(y):
    if y > 3:
        return y * 4
    return y
`)
	p := Policy{Version: 1, Project: "py", Layers: []Layer{{Name: "domain", Paths: []string{"src/domain/**"}}, {Name: "infra", Paths: []string{"src/infra/**"}, MayImport: []string{"domain"}}}, Analysis: AnalysisPolicy{Languages: []string{"python"}, PythonRoots: []string{"src"}, ForbidCycles: true, ForbidDynamic: true, RequireResolved: true, DuplicateMinNodes: 10}, Quality: Quality{MaxComplexity: 1, Severity: "error"}}
	s := snapshot(t, root, "worktree", "", false)
	r := check(t, p, s, nil, "", Options{})
	need(t, r, "ARCH.LAYER_IMPORT", "ARCH.DYNAMIC_IMPORT", "ARCH.POLYGLOT_CYCLE", "QUAL.STRUCTURAL_DUPLICATE", "QUAL.COMPLEXITY")
	if r.Index == nil || r.Index.ParsedFiles != 3 || len(r.Index.Errors) > 0 {
		t.Fatalf("bad index: %+v", r.Index)
	}
	for _, l := range r.Index.Links {
		if strings.Contains(l.Specifier, "ignored") || strings.Contains(l.Specifier, "fake") {
			t.Fatal("parsed a string or comment as import")
		}
	}
	if len(r.Index.Impact("src/domain/helper.py")) == 0 || len(r.Index.Search("compute", 5)) != 1 {
		t.Fatal("missing impact/search")
	}
}
func TestTypeScriptASTAndAliases(t *testing.T) {
	tsAvailable(t)
	root := t.TempDir()
	put(t, root, "src/domain/a.tsx", `import { save } from '@/infra/save.js';
// import x from 'ignore';
const text = "import x from 'fake'";
export const compute = (x: number) => x > 0 ? x * 2 : 0;
export const load = (name: string) => import(name);
export const View = () => <div/>;
`)
	put(t, root, "src/infra/save.ts", `export const save = () => 1;`)
	p := Policy{Version: 1, Project: "ts", Layers: []Layer{{Name: "domain", Paths: []string{"src/domain/**"}}, {Name: "infra", Paths: []string{"src/infra/**"}}}, Analysis: AnalysisPolicy{Languages: []string{"typescript"}, TypeScriptAliases: map[string]string{"@/": "src"}, ForbidDynamic: true, RequireResolved: true}, Quality: Quality{MaxComplexity: 1, Severity: "error"}}
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "ARCH.LAYER_IMPORT", "ARCH.DYNAMIC_IMPORT", "QUAL.COMPLEXITY")
	if r.Index.ParsedFiles != 2 || len(r.Index.Errors) > 0 {
		t.Fatalf("%+v", r.Index)
	}
	if got := r.Index.Impact("src/infra/save.ts"); len(got) != 1 || got[0] != "src/domain/a.tsx" {
		t.Fatal(got)
	}
	for _, l := range r.Index.Links {
		if strings.Contains(l.Specifier, "ignore") || strings.Contains(l.Specifier, "fake") {
			t.Fatal(l)
		}
	}
}
func TestDeepPolicyAndParserFailure(t *testing.T) {
	pythonAvailable(t)
	root := t.TempDir()
	put(t, root, "web/tsconfig.json", `{"compilerOptions":{"paths":{"@/*":["./src/*"]}}}`)
	put(t, root, "web/src/x.ts", "export const x = 1;")
	put(t, root, "ml/pyproject.toml", "[project]\nname='ml'\n")
	put(t, root, "ml/src/app.py", "def bad(:\n")
	s := snapshot(t, root, "worktree", "", false)
	p := DeepProposal(s, Discover(s))
	if p.Analysis.TypeScriptAliases["@/"] != "web/src" || !containsString(p.Analysis.PythonRoots, "ml/src") {
		t.Fatalf("%+v", p.Analysis)
	}
	p.Analysis.Languages = []string{"python"}
	r := check(t, p, s, nil, "", Options{})
	need(t, r, "SYS.ADAPTER")
	if r.Errors == 0 {
		t.Fatal("parser failed open")
	}
}
func TestNativeStagedSnapshot(t *testing.T) {
	pythonAvailable(t)
	root := repo(t)
	put(t, root, "src/a.py", "def ok(): return 1\n")
	ref := commit(t, root)
	put(t, root, "src/a.py", "import os\n")
	if _, e := git(root, "add", "-A"); e != nil {
		t.Fatal(e)
	}
	put(t, root, "src/a.py", "def ok(): return 1\n")
	p := Policy{Version: 1, Project: "py", Analysis: AnalysisPolicy{Languages: []string{"python"}, ForbiddenImports: []ScopedImport{{Path: "os", Reason: "approved abstraction only"}}}}
	base := snapshot(t, root, "commit", ref, true)
	r := check(t, p, snapshot(t, root, "staged", "", true), base, ref, Options{ChangedOnly: true})
	need(t, r, "ARCH.FORBIDDEN_IMPORT")
	r = check(t, p, snapshot(t, root, "worktree", "", true), base, ref, Options{})
	if r.Errors != 0 {
		t.Fatal(r.Diagnostics)
	}
}
func TestGoIndexPackageImpact(t *testing.T) {
	root := t.TempDir()
	put(t, root, "pkg/a.go", "package pkg\nfunc Value()int{return 1}")
	put(t, root, "pkg/b.go", "package pkg\nfunc Other()int{return 2}")
	put(t, root, "use/c.go", "package use\nimport \"example.com/x/pkg\"\nvar _=pkg.Value")
	p := Policy{Version: 1, Project: "x", Module: "example.com/x", Analysis: AnalysisPolicy{Languages: []string{"go"}}}
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Index.ParsedFiles != 3 || len(r.Index.Impact("pkg/b.go")) != 1 {
		t.Fatalf("%+v", r.Index)
	}
}
func TestTrustedPluginProtocol(t *testing.T) {
	if _, e := exec.LookPath("sh"); e != nil {
		t.Skip("shell needed for test fixture")
	}
	root := t.TempDir()
	outside := t.TempDir()
	script := `#!/bin/sh
while IFS= read -r line; do printf '%s\n' '{"imports":[{"specifier":"lib","target":"lib.zig","line":1}],"symbols":[{"name":"example","kind":"function","line":1,"end_line":1,"nodes":12,"complexity":1,"shape":"test"}]}'; done
`
	plugin := filepath.Join(outside, "parser")
	if e := os.WriteFile(plugin, []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	put(t, root, "main.zig", "some code\n")
	put(t, root, "lib.zig", "some code\n")
	p := Policy{Version: 1, Project: "plugin", Analysis: AnalysisPolicy{Plugins: []Plugin{{Language: "zig", Extensions: []string{".zig"}, Executable: plugin, SHA256: digest(script)}}}}
	s := snapshot(t, root, "worktree", "", false)
	t.Setenv("GUARDGO_ENABLE_PLUGINS", "0")
	r := check(t, p, s, nil, "", Options{})
	need(t, r, "SYS.ADAPTER")
	t.Setenv("GUARDGO_ENABLE_PLUGINS", "1")
	r = check(t, p, s, nil, "", Options{})
	if r.Errors != 0 || r.Index.ParsedFiles != 2 || len(r.Index.Impact("lib.zig")) != 1 {
		t.Fatalf("%+v", r)
	}
	p.Analysis.Plugins[0].SHA256 = strings.Repeat("0", 64)
	r = check(t, p, s, nil, "", Options{})
	need(t, r, "SYS.ADAPTER")
}
func TestLocalModelAdvisorAndEmbeddings(t *testing.T) {
	root := t.TempDir()
	put(t, root, "internal/domain/a.go", "package domain\nfunc Value()int{return 1}")
	put(t, root, "internal/infra/b.go", "package infra\nfunc Save()int{return 2}")
	put(t, root, "go.mod", "module example.com/x\n")
	s := snapshot(t, root, "worktree", "", false)
	d := Discover(s)
	p := DeepProposal(s, d)
	idx := BuildIndex(context.Background(), s, p)
	bad := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		if e := json.NewDecoder(r.Body).Decode(&in); e != nil {
			t.Error(e)
		}
		if r.URL.Path == "/api/chat" {
			ev := "internal/domain"
			if bad {
				ev = "invented/path"
			}
			v := map[string]any{"summary": "review", "suggestions": []map[string]any{{"title": "domain", "rationale": "separate", "evidence": []string{ev}, "kind": "boundary", "confidence": "medium"}}, "candidate_layers": []Layer{{Name: "domain", Paths: []string{"internal/domain/**"}}}, "uncertainty": []string{"review"}}
			b, _ := json.Marshal(v)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": string(b)}})
		} else if r.URL.Path == "/api/embed" {
			_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float64{{1, 0}, {1, 0}, {0, 1}}})
		} else {
			http.Error(w, "bad", 400)
		}
	}))
	defer server.Close()
	m := LocalModel{Endpoint: server.URL, Model: "test-model"}
	r, e := m.Advise(context.Background(), s, p, idx, d)
	if e != nil || r.Draft == nil || !r.ReviewRequired || len(r.Draft.Protected) != len(p.Protected) {
		t.Fatal(r, e)
	}
	hits, e := m.Similar(context.Background(), s, idx, "value", true, 10)
	if e != nil || len(hits) != 2 || hits[0].Symbol.Name != "Value" {
		t.Fatal(hits, e)
	}
	bad = true
	if _, e = m.Advise(context.Background(), s, p, idx, d); e == nil {
		t.Fatal("accepted fabricated evidence")
	}
	m.Endpoint = "https://example.com"
	if _, e = m.Similar(context.Background(), s, idx, "value", false, 10); e == nil {
		t.Fatal("accepted remote endpoint")
	}
}
func TestSignedTaskEvidence(t *testing.T) {
	pub, priv, e := GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	task := Task{Version: 1, ID: "T-1", Description: "implement", Allowed: []string{"src/**"}, Forbidden: []string{"src/secret/**"}, RequiredChanges: []string{"src/a.go"}, RequiredTests: []string{"hidden-acceptance"}, MaxChangedFiles: 2, PublicKey: pub, MaxEvidenceAgeHours: 2}
	raw, _ := json.Marshal(task)
	now := time.Now().UTC()
	base, head := strings.Repeat("a", 40), strings.Repeat("b", 40)
	rs := []TestResult{{ID: "hidden-acceptance", Passed: true, EvidenceSHA256: strings.Repeat("c", 64)}}
	v, e := SignEvidence(raw, base, head, rs, priv, now)
	if e != nil {
		t.Fatal(e)
	}
	if e = VerifyEvidence(raw, base, head, v, now); e != nil {
		t.Fatal(e)
	}
	if VerifyEvidence(raw, base, strings.Repeat("d", 40), v, now) == nil || VerifyEvidence(raw, base, head, v, now.Add(3*time.Hour)) == nil {
		t.Fatal("accepted replay or expired evidence")
	}
	v.Results[0].EvidenceSHA256 = strings.Repeat("d", 64)
	if VerifyEvidence(raw, base, head, v, now) == nil {
		t.Fatal("accepted modified evidence")
	}
	if EvaluateTask(task, map[string]bool{"src/a.go": true, "src/secret/b.go": true}).Pass {
		t.Fatal("accepted forbidden path")
	}
	if !EvaluateTask(task, map[string]bool{"src/a.go": true}).Pass {
		t.Fatal("rejected valid scope")
	}
	if EvaluateTask(task, map[string]bool{"src/b.go": true}).Pass {
		t.Fatal("accepted missing required change")
	}
}

func TestSignedRelease(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "binary", "test asset")
	raw := []byte(digest("test asset") + "  binary\n")
	pub, priv, e := GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	sig, e := SignRelease(dir, raw, priv)
	if e != nil {
		t.Fatal(e)
	}
	if e = VerifyRelease(dir, raw, pub, sig); e != nil {
		t.Fatal(e)
	}
	put(t, dir, "binary", "tampered asset")
	if VerifyRelease(dir, raw, pub, sig) == nil {
		t.Fatal("accepted modified binary")
	}
	if VerifyManifest(dir, []byte(digest("x")+"  ../outside\n")) == nil {
		t.Fatal("accepted path traversal")
	}
}

func TestSemanticDuplicates(t *testing.T) {
	root := t.TempDir()
	put(t, root, "a.go", "package x\nfunc Value(a int)int{if a>0{return a*2};return 0}\nfunc Other(a int)int{if a>1{return a*3};return 1}\n")
	s := snapshot(t, root, "worktree", "", false)
	p := Policy{Version: 1, Project: "x", Analysis: AnalysisPolicy{Languages: []string{"go"}}}
	idx := BuildIndex(context.Background(), s, p)
	r := StructuralDuplicates(idx, 5, 10)
	if len(r.Pairs) != 1 {
		t.Fatal(r)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"embeddings": [][]float64{{1, 0}, {.9, .1}}})
	}))
	defer server.Close()
	v, e := (LocalModel{Endpoint: server.URL, Model: "test"}).SemanticDuplicates(context.Background(), s, idx, 5, 10, .8)
	if e != nil || len(v.Pairs) != 1 || v.Pairs[0].Method != "local_embedding" {
		t.Fatal(v, e)
	}
}
func TestTemplateDiscovery(t *testing.T) {
	root := t.TempDir()
	put(t, root, "src/domain/a.py", "def calculate(): return 1\n")
	put(t, root, "src/infra/b.py", "def persist(): return 1\n")
	put(t, root, "pyproject.toml", "[project]\nname='demo'\n")
	s := snapshot(t, root, "worktree", "", false)
	d := Discover(s)
	r := Templates(s, d, Index{})
	if len(r.Templates) < 2 || len(r.Templates[0].CandidateLayers) != 2 || len(r.DraftPolicy.Layers) != 0 {
		t.Fatal(r)
	}
}
