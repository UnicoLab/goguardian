package guard

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// ComponentContract applies independently to each matching directory. Only
// Roots, ExcludeRoots and SharedImports are repository-relative.
type ComponentContract struct {
	ID               string                 `json:"id"`
	Roots            []string               `json:"roots"`
	ExcludeRoots     []string               `json:"exclude_roots,omitempty"`
	Severity         string                 `json:"severity,omitempty"`
	NameRegex        string                 `json:"name_regex,omitempty"`
	MinInstances     int                    `json:"min_instances,omitempty"`
	ProtectInstances bool                   `json:"protect_instances,omitempty"`
	Required         []ComponentRequirement `json:"required,omitempty"`
	AllowedFiles     []string               `json:"allowed_files,omitempty"`
	ForbiddenFiles   []string               `json:"forbidden_files,omitempty"`
	Content          []ComponentContent     `json:"content,omitempty"`
	IsolateImports   bool                   `json:"isolate_imports,omitempty"`
	SharedImports    []string               `json:"shared_imports,omitempty"`
}
type ComponentRequirement struct {
	ID          string   `json:"id"`
	AnyOf       []string `json:"any_of"`
	WhenPresent []string `json:"when_present,omitempty"`
	Min         *int     `json:"min,omitempty"` // nil defaults to one
	Max         *int     `json:"max,omitempty"` // nil means unlimited
	NonEmpty    bool     `json:"non_empty,omitempty"`
}
type ComponentContent struct {
	ID           string   `json:"id"`
	Paths        []string `json:"paths"`
	RequireRegex []string `json:"require_regex,omitempty"`
	ForbidRegex  []string `json:"forbid_regex,omitempty"`
}

func (c ComponentContract) severity() string {
	if c.Severity == "" {
		return "error"
	}
	return c.Severity
}
func (r ComponentRequirement) min() int {
	if r.Min == nil {
		return 1
	}
	return *r.Min
}
func validateComponents(p Policy) error {
	ids := map[string]bool{}
	idPattern := regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]*$`)
	for _, c := range p.Components {
		if !idPattern.MatchString(c.ID) || ids[c.ID] || len(c.Roots) == 0 || !validSeverity(c.severity()) || c.MinInstances < 0 {
			return fmt.Errorf("invalid or duplicate component contract %q", c.ID)
		}
		ids[c.ID] = true
		validateGlobs := func(groups ...[]string) error {
			for _, group := range groups {
				for _, g := range group {
					if !validGlob(g) || g == "." {
						return fmt.Errorf("component %s: invalid path pattern %q", c.ID, g)
					}
				}
			}
			return nil
		}
		if err := validateGlobs(c.Roots, c.ExcludeRoots, c.AllowedFiles, c.ForbiddenFiles, c.SharedImports); err != nil {
			return err
		}
		if c.NameRegex != "" {
			if _, err := regexp.Compile(c.NameRegex); err != nil {
				return fmt.Errorf("component %s: invalid name regex: %w", c.ID, err)
			}
		}
		if c.IsolateImports && !p.Analysis.enabled() {
			return fmt.Errorf("component %s: isolate_imports requires native analysis", c.ID)
		}
		if !c.IsolateImports && len(c.SharedImports) > 0 {
			return fmt.Errorf("component %s: shared_imports requires isolate_imports", c.ID)
		}
		subIDs := map[string]bool{}
		subID := func(id string) bool {
			if !idPattern.MatchString(id) || subIDs[id] {
				return false
			}
			subIDs[id] = true
			return true
		}
		for _, r := range c.Required {
			if !subID(r.ID) || len(r.AnyOf) == 0 || r.min() < 0 || (r.Max != nil && *r.Max < r.min()) {
				return fmt.Errorf("component %s: invalid or duplicate requirement %q", c.ID, r.ID)
			}
			if err := validateGlobs(r.AnyOf, r.WhenPresent); err != nil {
				return err
			}
		}
		for _, r := range c.Content {
			if !subID(r.ID) || len(r.Paths) == 0 || len(r.RequireRegex)+len(r.ForbidRegex) == 0 {
				return fmt.Errorf("component %s: invalid or duplicate content rule %q", c.ID, r.ID)
			}
			if err := validateGlobs(r.Paths); err != nil {
				return err
			}
			for _, rx := range append(append([]string(nil), r.RequireRegex...), r.ForbidRegex...) {
				if rx == "" {
					return fmt.Errorf("component %s: empty content regex", c.ID)
				}
				if _, err := regexp.Compile(rx); err != nil {
					return fmt.Errorf("component %s: invalid content regex: %w", c.ID, err)
				}
			}
		}
	}
	return nil
}
func regularComponentFile(e Entry) bool { return e.Mode == "100644" || e.Mode == "100755" }

// Infer directories from the selected snapshot, including globally ignored
// tracked files. Empty directories are not representable in Git.
func componentInstances(s *Snapshot, c ComponentContract) map[string][]string {
	out := map[string][]string{}
	if s == nil {
		return out
	}
	for _, f := range s.Paths() {
		if !regularComponentFile(s.Files[f]) && matches(c.Roots, f) && !matches(c.ExcludeRoots, f) {
			if _, ok := out[f]; !ok {
				out[f] = nil
			}
		}
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			if matches(c.Roots, d) && !matches(c.ExcludeRoots, d) {
				out[d] = append(out[d], f)
			}
		}
	}
	return out
}
func componentRoots(instances map[string][]string) []string {
	roots := make([]string, 0, len(instances))
	for root := range instances {
		roots = append(roots, root)
	}
	sort.Strings(roots)
	return roots
}
func (e *engine) componentAdd(c ComponentContract, rule, file, msg, hint, anchor string) {
	e.add("COMP."+rule, c.severity(), file, 1, "["+c.ID+"] "+msg, hint, c.ID+":"+anchor, true)
}
func (e *engine) scanComponents() {
	for _, c := range e.p.Components {
		instances := componentInstances(e.now, c)
		if len(instances) < c.MinInstances {
			e.componentAdd(c, "MIN_INSTANCES", c.Roots[0], fmt.Sprintf("Found %d components; require at least %d.", len(instances), c.MinInstances), "Create component directories with tracked files.", "min_instances")
		}
		if c.ProtectInstances && !e.opts.StaticOnly && e.base != nil {
			for _, root := range componentRoots(componentInstances(e.base, c)) {
				if _, ok := instances[root]; !ok {
					e.componentAdd(c, "REMOVED", root, "Existing component was removed or moved.", "Restore the component or obtain a reviewed exception.", "removed")
				}
			}
		}
		for _, root := range componentRoots(instances) {
			e.checkComponent(c, root, instances[root])
		}
		if c.IsolateImports && e.r.Index != nil {
			e.componentImports(c, instances)
		}
	}
}
func (e *engine) checkComponent(c ComponentContract, root string, files []string) {
	if c.NameRegex != "" && !regexp.MustCompile(c.NameRegex).MatchString(path.Base(root)) {
		e.componentAdd(c, "NAME", root, "Component directory name does not match "+c.NameRegex, "Rename the directory.", "name")
	}
	if entry, ok := e.now.Files[root]; ok && !regularComponentFile(entry) {
		e.componentAdd(c, "SPECIAL_FILE", root, "A non-regular file occupies the component root.", "Use an actual directory.", "special-root")
	}
	for _, f := range files {
		rel := strings.TrimPrefix(f, root+"/")
		if !regularComponentFile(e.now.Files[f]) {
			e.componentAdd(c, "SPECIAL_FILE", f, "Component contains a non-regular file.", "Use regular repository files.", rel)
			continue
		}
		if len(c.AllowedFiles) > 0 && !matches(c.AllowedFiles, rel) {
			e.componentAdd(c, "UNEXPECTED_FILE", f, "File is outside the component allowlist.", "Move to an approved location.", rel)
		}
		if matches(c.ForbiddenFiles, rel) {
			e.componentAdd(c, "FORBIDDEN_FILE", f, "File is forbidden in this component.", "Remove it or use the approved location.", rel)
		}
	}
	content := map[string][]byte{}
	readOK := map[string]bool{}
	read := func(f string) ([]byte, bool) {
		if ok, seen := readOK[f]; seen {
			return content[f], ok
		}
		b, ok := e.read(e.now, f)
		content[f] = b
		readOK[f] = ok
		return b, ok
	}
	for _, r := range c.Required {
		if len(r.WhenPresent) > 0 {
			active := false
			for _, f := range files {
				if matches(r.WhenPresent, strings.TrimPrefix(f, root+"/")) {
					active = true
					break
				}
			}
			if !active {
				continue
			}
		}
		count := 0
		for _, f := range files {
			if !regularComponentFile(e.now.Files[f]) || !matches(r.AnyOf, strings.TrimPrefix(f, root+"/")) {
				continue
			}
			count++
			if r.NonEmpty {
				if b, ok := read(f); ok && len(bytes.TrimSpace(b)) == 0 {
					e.componentAdd(c, "EMPTY_FILE", f, "Required file is empty ("+r.ID+").", "Supply meaningful content.", r.ID)
				}
			}
		}
		if count < r.min() || (r.Max != nil && count > *r.Max) {
			want := fmt.Sprintf("at least %d", r.min())
			if r.Max != nil {
				want = fmt.Sprintf("%d–%d", r.min(), *r.Max)
			}
			e.componentAdd(c, "REQUIRED", root, fmt.Sprintf("Requirement %s: found %d regular files; expected %s matching %s.", r.ID, count, want, strings.Join(r.AnyOf, " or ")), "Create or move files into required locations.", r.ID)
		}
	}
	for _, r := range c.Content {
		req := make([]*regexp.Regexp, 0, len(r.RequireRegex))
		for _, rx := range r.RequireRegex {
			req = append(req, regexp.MustCompile(rx))
		}
		forbid := make([]*regexp.Regexp, 0, len(r.ForbidRegex))
		for _, rx := range r.ForbidRegex {
			forbid = append(forbid, regexp.MustCompile(rx))
		}
		for _, f := range files {
			if !regularComponentFile(e.now.Files[f]) || !matches(r.Paths, strings.TrimPrefix(f, root+"/")) {
				continue
			}
			b, ok := read(f)
			if !ok {
				continue
			}
			for i, rx := range req {
				if !rx.Match(b) {
					e.componentAdd(c, "CONTENT_REQUIRED", f, "Missing required content ("+r.ID+"): "+rx.String(), "Add the required content.", fmt.Sprintf("%s:req:%d", r.ID, i))
				}
			}
			for i, rx := range forbid {
				if rx.Match(b) {
					e.componentAdd(c, "CONTENT_FORBIDDEN", f, "Forbidden content ("+r.ID+"): "+rx.String(), "Move or replace the forbidden content.", fmt.Sprintf("%s:forbid:%d", r.ID, i))
				}
			}
		}
	}
}
func (e *engine) componentImports(c ComponentContract, instances map[string][]string) {
	byFile := map[string][]string{}
	for _, root := range componentRoots(instances) {
		for _, f := range instances[root] {
			lang := analysisLanguage(e.p.Analysis, f)
			if lang != "" {
				enabled := containsString(e.p.Analysis.Languages, lang)
				for _, p := range e.p.Analysis.Plugins {
					enabled = enabled || p.Language == lang
				}
				if !enabled || ignored(e.p, f) {
					e.componentAdd(c, "ANALYSIS_REQUIRED", f, "Import isolation requires an enabled analyzer and a non-ignored source file.", "Enable the corresponding language adapter and review ignore patterns.", root)
					continue
				}
			}
			byFile[f] = append(byFile[f], root)
		}
	}
	for _, link := range e.r.Index.Links {
		if link.Status != "internal" || matches(c.SharedImports, link.To) {
			continue
		}
		for _, root := range byFile[link.From] {
			if !strings.HasPrefix(link.To, root+"/") {
				e.add("COMP.IMPORT_BOUNDARY", c.severity(), link.From, link.Line, "["+c.ID+"] Import crosses component boundary: "+link.To, "Use approved shared interfaces.", c.ID+":"+root+":"+link.To, true)
			}
		}
	}
}
