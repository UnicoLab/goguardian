package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStudioStructureCheckAndBrowse(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"src/nested", "empty", "build"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	put(t, root, "src/nested/a.txt", "contents stay on disk")
	put(t, root, "build/ignored.txt", "ignored")
	put(t, root, "file-only", "x")
	for i := 0; i < 89; i++ {
		put(t, root, fmt.Sprintf("file-%03d", i), "x")
	}
	s := liveStudio{root: root}
	p := []byte(`{"version":1,"project":"sample","required_paths":["src/**/*","src/nested/a.txt","file-only/**/*","empty/**/*","build/**/*"],"ignore":["build/**"]}`)
	got, err := s.structure(p, "", 0, false, false)
	if err != nil || len(got.Matches) != 5 || got.Matches["src/**/*"] != "src/nested/a.txt" || got.Matches["file-only/**/*"] != "" || got.Matches["empty/**/*"] != "" || got.Matches["build/**/*"] != "" {
		t.Fatal(got, err)
	}
	page, err := s.structure(p, "", 0, true, false)
	if err != nil || page.Total != 91 || len(page.Children) != 80 || page.Children[0] != (structureEntry{"src", "folder"}) {
		t.Fatal(page, err)
	}
	page, err = s.structure(p, "", 80, true, false)
	if err != nil || len(page.Children) != 11 || page.Children[0].Name != "file-079" {
		t.Fatal(page, err)
	}
	page, err = s.structure(p, "src/nested", 0, true, false)
	if err != nil || page.Total != 1 || page.Children[0] != (structureEntry{"a.txt", "file"}) {
		t.Fatal(page, err)
	}
	for _, bad := range []string{"..", ".", "../other", "/tmp", "a//b", "some\\path"} {
		if _, err := s.structure(p, bad, 0, true, false); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := s.structure(p, "", -1, true, false); err == nil {
		t.Fatal("accepted negative offset")
	}
	put(t, root, "src/nested/recent.txt", "new file")
	page, _ = s.structure(p, "src/nested", 0, true, false)
	if page.Total != 1 {
		t.Fatal("navigating the picker should reuse its file list")
	}
	check, _ := s.structure([]byte(`{"version":1,"project":"sample","required_paths":["src/nested/recent.txt"]}`), "", 0, false, false)
	if check.Matches["src/nested/recent.txt"] == "" {
		t.Fatal("a structure check must always read fresh files")
	}
	page, _ = s.structure(p, "src/nested", 0, true, true)
	if page.Total != 2 {
		t.Fatal("opening the picker must refresh the file list")
	}
}
