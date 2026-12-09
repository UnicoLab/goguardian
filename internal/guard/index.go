package guard

import (
	"bufio"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed adapters/*
var scripts embed.FS

type AnalysisPolicy struct {
	Languages         []string          `json:"languages,omitempty"`
	PythonRoots       []string          `json:"python_roots,omitempty"`
	TypeScriptAliases map[string]string `json:"typescript_aliases,omitempty"`
	ForbiddenImports  []ScopedImport    `json:"forbidden_imports,omitempty"`
	RequireResolved   bool              `json:"require_resolved_local_imports,omitempty"`
	ForbidDynamic     bool              `json:"forbid_dynamic_imports,omitempty"`
	ForbidCycles      bool              `json:"forbid_cycles,omitempty"`
	DuplicateMinNodes int               `json:"duplicate_min_nodes,omitempty"`
	DuplicateSeverity string            `json:"duplicate_severity,omitempty"`
	Plugins           []Plugin          `json:"plugins,omitempty"`
}
type Plugin struct {
	Language   string   `json:"language"`
	Extensions []string `json:"extensions"`
	Executable string   `json:"executable"`
	SHA256     string   `json:"sha256"`
}
type Import struct {
	Specifier string `json:"specifier"`
	Member    string `json:"member,omitempty"`
	Target    string `json:"target,omitempty"`
	Line      int    `json:"line"`
}
type Symbol struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	File       string `json:"file,omitempty"`
	Language   string `json:"language,omitempty"`
	Line       int    `json:"line"`
	EndLine    int    `json:"end_line"`
	Complexity int    `json:"complexity"`
	Nodes      int    `json:"nodes"`
	Shape      string `json:"shape"`
}
type Parsed struct {
	Usages  []Usage  `json:"usages,omitempty"`
	Imports []Import `json:"imports"`
	Symbols []Symbol `json:"symbols"`
	Error   string   `json:"error,omitempty"`
}
type Link struct {
	From      string `json:"from"`
	To        string `json:"to,omitempty"`
	Specifier string `json:"specifier"`
	Line      int    `json:"line"`
	Status    string `json:"status"`
}
type Index struct {
	Usages      []Usage        `json:"usages,omitempty"`
	Symbols     []Symbol       `json:"symbols"`
	Links       []Link         `json:"links"`
	Errors      []Diagnostic   `json:"errors"`
	ParsedFiles int            `json:"parsed_files"`
	Languages   map[string]int `json:"languages"`
}
type parserProc struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Scanner
	cancel context.CancelFunc
}

func startParser(ctx context.Context, exe string, args []string, dir string) (*parserProc, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	// No inherited NODE_OPTIONS/PYTHONPATH, tokens, credentials or project environment.
	for _, key := range []string{"PATH", "SYSTEMROOT", "WINDIR", "TEMP", "TMP", "TMPDIR", "LANG"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	p := &parserProc{cmd: cmd, cancel: cancel}
	var err error
	p.in, err = cmd.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	p.out = bufio.NewScanner(out)
	p.out.Buffer(make([]byte, 4096), 16<<20)
	// Discard stderr to avoid unbounded logs and data leakage.
	cmd.Stderr = io.Discard
	if err = cmd.Start(); err != nil {
		cancel()
		return nil, err
	}
	return p, nil
}
func (p *parserProc) close() { _ = p.in.Close(); p.cancel(); _ = p.cmd.Wait() }
func (p *parserProc) parse(file string, b []byte) (Parsed, error) {
	var r Parsed
	if err := json.NewEncoder(p.in).Encode(map[string]string{"path": file, "source": string(b)}); err != nil {
		return r, err
	}
	if !p.out.Scan() {
		return r, fmt.Errorf("parser stopped: %v", p.out.Err())
	}
	if err := json.Unmarshal(p.out.Bytes(), &r); err != nil {
		return r, err
	}
	if r.Error != "" {
		return r, fmt.Errorf("%s", r.Error)
	}
	return r, nil
}
func envOr(key, fallback string) string {
	if x := os.Getenv(key); x != "" {
		return x
	}
	return fallback
}
func trustedExecutable(name string) (string, error) {
	p, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	return filepath.Abs(p)
}
func outsideRepository(root, executable string) error {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil {
		return err
	}
	if rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("trusted parser must be installed outside candidate repository")
	}
	return nil
}
func compilerPath() (string, error) {
	p := os.Getenv("GUARDGO_TYPESCRIPT")
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("set GUARDGO_TYPESCRIPT to an absolute, trusted typescript/lib/typescript.js path")
	}
	p, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return "", fmt.Errorf("invalid TypeScript compiler path")
	}
	return p, nil
}
func ParseGoIndex(file string, b []byte) (Parsed, error) {
	var r Parsed
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, file, b, 0)
	if err != nil {
		return r, err
	}
	line := func(p token.Pos) int { return fs.PositionFor(p, false).Line }
	bindings := map[string]string{}
	ambiguous := map[string]bool{}
	for _, im := range f.Imports {
		v, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return r, err
		}
		r.Imports = append(r.Imports, Import{Specifier: v, Line: line(im.Pos())})
		name := path.Base(v)
		if im.Name != nil {
			name = im.Name.Name
		}
		if name != "_" && name != "." {
			if _, ok := bindings[name]; ok {
				ambiguous[name] = true
			}
			bindings[name] = v
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var x ast.Expr = c.Fun
		if g, ok := x.(*ast.IndexExpr); ok {
			x = g.X
		}
		if g, ok := x.(*ast.IndexListExpr); ok {
			x = g.X
		}
		sel, ok := x.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Obj != nil || ambiguous[id.Name] {
			return true
		}
		if mod, ok := bindings[id.Name]; ok {
			r.Usages = append(r.Usages, Usage{Kind: "call", Module: mod, Member: sel.Sel.Name, Line: line(c.Pos())})
		}
		return true
	})
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		var parts []string
		nodes := 0
		ast.Inspect(fn, func(n ast.Node) bool {
			if n == nil {
				parts = append(parts, ")")
				return true
			}
			nodes++
			parts = append(parts, fmt.Sprintf("%T", n))
			switch x := n.(type) {
			case *ast.BinaryExpr:
				parts = append(parts, x.Op.String())
			case *ast.UnaryExpr:
				parts = append(parts, x.Op.String())
			case *ast.AssignStmt:
				parts = append(parts, x.Tok.String())
			case *ast.SelectorExpr:
				parts = append(parts, x.Sel.Name)
			}
			return true
		})
		name := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			name = exprName(fn.Recv.List[0].Type) + "." + name
		}
		r.Symbols = append(r.Symbols, Symbol{Name: name, Kind: "function", Line: line(fn.Pos()), EndLine: line(fn.End()), Complexity: complexity(fn.Body), Nodes: nodes, Shape: digest(strings.Join(parts, ","))})
	}
	return r, nil
}
func analysisLanguage(a AnalysisPolicy, file string) string {
	ext := strings.ToLower(path.Ext(file))
	for _, p := range a.Plugins {
		for _, x := range p.Extensions {
			if ext == x {
				return p.Language
			}
		}
	}
	switch languageExtensions[ext] {
	case "Go":
		return "go"
	case "Python":
		return "python"
	case "TypeScript", "JavaScript":
		return "typescript"
	}
	return ""
}
func containsString(xs []string, x string) bool {
	for _, y := range xs {
		if x == y {
			return true
		}
	}
	return false
}
func (a AnalysisPolicy) enabled() bool { return len(a.Languages) > 0 || len(a.Plugins) > 0 }
func (a AnalysisPolicy) Validate() error {
	for _, v := range a.Languages {
		if !containsString([]string{"go", "python", "typescript"}, v) {
			return fmt.Errorf("unknown analysis language %q", v)
		}
	}
	for _, v := range a.PythonRoots {
		if v != "." && !safePath(v) {
			return fmt.Errorf("invalid python root %q", v)
		}
	}
	for k, v := range a.TypeScriptAliases {
		if k == "" || !strings.HasSuffix(k, "/") || !safePath(strings.TrimSuffix(v, "/")) {
			return fmt.Errorf("alias %q must be prefix ending in / and map to repository-relative directory", k)
		}
	}
	if a.DuplicateMinNodes < 0 || a.DuplicateSeverity != "" && !validSeverity(a.DuplicateSeverity) {
		return fmt.Errorf("invalid duplicate settings")
	}
	for _, r := range a.ForbiddenImports {
		if !validGlob(r.Path) || r.Reason == "" {
			return fmt.Errorf("invalid analysis import rule")
		}
		for _, p := range append(append([]string{}, r.Paths...), r.Except...) {
			if !validGlob(p) {
				return fmt.Errorf("invalid import scope %q", p)
			}
		}
	}
	names := map[string]bool{}
	exts := map[string]bool{}
	for _, p := range a.Plugins {
		if p.Language == "" || names[p.Language] || containsString([]string{"go", "python", "typescript"}, p.Language) || !filepath.IsAbs(p.Executable) || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(p.SHA256) || len(p.Extensions) == 0 {
			return fmt.Errorf("plugin requires unique language, absolute executable and sha256")
		}
		names[p.Language] = true
		for _, x := range p.Extensions {
			if !regexp.MustCompile(`^\.[a-z0-9]+$`).MatchString(x) || exts[x] || containsString([]string{"Go", "Python", "TypeScript", "JavaScript"}, languageExtensions[x]) {
				return fmt.Errorf("invalid or duplicate plugin extension %q", x)
			}
			exts[x] = true
		}
	}
	return nil
}
func BuildIndex(ctx context.Context, s *Snapshot, p Policy) Index {
	idx := Index{Symbols: []Symbol{}, Links: []Link{}, Errors: []Diagnostic{}, Languages: map[string]int{}}
	a := p.Analysis
	dir, err := os.MkdirTemp("", "guardgo-parsers-")
	if err != nil {
		idx.Errors = append(idx.Errors, Diagnostic{Rule: "SYS.ADAPTER", Severity: "error", Path: ".", Line: 1, Message: err.Error()})
		return idx
	}
	defer os.RemoveAll(dir)
	procs := map[string]*parserProc{}
	failed := map[string]error{}
	defer func() {
		for _, pr := range procs {
			pr.close()
		}
	}()
	start := func(lang string) (*parserProc, error) {
		if pr := procs[lang]; pr != nil {
			return pr, nil
		}
		if e := failed[lang]; e != nil {
			return nil, e
		}
		var exe string
		var args []string
		var e error
		switch lang {
		case "python":
			exe, e = trustedExecutable(envOr("GUARDGO_PYTHON", "python3"))
			args = []string{"-I", "-S", "-u", "-c"}
			b, _ := scripts.ReadFile("adapters/python.py")
			args = append(args, string(b))
		case "typescript":
			exe, e = trustedExecutable(envOr("GUARDGO_NODE", "node"))
			var compiler string
			if e == nil {
				compiler, e = compilerPath()
			}
			b, _ := scripts.ReadFile("adapters/typescript.cjs")
			args = []string{"-e", string(b), compiler} // node -e uses argv[1], fixed in embedded script
		default:
			if os.Getenv("GUARDGO_ENABLE_PLUGINS") != "1" {
				return nil, fmt.Errorf("external adapters require GUARDGO_ENABLE_PLUGINS=1 in trusted environment")
			}
			for _, pl := range a.Plugins {
				if pl.Language == lang {
					exe = pl.Executable
					var b []byte
					b, e = os.ReadFile(exe)
					if e == nil {
						h := sha256.Sum256(b)
						if hex.EncodeToString(h[:]) != pl.SHA256 {
							e = fmt.Errorf("plugin digest mismatch")
						}
					}
					break
				}
			}
			if exe == "" {
				e = fmt.Errorf("adapter not configured")
			}
		}
		if e == nil {
			e = outsideRepository(s.Root, exe)
			if e == nil && lang == "typescript" {
				e = outsideRepository(s.Root, args[len(args)-1])
			}
		}
		if e == nil {
			var pr *parserProc
			pr, e = startParser(ctx, exe, args, dir)
			if e == nil {
				procs[lang] = pr
				return pr, nil
			}
		}
		failed[lang] = e
		return nil, e
	}
	dirs := map[string][]string{}
	for _, f := range s.Paths() {
		if ignored(p, f) {
			continue
		}
		d := path.Dir(f)
		dirs[d] = append(dirs[d], f)
		for d != "." {
			d = path.Dir(d)
			if _, ok := dirs[d]; !ok {
				dirs[d] = nil
			}
		}
	}
	for _, f := range s.Paths() {
		if ignored(p, f) {
			continue
		}
		lang := analysisLanguage(a, f)
		if lang == "" {
			continue
		}
		enabled := containsString(a.Languages, lang)
		for _, pl := range a.Plugins {
			enabled = enabled || pl.Language == lang
		}
		if !enabled {
			continue
		}
		b, e := s.Read(f)
		var r Parsed
		if e == nil {
			if lang == "go" {
				r, e = ParseGoIndex(f, b)
			} else {
				var pr *parserProc
				pr, e = start(lang)
				if e == nil {
					r, e = pr.parse(f, b)
				}
			}
		}
		if e != nil {
			idx.Errors = append(idx.Errors, Diagnostic{Rule: "SYS.ADAPTER", Severity: "error", Path: f, Line: 1, Message: e.Error()})
			continue
		}
		idx.ParsedFiles++
		idx.Languages[lang]++
		for _, sym := range r.Symbols {
			if sym.Line < 1 || sym.EndLine < sym.Line || sym.Name == "" || sym.Nodes < 0 || sym.Complexity < 0 {
				idx.Errors = append(idx.Errors, Diagnostic{Rule: "SYS.ADAPTER", Severity: "error", Path: f, Line: 1, Message: "invalid adapter symbol"})
				continue
			}
			sym.File = f
			sym.Language = lang
			idx.Symbols = append(idx.Symbols, sym)
		}
		for _, u := range r.Usages {
			if u.Line < 1 || u.Module == "" || (u.Kind != "import" && u.Member == "") || !containsString([]string{"import", "call", "jsx"}, u.Kind) {
				idx.Errors = append(idx.Errors, Diagnostic{Rule: "SYS.ADAPTER", Severity: "error", Path: f, Line: 1, Message: "invalid adapter usage"})
				continue
			}
			u.File = f
			idx.Usages = append(idx.Usages, u)
		}
		for _, im := range r.Imports {
			if im.Line < 1 || im.Specifier == "" {
				idx.Errors = append(idx.Errors, Diagnostic{Rule: "SYS.ADAPTER", Severity: "error", Path: f, Line: 1, Message: "invalid adapter import"})
				continue
			}
			idx.Links = append(idx.Links, resolveImport(s, p, f, lang, im, dirs)...)
			idx.Usages = append(idx.Usages, Usage{Kind: "import", Module: im.Specifier, Member: im.Member, Line: im.Line, File: f})
		}
	}
	sort.Slice(idx.Symbols, func(i, j int) bool {
		a, b := idx.Symbols[i], idx.Symbols[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Name < b.Name
	})
	return idx
}
func resolveImport(s *Snapshot, p Policy, file, lang string, im Import, dirs map[string][]string) []Link {
	l := Link{From: file, Specifier: im.Specifier, Line: im.Line, Status: "external_or_unresolved"}
	if im.Specifier == "<dynamic>" {
		l.Status = "dynamic"
		return []Link{l}
	}
	exists := func(f string) bool {
		e, ok := s.Files[f]
		return ok && !ignored(p, f) && (e.Mode == "100644" || e.Mode == "100755")
	}
	var candidates []string
	local := false
	switch lang {
	case "go":
		if p.Module != "" && (im.Specifier == p.Module || strings.HasPrefix(im.Specifier, p.Module+"/")) {
			local = true
			dir := strings.TrimPrefix(strings.TrimPrefix(im.Specifier, p.Module), "/")
			if dir == "" {
				dir = "."
			}
			var links []Link
			for _, f := range dirs[dir] {
				if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && exists(f) {
					x := l
					x.To = f
					x.Status = "internal"
					links = append(links, x)
				}
			}
			if len(links) > 0 {
				return links
			}
		}
	case "typescript":
		v := im.Specifier
		if strings.HasPrefix(v, ".") {
			local = true
			v = path.Join(path.Dir(file), v)
		} else {
			keys := []string{}
			for k := range p.Analysis.TypeScriptAliases {
				keys = append(keys, k)
			}
			sort.Slice(keys, func(i, j int) bool {
				if len(keys[i]) != len(keys[j]) {
					return len(keys[i]) > len(keys[j])
				}
				return keys[i] < keys[j]
			})
			for _, k := range keys {
				if strings.HasPrefix(v, k) {
					local = true
					v = path.Join(p.Analysis.TypeScriptAliases[k], strings.TrimPrefix(v, k))
					break
				}
			}
		}
		if local {
			candidates = append(candidates, v)
			ext := path.Ext(v)
			if ext == ".js" || ext == ".mjs" || ext == ".cjs" {
				candidates = append(candidates, strings.TrimSuffix(v, ext)+".ts", strings.TrimSuffix(v, ext)+".tsx", strings.TrimSuffix(v, ext)+".mts", strings.TrimSuffix(v, ext)+".cts")
			}
			for _, x := range []string{".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".d.ts"} {
				candidates = append(candidates, v+x, path.Join(v, "index"+x))
			}
		}
	case "python":
		v := im.Specifier
		roots := p.Analysis.PythonRoots
		if len(roots) == 0 {
			roots = []string{".", "src"}
		}
		if strings.HasPrefix(v, ".") {
			local = true
			n := len(v) - len(strings.TrimLeft(v, "."))
			dir := path.Dir(file)
			for i := 1; i < n; i++ {
				dir = path.Dir(dir)
			}
			roots = []string{dir}
			v = strings.TrimLeft(v, ".")
		}
		v = strings.ReplaceAll(v, ".", "/")
		for _, root := range roots {
			base := path.Join(root, v)
			if im.Member != "" && im.Member != "*" {
				sub := path.Join(base, im.Member)
				candidates = append(candidates, sub+".py", path.Join(sub, "__init__.py"), sub+".pyi")
			}
			candidates = append(candidates, base+".py", path.Join(base, "__init__.py"), base+".pyi")
			first := strings.Split(v, "/")[0]
			if first != "" {
				_, present := dirs[path.Join(root, first)]
				local = local || present || exists(path.Join(root, first)+".py")
			}
		}
	}
	if im.Target != "" && !containsString([]string{"go", "python", "typescript"}, lang) {
		local = true
		if safePath(im.Target) {
			candidates = append(candidates, im.Target)
		}
	}
	for _, c := range candidates {
		if exists(c) {
			l.To = c
			l.Status = "internal"
			return []Link{l}
		}
	}
	if local {
		l.Status = "unresolved_local"
	}
	return []Link{l}
}

type MatchResult struct {
	Symbol Symbol  `json:"symbol"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

var words = regexp.MustCompile(`[A-Za-z0-9]+`)
var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func terms(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range words.FindAllString(strings.ToLower(camelBoundary.ReplaceAllString(s, "$1 $2")), -1) {
		m[w] = true
	}
	return m
}
func (idx Index) Search(query string, limit int) []MatchResult {
	q := terms(query)
	out := []MatchResult{}
	for _, sym := range idx.Symbols {
		v := terms(sym.Name + " " + sym.File)
		n := 0
		for w := range q {
			if v[w] {
				n++
			}
		}
		if n > 0 {
			out = append(out, MatchResult{sym, float64(n) / float64(len(q)), "name/path token overlap"})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
func (idx Index) Impact(file string) []string {
	seen := map[string]bool{file: true}
	rev := map[string][]string{}
	for _, l := range idx.Links {
		if l.Status == "internal" {
			rev[l.To] = append(rev[l.To], l.From)
		}
	}
	queue := []string{file}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		for _, f := range rev[x] {
			if !seen[f] {
				seen[f] = true
				queue = append(queue, f)
			}
		}
	}
	delete(seen, file)
	out := []string{}
	for f := range seen {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}
func (e *engine) scanIndex() {
	idx := BuildIndex(context.Background(), e.now, e.p)
	e.r.Index = &idx
	e.scanStandards(idx)
	for _, d := range idx.Errors {
		e.add(d.Rule, "error", d.Path, d.Line, d.Message, "Install or repair the trusted parser; no silent fallback.", d.Message, true)
	}
	a := e.p.Analysis
	for _, f := range e.now.Paths() {
		lang := analysisLanguage(a, f)
		if ignored(e.p, f) || lang == "" || lang == "go" {
			continue
		}
		enabled := containsString(a.Languages, lang)
		for _, pl := range a.Plugins {
			enabled = enabled || pl.Language == lang
		}
		if !enabled {
			continue
		}
		layers := e.p.layersFor(path.Dir(f))
		if len(layers) > 1 {
			e.add("ARCH.AMBIGUOUS_LAYER", "error", f, 1, "Overlapping layer rules.", "Use disjoint layer patterns.", path.Dir(f), true)
		} else if len(layers) == 0 && matches(e.p.RequireLayer, path.Dir(f)) {
			e.add("ARCH.UNCLASSIFIED", "error", f, 1, "File directory is unclassified.", "Place in an approved layer.", path.Dir(f), true)
		}
	}
	for _, l := range idx.Links {
		if l.Status == "dynamic" && a.ForbidDynamic {
			e.add("ARCH.DYNAMIC_IMPORT", "error", l.From, l.Line, "Non-literal import cannot be verified.", "Use statically resolvable imports.", l.Specifier, false)
		}
		if l.Status == "unresolved_local" && a.RequireResolved {
			e.add("ARCH.UNRESOLVED_IMPORT", "error", l.From, l.Line, "Unresolved local import: "+l.Specifier, "Correct the import or configure source roots/aliases.", l.Specifier, true)
		}
		for _, r := range a.ForbiddenImports {
			if Match(r.Path, l.Specifier) && scoped(r.Paths, r.Except, l.From) {
				e.add("ARCH.FORBIDDEN_IMPORT", "error", l.From, l.Line, r.Reason, "Use the approved dependency.", l.Specifier, false)
			}
		}
		if l.Status != "internal" {
			continue
		}
		if analysisLanguage(a, l.From) == "go" {
			continue
		}
		from, to := e.p.layersFor(path.Dir(l.From)), e.p.layersFor(path.Dir(l.To))
		if len(from) > 1 || len(to) > 1 {
			e.add("ARCH.AMBIGUOUS_LAYER", "error", l.From, l.Line, "Overlapping layer rules.", "Use disjoint layer patterns.", l.Specifier, true)
		} else if len(from) == 1 && len(to) == 1 && !e.p.allowed(from[0], to[0]) {
			e.add("ARCH.LAYER_IMPORT", "error", l.From, l.Line, fmt.Sprintf("%s cannot import %s (%s).", from[0], to[0], l.Specifier), "Use an approved interface.", from[0]+":"+l.Specifier, false)
		}
	}
	groups := map[string][]Symbol{}
	for _, s := range idx.Symbols {
		if s.Language != "go" && s.Kind == "function" && scoped(e.p.Quality.Paths, nil, s.File) {
			q := e.p.Quality
			sev := q.Severity
			if sev == "" {
				sev = "warning"
			}
			if q.MaxFunctionLines > 0 && s.EndLine-s.Line+1 > q.MaxFunctionLines {
				e.add("QUAL.FUNC_LINES", sev, s.File, s.Line, "Function exceeds line limit.", "Extract cohesive helpers.", s.Name+":"+strconv.Itoa(s.EndLine-s.Line+1), false)
			}
			if q.MaxComplexity > 0 && s.Complexity > q.MaxComplexity {
				e.add("QUAL.COMPLEXITY", sev, s.File, s.Line, "Function exceeds complexity limit.", "Simplify control flow.", s.Name+":"+strconv.Itoa(s.Complexity), false)
			}
		}
		if s.Kind == "function" && a.DuplicateMinNodes > 0 && s.Nodes >= a.DuplicateMinNodes && s.Shape != "" && !matches(standardTests, s.File) {
			groups[s.Language+":"+s.Shape] = append(groups[s.Language+":"+s.Shape], s)
		}
	}
	sev := a.DuplicateSeverity
	if sev == "" {
		sev = "warning"
	}
	for _, ss := range groups {
		if len(ss) < 2 {
			continue
		}
		for i, s := range ss {
			other := ss[(i+1)%len(ss)]
			e.add("QUAL.STRUCTURAL_DUPLICATE", sev, s.File, s.Line, fmt.Sprintf("Similar normalized AST: %s (%s:%d)", other.Name, other.File, other.Line), "Review reuse; structural similarity is not proof of semantic equivalence.", s.Name+":"+s.Shape, false)
		}
	}
	if a.ForbidCycles {
		adj := map[string][]Link{}
		for _, l := range idx.Links {
			if l.Status == "internal" && l.From != l.To && analysisLanguage(a, l.From) != "go" {
				adj[l.From] = append(adj[l.From], l)
			}
		}
		state := map[string]int{}
		var visit func(string)
		visit = func(f string) {
			state[f] = 1
			for _, l := range adj[f] {
				if state[l.To] == 0 {
					visit(l.To)
				} else if state[l.To] == 1 {
					e.add("ARCH.POLYGLOT_CYCLE", "error", l.From, l.Line, "Import cycle includes "+l.To, "Break the dependency cycle.", l.To, true)
				}
			}
			state[f] = 2
		}
		for _, f := range e.now.Paths() {
			if state[f] == 0 {
				visit(f)
			}
		}
	}
}
