package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root, name, data string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func runGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	data, err := git(root, args...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

func fixture(t *testing.T) string {
	t.Helper()
	r := t.TempDir()
	put(t, r, "site/hugo.json", `{"baseURL":"http://localhost:1313/","params":{},"menu":{"main":[{"identifier":"versions","name":"Versions","pageRef":"/versions"}]}}`)
	put(t, r, "site/go.mod", "module example.com/docs\n\ngo 1.23\n")
	put(t, r, "site/references.json", `[{"source":"RULES.md","page":"docs/reference/rules","title":"Rule catalog","weight":1},{"source":"CLI.md","page":"docs/reference/cli","title":"CLI","weight":2}]`)
	put(t, r, "site/content/_index.md", "---\ntitle: Home\n---\n\n[Start]({{< relref \"/docs/start/quickstart\" >}})\n")
	put(t, r, "site/content/docs/_index.md", "---\ntitle: Docs\n---\n")
	put(t, r, "site/content/docs/start/quickstart.md", "---\ntitle: Start\n---\n\nRead [rules]({{< relref \"/docs/reference/rules\" >}}).\n")
	put(t, r, "site/content/showcase/_index.md", "---\ntitle: Showcase\n---\n")
	put(t, r, "site/static/images/policy-studio-preview.png", "test-image")
	put(t, r, "site/static/images/validation-cockpit-preview.png", "test-image")
	put(t, r, "docs/RULES.md", "# Rules\n\nVERSION ONE\n\n[CLI](CLI.md) · [example](../examples/policy.json)\n\n```text\n[do not rewrite](missing.md)\n```\n")
	put(t, r, "docs/CLI.md", "# CLI\n\n[Rules](RULES.md)\n")
	put(t, r, "examples/policy.json", "{}\n")
	put(t, r, "integrations/hook", "test\n")
	put(t, r, "site/versions.json", `{"latest":"v1.0.0-rc.4","versions":[{"version":"v1.0.0-rc.4","ref":"docs/v1.0.0-rc.4"}]}`)
	return r
}

func TestNormalizeBase(t *testing.T) {
	for input, want := range map[string]string{"https://docs.example/goguardian": "https://docs.example/goguardian/", "https://docs.example/": "https://docs.example/", "http://127.0.0.1:1313": "http://127.0.0.1:1313/"} {
		got, err := normalizeBase(input)
		if err != nil || got != want {
			t.Fatalf("%q: %q, %v", input, got, err)
		}
	}
	for _, bad := range []string{"/goguardian", "file:///tmp/site", "https://u:p@docs.example/", "https://docs.example/?x=1", "https://docs.example/a/../b", "https://docs.example/#frag", "https://docs.example/a//b", "https://docs.example/%2e%2e/b"} {
		if _, err := normalizeBase(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestCatalogRejectsInvalidOrDuplicateVersions(t *testing.T) {
	r := fixture(t)
	if _, err := loadCatalog(r); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		`{"latest":"v1.0.1","versions":[]}`,
		`{"latest":"v1.0.0","versions":[{"version":"v1.0.0","ref":"main"}]}`,
		`{"latest":"../x","versions":[{"version":"../x","ref":"docs/../x"}]}`,
		`{"latest":"v1.0.0","versions":[{"version":"v1.0.0","ref":"docs/v1.0.0","commit":"HEAD"}]}`,
		`{"latest":"v1.0.0","versions":[{"version":"v1.0.0","ref":"docs/v1.0.0"},{"version":"v1.0.0","ref":"docs/v1.0.0"}]}`,
	} {
		put(t, r, "site/versions.json", raw)
		if _, err := loadCatalog(r); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestPrepareReferencesAndPreview(t *testing.T) {
	r := fixture(t)
	out := filepath.Join(t.TempDir(), "prepared")
	sha := strings.Repeat("a", 40)
	c, _ := loadCatalog(r)
	c.Versions[0].Commit = sha
	if got, err := previewIdentity(r, c); err != nil || got != sha {
		t.Fatalf("source archive identity: %q, %v", got, err)
	}
	if err := prepare(r, out, "http://localhost:1313/", "http://localhost:1313/", Version{Version: c.Latest, Commit: sha}, c, true); err != nil {
		t.Fatal(err)
	}
	text := get(t, out, "content/docs/reference/rules.md")
	for _, want := range []string{`title: "Rule catalog"`, `{{< relref "/docs/reference/cli" >}}`, repository + "/blob/" + sha + "/examples/policy.json", `[do not rewrite](missing.md)`} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in %s", want, text)
		}
	}
	if strings.Contains(text, "# Rules") {
		t.Fatal("duplicate H1")
	}
	if !strings.Contains(get(t, out, "content/versions/_index.md"), "local preview") {
		t.Fatal("preview not labeled")
	}
	if err := prepare(r, out, "http://localhost:1313/", "http://localhost:1313/", Version{Version: c.Latest, Commit: sha}, c, true); err == nil {
		t.Fatal("overwrote destination")
	}
	put(t, r, "site/content/broken.md", `[broken]({{< relref "/docs/does-not-exist" >}})`)
	if err := prepare(r, filepath.Join(t.TempDir(), "broken"), "http://localhost:1313/", "http://localhost:1313/", Version{Version: c.Latest, Commit: sha}, c, true); err == nil {
		t.Fatal("accepted missing internal reference")
	}
}

func TestArchiveRejectsTraversalAndSymlink(t *testing.T) {
	for _, entry := range []tar.Header{{Name: "../escape", Typeflag: tar.TypeReg}, {Name: "/etc/file", Typeflag: tar.TypeReg}, {Name: "site/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}, {Name: "C:/escape", Typeflag: tar.TypeReg}} {
		var b bytes.Buffer
		tw := tar.NewWriter(&b)
		entry.Mode = 0o644
		if err := tw.WriteHeader(&entry); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := extract(&b, t.TempDir()); err == nil {
			t.Fatalf("accepted unsafe archive entry %+v", entry)
		}
	}
}

// This renderer is a deliberately small stand-in for Hugo. It tests the
// orchestration, not the theme/rendered UI. CI separately runs real Hugo.
func fakeRenderer(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	if err := filepath.WalkDir(filepath.Join(src, "content"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		rel, err := filepath.Rel(filepath.Join(src, "content"), p)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(rel, ".md")
		if filepath.Base(name) == "_index" {
			name = filepath.Dir(name)
		}
		file := filepath.Join(dst, name, "index.html")
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		body, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(file, body, 0o644)
	}); err != nil {
		return err
	}
	for _, name := range []string{"policy-studio-preview.png", "validation-cockpit-preview.png"} {
		data, err := os.ReadFile(filepath.Join(src, "static", "images", name))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(dst, "images"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, "images", name), data, 0o644); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(filepath.Join(src, "hugo.json"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dst, "render-config.json"), data, 0o644); err != nil {
		return err
	}
	return verifyRendered(dst)
}

func TestVersionedBuildUsesPinnedTagsAndDeepAliases(t *testing.T) {
	r := fixture(t)
	runGit(t, r, "init", "-q")
	runGit(t, r, "config", "user.name", "Doc Test")
	runGit(t, r, "config", "user.email", "docs@example.invalid")
	runGit(t, r, "add", "-A")
	runGit(t, r, "commit", "-qm", "Version one")
	sha1 := runGit(t, r, "rev-parse", "HEAD")
	runGit(t, r, "tag", "docs/v1.0.0-rc.4")
	put(t, r, "docs/RULES.md", "# Rules\n\nVERSION TWO\n\n[CLI](CLI.md)\n")
	runGit(t, r, "add", "-A")
	runGit(t, r, "commit", "-qm", "Version two")
	sha2 := runGit(t, r, "rev-parse", "HEAD")
	runGit(t, r, "tag", "docs/v1.0.0")
	c := Catalog{Latest: "v1.0.0", Versions: []Version{{Version: "v1.0.0-rc.4", Ref: "docs/v1.0.0-rc.4", Commit: sha1}, {Version: "v1.0.0", Ref: "docs/v1.0.0", Commit: sha2}}}
	if err := writeJSON(filepath.Join(r, "site", "versions.json"), c); err != nil {
		t.Fatal(err)
	}
	put(t, r, "docs/RULES.md", "# Rules\n\nUNCOMMITTED CHANGE\n")
	out := filepath.Join(t.TempDir(), "public")
	base := "https://docs.example/goguardian/"
	if err := build(r, out, base, c, fakeRenderer); err != nil {
		t.Fatal(err)
	}
	if s := get(t, out, "versions/v1.0.0-rc.4/docs/reference/rules/index.html"); !strings.Contains(s, "VERSION ONE") || strings.Contains(s, "VERSION TWO") || strings.Contains(s, "UNCOMMITTED") {
		t.Fatal(s)
	}
	if s := get(t, out, "versions/v1.0.0/docs/reference/rules/index.html"); !strings.Contains(s, "VERSION TWO") || strings.Contains(s, "UNCOMMITTED") {
		t.Fatal(s)
	}
	for name, want := range map[string]string{"index.html": base + "versions/v1.0.0/", "latest/docs/start/quickstart/index.html": base + "versions/v1.0.0/docs/start/quickstart/", "versions/v1.0.0-rc.4/render-config.json": base + "versions/v1.0.0-rc.4/", "versions/v1.0.0-rc.4/versions/index.html": base + "latest/"} {
		if s := get(t, out, name); !strings.Contains(s, want) {
			t.Fatalf("%s missing %s", name, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, ".nojekyll")); err != nil {
		t.Fatal(err)
	}
	var result Catalog
	if err := json.Unmarshal([]byte(get(t, out, "versions.json")), &result); err != nil {
		t.Fatal(err)
	}
	if result.Versions[0].Commit != sha1 || result.Versions[1].Commit != sha2 {
		t.Fatal(result)
	}
	// Ref drift must fail before rendering (even if an operator moves a tag).
	runGit(t, r, "tag", "-f", "docs/v1.0.0-rc.4", sha2)
	if err := build(r, filepath.Join(t.TempDir(), "moved"), base, c, fakeRenderer); err == nil {
		t.Fatal("accepted moved docs tag")
	}
}

func TestRealRepositoryContentPreparation(t *testing.T) {
	r, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	// A source-only release has no Git metadata. The content pipeline itself
	// does not need it; use a fixed source identity for this test in both cases.
	c, err := loadCatalog(r)
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "site")
	if err := prepare(r, out, "https://docs.example/goguardian/", "https://docs.example/goguardian/", Version{Version: c.Latest, Commit: strings.Repeat("a", 40)}, c, true); err != nil {
		t.Fatal(err)
	}
	var refs []Reference
	if err := readJSON(filepath.Join(r, "site", "references.json"), &refs); err != nil {
		t.Fatal(err)
	}
	if len(refs) < 15 {
		t.Fatalf("reference coverage shrank: %d", len(refs))
	}
	for _, ref := range refs {
		if _, err := os.Stat(filepath.Join(out, "content", filepath.FromSlash(ref.Page)+".md")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "static", "images", "policy-studio-preview.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "docs", "test-output.txt")); !os.IsNotExist(err) {
		t.Fatal("raw logs were copied")
	}
}

func TestSourceArchiveCommitMarker(t *testing.T) {
	r := t.TempDir()
	sha := strings.Repeat("b", 40)
	put(t, r, "site/archive-commit", sha+"\n")
	got, err := previewIdentity(r, Catalog{})
	if err != nil || got != sha {
		t.Fatal(got, err)
	}
}
