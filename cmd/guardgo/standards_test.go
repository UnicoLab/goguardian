package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnicoLab/goguardian/internal/guard"
)

func TestStandardsAndComposeCLI(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, ".guardgo.json")
	put(t, root, ".guardgo.json", `{"version":1,"project":"example"}`)
	pack := filepath.Join(root, "pack.json")
	put(t, root, "pack.json", `{"version":1,"name":"advice","standards":[{"id":"STD.REUSE","instruction":"Reuse existing abstractions","reason":"Avoid duplication","severity":"advisory"}]}`)
	c, o, e := invoke(t, "compose", "--config", cfg, "--pack", pack)
	if c != 0 {
		t.Fatal(c, e)
	}
	put(t, root, ".guardgo.json", o)
	c, o, e = invoke(t, "validate-policy", "--config", cfg)
	if c != 0 || !strings.Contains(o, `"standards":1`) {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, "standards", "--root", root)
	if c != 0 || !strings.Contains(o, "Reuse existing abstractions") || !strings.Contains(o, "Advisory only") {
		t.Fatal(c, o, e)
	}
}
func TestMandatoryValidationCLI(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 unavailable")
	}
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.name", "Test")
	gitRun(t, root, "config", "user.email", "test@example.com")
	put(t, root, ".guardgo.json", `{"version":1,"project":"strict","validation_checks":[{"id":"check-content","description":"Independent content check","command":["python3","-I","-c","from pathlib import Path; assert Path('input.txt').read_text()=='ok'"],"timeout_seconds":10}],"standards":[{"id":"STD.BEHAVIOR","severity":"acceptance","instruction":"Meet acceptance contract","reason":"Require evidence","requires_checks":["check-content"]}]}`)
	key := filepath.Join(t.TempDir(), "key")
	c, pub, e := invoke(t, "keygen", "--key", key)
	if c != 0 {
		t.Fatal(c, e)
	}
	task := guard.Task{Version: 1, ID: "T", Description: "test", Allowed: []string{"input.txt"}, RequiredTests: []string{"check-content"}, PublicKey: strings.TrimSpace(pub), MaxEvidenceAgeHours: 24}
	raw, _ := json.Marshal(task)
	put(t, root, "task.json", string(raw))
	put(t, root, "input.txt", "before")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "base")
	base, err := guard.Resolve(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, "input.txt", "ok")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "candidate")
	head, err := guard.Resolve(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	flags := []string{"--root", root, "--policy-ref", base, "--base", base, "--head", head}
	c, o, e := invoke(t, append([]string{"run-checks"}, flags...)...)
	if c != 2 || !strings.Contains(e, "isolated-runner") {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, append(append([]string{"run-checks"}, flags...), "--isolated-runner")...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	res := filepath.Join(t.TempDir(), "results.json")
	if err = os.WriteFile(res, []byte(o), 0600); err != nil {
		t.Fatal(err)
	}
	af := append(append([]string{}, flags...), "--task", "task.json")
	c, o, e = invoke(t, append([]string{"accept"}, af...)...)
	if c != 1 || !strings.Contains(o, "missing signed test evidence") {
		t.Fatal(c, o, e)
	}
	c, o, e = invoke(t, append(append([]string{"attest"}, af...), "--results", res, "--key", key)...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	ev := filepath.Join(t.TempDir(), "evidence.json")
	if err = os.WriteFile(ev, []byte(o), 0600); err != nil {
		t.Fatal(err)
	}
	c, o, e = invoke(t, append(append([]string{"accept"}, af...), "--evidence", ev)...)
	if c != 0 {
		t.Fatal(c, o, e)
	}
	for _, format := range []string{"markdown", "html"} {
		c, o, e = invoke(t, append(append([]string{"accept"}, af...), "--evidence", ev, "--format", format)...)
		if c != 0 || !strings.Contains(o, "Accepted for this task") || !strings.Contains(o, "check-content") || !strings.Contains(o, "Evidence SHA-256") {
			t.Fatal(c, o, e)
		}
	}
	// A new task that omits project checks must fail even without requiring evidence.
	task.RequiredTests = nil
	task.PublicKey = ""
	task.MaxEvidenceAgeHours = 0
	raw, _ = json.Marshal(task)
	put(t, root, "task.json", string(raw))
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "new task")
	newBase, err := guard.Resolve(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	c, o, e = invoke(t, "accept", "--root", root, "--policy-ref", newBase, "--base", newBase, "--head", newBase, "--task", "task.json")
	if c != 1 || !strings.Contains(o, "task omits mandatory project check") {
		t.Fatal(c, o, e)
	}
}
