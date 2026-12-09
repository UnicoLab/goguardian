package guard

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Entry struct{ Mode, OID string }
type Snapshot struct {
	Root, Kind string
	Files      map[string]Entry
	batch      *blobReader
}

const maxBytes = 4 * 1024 * 1024

func git(root string, args ...string) ([]byte, error) {
	c := exec.Command("git", append([]string{"-C", root, "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	var stderr bytes.Buffer
	c.Stderr = &stderr
	b, e := c.Output()
	if e != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), e, strings.TrimSpace(stderr.String()))
	}
	return b, nil
}
func GitRoot(root string) (string, error) {
	b, e := git(root, "rev-parse", "--show-toplevel")
	return strings.TrimSpace(string(b)), e
}
func Resolve(root, ref string) (string, error) {
	b, e := git(root, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	return strings.TrimSpace(string(b)), e
}
func records(b []byte) []string {
	var out []string
	for _, x := range bytes.Split(b, []byte{0}) {
		if len(x) > 0 {
			out = append(out, string(x))
		}
	}
	return out
}
func safePath(p string) bool {
	return p != "" && !strings.Contains(p, "\x00") && !strings.Contains(p, "\\") && !strings.HasPrefix(p, "/") && filepath.ToSlash(filepath.Clean(p)) == p && p != "." && p != ".." && !strings.HasPrefix(p, "../")
}
func NewSnapshot(root, kind, ref string, inGit bool) (*Snapshot, error) {
	s := &Snapshot{Root: root, Kind: kind, Files: map[string]Entry{}}
	add := func(p string, e Entry) error {
		if !safePath(p) {
			return fmt.Errorf("unsafe repository path %q", p)
		}
		s.Files[p] = e
		return nil
	}
	switch kind {
	case "commit":
		b, e := git(root, "ls-tree", "-r", "-z", ref)
		if e != nil {
			return nil, e
		}
		for _, r := range records(b) {
			meta, p, ok := strings.Cut(r, "\t")
			f := strings.Fields(meta)
			if !ok || len(f) != 3 {
				return nil, fmt.Errorf("invalid tree record")
			}
			if e := add(p, Entry{f[0], f[2]}); e != nil {
				return nil, e
			}
		}
	case "staged":
		b, e := git(root, "ls-files", "--stage", "-z")
		if e != nil {
			return nil, e
		}
		for _, r := range records(b) {
			meta, p, ok := strings.Cut(r, "\t")
			f := strings.Fields(meta)
			if !ok || len(f) != 3 || f[2] != "0" {
				return nil, fmt.Errorf("invalid or unmerged index entry: %q", p)
			}
			if e := add(p, Entry{f[0], f[1]}); e != nil {
				return nil, e
			}
		}
	case "worktree":
		if inGit {
			b, e := git(root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
			if e != nil {
				return nil, e
			}
			for _, p := range records(b) {
				if !safePath(p) {
					return nil, fmt.Errorf("unsafe path %q", p)
				}
				info, e := safeStat(root, p)
				if os.IsNotExist(e) {
					continue
				}
				if e != nil {
					return nil, e
				}
				mode := "100644"
				if info.Mode()&os.ModeSymlink != 0 {
					mode = "120000"
				} else if !info.Mode().IsRegular() {
					mode = "160000"
				} else if info.Mode()&0111 != 0 {
					mode = "100755"
				}
				if e = add(p, Entry{Mode: mode}); e != nil {
					return nil, e
				}
			}
		} else {
			e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
				if e != nil {
					return e
				}
				if p == root {
					return nil
				}
				rel, e := filepath.Rel(root, p)
				if e != nil {
					return e
				}
				rel = filepath.ToSlash(rel)
				if d.IsDir() {
					if rel == ".guardgo/local" {
						return filepath.SkipDir
					}
					switch d.Name() {
					case ".git", "node_modules", ".next", "vendor", ".venv", "venv", "__pycache__", ".pytest_cache", ".ruff_cache", ".mypy_cache", ".tox", ".gradle":
						return filepath.SkipDir
					}
					return nil
				}
				mode := "100644"
				if d.Type()&os.ModeSymlink != 0 {
					mode = "120000"
				} else if !d.Type().IsRegular() {
					mode = "160000"
				}
				return add(rel, Entry{Mode: mode})
			})
			if e != nil {
				return nil, e
			}
		}
	default:
		return nil, fmt.Errorf("unknown snapshot %s", kind)
	}
	return s, nil
}
func safeStat(root, p string) (fs.FileInfo, error) {
	if !safePath(p) {
		return nil, fmt.Errorf("unsafe path %q", p)
	}
	parts := strings.Split(p, "/")
	cur := root
	for i, x := range parts {
		cur = filepath.Join(cur, x)
		st, e := os.Lstat(cur)
		if e != nil {
			return nil, e
		}
		if i == len(parts)-1 {
			return st, nil
		}
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("non-directory or symbolic-link ancestor of %q", p)
		}
	}
	return nil, fmt.Errorf("empty path")
}
func (s *Snapshot) Read(p string) ([]byte, error) {
	entry, ok := s.Files[p]
	if !ok {
		return nil, os.ErrNotExist
	}
	if entry.Mode != "100644" && entry.Mode != "100755" {
		return nil, fmt.Errorf("not a regular file: %q", p)
	}
	if s.Kind == "worktree" {
		st, e := safeStat(s.Root, p)
		if e != nil {
			return nil, e
		}
		if !st.Mode().IsRegular() || st.Size() > maxBytes {
			return nil, fmt.Errorf("not a regular file or exceeds %d bytes: %q", maxBytes, p)
		}
		f, e := os.Open(filepath.Join(s.Root, filepath.FromSlash(p)))
		if e != nil {
			return nil, e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, maxBytes+1))
		if len(b) > maxBytes {
			return nil, fmt.Errorf("file too large: %q", p)
		}
		return b, e
	}
	if s.batch == nil {
		b, e := newBlobReader(s.Root)
		if e != nil {
			return nil, e
		}
		s.batch = b
	}
	return s.batch.read(entry.OID)
}
func (s *Snapshot) Close() {
	if s.batch != nil {
		s.batch.close()
		s.batch = nil
	}
}
func (s *Snapshot) Paths() []string {
	out := make([]string, 0, len(s.Files))
	for p := range s.Files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}
func Changes(now, base *Snapshot, baseRef string, inGit bool) (map[string]bool, error) {
	out := map[string]bool{}
	if base == nil {
		for p := range now.Files {
			out[p] = true
		}
		return out, nil
	}
	if now.Kind != "worktree" {
		for p, e := range now.Files {
			if b, ok := base.Files[p]; !ok || b != e {
				out[p] = true
			}
		}
		for p := range base.Files {
			if _, ok := now.Files[p]; !ok {
				out[p] = true
			}
		}
		return out, nil
	}
	if !inGit {
		return nil, fmt.Errorf("base comparison needs git")
	}
	b, e := git(now.Root, "diff", "--no-ext-diff", "--no-textconv", "--name-only", "--no-renames", "-z", baseRef, "--")
	if e != nil {
		return nil, e
	}
	for _, p := range records(b) {
		out[p] = true
	}
	for p := range now.Files {
		if _, ok := base.Files[p]; !ok {
			out[p] = true
		}
	}
	for p := range base.Files {
		if _, ok := now.Files[p]; !ok {
			out[p] = true
		}
	}
	return out, nil
}

type blobReader struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func newBlobReader(root string) (*blobReader, error) {
	c := exec.Command("git", "-C", root, "cat-file", "--batch")
	in, e := c.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := c.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	c.Stderr = os.Stderr
	if e = c.Start(); e != nil {
		in.Close()
		return nil, e
	}
	return &blobReader{c, in, bufio.NewReader(out)}, nil
}
func (b *blobReader) read(oid string) ([]byte, error) {
	if len(oid) != 40 && len(oid) != 64 {
		return nil, fmt.Errorf("invalid object ID")
	}
	if _, e := fmt.Fprintln(b.in, oid); e != nil {
		return nil, e
	}
	h, e := b.out.ReadString('\n')
	if e != nil {
		return nil, e
	}
	f := strings.Fields(h)
	if len(f) != 3 || f[1] != "blob" {
		return nil, fmt.Errorf("unexpected object header %q", h)
	}
	n, e := strconv.ParseInt(f[2], 10, 64)
	if e != nil || n < 0 {
		return nil, fmt.Errorf("invalid blob length")
	}
	if n > maxBytes {
		_, e = io.CopyN(io.Discard, b.out, n+1)
		if e != nil {
			return nil, e
		}
		return nil, fmt.Errorf("blob exceeds %d bytes", maxBytes)
	}
	data := make([]byte, n)
	if _, e = io.ReadFull(b.out, data); e != nil {
		return nil, e
	}
	end, e := b.out.ReadByte()
	if e != nil || end != '\n' {
		return nil, fmt.Errorf("invalid blob framing")
	}
	return data, nil
}
func (b *blobReader) close() { _ = b.in.Close(); _ = b.cmd.Wait() }
