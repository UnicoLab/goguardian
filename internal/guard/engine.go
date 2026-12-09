package guard

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Diagnostic struct {
	Rule        string `json:"rule"`
	Severity    string `json:"severity"`
	Path        string `json:"path"`
	Line        int    `json:"line"`
	Message     string `json:"message"`
	Hint        string `json:"hint,omitempty"`
	Fingerprint string `json:"fingerprint"`
	Suppressed  string `json:"suppressed,omitempty"`
}
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	File string `json:"file"`
	Line int    `json:"line"`
}
type Package struct {
	Path          string `json:"path"`
	Layer         string `json:"layer,omitempty"`
	GoFiles       int    `json:"go_files"`
	TestFiles     int    `json:"test_files"`
	TestFunctions int    `json:"test_functions"`
}
type Report struct {
	Standards     []StandardEvaluation `json:"standards,omitempty"`
	PendingChecks []string             `json:"pending_validation_checks,omitempty"`
	Index         *Index               `json:"index,omitempty"`
	Project       string               `json:"project"`
	Snapshot      string               `json:"snapshot"`
	Base          string               `json:"base,omitempty"`
	Files         int                  `json:"files"`
	ChangedFiles  int                  `json:"changed_files"`
	Errors        int                  `json:"errors"`
	Warnings      int                  `json:"warnings"`
	Suppressed    int                  `json:"suppressed"`
	Diagnostics   []Diagnostic         `json:"diagnostics"`
	Packages      []Package            `json:"packages"`
	Edges         []Edge               `json:"edges"`
}
type Options struct {
	ChangedOnly, StaticOnly bool
	BaseRef                 string
	Baseline                map[string]int
	Today                   time.Time
}
type engine struct {
	p          Policy
	now, base  *Snapshot
	changed    map[string]bool
	opts       Options
	r          Report
	packageMap map[string]*Package
	impacted   map[string]bool
	regexes    map[string]*regexp.Regexp
}

func digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func (e *engine) add(rule, severity, file string, line int, msg, hint, anchor string, force bool) {
	if !force && e.opts.ChangedOnly && !e.changed[file] {
		return
	}
	e.r.Diagnostics = append(e.r.Diagnostics, Diagnostic{Rule: rule, Severity: severity, Path: file, Line: line, Message: msg, Hint: hint, Fingerprint: digest(rule + "\x00" + file + "\x00" + anchor)})
}
func (e *engine) read(s *Snapshot, file string) ([]byte, bool) {
	b, err := s.Read(file)
	if err != nil {
		e.add("SYS.READ", "error", file, 1, err.Error(), "Use a regular readable file within the supported size limit.", err.Error(), true)
		return nil, false
	}
	return b, true
}
func ignored(p Policy, f string) bool {
	return matches(p.Ignore, f) || matches([]string{".git/**", "**/.git/**"}, f)
}
func Run(p Policy, now, base *Snapshot, changed map[string]bool, opts Options) Report {
	e := &engine{p: p, now: now, base: base, changed: changed, opts: opts, r: Report{Project: p.Project, Snapshot: now.Kind, Base: opts.BaseRef, Files: len(now.Files), ChangedFiles: len(changed), Diagnostics: []Diagnostic{}, Packages: []Package{}, Edges: []Edge{}}, packageMap: map[string]*Package{}, impacted: map[string]bool{}, regexes: map[string]*regexp.Regexp{}}
	for _, r := range p.FileRules {
		e.regexes[r.ID] = regexp.MustCompile(r.NameRegex)
	}
	for _, r := range append(append([]TextRule(nil), p.TextRules...), p.NewTextRules...) {
		e.regexes[r.ID] = regexp.MustCompile(r.Regex)
	}
	for f := range changed {
		if strings.HasSuffix(f, ".go") {
			e.impacted[path.Dir(f)] = true
		}
	}
	// Governance and test integrity are evaluated even when an ignored path changes.
	if !opts.StaticOnly {
		e.governance()
	}
	for _, f := range now.Paths() {
		if ignored(p, f) {
			continue
		}
		entry := now.Files[f]
		if entry.Mode != "100644" && entry.Mode != "100755" {
			e.add("SYS.SPECIAL_FILE", "error", f, 1, "Symbolic links, submodules and special files are not supported.", "Use regular repository files, or explicitly exclude a reviewed legacy path.", entry.Mode, false)
			continue
		}
		for _, r := range p.FileRules {
			if matches(r.Paths, f) && !e.regexes[r.ID].MatchString(path.Base(f)) {
				e.add(r.ID, r.Severity, f, 1, r.Message, "Rename the file to match "+r.NameRegex, path.Base(f), false)
			}
		}
		goFile := strings.HasSuffix(f, ".go")
		needsRead := goFile || (p.Quality.MaxFileLines > 0 && len(p.Quality.Paths) > 0 && matches(p.Quality.Paths, f))
		for _, r := range append(append([]TextRule(nil), p.TextRules...), p.NewTextRules...) {
			if matches(r.Paths, f) {
				needsRead = true
				break
			}
		}
		if !needsRead {
			continue
		}
		b, ok := e.read(now, f)
		if !ok {
			continue
		}
		for _, r := range p.TextRules {
			if matches(r.Paths, f) {
				rx := e.regexes[r.ID]
				for _, loc := range rx.FindAllIndex(b, -1) {
					e.add(r.ID, r.Severity, f, 1+bytes.Count(b[:loc[0]], []byte{'\n'}), r.Message, "Use the approved project abstraction.", string(b[loc[0]:loc[1]]), false)
				}
			}
		}
		if !goFile && p.Quality.MaxFileLines > 0 && len(p.Quality.Paths) > 0 && matches(p.Quality.Paths, f) {
			e.fileSize(f, b)
		}
		if !opts.StaticOnly && changed[f] {
			e.scanNewText(f, b)
		}
		if goFile {
			e.scanGo(f, b)
		}
	}
	for _, pattern := range p.RequiredPaths {
		found := false
		for f, v := range now.Files {
			if !ignored(p, f) && matches([]string{pattern}, f) && (v.Mode == "100644" || v.Mode == "100755") {
				found = true
				break
			}
		}
		if !found {
			e.add("ARCH.REQUIRED_PATH", "error", pattern, 1, "Required repository path is missing.", "Restore a regular file matching "+pattern, pattern, true)
		}
	}
	for _, pkg := range e.packageMap {
		e.r.Packages = append(e.r.Packages, *pkg)
		if pkg.GoFiles > 0 && pkg.TestFunctions == 0 && matches(p.Go.RequirePackageTests, pkg.Path) {
			e.add("TEST.MISSING", "error", pkg.Path, 1, "Package has no non-empty top-level Test function.", "Add meaningful tests to this package.", pkg.Path, !opts.ChangedOnly || e.impacted[pkg.Path])
		}
	}
	if p.Go.ForbidCycles {
		e.cycles()
	}
	if p.Analysis.enabled() {
		e.scanIndex()
	} else {
		e.scanStandards(Index{})
	}
	for _, c := range p.ValidationChecks {
		e.r.PendingChecks = append(e.r.PendingChecks, c.ID)
	}
	e.scanComponents()
	sort.Slice(e.r.Packages, func(i, j int) bool { return e.r.Packages[i].Path < e.r.Packages[j].Path })
	sort.Slice(e.r.Edges, func(i, j int) bool {
		a, b := e.r.Edges[i], e.r.Edges[j]
		if a.From != b.From {
			return a.From < b.From
		}
		if a.To != b.To {
			return a.To < b.To
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.Slice(e.r.Diagnostics, func(i, j int) bool {
		a, b := e.r.Diagnostics[i], e.r.Diagnostics[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Fingerprint < b.Fingerprint
	})
	remaining := map[string]int{}
	for k, v := range opts.Baseline {
		remaining[k] = v
	}
	today := opts.Today
	if today.IsZero() {
		today = time.Now().UTC()
	}
	date := today.UTC().Format("2006-01-02")
	for i := range e.r.Diagnostics {
		d := &e.r.Diagnostics[i]
		if !nonWaivable(d.Rule) {
			for _, x := range p.Exceptions {
				if x.Rule == d.Rule && x.Path == d.Path && x.Fingerprint == d.Fingerprint && date <= x.Expires {
					d.Suppressed = "exception: " + x.Reason + " (expires " + x.Expires + ")"
					break
				}
			}
		}
		if d.Suppressed == "" && BaselineEligible(d.Rule) && remaining[d.Fingerprint] > 0 {
			remaining[d.Fingerprint]--
			d.Suppressed = "baseline"
		}
		if d.Suppressed != "" {
			e.r.Suppressed++
		} else if d.Severity == "error" {
			e.r.Errors++
		} else {
			e.r.Warnings++
		}
	}
	return e.r
}
func BaselineEligible(rule string) bool {
	return strings.HasPrefix(rule, "QUAL.") || rule == "ARCH.LAYER_IMPORT" || rule == "ARCH.UNCLASSIFIED"
}
func (e *engine) governance() {
	for f := range e.changed {
		if matches(e.p.Protected, f) {
			e.add("GOV.PROTECTED", "error", f, 1, "Protected policy, validator, CI or benchmark file changed.", "Use an independently reviewed governance change; this rule cannot be waived by the candidate policy.", f, true)
		}
		if matches(e.p.Dependencies, f) {
			e.add("GOV.DEPENDENCY", "error", f, 1, "Dependency manifest or lockfile changed.", "Request an explicit fingerprint-bound exception from the policy owner.", e.changeAnchor(f), true)
		}
		if e.base == nil || !((e.p.Go.ProtectExistingTests && strings.HasSuffix(f, "_test.go")) || matches(e.p.ProtectedTests, f)) {
			continue
		}
		if _, ok := e.base.Files[f]; !ok {
			continue
		}
		old, ok := e.read(e.base, f)
		if !ok {
			continue
		}
		cur, exists := e.now.Files[f]
		if !exists {
			e.add("TEST.MODIFIED", "error", f, 1, "Existing protected test file deleted or renamed.", "Preserve existing tests or obtain an approved exception.", digest(string(old))+":deleted", true)
			continue
		}
		if cur.Mode != "100644" && cur.Mode != "100755" {
			e.add("TEST.MODIFIED", "error", f, 1, "Existing protected test file replaced with a non-regular file.", "Restore the test file.", e.changeAnchor(f), true)
			continue
		}
		next, ok := e.read(e.now, f)
		if ok && !bytes.Equal(old, next) {
			e.add("TEST.MODIFIED", "error", f, 1, "Existing protected test file modified (including helpers, assertions or build tags).", "Add new tests in a separate test file, or request reviewed approval for this exact change.", digest(string(old))+":"+digest(string(next)), true)
		}
	}
}
func (e *engine) changeAnchor(f string) string {
	part := func(s *Snapshot) string {
		if s == nil {
			return "absent"
		}
		v, ok := s.Files[f]
		if !ok {
			return "absent"
		}
		if v.Mode != "100644" && v.Mode != "100755" {
			return v.Mode + ":" + v.OID
		}
		b, ok := e.read(s, f)
		if !ok {
			return "unreadable"
		}
		return v.Mode + ":" + digest(string(b))
	}
	return part(e.base) + ":" + part(e.now)
}
func (e *engine) scanGo(file string, src []byte) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		e.add("SYS.GO_PARSE", "error", file, 1, err.Error(), "Fix Go syntax before validation.", err.Error(), false)
		return
	}
	pos := func(p token.Pos) int { return fset.PositionFor(p, false).Line }
	dir := path.Dir(file)
	pkg := e.packageMap[dir]
	if pkg == nil {
		pkg = &Package{Path: dir}
		e.packageMap[dir] = pkg
	}
	isTest := strings.HasSuffix(file, "_test.go")
	if isTest {
		pkg.TestFiles++
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Body != nil && len(fn.Body.List) > 0 && strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain" && fn.Type.Params != nil && len(fn.Type.Params.List) == 1 {
				arg := fn.Type.Params.List[0].Type
				if star, ok := arg.(*ast.StarExpr); ok {
					if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "T" {
						pkg.TestFunctions++
					}
				}
			}
		}
	} else {
		pkg.GoFiles++
	}
	layers := e.p.layersFor(dir)
	if len(layers) == 1 {
		pkg.Layer = layers[0]
	} else if len(layers) > 1 {
		e.add("ARCH.AMBIGUOUS_LAYER", "error", file, 1, "Package matches multiple layers: "+strings.Join(layers, ", "), "Make layer patterns disjoint.", dir, true)
	} else if matches(e.p.RequireLayer, dir) {
		e.add("ARCH.UNCLASSIFIED", "error", file, 1, "Package is not assigned to a layer.", "Place the package under an approved layer.", dir, false)
	}
	imports := map[string]string{}
	for _, im := range f.Imports {
		imp, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			e.add("SYS.GO_PARSE", "error", file, pos(im.Pos()), "Invalid Go import string.", "Fix import.", im.Path.Value, false)
			continue
		}
		alias := path.Base(imp)
		if im.Name != nil {
			alias = im.Name.Name
		}
		if alias != "_" && alias != "." {
			imports[alias] = imp
		}
		if e.p.Go.ForbidCGO && imp == "C" {
			e.add("GO.CGO", "error", file, pos(im.Pos()), "cgo import is forbidden.", "Use a pure Go implementation.", imp, false)
		}
		for _, r := range e.p.Go.ForbiddenImports {
			if Match(r.Path, imp) && scoped(r.Paths, r.Except, file) {
				e.add("GO.FORBIDDEN_IMPORT", "error", file, pos(im.Pos()), "Forbidden import "+imp+": "+r.Reason, "Use the approved interface or adapter.", imp+":"+r.Path, false)
			}
		}
		if e.p.Module != "" && (imp == e.p.Module || strings.HasPrefix(imp, e.p.Module+"/")) {
			to := strings.TrimPrefix(strings.TrimPrefix(imp, e.p.Module), "/")
			if to == "" {
				to = "."
			}
			target := e.p.layersFor(to)
			if len(layers) == 1 && len(target) == 1 && !e.p.allowed(layers[0], target[0]) {
				e.add("ARCH.LAYER_IMPORT", "error", file, pos(im.Pos()), fmt.Sprintf("%s cannot import %s (%s).", layers[0], target[0], imp), "Depend on an allowed interface or move implementation to the proper layer.", layers[0]+":"+imp, false)
			}
			if len(layers) == 1 && len(target) == 0 && matches(e.p.RequireLayer, to) {
				e.add("ARCH.UNCLASSIFIED", "error", file, pos(im.Pos()), "Import targets an unclassified package: "+imp, "Classify the target package.", imp, false)
			}
			if !isTest {
				e.r.Edges = append(e.r.Edges, Edge{dir, to, file, pos(im.Pos())})
			}
		}
	}
	if scoped(e.p.Quality.Paths, nil, file) {
		q := e.p.Quality
		sev := q.Severity
		if sev == "" {
			sev = "warning"
		}
		e.fileSize(file, src)
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			name := fn.Name.Name
			if fn.Recv != nil && len(fn.Recv.List) > 0 {
				name = exprName(fn.Recv.List[0].Type) + "." + name
			}
			n := pos(fn.End()) - pos(fn.Pos()) + 1
			if q.MaxFunctionLines > 0 && n > q.MaxFunctionLines {
				e.add("QUAL.FUNC_LINES", sev, file, pos(fn.Pos()), fmt.Sprintf("%s has %d lines (limit %d).", name, n, q.MaxFunctionLines), "Extract cohesive helpers.", name+":"+strconv.Itoa(n), false)
			}
			c := complexity(fn.Body)
			if q.MaxComplexity > 0 && c > q.MaxComplexity {
				e.add("QUAL.COMPLEXITY", sev, file, pos(fn.Pos()), fmt.Sprintf("%s has estimated complexity %d (limit %d).", name, c, q.MaxComplexity), "Simplify control flow.", name+":"+strconv.Itoa(c), false)
			}
		}
	}
	// Package-qualified call detection is syntactic, not go/types resolution.
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		imp, ok := imports[id.Name]
		if !ok {
			return true
		}
		symbol := imp + "." + sel.Sel.Name
		for _, r := range e.p.Go.ForbiddenCalls {
			if symbol == r.Symbol && scoped(r.Paths, r.Except, file) {
				e.add("GO.FORBIDDEN_CALL", "error", file, pos(call.Pos()), "Forbidden call "+symbol+": "+r.Reason, "Use the approved abstraction.", symbol, false)
			}
		}
		return true
	})
	if !e.opts.StaticOnly && e.changed[file] && (e.p.Go.ForbidTestSkips || e.p.Go.ForbidNewSuppressions) {
		prior := map[string]int{}
		if e.base != nil {
			if _, ok := e.base.Files[file]; ok {
				b, ok := e.read(e.base, file)
				if ok {
					ps := token.NewFileSet()
					pf, err := parser.ParseFile(ps, file, b, parser.ParseComments|parser.SkipObjectResolution)
					if err != nil {
						e.add("SYS.BASE_PARSE", "error", file, 1, "Cannot parse base file for regression comparison.", "Repair the base or review the change independently.", err.Error(), true)
					} else {
						for _, v := range markers(pf, e.p.Go.ForbidTestSkips && isTest, e.p.Go.ForbidNewSuppressions) {
							prior[v.key]++
						}
					}
				}
			}
		}
		for _, v := range markers(f, e.p.Go.ForbidTestSkips && isTest, e.p.Go.ForbidNewSuppressions) {
			if prior[v.key] > 0 {
				prior[v.key]--
				continue
			}
			e.add(v.rule, "error", file, pos(v.pos), v.msg, "Remove the bypass or request independent approval.", v.key, true)
		}
	}
}
func exprName(x ast.Expr) string {
	switch v := x.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		return "*" + exprName(v.X)
	case *ast.IndexExpr:
		return exprName(v.X)
	case *ast.IndexListExpr:
		return exprName(v.X)
	}
	return "receiver"
}
func complexity(body *ast.BlockStmt) int {
	c := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			c++
		case *ast.CaseClause:
			if x.List != nil {
				c++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				c++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				c++
			}
		}
		return true
	})
	return c
}

type marker struct {
	rule, key, msg string
	pos            token.Pos
}

func markers(f *ast.File, skips, suppress bool) []marker {
	var out []marker
	if skips {
		ast.Inspect(f, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			s, ok := c.Fun.(*ast.SelectorExpr)
			if ok && (s.Sel.Name == "Skip" || s.Sel.Name == "Skipf" || s.Sel.Name == "SkipNow") {
				out = append(out, marker{"TEST.SKIP", "skip:" + s.Sel.Name, "New test-skip call (syntactic check).", c.Pos()})
			}
			return true
		})
	}
	if suppress {
		for _, g := range f.Comments {
			for _, c := range g.List {
				t := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*"))
				if strings.Contains(t, "nolint") || strings.HasPrefix(t, "lint:ignore") || strings.HasPrefix(t, "lint:file-ignore") || strings.HasPrefix(t, "go:build") || strings.HasPrefix(t, "+build") {
					out = append(out, marker{"GO.SUPPRESSION", "directive:" + t, "New lint suppression or build constraint.", c.Pos()})
				}
			}
		}
	}
	return out
}
func (e *engine) cycles() {
	adj := map[string][]Edge{}
	for _, x := range e.r.Edges {
		adj[x.From] = append(adj[x.From], x)
	}
	for k := range adj {
		sort.Slice(adj[k], func(i, j int) bool { return adj[k][i].To < adj[k][j].To })
	}
	keys := make([]string, 0, len(adj))
	for k := range adj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	state := map[string]int{}
	stack := []string{}
	var visit func(string)
	visit = func(n string) {
		state[n] = 1
		stack = append(stack, n)
		for _, x := range adj[n] {
			if state[x.To] == 0 {
				visit(x.To)
			} else if state[x.To] == 1 {
				start := 0
				for stack[start] != x.To {
					start++
				}
				cyc := append(append([]string{}, stack[start:]...), x.To)
				affected := !e.opts.ChangedOnly
				for _, d := range cyc {
					affected = affected || e.impacted[d]
				}
				if affected {
					e.add("ARCH.CYCLE", "error", x.File, x.Line, "Potential package import cycle: "+strings.Join(cyc, " -> "), "Break the cycle through an interface or shared package.", strings.Join(cyc, "->"), true)
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[n] = 2
	}
	for _, k := range keys {
		if state[k] == 0 {
			visit(k)
		}
	}
}

// Generic line count is opt-in via explicit quality.paths to avoid reading binary assets.
func (e *engine) fileSize(file string, src []byte) {
	q := e.p.Quality
	if q.MaxFileLines <= 0 {
		return
	}
	sev := q.Severity
	if sev == "" {
		sev = "warning"
	}
	n := bytes.Count(src, []byte{'\n'})
	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}
	if n > q.MaxFileLines {
		e.add("QUAL.FILE_LINES", sev, file, 1, fmt.Sprintf("File has %d lines (limit %d).", n, q.MaxFileLines), "Split cohesive responsibilities.", strconv.Itoa(n), false)
	}
}

// Match counts against the base; lexical checks are intentionally not semantic parsing.
func (e *engine) scanNewText(file string, src []byte) {
	for _, r := range e.p.NewTextRules {
		if !matches(r.Paths, file) {
			continue
		}
		rx := e.regexes[r.ID]
		prior := map[string]int{}
		if e.base != nil {
			if _, exists := e.base.Files[file]; exists {
				b, ok := e.read(e.base, file)
				if !ok {
					continue
				}
				for _, m := range rx.FindAll(b, -1) {
					prior[string(m)]++
				}
			}
		}
		for _, loc := range rx.FindAllIndex(src, -1) {
			m := string(src[loc[0]:loc[1]])
			if prior[m] > 0 {
				prior[m]--
				continue
			}
			e.add(r.ID, r.Severity, file, 1+bytes.Count(src[:loc[0]], []byte{'\n'}), r.Message, "Review this new occurrence; prefer an approved alternative.", m, true)
		}
	}
}
