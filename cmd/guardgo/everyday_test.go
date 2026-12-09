package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnicoLab/goguardian/internal/guard"
)

func TestEverydayWorkflow(t *testing.T) {
	r := t.TempDir()
	sub := filepath.Join(r, "src")
	if e := os.Mkdir(sub, 0700); e != nil {
		t.Fatal(e)
	}
	check := func(code int, args ...string) string {
		t.Helper()
		c, o, e := invoke(t, args...)
		if c != code {
			t.Fatalf("%v = %d, want %d: %s %s", args, c, code, e, o)
		}
		return o
	}
	check(0, "check", r)
	if _, e := os.Stat(filepath.Join(r, activeFile)); !os.IsNotExist(e) {
		t.Fatal("check wrote policy")
	}
	check(2, "check", "--root", r, "--config", "missing.json")
	check(0, "setup", "--root", r, "--ci")
	old, _, _ := workspaceRead(r, activeFile)
	check(0, "setup", "--root", sub, "--ci")
	again, _, _ := workspaceRead(r, activeFile)
	if !bytes.Equal(old, again) {
		t.Fatal("setup replaced policy")
	}
	team := filepath.Join(r, "team.yaml")
	put(t, r, "team.yaml", "version: 1\nproject: Sample\nrequired_paths: [README.md]\n")
	check(0, "import", "--root", sub, team)
	check(1, "report", "--draft", "--root", sub)
	if b, e := os.ReadFile(filepath.Join(r, localDir, "draft-report.html")); e != nil || !bytes.Contains(b, []byte("README.md")) {
		t.Fatal(e)
	}
	check(0, "apply", "--root", sub)
	bak, e := filepath.Glob(filepath.Join(r, localDir, "previous-policy-*.json"))
	if e != nil || len(bak) != 1 {
		t.Fatal(bak, e)
	}
	check(1, "check", sub)
	put(t, r, "README.md", "# Hello")
	check(0, "report", "--root", sub, "--format", "json")
	raw, e := os.ReadFile(filepath.Join(r, localDir, "report.json"))
	if e != nil {
		t.Fatal(e)
	}
	var review ReviewData
	if e = json.Unmarshal(raw, &review); e != nil || review.Errors != 0 {
		t.Fatal(e, review.Errors)
	}
	check(0, "ci", "--root", r)
	put(t, r, workflowFile, "name: keep\n")
	check(2, "ci", "--root", r)
	for _, bad := range []string{"version: 1\nproject: X\nproject: Y", "version: 1\nproject: X\nunknown: true", "---\nversion: 1\nproject: X\n---\nproject: Y", "version: 1\nproject: &x X\nignore: [*x]"} {
		if _, _, e := importPolicy([]byte(bad), "team.yml"); e == nil {
			t.Fatal("accepted invalid YAML", bad)
		}
	}
}
func TestStudioHTTP(t *testing.T) {
	root := t.TempDir()
	s := &liveStudio{root: root, host: "127.0.0.1:39101", prefix: "/s/test/"}
	call := func(method, path, origin, host string, payload any) (int, []byte) {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, "http://"+s.host+path, bytes.NewReader(raw))
		req.Host = host
		req.Header.Set("Origin", origin)
		req.Header.Set("X-GuardGo-Studio", "1")
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}
	api := func(action string, body any, code int) map[string]any {
		t.Helper()
		c, b := call("POST", s.prefix+"api/"+action, "http://"+s.host, s.host, body)
		if c != code {
			t.Fatalf("%s=%d %s", action, c, b)
		}
		var result map[string]any
		if err := json.Unmarshal(b, &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	if c, _ := call("GET", "/", "", s.host, nil); c != 404 {
		t.Fatal(c)
	}
	if c, _ := call("POST", s.prefix+"api/save", "http://example.invalid", s.host, nil); c != 403 {
		t.Fatal(c)
	}
	if c, _ := call("POST", s.prefix+"api/save", "http://"+s.host, "other.invalid", nil); c != 404 {
		t.Fatal(c)
	}
	raw := api("import", map[string]string{"name": "p.yaml", "content": "version: 1\nproject: demo\nrequired_paths: [README.md]"}, 200)["policy"]
	api("ci", nil, 422)
	body := map[string]any{"policy": raw}
	r := api("test", body, 200)
	if r["report"].(map[string]any)["errors"] != float64(1) || r["complete"] != true {
		t.Fatal(r)
	}
	saved := api("save", body, 200)
	api("save", body, 409)
	if _, e := os.Stat(filepath.Join(root, activeFile)); !os.IsNotExist(e) {
		t.Fatal("preview or save activated policy")
	}
	api("apply", body, 200)
	api("ci", nil, 200)
	put(t, root, "README.md", "ok")
	body["compare"] = true
	r = api("test", body, 200)
	if r["report"].(map[string]any)["errors"] != float64(0) || r["delta"] == nil {
		t.Fatal(r)
	}
	body["revision"] = saved["revision"]
	api("save", body, 200)
	body["policy"] = map[string]any{"version": 1, "project": "changed", "typo": 1}
	api("apply", body, 422)
}
func TestProjectWritesRefuseLinks(t *testing.T) {
	r, away := t.TempDir(), t.TempDir()
	if e := os.Symlink(away, filepath.Join(r, ".guardgo")); e != nil {
		t.Skip(e)
	}
	if _, _, e := savePolicy(r, activeFile, []byte("{}"), ""); e == nil {
		t.Fatal("accepted local directory symlink")
	}
	if c, _, _ := invoke(t, "report", "--root", r); c != 2 {
		t.Fatal(c)
	}
	entries, _ := os.ReadDir(away)
	if len(entries) > 0 {
		t.Fatal(entries)
	}
}
func TestSimulationDefaultAndGeneratedPullRequestGate(t *testing.T) {
	r := t.TempDir()
	gitRun(t, r, "init", "-q")
	gitRun(t, r, "config", "user.email", "test@example.invalid")
	gitRun(t, r, "config", "user.name", "Test")
	put(t, r, activeFile, `{"version":1,"project":"sample","required_paths":["README.md"]}`)
	put(t, r, "README.md", "ok")
	gitRun(t, r, "add", ".")
	gitRun(t, r, "commit", "-qm", "base")
	base, e := guard.Resolve(r, "HEAD")
	if e != nil {
		t.Fatal(e)
	}
	team := filepath.Join(r, "team.yml")
	put(t, r, "team.yml", "version: 1\nproject: sample\nrequired_paths: [CONTRIBUTING.md]")
	if c, _, e := invoke(t, "import", "--root", r, team); c != 0 {
		t.Fatal(e)
	}
	if c, o, e := invoke(t, "simulate", "--root", r); c != 0 || !strings.Contains(o, "1 introduced") {
		t.Fatal(c, o, e)
	}
	put(t, r, activeFile, `{"version":1,"project":"weaker"}`)
	if e := os.Remove(filepath.Join(r, "README.md")); e != nil {
		t.Fatal(e)
	}
	gitRun(t, r, "add", "-A")
	gitRun(t, r, "commit", "-qm", "candidate")
	if c, o, e := invoke(t, "check", "--root", r, "--head", "HEAD", "--base", base, "--policy-ref", base); c != 1 || !strings.Contains(o, "ARCH.REQUIRED_PATH") {
		t.Fatal(c, o, e)
	}
}
