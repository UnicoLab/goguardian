package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/UnicoLab/goguardian/internal/guard"
)

func TestDeliveryIndependentEvidence(t *testing.T) {
	root := t.TempDir()
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.email", "bot@example.invalid")
	gitRun(t, root, "config", "user.name", "Example Bot")
	setup := `{"version":1,"project":"sample","required_paths":["README.md"]}`
	put(t, root, activeFile, setup)
	put(t, root, "README.md", "ok")
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-qm", "approved")
	base, _ := guard.Resolve(root, "HEAD")
	gitRun(t, root, "checkout", "-qb", "change")
	put(t, root, "new.txt", "change")
	gitRun(t, root, "add", ".")
	gitRun(t, root, "commit", "-qm", "candidate")
	head, _ := guard.Resolve(root, "HEAD")
	makePR := func() pullEvidence {
		p := pullEvidence{Number: 7, State: "open", User: gitUser{"agent"}}
		p.Base.SHA = base
		p.Base.Ref = "main"
		p.Base.Repo.FullName = "org/repo"
		p.Head.SHA = head
		return p
	}
	pr := makePR()
	hasPR := true
	failAPI := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer fixture" || failAPI {
			http.Error(w, "denied", 403)
			return
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/pulls"):
			rows := []pullEvidence{}
			if hasPR {
				rows = append(rows, pr)
			}
			_ = json.NewEncoder(w).Encode(rows)
		case strings.HasSuffix(r.URL.Path, "/pulls/7"):
			_ = json.NewEncoder(w).Encode(pr)
		case strings.Contains(r.URL.Path, "/commits/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"sha": filepath.Base(r.URL.Path), "author": gitUser{"writer"}, "committer": gitUser{"agent"}, "commit": map[string]any{"verification": map[string]any{"verified": true, "reason": "valid"}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	api := deliveryAPI{client: server.Client(), base: server.URL, token: "fixture"}
	check := func(code int, extra ...string) deliveryReport {
		t.Helper()
		var out, err bytes.Buffer
		a := append([]string{"--root", root, "--repo", "org/repo", "--format", "json"}, extra...)
		got := deliveryWithAPI(a, &out, &err, api)
		if got != code {
			t.Fatalf("code %d want %d %s %.1000s", got, code, err.String(), out.String())
		}
		var rep deliveryReport
		if e := json.Unmarshal(out.Bytes(), &rep); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(filepath.Join(root, deliveryFile))
		if e != nil || !bytes.Equal(b, out.Bytes()) {
			t.Fatal("missing or different saved report")
		}
		return rep
	}
	rep := check(0)
	if rep.PR != 7 || rep.Checks == nil || rep.PolicyRef != base || rep.Facts["commit"].Actor != "agent" || !rep.Facts["signed_commit"].Met {
		t.Fatal(rep)
	}
	hasPR = false
	check(1)
	hasPR = true
	pr.Head.SHA = base
	check(2, "--pr", "7")
	pr = makePR()
	check(1, "--phase", "after", "--policy-ref", base)
	failAPI = true
	check(2, "--policy-ref", base)
	failAPI = false
	gitRun(t, root, "checkout", "-qb", "target", base)
	gitRun(t, root, "merge", "-q", "--no-ff", "change", "-m", "merge")
	merge, _ := guard.Resolve(root, "HEAD")
	stamp := "2026-01-01"
	pr.MergedAt = &stamp
	pr.Merger = gitUser{"maintainer"}
	pr.State = "closed"
	pr.MergeSHA = merge
	rep = check(0, "--phase", "after")
	if rep.Facts["merged"].Actor != "maintainer" || rep.Commit != merge || rep.PolicyRef != base {
		t.Fatal(rep)
	}
	check(2, "--phase", "after", "--head", head, "--policy-ref", base, "--pr", "7")
	gitRun(t, root, "checkout", "-q", "change")
	if e := os.Remove(filepath.Join(root, "README.md")); e != nil {
		t.Fatal(e)
	}
	put(t, root, activeFile, `{"version":1,"project":"weakened"}`)
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "weaken rules")
	head, _ = guard.Resolve(root, "HEAD")
	pr = makePR()
	rep = check(1)
	if rep.Checks == nil || rep.Checks.Errors < 1 || rep.Trace.Allowed {
		t.Fatal("candidate changed the gate", rep)
	}
}
