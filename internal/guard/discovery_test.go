package guard

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestDiscoverPolyglot(t *testing.T) {
	root := repo(t)
	put(t, root, "go.mod", "module example.com/mixed\n\ngo 1.23\n")
	put(t, root, "internal/domain/model.go", "package domain\n")
	put(t, root, "internal/api/api.go", "package api\nimport _ \"example.com/mixed/internal/domain\"\n")
	put(t, root, "web/package.json", `{"dependencies":{"next":"x","react":"x","@mui/material":"x","@tanstack/react-query":"x"}}`)
	put(t, root, "web/src/features/FeaturePanel.tsx", "export const FeaturePanel = () => null;\n")
	put(t, root, "web/src/features/feature.test.ts", "test('one', () => {});\n")
	put(t, root, "ml/pyproject.toml", "[project]\ndependencies=['fastapi']\n[tool.ruff]\n")
	put(t, root, "ml/src/domain/business_model.py", "class BusinessModel: pass\n")
	put(t, root, "ml/tests/test_model.py", "def test_model(): assert True\n")
	put(t, root, "native/src/lib.rs", "pub fn hello() {}\n")
	put(t, root, "web/node_modules/example/ignored.ts", "export {};\n")
	put(t, root, "secret.txt", "do not include this secret text")
	s := snapshot(t, root, "worktree", "", true)
	d := Discover(s)
	if !reflect.DeepEqual(d.Languages, map[string]int{"Go": 2, "TypeScript": 2, "Python": 2, "Rust": 1}) {
		t.Fatalf("wrong languages: %+v", d.Languages)
	}
	if d.TestFiles != 2 || len(d.GoModules) != 1 || len(d.ObservedGoEdges) != 1 || len(d.ArchitectureHints) == 0 || len(d.Naming) == 0 {
		t.Fatalf("incomplete discovery: %+v", d)
	}
	for _, want := range []string{"Next.js", "React", "MUI", "TanStack Query", "fastapi (manifest hint)", "ruff (manifest hint)"} {
		found := false
		for _, f := range d.Frameworks {
			if f == want {
				found = true
			}
		}
		if !found {
			t.Errorf("missing framework %s", want)
		}
	}
	if !reflect.DeepEqual(d, Discover(s)) {
		t.Fatal("nondeterministic discovery")
	}
	p := Propose(d)
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if p.Module != "example.com/mixed" || !p.Go.ForbidCycles || p.Go.ForbidCGO || len(p.Layers) != 0 || len(p.NewTextRules) != 4 {
		t.Fatalf("bad proposal: %+v", p)
	}
	prompt, err := AdvicePrompt(d)
	if err != nil || !strings.Contains(prompt, "untrusted data") || strings.Contains(prompt, "do not include this secret text") {
		t.Fatalf("invalid advice: %v", err)
	}
	raw, _ := json.Marshal(p)
	if _, err = DecodePolicy(strings.NewReader(string(raw))); err != nil {
		t.Fatal(err)
	}
}

func TestPolyglotRegression(t *testing.T) {
	root := repo(t)
	put(t, root, "src/model.py", "value=1 # noqa\n")
	put(t, root, "tests/test_model.py", "def test_model(): assert True\n")
	put(t, root, "web/src/model.ts", "export const x = 1;\n")
	put(t, root, "web/src/model.test.ts", "test('works', () => {});\n")
	put(t, root, "pyproject.toml", "[project]\nname='test'\n")
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	p := Propose(Discover(base))
	put(t, root, "src/model.py", "value=2 # noqa\n") // old suppression not a new one
	put(t, root, "src/new.py", "value=1 # noqa\n")
	put(t, root, "tests/test_model.py", "import pytest\n@pytest.mark.skip\ndef test_model(): assert True\n")
	put(t, root, "web/src/model.ts", "// @ts-ignore\nexport const x = 1;\n")
	put(t, root, "web/src/new.test.ts", "test.only('works', () => {});\n")
	put(t, root, "pyproject.toml", "[project]\nname='test'\ndependencies=['x']\n")
	if _, err := git(root, "add", "-A"); err != nil {
		t.Fatal(err)
	}
	// Deliberately leave a working-tree correction outside the staged snapshot.
	put(t, root, "src/new.py", "value=1\n")
	now := snapshot(t, root, "staged", "", true)
	p.Quality.MaxFileLines = 1
	r := check(t, p, now, base, ref, Options{ChangedOnly: true})
	need(t, r, "CUSTOM.PY_SUPPRESSION", "CUSTOM.PY_TEST_SKIP", "CUSTOM.JS_SUPPRESSION", "CUSTOM.JS_TEST_SKIP", "GOV.DEPENDENCY", "TEST.MODIFIED", "QUAL.FILE_LINES")
	for _, d := range r.Diagnostics {
		if d.Rule == "CUSTOM.PY_SUPPRESSION" && d.Path == "src/model.py" {
			t.Fatal("legacy suppression flagged as new")
		}
	}
	r = check(t, p, now, base, ref, Options{StaticOnly: true})
	if has(r, "CUSTOM.PY_SUPPRESSION") || has(r, "TEST.MODIFIED") {
		t.Fatal("static audit triggered delta-only rules")
	}
}

func TestUnknownLanguageStillGoverned(t *testing.T) {
	root := repo(t)
	put(t, root, "src/custom.xyz", "example\n")
	put(t, root, ".guardgo.json", `{"version":1,"project":"unknown"}`)
	ref := commit(t, root)
	base := snapshot(t, root, "commit", ref, true)
	p := Propose(Discover(base))
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	put(t, root, ".guardgo.json", `{"version":1,"project":"modified"}`)
	now := snapshot(t, root, "worktree", "", true)
	need(t, check(t, p, now, base, ref, Options{}), "GOV.PROTECTED")
}
