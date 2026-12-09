package main

import (
	"bytes"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioStopsAtPersonalFolders(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	gitRun(t, home, "init", "-q")
	put(t, home, activeFile, "this personal policy must never be loaded")
	dir := filepath.Join(home, "Documents", "my-project")
	sub := filepath.Join(dir, "src")
	if err := os.MkdirAll(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{home, filepath.Dir(home), filepath.Dir(dir), filepath.Join(home, "Desktop"), filepath.Join(home, "Library"), filepath.Join(home, "Downloads")} {
		if _, _, err := studioProjectRoot(path); !errors.Is(err, errStudioProjectFolder) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if link := filepath.Join(dir, "home-link"); os.Symlink(home, link) == nil {
		if _, _, e := studioProjectRoot(link); !errors.Is(e, errStudioProjectFolder) {
			t.Fatal("followed a link to the home folder")
		}
	}
	if c, html, err := invoke(t, "studio", "--root", home, "--with-results"); c != 2 || html != "" || !strings.Contains(err, "project folder") {
		t.Fatal("a standalone export tried to use the home folder", c, err)
	}
	check := func(start, want string, git bool) {
		t.Helper()
		if root, g, err := studioProjectRoot(start); err != nil || root != want || g != git {
			t.Fatalf("from %s got root %q git=%v err=%v, want %s git=%v", start, root, g, err, want, git)
		}
	}
	check(dir, dir, false)
	put(t, dir, activeFile, `{"version":1,"project":"sample"}`)
	check(sub, dir, false)
	gitRun(t, dir, "init", "-q")
	check(sub, dir, true)
}

type watchStudioFlush struct {
	*httptest.ResponseRecorder
	beforeLoad func()
}

func (w watchStudioFlush) Flush() { w.ResponseRecorder.Flush(); w.beforeLoad() }

func TestStudioPaintsBeforeDiscoveryAndCanRetry(t *testing.T) {
	parent := t.TempDir()
	project := filepath.Join(parent, "my-project")
	s := &liveStudio{requested: project, host: "127.0.0.1:1234", prefix: "/s/sample/"}
	get := func(w *httptest.ResponseRecorder, beforeLoad func()) {
		s.ServeHTTP(watchStudioFlush{w, beforeLoad}, httptest.NewRequest("GET", "http://"+s.host+s.prefix, nil))
	}
	w := httptest.NewRecorder()
	flushed := false
	get(w, func() {
		flushed = true
		if !strings.Contains(w.Body.String(), "Opening Policy Studio") || s.root != "" {
			t.Fatal("project discovery started before the first paintable HTML")
		}
	})
	if !flushed || !strings.Contains(w.Body.String(), "couldn’t open this project") || !strings.Contains(w.Body.String(), "Try again") {
		t.Fatal("missing visible recovery screen")
	}
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	get(w, func() {})
	if !strings.Contains(w.Body.String(), "Rule composer") || strings.Contains(w.Body.String(), "<main id=\"studio-recovery\"") {
		t.Fatal("recoverable error persisted after the folder was fixed")
	}
	put(t, project, activeFile, "invalid json")
	w = httptest.NewRecorder()
	get(w, func() {})
	if !strings.Contains(w.Body.String(), "What happened") {
		t.Fatal("invalid policy did not have a visible explanation")
	}
	var b bytes.Buffer
	studioRecovery(&b, "/project", &os.PathError{Op: "open", Path: "/project/<private>", Err: os.ErrPermission})
	if !strings.Contains(b.String(), "needs access to this project") || strings.Contains(b.String(), "<private>") {
		t.Fatal("missing permission guidance or unescaped filename")
	}
}

func TestStudioPlaygroundUsesAnIsolatedRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	put(t, home, activeFile, "never load this")
	s := &liveStudio{requested: home}
	if err := s.resolve(); err != nil {
		t.Fatal(err)
	}
	if !s.playground || s.git || s.root == "" || s.root == home || s.tempDir.Load() == nil {
		t.Fatal("failed to isolate playground")
	}
	t.Cleanup(func() { os.RemoveAll(s.root) })
	first := s.root
	if e := s.resolve(); e != nil || s.root != first {
		t.Fatal("the playground changed during the session")
	}
	p, _, state, _, err := s.load()
	if err != nil || p.Project != "GoGuardian Playground" || !state.Playground || state.Root != s.root {
		t.Fatal(p.Project, err)
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 1 {
		t.Fatal("Studio wrote to the home folder", err)
	}
}
