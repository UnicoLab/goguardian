package main

import (
	"bytes"
	"encoding/json"
	"github.com/UnicoLab/goguardian/internal/guard"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func invoke(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var o, e bytes.Buffer
	c := run(args, &o, &e)
	return c, o.String(), e.String()
}
func put(t *testing.T, root, p, s string) {
	t.Helper()
	if e := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); e != nil {
		t.Fatal(e)
	}
}
func gitRun(t *testing.T, root string, args ...string) {
	t.Helper()
	b, e := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput()
	if e != nil {
		t.Fatalf("%v: %s %v", args, b, e)
	}
}
func TestCLI(t *testing.T) {
	root := t.TempDir()
	c, _, e := invoke(t, "init", "--root", root)
	if c != 0 {
		t.Fatal(e)
	}
	c, _, _ = invoke(t, "init", "--root", root)
	if c != 2 {
		t.Fatal("overwrote config")
	}
	put(t, root, "main.go", "package main\n")
	c, o, e := invoke(t, "check", "--root", root, "--static-only", "--format", "json")
	if c != 0 {
		t.Fatal(e, o)
	}
	var r guard.Report
	if e := json.Unmarshal([]byte(o), &r); e != nil || r.Errors != 0 {
		t.Fatal(o, e)
	}
	put(t, root, "main.go", "package main\nimport \"C\"\n")
	c, o, e = invoke(t, "check", "--root", root, "--static-only")
	if c != 1 || !strings.Contains(o, "GO.CGO") {
		t.Fatal(c, o, e)
	}
	c, _, _ = invoke(t, "check", "--root", root, "--config", "missing")
	if c != 2 {
		t.Fatal("missing policy accepted")
	}
}
func TestTrustedPolicy(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	put(t, root, ".guardgo.json", `{"version":1,"project":"test","go":{"forbid_cgo":true}}`)
	put(t, root, "main.go", "package main\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "base")
	put(t, root, ".guardgo.json", `{"version":1,"project":"test"}`)
	put(t, root, "main.go", "package main\nimport \"C\"\n")
	gitRun(t, root, "add", "-A")
	c, o, e := invoke(t, "check", "--root", root, "--staged", "--policy-ref", "HEAD", "--changed")
	if c != 1 || !strings.Contains(o, "GO.CGO") || !strings.Contains(o, "GOV.PROTECTED") {
		t.Fatal(c, o, e)
	}
}
func TestHook(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	put(t, root, ".guardgo.json", `{"version":1,"project":"test","go":{"forbid_cgo":true}}`)
	put(t, root, "main.go", "package main\nimport \"C\"\n")
	var o, e bytes.Buffer
	payload, _ := json.Marshal(map[string]any{"cwd": root, "hook_event_name": "Stop", "stop_hook_active": false})
	c := agentHook(nil, bytes.NewReader(payload), &o, &e)
	if c != 2 || !strings.Contains(e.String(), "GO.CGO") {
		t.Fatal(c, o.String(), e.String())
	}
}
func TestBaselineCLI(t *testing.T) {
	root := t.TempDir()
	put(t, root, ".guardgo.json", `{"version":1,"project":"test","quality":{"max_file_lines":1,"severity":"error"}}`)
	put(t, root, "main.go", "package main\n\nfunc main(){}\n")
	c, o, e := invoke(t, "baseline", "--root", root)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, "check", "--root", root, "--static-only", "--baseline", ".guardgo-baseline.json")
	if c != 0 || !strings.Contains(o, "1 suppressed") {
		t.Fatal(c, o, e)
	}
	c, _, _ = invoke(t, "baseline", "--root", root)
	if c != 2 {
		t.Fatal("overwrote baseline")
	}
}

func TestDiscoveryCLI(t *testing.T) {
	root := t.TempDir()
	put(t, root, "main.py", "print('hello')\n")
	put(t, root, "package.json", `{"dependencies":{"next":"x"}}`)
	c, o, e := invoke(t, "inspect", "--root", root)
	if c != 0 || !strings.Contains(o, "Python") || !strings.Contains(o, "Next.js") {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, "propose", "--root", root)
	if c != 0 {
		t.Fatal(e)
	}
	if _, err := guard.DecodePolicy(strings.NewReader(o)); err != nil {
		t.Fatal(err)
	}
	c, o, e = invoke(t, "advise", "--root", root)
	if c != 0 || !strings.Contains(o, "Repository evidence") {
		t.Fatal(c, o, e)
	}
	c, _, e = invoke(t, "init", "--auto", "--root", root)
	if c != 0 {
		t.Fatal(e)
	}
	c, _, _ = invoke(t, "init", "--auto", "--root", root)
	if c != 2 {
		t.Fatal("auto init overwrote policy")
	}
	c, o, e = invoke(t, "check", "--static-only", "--root", root)
	if c != 0 {
		t.Fatal(c, o, e)
	}
}
