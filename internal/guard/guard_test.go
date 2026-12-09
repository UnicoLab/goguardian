package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, p, s string) {
	t.Helper()
	f := filepath.Join(root, p)
	if e := os.MkdirAll(filepath.Dir(f), 0755); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(f, []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "GuardGo test"}, {"config", "user.email", "test@example.com"}, {"config", "core.autocrlf", "false"}, {"config", "core.hooksPath", "/dev/null"}} {
		if _, e := git(root, args...); e != nil {
			t.Fatal(e)
		}
	}
	return root
}
func commit(t *testing.T, root string) string {
	t.Helper()
	if _, e := git(root, "add", "-A"); e != nil {
		t.Fatal(e)
	}
	if _, e := git(root, "commit", "-qm", "snapshot"); e != nil {
		t.Fatal(e)
	}
	r, e := Resolve(root, "HEAD")
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func snapshot(t *testing.T, root, kind, ref string, inGit bool) *Snapshot {
	t.Helper()
	s, e := NewSnapshot(root, kind, ref, inGit)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(s.Close)
	return s
}
func check(t *testing.T, p Policy, now, base *Snapshot, ref string, opts Options) Report {
	t.Helper()
	if e := p.Validate(); e != nil {
		t.Fatal(e)
	}
	c, e := Changes(now, base, ref, base != nil)
	if e != nil {
		t.Fatal(e)
	}
	return Run(p, now, base, c, opts)
}
func has(r Report, id string) bool {
	for _, d := range r.Diagnostics {
		if d.Rule == id && d.Suppressed == "" {
			return true
		}
	}
	return false
}
func need(t *testing.T, r Report, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if !has(r, id) {
			t.Errorf("missing %s: %+v", id, r.Diagnostics)
		}
	}
}
func pol() Policy {
	return Policy{Version: 1, Project: "test", Module: "example.com/demo", Layers: []Layer{{Name: "domain", Paths: []string{"internal/domain/**"}}, {Name: "infra", Paths: []string{"internal/infra/**"}, MayImport: []string{"domain"}}}, RequireLayer: []string{"internal/**"}, Go: GoRules{ForbidCGO: true, ForbidCycles: true, ForbiddenCalls: []ScopedCall{{Symbol: "fmt.Println", Reason: "use logger"}}, ForbiddenImports: []ScopedImport{{Path: "net/http", Paths: []string{"internal/domain/**"}, Reason: "use port"}}, RequirePackageTests: []string{"internal/domain/**"}, ProtectExistingTests: true, ForbidTestSkips: true, ForbidNewSuppressions: true}, Protected: []string{".guardgo.json", "benchmarks/**"}, Dependencies: []string{"**/go.mod"}, Quality: Quality{MaxComplexity: 2, Severity: "error"}}
}
func TestGlob(t *testing.T) {
	for _, c := range []struct {
		p, n string
		want bool
	}{{"**/go.mod", "go.mod", true}, {"**/go.mod", "a/b/go.mod", true}, {"internal/**", "internal", true}, {"internal/**", "internal/a/b", true}, {"internal/*", "internal/a/b", false}, {"a/**/b", "a/b", true}, {"a/**/b", "a/c/d/b", true}, {"a/**/b", "a/c/b/c", false}, {"**/*.go", "main.go", true}, {"**/*.go", "x/a.ts", false}} {
		if got := Match(c.p, c.n); got != c.want {
			t.Errorf("%q %q: %v", c.p, c.n, got)
		}
	}
}
func TestInvalidPolicy(t *testing.T) {
	for _, s := range []string{`{"version":1,"project":"x","typo":true}`, `{"version":2,"project":"x"}`, `{"version":1,"project":"x","go_module":"REPLACE_WITH_HIVE_GO_MODULE"}`, `{"version":1,"project":"x","ignore":["../bad"]}`, `{"version":1,"project":"x","text_rules":[{"id":"CUSTOM.BAD","paths":["**"],"regex":"[","severity":"error","message":"bad"}]}`, `{"version":1,"project":"x"} {}`} {
		if _, e := DecodePolicy(strings.NewReader(s)); e == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
func TestArchitecture(t *testing.T) {
	root := t.TempDir()
	put(t, root, "internal/domain/model.go", `package domain
import ("example.com/demo/internal/infra"; "net/http"; f "fmt"; "C")
func Run(a,b bool) {if a && b { f.Println(infra.X, http.MethodGet) } }`)
	put(t, root, "internal/infra/storage.go", `package infra; import "example.com/demo/internal/domain"; var X = domain.Run`)
	put(t, root, "internal/unknown/foo.go", "package unknown\n")
	r := check(t, pol(), snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "ARCH.LAYER_IMPORT", "ARCH.CYCLE", "ARCH.UNCLASSIFIED", "GO.FORBIDDEN_IMPORT", "GO.FORBIDDEN_CALL", "GO.CGO", "QUAL.COMPLEXITY", "TEST.MISSING")
	if len(r.Edges) != 2 {
		t.Fatalf("edges %v", r.Edges)
	}
}
func TestCompliant(t *testing.T) {
	root := t.TempDir()
	put(t, root, "internal/domain/model.go", "package domain\nfunc Value() int {return 1}\n")
	put(t, root, "internal/domain/model_test.go", "package domain\nimport \"testing\"\nfunc TestValue(t *testing.T){if Value()!=1 { t.Fatal(\"bad\") }}\n")
	put(t, root, "internal/infra/store.go", "package infra\nimport \"example.com/demo/internal/domain\"\nvar X=domain.Value()\n")
	r := check(t, pol(), snapshot(t, root, "worktree", "", false), nil, "", Options{})
	if r.Errors != 0 {
		t.Fatalf("%+v", r.Diagnostics)
	}
}
func TestCustomRules(t *testing.T) {
	root := t.TempDir()
	put(t, root, "src/Bad.tsx", "fetch('/api')\nfetch('/api2')")
	p := Policy{Version: 1, Project: "ts", FileRules: []FileRule{{"CUSTOM.NAME", []string{"src/**"}, `^[a-z].*\.tsx$`, "error", "name"}}, TextRules: []TextRule{{"CUSTOM.FETCH", []string{"src/**"}, `\bfetch\(`, "error", "use API client"}}, RequiredPaths: []string{"src/api/client.ts"}}
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "CUSTOM.NAME", "CUSTOM.FETCH", "ARCH.REQUIRED_PATH")
	if r.Errors != 4 {
		t.Fatalf("%+v", r)
	}
}
func TestStagedAndCommitSnapshots(t *testing.T) {
	root := repo(t)
	put(t, root, "internal/domain/model.go", "package domain\n")
	p := pol()
	p.Go.RequirePackageTests = nil
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	put(t, root, "internal/domain/model.go", "package domain\nimport \"net/http\"\nvar _=http.MethodGet\n")
	if _, e := git(root, "add", "-A"); e != nil {
		t.Fatal(e)
	}
	put(t, root, "internal/domain/model.go", "package domain\n")
	r := check(t, p, snapshot(t, root, "staged", "", true), base, ref, Options{ChangedOnly: true})
	need(t, r, "GO.FORBIDDEN_IMPORT")
	r = check(t, p, snapshot(t, root, "worktree", "", true), base, ref, Options{})
	if r.Errors != 0 {
		t.Fatalf("working tree should pass: %+v", r.Diagnostics)
	}
	put(t, root, "internal/domain/model.go", "package domain\nimport \"net/http\"\nvar _=http.MethodGet\n")
	head := commit(t, root)
	put(t, root, "internal/domain/model.go", "package domain\n")
	r = check(t, p, snapshot(t, root, "commit", head, true), base, ref, Options{})
	need(t, r, "GO.FORBIDDEN_IMPORT")
}
func TestGovernance(t *testing.T) {
	root := repo(t)
	put(t, root, ".guardgo.json", "original")
	put(t, root, "benchmarks/holdout.json", "expected")
	put(t, root, "go.mod", "module example.com/demo\n")
	put(t, root, "x_test.go", "package x\nimport \"testing\"\nfunc TestX(t *testing.T){t.Fatal(\"old\")}\n")
	put(t, root, "src/x.test.ts", "expect(true).toBe(true)")
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	put(t, root, ".guardgo.json", "weakened")
	put(t, root, "go.mod", "module evil\n")
	if e := os.Remove(filepath.Join(root, "x_test.go")); e != nil {
		t.Fatal(e)
	}
	put(t, root, "src/x.test.ts", "expect(true).toBe(false)")
	put(t, root, "benchmarks/holdout.json", "cheated")
	put(t, root, "new_test.go", "//go:build never\n\npackage x\nimport \"testing\"\nfunc TestY(t *testing.T){t.Skip(\"x\")}\n")
	p := pol()
	p.Ignore = []string{"benchmarks/**"}
	p.ProtectedTests = []string{"**/*.test.ts"}
	r := check(t, p, snapshot(t, root, "worktree", "", true), base, ref, Options{ChangedOnly: true})
	need(t, r, "GOV.PROTECTED", "GOV.DEPENDENCY", "TEST.MODIFIED", "TEST.SKIP", "GO.SUPPRESSION")
	n := 0
	for _, d := range r.Diagnostics {
		if d.Rule == "TEST.MODIFIED" {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("expected Go and TS test protection: %+v", r.Diagnostics)
	}
}
func TestBaselineCountAndSecurity(t *testing.T) {
	root := t.TempDir()
	put(t, root, "internal/domain/m.go", "package domain\nimport \"example.com/demo/internal/infra\"\nimport \"C\"\n")
	p := pol()
	p.Go.RequirePackageTests = nil
	r := check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{})
	m := map[string]int{}
	for _, d := range r.Diagnostics {
		m[d.Fingerprint] = 1
	}
	r = check(t, p, snapshot(t, root, "worktree", "", false), nil, "", Options{Baseline: m})
	if has(r, "ARCH.LAYER_IMPORT") || !has(r, "GO.CGO") || r.Suppressed != 1 {
		t.Fatalf("%+v", r.Diagnostics)
	}
}
func TestExceptionExpiry(t *testing.T) {
	root := repo(t)
	put(t, root, "go.mod", "old")
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	put(t, root, "go.mod", "new")
	p := pol()
	s := snapshot(t, root, "worktree", "", true)
	r := check(t, p, s, base, ref, Options{})
	if len(r.Diagnostics) != 1 {
		t.Fatal(r)
	}
	d := r.Diagnostics[0]
	p.Exceptions = []Exception{{Rule: d.Rule, Path: d.Path, Fingerprint: d.Fingerprint, Reason: "review", Expires: "2026-12-10"}}
	r = check(t, p, s, base, ref, Options{Today: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)})
	if r.Errors != 0 || r.Suppressed != 1 {
		t.Fatal(r)
	}
	r = check(t, p, s, base, ref, Options{Today: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)})
	need(t, r, "GOV.DEPENDENCY")
	put(t, root, "go.mod", "different new")
	r = check(t, p, s, base, ref, Options{Today: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)})
	need(t, r, "GOV.DEPENDENCY")
}
func TestSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	put(t, outside, "outside.go", "package outside")
	if e := os.Symlink(filepath.Join(outside, "outside.go"), filepath.Join(root, "bad.go")); e != nil {
		t.Skip(e)
	}
	r := check(t, pol(), snapshot(t, root, "worktree", "", false), nil, "", Options{})
	need(t, r, "SYS.SPECIAL_FILE")
}
func TestDeletedLastTest(t *testing.T) {
	root := repo(t)
	put(t, root, "internal/domain/m.go", "package domain")
	put(t, root, "internal/domain/m_test.go", "package domain\nimport \"testing\"\nfunc TestM(t *testing.T){t.Log(1)}")
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	if e := os.Remove(filepath.Join(root, "internal/domain/m_test.go")); e != nil {
		t.Fatal(e)
	}
	r := check(t, pol(), snapshot(t, root, "worktree", "", true), base, ref, Options{ChangedOnly: true})
	need(t, r, "TEST.MISSING", "TEST.MODIFIED")
}
