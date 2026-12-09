package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/UnicoLab/goguardian/internal/guard"
	yaml "go.yaml.in/yaml/v3"
)

const activeFile = ".guardgo.json"
const localDir = ".guardgo/local"
const draftFile = localDir + "/draft.json"
const reportFile = localDir + "/report.html"
const workflowFile = ".github/workflows/guardgo.yml"
const maxPolicyBytes = 4 << 20

var errConflict = errors.New("the file changed on disk; reload the workspace before saving")

func projectRoot(dir string) (string, bool, error) {
	return projectRootWithin(dir, nil)
}

// Studio can stop discovery at personal folders. Other commands keep their
// normal Git and policy-root discovery.
func projectRootWithin(dir string, excluded func(string) bool) (string, bool, error) {
	p, e := filepath.Abs(dir)
	if e != nil {
		return "", false, e
	}
	if excluded != nil && excluded(p) {
		return "", false, errStudioProjectFolder
	}
	p, e = filepath.EvalSymlinks(p)
	if e != nil {
		return "", false, e
	}
	if excluded != nil && excluded(p) {
		return "", false, errStudioProjectFolder
	}
	info, e := os.Stat(p)
	if e != nil {
		return "", false, e
	}
	if !info.IsDir() {
		return "", false, fmt.Errorf("open a project directory: %s", dir)
	}
	if r, e := guard.GitRoot(p); e == nil && (excluded == nil || !excluded(r)) {
		return r, true, nil
	}
	for q := p; ; q = filepath.Dir(q) {
		if excluded != nil && excluded(q) {
			break
		}
		if _, e := os.Lstat(filepath.Join(q, activeFile)); e == nil {
			return q, false, nil
		}
		if filepath.Dir(q) == q {
			break
		}
	}
	return p, false, nil
}

// These helpers receive only fixed workspace-relative names. Refuse symlinks,
// devices and pipes even in an existing checkout, and never write through them.
func workspacePath(root, rel string, mkdir bool) (string, error) {
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("invalid workspace path")
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	p := root
	for i, s := range parts {
		if s == "." || s == ".." || s == "" {
			return "", fmt.Errorf("invalid workspace path")
		}
		p = filepath.Join(p, s)
		st, e := os.Lstat(p)
		if os.IsNotExist(e) {
			if i == len(parts)-1 {
				continue
			}
			if !mkdir {
				return "", e
			}
			if e = os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
				return "", e
			}
			st, e = os.Lstat(p)
		}
		if e != nil {
			return "", e
		}
		if st.Mode()&os.ModeSymlink != 0 || (i < len(parts)-1 && !st.IsDir()) || (i == len(parts)-1 && !st.Mode().IsRegular()) {
			return "", fmt.Errorf("expected a regular workspace path: %s", rel)
		}
	}
	return p, nil
}
func readLimited(r io.Reader) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, maxPolicyBytes+1))
	if len(b) > maxPolicyBytes {
		return nil, fmt.Errorf("policy exceeds 4 MiB")
	}
	return b, e
}
func workspaceRead(root, rel string) ([]byte, string, error) {
	p, e := workspacePath(root, rel, false)
	if os.IsNotExist(e) {
		return nil, "", nil
	}
	if e != nil {
		return nil, "", e
	}
	f, e := os.Open(p)
	if os.IsNotExist(e) {
		return nil, "", nil
	}
	if e != nil {
		return nil, "", e
	}
	defer f.Close()
	b, e := readLimited(f)
	if e != nil {
		return nil, "", e
	}
	return b, guard.SHA256(b), nil
}
func localFiles(root string) error {
	p, e := workspacePath(root, localDir+"/.gitignore", true)
	if e != nil {
		return e
	}
	e = writeNew(p, []byte("# Private GoGuardian drafts, reports and backups.\n*\n"))
	if os.IsExist(e) {
		return nil
	}
	return e
}
func replaceFile(path string, data []byte, mode os.FileMode) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".guardgo-write-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(mode); e == nil {
		_, e = f.Write(data)
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func savePolicy(root, rel string, b []byte, expected string) (string, string, error) {
	if rel != draftFile && rel != activeFile {
		return "", "", fmt.Errorf("unknown policy destination")
	}
	if e := localFiles(root); e != nil {
		return "", "", e
	}
	lock := filepath.Join(root, localDir, "write.lock")
	lf, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", "", fmt.Errorf("workspace is busy (%s): %w", lock, e)
	}
	lf.Close()
	defer os.Remove(lock)
	old, sha, e := workspaceRead(root, rel)
	if e != nil {
		return "", "", e
	}
	if sha != expected {
		return "", "", errConflict
	}
	if bytes.Equal(old, b) {
		return sha, "", nil
	}
	p, e := workspacePath(root, rel, true)
	if e != nil {
		return "", "", e
	}
	backup := ""
	if old != nil {
		prefix := "previous-draft-"
		if rel == activeFile {
			prefix = "previous-policy-"
		}
		f, e := os.CreateTemp(filepath.Join(root, localDir), prefix+"*.json")
		if e != nil {
			return "", "", e
		}
		_, e = f.Write(old)
		ce := f.Close()
		if e != nil {
			return "", "", e
		}
		if ce != nil {
			return "", "", ce
		}
		backup = localDir + "/" + filepath.Base(f.Name())
	}
	mode := os.FileMode(0600)
	if rel == activeFile {
		mode = 0644
	}
	if old != nil {
		st, e := os.Stat(p)
		if e != nil {
			return "", "", e
		}
		mode = st.Mode().Perm()
	}
	if e = replaceFile(p, b, mode); e != nil {
		return "", "", e
	}
	return guard.SHA256(b), backup, nil
}

// YAML is an interchange format. Hashes, repository policy and pinned CI
// continue to use the exact bytes of one JSON file.
func importPolicy(raw []byte, name string) (guard.Policy, []byte, error) {
	var zero guard.Policy
	if len(raw) > maxPolicyBytes {
		return zero, nil, fmt.Errorf("policy exceeds 4 MiB")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".yaml" || ext == ".yml" {
		d := yaml.NewDecoder(bytes.NewReader(raw))
		var n yaml.Node
		if e := d.Decode(&n); e != nil {
			return zero, nil, e
		}
		if len(n.Content) != 1 {
			return zero, nil, fmt.Errorf("expected a YAML policy mapping")
		}
		v, e := yamlJSON(n.Content[0], 0)
		if e != nil {
			return zero, nil, e
		}
		if e = d.Decode(&yaml.Node{}); e != io.EOF {
			return zero, nil, fmt.Errorf("expected one YAML document")
		}
		raw, e = json.Marshal(v)
		if e != nil {
			return zero, nil, e
		}
	} else if ext != ".json" {
		return zero, nil, fmt.Errorf("choose a .json, .yaml or .yml policy file")
	}
	p, e := guard.DecodePolicy(bytes.NewReader(raw))
	if e != nil {
		return zero, nil, e
	}
	var out bytes.Buffer
	if e = json.Indent(&out, bytes.TrimSpace(raw), "", "  "); e != nil {
		return zero, nil, e
	}
	out.WriteByte('\n')
	return p, out.Bytes(), nil
}
func yamlJSON(n *yaml.Node, depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("YAML nesting is too deep")
	}
	switch n.Kind {
	case yaml.MappingNode:
		if n.ShortTag() != "!!map" {
			break
		}
		m := map[string]any{}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" {
				return nil, fmt.Errorf("line %d: use a plain text key", k.Line)
			}
			if _, ok := m[k.Value]; ok {
				return nil, fmt.Errorf("line %d: duplicate field %s", k.Line, k.Value)
			}
			v, e := yamlJSON(n.Content[i+1], depth+1)
			if e != nil {
				return nil, e
			}
			m[k.Value] = v
		}
		return m, nil
	case yaml.SequenceNode:
		if n.ShortTag() != "!!seq" {
			break
		}
		a := []any{}
		for _, c := range n.Content {
			v, e := yamlJSON(c, depth+1)
			if e != nil {
				return nil, e
			}
			a = append(a, v)
		}
		return a, nil
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!str", "!!timestamp":
			return n.Value, nil
		case "!!null", "!!int", "!!bool", "!!float":
			var v any
			e := n.Decode(&v)
			return v, e
		}
	}
	return nil, fmt.Errorf("line %d: use JSON-compatible YAML values without aliases, merge keys or custom tags", n.Line)
}
