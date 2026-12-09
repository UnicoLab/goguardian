package main

import (
	"bytes"
	"encoding/json"
	"github.com/UnicoLab/goguardian/internal/guard"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func createTaskRepo(t *testing.T) (string, string, string, string) {
	t.Helper()
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	put(t, root, ".guardgo.json", `{"version":1,"project":"task","go":{"forbid_cgo":true}}`)
	put(t, root, "main.go", "package main\nfunc main(){}\n")
	privPath := filepath.Join(t.TempDir(), "key")
	c, pub, e := invoke(t, "keygen", "--key", privPath)
	if c != 0 {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(guard.Task{Version: 1, ID: "T1", Description: "test", Allowed: []string{"main.go"}, RequiredChanges: []string{"main.go"}, RequiredTests: []string{"acceptance"}, PublicKey: strings.TrimSpace(pub), MaxEvidenceAgeHours: 24})
	put(t, root, "task.json", string(raw))
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "base")
	base, e2 := guard.Resolve(root, "HEAD")
	if e2 != nil {
		t.Fatal(e2)
	}
	put(t, root, "main.go", "package main\nfunc main(){_ = 1}\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "candidate")
	head, e2 := guard.Resolve(root, "HEAD")
	if e2 != nil {
		t.Fatal(e2)
	}
	return root, base, head, privPath
}
func TestAcceptCLI(t *testing.T) {
	root, base, head, key := createTaskRepo(t)
	args := []string{"--root", root, "--base", base, "--head", head, "--policy-ref", base, "--task", "task.json"}
	c, o, e := invoke(t, append([]string{"accept"}, args...)...)
	if c != 1 || !strings.Contains(o, "missing signed test evidence") {
		t.Fatal(c, o, e)
	}
	resPath := filepath.Join(t.TempDir(), "results.json")
	raw, _ := json.Marshal([]guard.TestResult{{ID: "acceptance", Passed: true, EvidenceSHA256: strings.Repeat("a", 64)}})
	if err := os.WriteFile(resPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	c, o, e = invoke(t, append(append([]string{"attest"}, args...), "--results", resPath, "--key", key)...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	evidence := filepath.Join(t.TempDir(), "evidence.json")
	if err := os.WriteFile(evidence, []byte(o), 0600); err != nil {
		t.Fatal(err)
	}
	c, o, e = invoke(t, append(append([]string{"accept"}, args...), "--evidence", evidence)...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	put(t, root, "main.go", "package main\nimport \"C\"\nfunc main(){}\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "bad")
	args[5] = "HEAD"
	c, o, e = invoke(t, append(append([]string{"accept"}, args...), "--evidence", evidence)...)
	if c != 1 || !strings.Contains(o, "GO.CGO") {
		t.Fatal(c, o, e)
	}
}
func TestMCPProtocol(t *testing.T) {
	root, base, _, _ := createTaskRepo(t)
	input := strings.Join([]string{`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"plan_change","arguments":{"query":"main"}}}`, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"plan_change","arguments":{"query":"main","root":"/etc"}}}`, `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"check_changes","arguments":{}}}`}, "\n") + "\n"
	var out, err bytes.Buffer
	c := mcpCommand([]string{"--root", root, "--policy-ref", base, "--base", base}, strings.NewReader(input), &out, &err)
	if c != 0 {
		t.Fatal(err.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 5 {
		t.Fatal(out.String())
	}
	for i, l := range lines {
		var r map[string]any
		if e := json.Unmarshal([]byte(l), &r); e != nil || r["id"] != float64(i+1) {
			t.Fatal(l, e)
		}
	}
	if !strings.Contains(lines[1], "plan_change") || !strings.Contains(lines[2], "reuse_candidates") || !strings.Contains(lines[3], "-32602") {
		t.Fatal(out.String())
	}
}

func TestPreflightCLI(t *testing.T) {
	root, base, _, _ := createTaskRepo(t)
	args := []string{"preflight", "--root", root, "--policy-ref", base, "--task", "task.json", "--file", "main.go"}
	c, o, e := invoke(t, args...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	args[len(args)-1] = ".guardgo.json"
	c, o, e = invoke(t, args...)
	if c != 1 || !strings.Contains(o, "protected") {
		t.Fatal(c, o, e)
	}
	args[len(args)-1] = "../escape"
	c, _, _ = invoke(t, args...)
	if c != 2 {
		t.Fatal("accepted path escape")
	}
}

func TestPreflightCheckoutAlias(t *testing.T) {
	root, base, _, _ := createTaskRepo(t)
	alias := filepath.Join(t.TempDir(), "checkout")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "external")); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]int{
		filepath.Join(alias, "new", "file.go"):     0,
		filepath.Join(alias, ".guardgo.json"):      1,
		filepath.Join(alias, "external", "new.go"): 2,
	} {
		c, _, e := invoke(t, "preflight", "--root", alias, "--policy-ref", base, "--file", file)
		if c != want {
			t.Errorf("%s: got %d, want %d (%s)", file, c, want, e)
		}
	}
}
