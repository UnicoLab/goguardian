package guard

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"time"
)

// Policy is intentionally JSON: strict decoding and no third-party dependencies.
type Policy struct {
	Delivery         *DeliveryFlow       `json:"delivery_flow,omitempty"`
	ValidationChecks []ValidationCheck   `json:"validation_checks,omitempty"`
	Standards        []Standard          `json:"standards,omitempty"`
	Components       []ComponentContract `json:"component_contracts,omitempty"`
	Analysis         AnalysisPolicy      `json:"analysis,omitempty"`
	Version          int                 `json:"version"`
	Project          string              `json:"project"`
	Module           string              `json:"go_module"`
	Ignore           []string            `json:"ignore"`
	Protected        []string            `json:"protected_paths"`
	Dependencies     []string            `json:"dependency_files"`
	ProtectedTests   []string            `json:"protected_test_paths"`
	Layers           []Layer             `json:"layers"`
	RequireLayer     []string            `json:"require_layer_for"`
	Go               GoRules             `json:"go"`
	Quality          Quality             `json:"quality"`
	FileRules        []FileRule          `json:"file_rules"`
	TextRules        []TextRule          `json:"text_rules"`
	NewTextRules     []TextRule          `json:"new_text_rules"`
	RequiredPaths    []string            `json:"required_paths"`
	Exceptions       []Exception         `json:"exceptions"`
}
type Layer struct {
	Name      string   `json:"name"`
	Paths     []string `json:"paths"`
	MayImport []string `json:"may_import"`
}
type ScopedImport struct {
	Path   string   `json:"import"`
	Paths  []string `json:"paths"`
	Except []string `json:"except"`
	Reason string   `json:"reason"`
}
type ScopedCall struct {
	Symbol string   `json:"symbol"`
	Paths  []string `json:"paths"`
	Except []string `json:"except"`
	Reason string   `json:"reason"`
}
type GoRules struct {
	ForbidCGO             bool           `json:"forbid_cgo"`
	ForbiddenImports      []ScopedImport `json:"forbidden_imports"`
	ForbiddenCalls        []ScopedCall   `json:"forbidden_calls"`
	RequirePackageTests   []string       `json:"require_package_tests"`
	ProtectExistingTests  bool           `json:"protect_existing_tests"`
	ForbidTestSkips       bool           `json:"forbid_test_skips"`
	ForbidNewSuppressions bool           `json:"forbid_new_suppressions"`
	ForbidCycles          bool           `json:"forbid_cycles"`
}
type Quality struct {
	MaxFileLines     int      `json:"max_file_lines"`
	MaxFunctionLines int      `json:"max_function_lines"`
	MaxComplexity    int      `json:"max_complexity"`
	Severity         string   `json:"severity"`
	Paths            []string `json:"paths"`
}
type FileRule struct {
	ID        string   `json:"id"`
	Paths     []string `json:"paths"`
	NameRegex string   `json:"name_regex"`
	Severity  string   `json:"severity"`
	Message   string   `json:"message"`
}
type TextRule struct {
	ID       string   `json:"id"`
	Paths    []string `json:"paths"`
	Regex    string   `json:"regex"`
	Severity string   `json:"severity"`
	Message  string   `json:"message"`
}
type Exception struct {
	Rule        string `json:"rule"`
	Path        string `json:"path"`
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"reason"`
	Expires     string `json:"expires"`
}

func LoadPolicy(filename string) (Policy, error) {
	f, err := os.Open(filename)
	if err != nil {
		return Policy{}, err
	}
	defer f.Close()
	return DecodePolicy(f)
}
func DecodePolicy(r io.Reader) (Policy, error) {
	var p Policy
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return p, fmt.Errorf("expected exactly one JSON object")
	}
	return p, p.Validate()
}

// Match implements path globs with ** matching zero or more entire segments.
// A single * or ? never crosses a slash. Patterns are repository-relative.
func Match(pattern, name string) bool {
	a, b := strings.Split(pattern, "/"), strings.Split(name, "/")
	memo := map[[2]int]bool{}
	seen := map[[2]int]bool{}
	var rec func(int, int) bool
	rec = func(i, j int) bool {
		k := [2]int{i, j}
		if seen[k] {
			return memo[k]
		}
		seen[k] = true
		v := false
		if i == len(a) {
			v = j == len(b)
		} else if a[i] == "**" {
			v = rec(i+1, j) || (j < len(b) && rec(i, j+1))
		} else if j < len(b) {
			ok, _ := path.Match(a[i], b[j])
			v = ok && rec(i+1, j+1)
		}
		memo[k] = v
		return v
	}
	return rec(0, 0)
}
func matches(patterns []string, name string) bool {
	for _, p := range patterns {
		if Match(p, name) {
			return true
		}
	}
	return false
}
func scoped(paths, except []string, name string) bool {
	return (len(paths) == 0 || matches(paths, name)) && !matches(except, name)
}
func validGlob(p string) bool {
	if p == "." {
		return true
	}
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for _, s := range strings.Split(p, "/") {
		if s == "" || s == "." || s == ".." || strings.Contains(s, "**") && s != "**" {
			return false
		}
		if _, e := path.Match(s, "x"); e != nil {
			return false
		}
	}
	return true
}
func validSeverity(s string) bool { return s == "error" || s == "warning" }
func (p Policy) Validate() error {
	if p.Delivery != nil {
		if err := p.Delivery.Validate(); err != nil {
			return err
		}
	}
	if err := validateChecks(p); err != nil {
		return err
	}
	if err := validateStandards(p); err != nil {
		return err
	}
	if err := validateComponents(p); err != nil {
		return err
	}
	if err := p.Analysis.Validate(); err != nil {
		return err
	}
	if p.Version != 1 || strings.TrimSpace(p.Project) == "" {
		return fmt.Errorf("version must be 1 and project must be nonempty")
	}
	check := func(ps []string) error {
		for _, s := range ps {
			if !validGlob(s) {
				return fmt.Errorf("invalid glob %q", s)
			}
		}
		return nil
	}
	for _, ps := range [][]string{p.Ignore, p.Protected, p.Dependencies, p.ProtectedTests, p.RequireLayer, p.Go.RequirePackageTests, p.Quality.Paths, p.RequiredPaths} {
		if e := check(ps); e != nil {
			return e
		}
	}
	if strings.HasPrefix(p.Module, "REPLACE_WITH_") {
		return fmt.Errorf("replace go_module placeholder with the actual module path")
	}
	if (p.Go.ForbidCycles || (len(p.Layers) > 0 && !p.Analysis.enabled())) && strings.TrimSpace(p.Module) == "" {
		return fmt.Errorf("go_module required for layers or cycle analysis")
	}
	names := map[string]bool{}
	for _, l := range p.Layers {
		if l.Name == "" || names[l.Name] || len(l.Paths) == 0 {
			return fmt.Errorf("invalid or duplicate layer %q", l.Name)
		}
		names[l.Name] = true
		if e := check(l.Paths); e != nil {
			return e
		}
	}
	for _, l := range p.Layers {
		for _, n := range l.MayImport {
			if !names[n] {
				return fmt.Errorf("layer %s references unknown layer %s", l.Name, n)
			}
		}
	}
	for _, r := range p.Go.ForbiddenImports {
		if !validGlob(r.Path) || strings.TrimSpace(r.Reason) == "" {
			return fmt.Errorf("invalid forbidden import or missing reason: %q", r.Path)
		}
		if e := check(r.Paths); e != nil {
			return e
		}
		if e := check(r.Except); e != nil {
			return e
		}
	}
	for _, r := range p.Go.ForbiddenCalls {
		if !strings.Contains(r.Symbol, ".") || strings.TrimSpace(r.Reason) == "" {
			return fmt.Errorf("invalid forbidden call or missing reason: %q", r.Symbol)
		}
		if e := check(r.Paths); e != nil {
			return e
		}
		if e := check(r.Except); e != nil {
			return e
		}
	}
	if p.Quality.MaxFileLines < 0 || p.Quality.MaxFunctionLines < 0 || p.Quality.MaxComplexity < 0 {
		return fmt.Errorf("quality limits cannot be negative")
	}
	if p.Quality.Severity != "" && !validSeverity(p.Quality.Severity) {
		return fmt.Errorf("invalid quality severity")
	}
	ids := map[string]bool{}
	idre := regexp.MustCompile(`^CUSTOM\.[A-Z0-9_]+$`)
	rule := func(id, sev, rx, msg string, ps []string) error {
		if !idre.MatchString(id) || ids[id] || !validSeverity(sev) || len(ps) == 0 || msg == "" || rx == "" {
			return fmt.Errorf("invalid/duplicate custom rule %q (require CUSTOM.*, severity, message, regex, paths)", id)
		}
		ids[id] = true
		if _, e := regexp.Compile(rx); e != nil {
			return fmt.Errorf("%s: %w", id, e)
		}
		return check(ps)
	}
	for _, r := range p.FileRules {
		if e := rule(r.ID, r.Severity, r.NameRegex, r.Message, r.Paths); e != nil {
			return e
		}
	}
	for _, r := range append(append([]TextRule(nil), p.TextRules...), p.NewTextRules...) {
		if e := rule(r.ID, r.Severity, r.Regex, r.Message, r.Paths); e != nil {
			return e
		}
	}
	for _, e := range p.Exceptions {
		if !validGlob(e.Path) || strings.ContainsAny(e.Path, "*?[") || e.Rule == "" || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(e.Fingerprint) || strings.TrimSpace(e.Reason) == "" {
			return fmt.Errorf("exception requires exact path, rule, fingerprint and reason")
		}
		if _, err := time.Parse("2006-01-02", e.Expires); err != nil {
			return fmt.Errorf("exception %s: invalid expiry", e.Rule)
		}
		if nonWaivable(e.Rule) {
			return fmt.Errorf("rule %s cannot be waived", e.Rule)
		}
	}
	return nil
}
func (p Policy) layersFor(name string) []string {
	var out []string
	for _, l := range p.Layers {
		if matches(l.Paths, name) {
			out = append(out, l.Name)
		}
	}
	return out
}
func (p Policy) allowed(from, to string) bool {
	if from == to {
		return true
	}
	for _, l := range p.Layers {
		if l.Name == from {
			for _, n := range l.MayImport {
				if n == to {
					return true
				}
			}
		}
	}
	return false
}
func nonWaivable(rule string) bool { return strings.HasPrefix(rule, "SYS.") || rule == "GOV.PROTECTED" }
