package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"sort"

	"github.com/UnicoLab/goguardian/internal/guard"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkbenchReadOnlyTools(t *testing.T) {
	root := t.TempDir()
	s := liveStudio{root: root, git: true}
	gitRun(t, root, "init", "-q")
	gitRun(t, root, "config", "user.name", "Studio Test")
	gitRun(t, root, "config", "user.email", "test@example.invalid")
	p := []byte(`{"version":1,"project":"Tools","go_module":"example.org/shop","analysis":{"languages":["go"]},"protected_paths":["README.md"],"standards":[{"id":"STD.DOC","instruction":"Explain your change.","reason":"Help reviewers.","severity":"advisory"}],"text_rules":[{"id":"CUSTOM.TODO","paths":["**/*.md"],"severity":"warning","message":"Finish this item.","regex":"TODO"}]}`)
	put(t, root, ".guardgo.json", string(p))
	put(t, root, "book.go", "package book\nfunc BookPrice(n int) int {return n * 2}\n")
	put(t, root, "README.md", "hello\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-qm", "Base")
	put(t, root, "README.md", "TODO\n")
	gitRun(t, root, "add", "README.md")
	put(t, root, "README.md", "hello\n")
	run := func(q studioToolRequest) studioToolOutput {
		t.Helper()
		out, err := s.workbench(context.Background(), p, q)
		if err != nil {
			t.Fatalf("%s: %v", q.Action, err)
		}
		return out
	}
	for _, a := range []string{"doctor", "inventory", "templates", "map", "index", "advise", "standards", "validation-plan", "policy-diff", "duplicates", "similar", "plan", "impact", "simulate"} {
		v := run(studioToolRequest{Action: a, Query: "book price", File: "book.go", Minimum: 1, Head: "HEAD"})
		if v.Title == "" {
			t.Fatal(a)
		}
		if (a == "similar" || a == "plan" || a == "index") && v.Total < 1 {
			t.Fatal(a, v)
		}
	}
	if v := run(studioToolRequest{Action: "explain", Query: "CUSTOM.TODO"}); v.Rows[0].Title != "Finish this item." {
		t.Fatal(v)
	}
	for _, f := range []string{"json", "html", "sarif", "markdown"} {
		v := run(studioToolRequest{Action: "report", Mode: f})
		if len(v.Download) < 40 || v.Extension == "" {
			t.Fatal(f)
		}
	}
	for _, m := range []string{"worktree", "staged", "commit"} {
		v := run(studioToolRequest{Action: "git-check", Mode: m, Base: "HEAD", Head: "HEAD"})
		b, _ := json.Marshal(v.Rows)
		if strings.Contains(string(b), "GOV.PROTECTED") != (m == "staged") {
			t.Fatal(m, v)
		}
	}
	v := run(studioToolRequest{Action: "pattern", Query: `^\p{Lu}\w+\.go$`, Sample: "Book.go"})
	if !v.Matches {
		t.Fatal(v)
	}
	for _, q := range []studioToolRequest{{Action: "pattern", Query: "(?=x)"}, {Action: "arbitrary-command"}, {Action: "git-check", Mode: "other"}, {Action: "impact", File: "../away"}, {Action: "rule-lab", File: "../manifest.json"}, {Action: "report", Mode: "bad"}, {Action: "semantic-duplicates", Minimum: 1}} {
		if _, e := s.workbench(context.Background(), p, q); e == nil {
			t.Fatalf("accepted %v", q)
		}
	}
	if _, e := os.Stat(filepath.Join(root, ".guardgo", "local")); !os.IsNotExist(e) {
		t.Fatal("read-only tools wrote project state", e)
	}
}

func TestWorkbenchArtifactsAndModelCredentials(t *testing.T) {
	s := liveStudio{root: t.TempDir()}
	raw := []byte(`{"version":1,"project":"Shop"}`)
	q := studioToolRequest{Action: "task-preview", Document: json.RawMessage(`{"version":1,"id":"doc","description":"Write the guide","allowed_paths":["docs/**"]}`), Changed: []string{"other.go"}}
	v, e := s.workbench(context.Background(), raw, q)
	if e != nil || v.Total != 1 {
		t.Fatal(v, e)
	}
	q.Action = "lab-preview"
	q.Document = json.RawMessage(`{"version":1,"cases":[{"name":"good","fixture":"good","expect":{}}]}`)
	v, e = s.workbench(context.Background(), raw, q)
	if e != nil || v.Total != 1 {
		t.Fatal(v, e)
	}
	reqs := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs <- r.Header.Get("Authorization")
		if r.URL.Path != "/v1/models" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"data":[{"id":"small-model"}]}`))
	}))
	defer server.Close()
	t.Setenv("GUARDGO_MODEL_API_KEY", "test-operator-key")
	t.Setenv("GUARDGO_STUDIO_MODEL_ENDPOINT", "http://127.0.0.1:8000/v1")
	q = studioToolRequest{Action: "models", Provider: "openai", Endpoint: server.URL + "/v1"}
	for _, expected := range []string{"", "Bearer test-entered-key", "Bearer test-operator-key"} {
		if expected == "Bearer test-entered-key" {
			q.APIKey = "test-entered-key"
		}
		if expected == "Bearer test-operator-key" {
			q.APIKey = ""
			t.Setenv("GUARDGO_STUDIO_MODEL_ENDPOINT", q.Endpoint)
		}
		v, e = s.workbench(context.Background(), nil, q)
		if e != nil || len(v.Models) != 1 || <-reqs != expected {
			t.Fatal("model discovery or credential scope failed", e)
		}
		b, _ := json.Marshal(v)
		if strings.Contains(string(b), "-key") {
			t.Fatal("returned credentials")
		}
	}
	q.Endpoint = "https://example.invalid/v1"
	if _, e = s.workbench(context.Background(), nil, q); e == nil {
		t.Fatal("accepted remote model")
	}
	plugin := []byte(`{"version":1,"project":"Shop","analysis":{"plugins":[{"language":"custom","extensions":[".exmp"],"executable":"` + filepath.ToSlash(filepath.Join(s.root, "test-parser")) + `","sha256":"` + strings.Repeat("a", 64) + `"}]}}`)
	if _, e = s.workbench(context.Background(), plugin, studioToolRequest{Action: "index"}); e == nil || !strings.Contains(e.Error(), "trusted CLI") {
		t.Fatal(e)
	}
}

// Keep the visual catalog synchronized with the public schema. Version is a
// format constant. Required paths and delivery have dedicated, tested editors.
func TestStudioVisualPolicyCoverage(t *testing.T) {
	node, e := exec.LookPath("node")
	if e != nil {
		t.Skip("Node is available in the browser CI job")
	}
	script := asset("workbench-catalog.js") + `
 const leaf=[];function fields(list,prefix){for(const f of list){const k=prefix+f.key;if(f.type==="records")fields(f.fields,k+".");else leaf.push(k);}}
 for(const c of studioCatalog.cards)if(c.fields)fields(c.fields,c.path?c.path+".":"");
 process.stdout.write(JSON.stringify([...new Set(leaf)].sort()));
`
	out, e := exec.Command(node, "-e", script).Output()
	if e != nil {
		t.Fatal(e)
	}
	var got []string
	if e = json.Unmarshal(out, &got); e != nil {
		t.Fatal(e)
	}
	var want []string
	var walk func(reflect.Type, string)
	walk = func(rt reflect.Type, pre string) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct {
			want = append(want, pre)
			return
		}
		for i := 0; i < rt.NumField(); i++ {
			field := rt.Field(i)
			name := strings.Split(field.Tag.Get("json"), ",")[0]
			if pre == "" && (name == "version" || name == "required_paths" || name == "delivery_flow") {
				continue
			}
			if pre != "" {
				name = pre + "." + name
			}
			walk(field.Type, name)
		}
	}
	walk(reflect.TypeOf(guard.Policy{}), "")
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("visual fields differ from checker schema\ngot  %v\nwant %v", got, want)
	}
}
