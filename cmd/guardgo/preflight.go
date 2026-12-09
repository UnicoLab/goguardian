package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/UnicoLab/goguardian/internal/guard"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func preflightCommand(args []string, in io.Reader, out, errOut io.Writer, hook bool) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	f := flag.NewFlagSet("preflight", flag.ContinueOnError)
	f.SetOutput(errOut)
	rootArg := f.String("root", ".", "root")
	trust := f.String("policy-ref", "", "approved ref (pin immutable SHA)")
	cfg := f.String("config", ".guardgo.json", "trusted policy path")
	task := f.String("task", "", "trusted task manifest")
	file := f.String("file", "", "target file to check")
	if e := f.Parse(args); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 || *trust == "" {
		return fail(fmt.Errorf("--policy-ref required"))
	}
	if hook {
		var event struct {
			Cwd       string `json:"cwd"`
			ToolInput struct {
				FilePath string `json:"file_path"`
			} `json:"tool_input"`
		}
		if e := json.NewDecoder(io.LimitReader(in, 1<<20)).Decode(&event); e != nil {
			return fail(e)
		}
		if event.Cwd == "" || event.ToolInput.FilePath == "" {
			return fail(fmt.Errorf("supported pre-edit hook requires cwd and tool_input.file_path"))
		}
		*rootArg = event.Cwd
		*file = event.ToolInput.FilePath
	}
	root, e := guard.GitRoot(*rootArg)
	if e != nil {
		return fail(e)
	}
	ref, e := guard.Resolve(root, *trust)
	if e != nil {
		return fail(e)
	}
	s, e := guard.NewSnapshot(root, "commit", ref, true)
	if e != nil {
		return fail(e)
	}
	defer s.Close()
	raw, e := s.Read(*cfg)
	if e != nil {
		return fail(e)
	}
	p, e := guard.DecodePolicy(strings.NewReader(string(raw)))
	if e != nil {
		return fail(e)
	}
	target := *file
	if !filepath.IsAbs(target) {
		target = filepath.Join(*rootArg, target)
	}
	target, e = filepath.Abs(target)
	if e != nil {
		return fail(e)
	}
	// Git returns the physical checkout path. Map a logical checkout alias
	// (such as macOS /var) to that root, preserving symlinks inside it for
	// the Lstat checks below. New target files need not exist.
	logical, e := filepath.Abs(*rootArg)
	if e != nil {
		return fail(e)
	}
	alias := root
	for dir := logical; ; dir = filepath.Dir(dir) {
		physical, err := filepath.EvalSymlinks(dir)
		if err == nil && physical == root {
			alias = dir
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	if suffix, err := filepath.Rel(alias, target); err == nil && filepath.IsLocal(suffix) {
		target = filepath.Join(root, suffix)
	}
	rel, e := filepath.Rel(root, target)
	if e != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fail(fmt.Errorf("target outside repository"))
	}
	rel = filepath.ToSlash(rel)
	for current := target; current != root; current = filepath.Dir(current) {
		st, err := os.Lstat(current)
		if err == nil && st.Mode()&os.ModeSymlink != 0 {
			return fail(fmt.Errorf("symbolic link in intended edit path"))
		}
		if err != nil && !os.IsNotExist(err) {
			return fail(err)
		}
		if filepath.Dir(current) == current {
			break
		}
	}
	violations := []string{}
	protected := append(append([]string{}, p.Protected...), p.Dependencies...)
	protected = append(protected, *cfg, ".guardgo/tasks/**", ".guardgo/keys/**")
	if p.Go.ProtectExistingTests && strings.HasSuffix(rel, "_test.go") {
		if _, ok := s.Files[rel]; ok {
			violations = append(violations, "existing Go test is protected")
		}
	}
	for _, g := range protected {
		if guard.Match(g, rel) {
			violations = append(violations, "protected by "+g)
		}
	}
	if _, exists := s.Files[rel]; exists {
		for _, g := range p.ProtectedTests {
			if guard.Match(g, rel) {
				violations = append(violations, "existing test protected by "+g)
			}
		}
	}
	if *task != "" {
		b, e := s.Read(*task)
		if e != nil {
			return fail(e)
		}
		t, e := guard.DecodeTask(b)
		if e != nil {
			return fail(e)
		}
		allowed := false
		for _, g := range t.Allowed {
			allowed = allowed || guard.Match(g, rel)
		}
		for _, g := range t.Forbidden {
			if guard.Match(g, rel) {
				allowed = false
			}
		}
		if !allowed || rel == *task {
			violations = append(violations, "outside approved task scope")
		}
	}
	r := map[string]any{"file": rel, "pass": len(violations) == 0, "violations": violations, "note": "Pre-edit advisory path gate; CI validates actual commit. Not a filesystem sandbox."}
	if hook && len(violations) > 0 {
		fmt.Fprintln(errOut, "GoGuardian denied edit:", strings.Join(violations, "; "))
		return 2
	}
	if e := json.NewEncoder(out).Encode(r); e != nil {
		return fail(e)
	}
	if len(violations) > 0 {
		return 1
	}
	return 0
}
