package guard

import (
	"sort"
	"testing"
)

func TestStructureUsesRequiredPathSemantics(t *testing.T) {
	s := &Snapshot{Files: map[string]Entry{}}
	for _, file := range []string{"docs/topic.md", "docs/nested/a.md", "docs-only", "only-a-file", ".hidden", "literal/[id]/a*?.txt", "vendor/ignored.txt", ".git/config", "eligible-but-ignored.md"} {
		s.Files[file] = Entry{Mode: "100644"}
	}
	s.Files["scripts/run"] = Entry{Mode: "100755"}
	s.Files["linked/file"] = Entry{Mode: "120000"}
	s.Files["submodule"] = Entry{Mode: "160000"}
	p := Policy{Ignore: []string{"vendor/**", "eligible-but-ignored.md"}}
	files := ProjectStructure(s, p)
	for _, pattern := range []string{
		"docs/topic.md", "docs", "docs/**/*", "only-a-file/**/*", "scripts/**/*", "**/*.md", "docs/**", "linked/**/*", "submodule",
		"literal/[[]id]/a[*][?].txt", "literal/[[]id]/**/*", ".hidden", "vendor/**/*", ".git/**/*", "eligible-but-ignored.md",
	} {
		var matching []string
		for f, e := range s.Files {
			if (e.Mode == "100644" || e.Mode == "100755") && !ignored(p, f) && Match(pattern, f) {
				matching = append(matching, f)
			}
		}
		sort.Strings(matching)
		want := ""
		if len(matching) > 0 {
			want = matching[0]
		}
		if got := files.FirstMatch(pattern); got != want {
			t.Errorf("%s matched %q, want %q", pattern, got, want)
		}
	}
	if files.FirstMatch("docs/**/*") != "docs/nested/a.md" || files.FirstMatch("literal/[[]id]/a[*][?].txt") == "" || files.FirstMatch("only-a-file/**/*") != "" {
		t.Fatal("folder or literal rule semantics changed")
	}
}
