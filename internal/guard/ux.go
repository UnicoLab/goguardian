package guard

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// PolicyDelta is a review artifact, not a proof of semantic equivalence or weakening.
// Every changed section is surfaced, including exceptions, ignored paths and tool commands.
type PolicyDelta struct {
	Section        string          `json:"section"`
	Before         json.RawMessage `json:"before"`
	After          json.RawMessage `json:"after"`
	Added          []string        `json:"added_ids,omitempty"`
	Removed        []string        `json:"removed_ids,omitempty"`
	Modified       []string        `json:"modified_ids,omitempty"`
	ReviewRequired bool            `json:"review_required"`
}

func SHA256(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func PolicyDiff(a, b Policy) []PolicyDelta {
	// Marshal decoded policies so whitespace and JSON key order are irrelevant.
	// Array order is preserved because it can affect semantics (e.g. exceptions).
	as, bs := map[string]json.RawMessage{}, map[string]json.RawMessage{}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	_ = json.Unmarshal(x, &as)
	_ = json.Unmarshal(y, &bs)
	keys := map[string]bool{}
	for k := range as {
		keys[k] = true
	}
	for k := range bs {
		keys[k] = true
	}
	order := make([]string, 0, len(keys))
	for k := range keys {
		order = append(order, k)
	}
	sort.Strings(order)
	out := []PolicyDelta{}
	for _, k := range order {
		old, ok := as[k]
		if !ok {
			old = json.RawMessage("null")
		}
		next, ok := bs[k]
		if !ok {
			next = json.RawMessage("null")
		}
		if bytes.Equal(old, next) {
			continue
		}
		d := PolicyDelta{Section: k, Before: old, After: next, ReviewRequired: true}
		key := "id"
		if k == "layers" {
			key = "name"
		}
		if containsString([]string{"standards", "component_contracts", "validation_checks", "layers", "file_rules", "text_rules", "new_text_rules"}, k) {
			aa, bb := namedItems(old, key), namedItems(next, key)
			for id, v := range aa {
				if w, ok := bb[id]; !ok {
					d.Removed = append(d.Removed, id)
				} else if !bytes.Equal(v, w) {
					d.Modified = append(d.Modified, id)
				}
			}
			for id := range bb {
				if _, ok := aa[id]; !ok {
					d.Added = append(d.Added, id)
				}
			}
			sort.Strings(d.Added)
			sort.Strings(d.Removed)
			sort.Strings(d.Modified)
		}
		out = append(out, d)
	}
	return out
}
func namedItems(raw []byte, key string) map[string]json.RawMessage {
	var list []json.RawMessage
	_ = json.Unmarshal(raw, &list)
	out := map[string]json.RawMessage{}
	for _, v := range list {
		var m map[string]json.RawMessage
		if json.Unmarshal(v, &m) != nil {
			continue
		}
		var id string
		if json.Unmarshal(m[key], &id) == nil && id != "" {
			out[id] = v
		}
	}
	return out
}

type DiagnosticDelta struct {
	Introduced []Diagnostic `json:"introduced"`
	Resolved   []Diagnostic `json:"resolved"`
	Unchanged  int          `json:"unchanged"`
}

// CompareFindings is multiset-based. A severity or waiver change is deliberately
// visible as removal plus addition, not silently counted as an unchanged finding.
func CompareFindings(before, after []Diagnostic) DiagnosticDelta {
	key := func(d Diagnostic) string {
		return d.Fingerprint + "\x00" + d.Rule + "\x00" + d.Path + "\x00" + d.Severity + "\x00" + d.Suppressed + "\x00" + d.Message
	}
	r := DiagnosticDelta{Introduced: []Diagnostic{}, Resolved: []Diagnostic{}}
	remaining := map[string]int{}
	for _, d := range before {
		remaining[key(d)]++
	}
	for _, d := range after {
		k := key(d)
		if remaining[k] > 0 {
			remaining[k]--
			r.Unchanged++
		} else {
			r.Introduced = append(r.Introduced, d)
		}
	}
	for _, d := range before {
		k := key(d)
		if remaining[k] > 0 {
			remaining[k]--
			r.Resolved = append(r.Resolved, d)
		}
	}
	return r
}

type PackRecommendation struct {
	Name     string   `json:"name"`
	Evidence []string `json:"evidence"`
	Note     string   `json:"note"`
}

func RecommendPacks(d Discovery) []PackRecommendation {
	r := []PackRecommendation{}
	add := func(name, note string, evidence ...string) { r = append(r, PackRecommendation{name, evidence, note}) }
	has := func(s string) bool {
		for _, f := range d.Frameworks {
			if strings.EqualFold(f, s) || strings.EqualFold(f, s+" (manifest hint)") {
				return true
			}
		}
		return false
	}
	if d.Languages["Python"] > 0 {
		if has("loguru") {
			add("python-loguru", "Review exemptions for CLI output and tests.", "Loguru manifest hint")
		}
		if has("click") {
			add("python-click", "Review entry point paths; the default is a template.", "Click manifest hint")
		}
		if has("langgraph") {
			add("python-langgraph", "Review agent roots, approved factories and shared imports.", "LangGraph manifest hint")
		}
		if has("ruff") || has("pytest") {
			add("python-validation", "Review installed commands and project working directories.", "Ruff or pytest manifest hint")
		}
	}
	if d.Languages["Go"] > 0 {
		add("go-validation", "Review module roots and race-test support.", "Go source files detected")
		add("go-structured-logging", "Optional preference, not evidence that slog is currently used.", "Go source files detected")
	}
	if d.Languages["TypeScript"]+d.Languages["JavaScript"] > 0 {
		add("typescript-validation", "Review ESLint and TypeScript command availability and monorepo roots.", "TypeScript/JavaScript source detected")
		if has("Next.js") && has("MUI") && has("TanStack Query") {
			add("nextjs-mui-query", "Review feature scopes, query wrappers and server/client boundaries.", "Next.js, MUI and TanStack Query manifest entries")
		}
	}
	return r
}

type ToolReadiness struct {
	ID     string `json:"id"`
	Ready  bool   `json:"ready"`
	Detail string `json:"detail"`
}

// Readiness only probes path/configuration existence. No repository code, parser,
// package manager, tool version command, plugin or test command is executed.
func Readiness(root string, p Policy) []ToolReadiness {
	out := []ToolReadiness{{"go-ast", true, "Built into the binary"}}
	probe := func(id, name string) {
		exe, e := trustedExecutable(name)
		if e == nil {
			e = outsideRepository(root, exe)
		}
		if e != nil {
			out = append(out, ToolReadiness{id, false, e.Error()})
		} else {
			out = append(out, ToolReadiness{id, true, "Located outside repository: " + exe + " (not executed)"})
		}
	}
	if containsString(p.Analysis.Languages, "python") {
		probe("python-ast", envOr("GUARDGO_PYTHON", "python3"))
	}
	if containsString(p.Analysis.Languages, "typescript") {
		probe("node", envOr("GUARDGO_NODE", "node"))
		c, e := compilerPath()
		if e == nil {
			e = outsideRepository(root, c)
		}
		if e != nil {
			out = append(out, ToolReadiness{"typescript-compiler", false, e.Error()})
		} else {
			out = append(out, ToolReadiness{"typescript-compiler", true, c + " (not executed)"})
		}
	}
	for _, pl := range p.Analysis.Plugins {
		out = append(out, ToolReadiness{"plugin:" + pl.Language, false, "Plugin requires independent executable/hash review; not probed"})
	}
	for _, c := range p.ValidationChecks {
		if len(c.Command) > 0 {
			probe("check:"+c.ID, c.Command[0])
		}
	}
	return out
}

type ScaffoldItem struct {
	ID            string   `json:"id"`
	Alternatives  []string `json:"alternatives"`
	ConditionalOn []string `json:"conditional_on,omitempty"`
	Min           int      `json:"min"`
	Max           *int     `json:"max,omitempty"`
	NonEmpty      bool     `json:"non_empty"`
	Existing      []string `json:"existing"`
	ConditionMet  bool     `json:"condition_met"`
	Note          string   `json:"note"`
}
type ScaffoldPlan struct {
	Contract       string             `json:"contract"`
	Component      string             `json:"component"`
	NameOK         bool               `json:"name_ok"`
	Requirements   []ScaffoldItem     `json:"requirements"`
	Allowed        []string           `json:"allowed_files,omitempty"`
	Forbidden      []string           `json:"forbidden_files,omitempty"`
	Content        []ComponentContent `json:"content_rules,omitempty"`
	IsolateImports bool               `json:"isolate_imports"`
	SharedImports  []string           `json:"shared_imports,omitempty"`
	Note           string             `json:"note"`
}

// Scaffold is intentionally read-only: it does not invent code or create empty
// placeholders that could mislead the validation gate.
func Scaffold(p Policy, s *Snapshot, id, component string) (ScaffoldPlan, error) {
	if !safePath(component) || strings.ContainsAny(component, "*?[]") || path.Clean(component) != component {
		return ScaffoldPlan{}, fmt.Errorf("component must be a literal repository-relative directory")
	}
	for _, c := range p.Components {
		if c.ID != id {
			continue
		}
		if !matches(c.Roots, component) || matches(c.ExcludeRoots, component) {
			return ScaffoldPlan{}, fmt.Errorf("component %q is outside contract %s", component, id)
		}
		nameOK := true
		if c.NameRegex != "" {
			nameOK = regexp.MustCompile(c.NameRegex).MatchString(path.Base(component))
		}
		if e, ok := s.Files[component]; ok {
			return ScaffoldPlan{}, fmt.Errorf("component path already exists as a file (%s)", e.Mode)
		}
		for ancestor := path.Dir(component); ancestor != "."; ancestor = path.Dir(ancestor) {
			if _, ok := s.Files[ancestor]; ok {
				return ScaffoldPlan{}, fmt.Errorf("component has non-directory ancestor %q", ancestor)
			}
		}
		result := ScaffoldPlan{Contract: id, Component: component, NameOK: nameOK, Requirements: []ScaffoldItem{}, Allowed: c.AllowedFiles, Forbidden: c.ForbiddenFiles, Content: c.Content, IsolateImports: c.IsolateImports, SharedImports: c.SharedImports, Note: "Planning only. Implement meaningful files and run full validation; no files are created."}
		files := []string{}
		for _, f := range s.Paths() {
			if strings.HasPrefix(f, component+"/") && regularComponentFile(s.Files[f]) {
				files = append(files, strings.TrimPrefix(f, component+"/"))
			}
		}
		for _, r := range c.Required {
			item := ScaffoldItem{ID: r.ID, Alternatives: r.AnyOf, ConditionalOn: r.WhenPresent, Min: r.min(), Max: r.Max, NonEmpty: r.NonEmpty, Existing: []string{}, ConditionMet: len(r.WhenPresent) == 0, Note: "Alternatives are relative to the component; choose valid paths and implement content."}
			for _, f := range files {
				if matches(r.WhenPresent, f) {
					item.ConditionMet = true
				}
				if matches(r.AnyOf, f) {
					if r.NonEmpty {
						b, e := s.Read(path.Join(component, f))
						if e != nil {
							return ScaffoldPlan{}, e
						}
						if len(bytes.TrimSpace(b)) == 0 {
							continue
						}
					}
					item.Existing = append(item.Existing, f)
				}
			}
			result.Requirements = append(result.Requirements, item)
		}
		return result, nil
	}
	return ScaffoldPlan{}, fmt.Errorf("unknown component contract %q", id)
}

// LabCase uses explicit independent fixtures and exact active diagnostic counts.
// It is not a security sandbox; external parser plugins are refused by this CLI.
type LabManifest struct {
	Version        int       `json:"version"`
	Cases          []LabCase `json:"cases"`
	RequireCovered []string  `json:"require_covered_standards,omitempty"`
}
type LabCase struct {
	Name            string         `json:"name"`
	Fixture         string         `json:"fixture"`
	Expect          map[string]int `json:"expect"`
	ExpectEvaluated map[string]int `json:"expect_evaluated,omitempty"`
}
type LabResult struct {
	Name        string               `json:"name"`
	Passed      bool                 `json:"passed"`
	Expected    map[string]int       `json:"expected"`
	Actual      map[string]int       `json:"actual"`
	Diagnostics []Diagnostic         `json:"diagnostics"`
	Standards   []StandardEvaluation `json:"standards,omitempty"`
	Error       string               `json:"error,omitempty"`
}

func DecodeLab(raw []byte) (LabManifest, error) {
	var m LabManifest
	if e := strictJSON(raw, &m); e != nil {
		return m, e
	}
	if m.Version != 1 || len(m.Cases) == 0 || len(m.Cases) > 100 {
		return m, fmt.Errorf("lab requires version 1 and 1..100 cases")
	}
	names := map[string]bool{}
	covered := map[string]bool{}
	for _, id := range m.RequireCovered {
		if !strings.HasPrefix(id, "STD.") || covered[id] {
			return m, fmt.Errorf("invalid or duplicate required coverage ID %q", id)
		}
		covered[id] = true
	}
	for _, c := range m.Cases {
		if strings.TrimSpace(c.Name) == "" || names[c.Name] || !safePath(c.Fixture) || c.Expect == nil {
			return m, fmt.Errorf("invalid lab case %q", c.Name)
		}
		names[c.Name] = true
		for k, v := range c.ExpectEvaluated {
			if !strings.HasPrefix(k, "STD.") || v <= 0 {
				return m, fmt.Errorf("invalid evaluated-unit expectation %q", k)
			}
		}
		for k, v := range c.Expect {
			if k == "" || v <= 0 || strings.HasPrefix(k, "SYS.") {
				return m, fmt.Errorf("invalid expected diagnostic %q", k)
			}
		}
	}
	return m, nil
}
func RunLab(root string, p Policy, m LabManifest) ([]LabResult, error) {
	if len(p.Analysis.Plugins) > 0 {
		return nil, fmt.Errorf("rule lab refuses executable analysis plugins")
	}
	base, e := filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	base, e = filepath.EvalSymlinks(base)
	if e != nil {
		return nil, e
	}
	out := []LabResult{}
	today := time.Now().UTC()
	for _, c := range m.Cases {
		r := LabResult{Name: c.Name, Expected: c.Expect, Actual: map[string]int{}}
		dir, e := filepath.EvalSymlinks(filepath.Join(base, filepath.FromSlash(c.Fixture)))
		if e != nil {
			return nil, e
		}
		rel, e := filepath.Rel(base, dir)
		if e != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("fixture %q escapes lab root", c.Fixture)
		}
		st, e := os.Stat(dir)
		if e != nil || !st.IsDir() {
			return nil, fmt.Errorf("fixture %q is not a directory", c.Fixture)
		}
		s, e := NewSnapshot(dir, "worktree", "", false)
		if e != nil {
			return nil, e
		}
		rep := Run(p, s, nil, map[string]bool{}, Options{StaticOnly: true, Today: today})
		s.Close()
		r.Diagnostics = rep.Diagnostics
		r.Standards = rep.Standards
		systemFailure := false
		for _, d := range rep.Diagnostics {
			if strings.HasPrefix(d.Rule, "SYS.") {
				systemFailure = true
			}
			if d.Suppressed == "" {
				r.Actual[d.Rule]++
			}
		}
		r.Passed = !systemFailure && equalCounts(r.Expected, r.Actual)
		if systemFailure {
			r.Error = "Analysis incomplete (SYS.* diagnostic)"
		}
		for id, n := range c.ExpectEvaluated {
			actual := 0
			for _, v := range rep.Standards {
				if v.ID == id {
					actual = v.EvaluatedUnits
					break
				}
			}
			if actual < n {
				r.Passed = false
				r.Error = strings.TrimSpace(r.Error + fmt.Sprintf(" %s: expected at least %d evaluated units, found %d.", id, n, actual))
			}
		}
		out = append(out, r)
	}
	return out, nil
}
func equalCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// Coverage requires explicitly expected, non-vacuous positive and negative
// fixtures for each selected standard. Missing scopes, waived failures and
// unrelated successful fixtures do not satisfy coverage.
type LabCoverage struct {
	Rule     string   `json:"rule"`
	Positive []string `json:"positive"`
	Negative []string `json:"negative"`
	Covered  bool     `json:"covered"`
}

func EvaluateLabCoverage(m LabManifest, results []LabResult) []LabCoverage {
	out := []LabCoverage{}
	cases := map[string]LabCase{}
	for _, c := range m.Cases {
		cases[c.Name] = c
	}
	for _, id := range m.RequireCovered {
		v := LabCoverage{Rule: id, Positive: []string{}, Negative: []string{}}
		for _, r := range results {
			if !r.Passed || cases[r.Name].ExpectEvaluated[id] <= 0 {
				continue
			}
			for _, s := range r.Standards {
				if s.ID != id || s.EvaluatedUnits <= 0 {
					continue
				}
				if s.Status == "static_pass" && r.Actual[id] == 0 {
					v.Positive = append(v.Positive, r.Name)
				}
				if s.Status == "findings" && r.Actual[id] > 0 && cases[r.Name].Expect[id] > 0 {
					v.Negative = append(v.Negative, r.Name)
				}
			}
		}
		v.Covered = len(v.Positive) > 0 && len(v.Negative) > 0
		out = append(out, v)
	}
	return out
}
