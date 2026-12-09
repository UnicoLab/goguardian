package guard

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Standard couples human guidance to deterministic evidence checks. Each selected
// source file is evaluated independently; a required call is syntactic evidence,
// not a proof of runtime execution or full type resolution.
type Standard struct {
	ID             string            `json:"id"`
	Instruction    string            `json:"instruction"`
	Reason         string            `json:"reason"`
	Severity       string            `json:"severity"` // error, warning, acceptance or advisory
	RequiresChecks []string          `json:"requires_checks,omitempty"`
	Language       string            `json:"language,omitempty"`
	Paths          []string          `json:"paths,omitempty"`
	Except         []string          `json:"except,omitempty"`
	RequireScope   bool              `json:"require_scope,omitempty"`
	Per            string            `json:"per,omitempty"` // file (default) or scope
	WhenAny        []EvidencePattern `json:"when_any,omitempty"`
	RequireAll     []EvidencePattern `json:"require_all,omitempty"`
	RequireAny     []EvidencePattern `json:"require_any,omitempty"`
	Forbid         []EvidencePattern `json:"forbid,omitempty"`
}
type EvidencePattern struct {
	Kind        string `json:"kind"` // import, call, jsx
	ModuleRegex string `json:"module_regex"`
	MemberRegex string `json:"member_regex,omitempty"`
}
type Usage struct {
	Kind   string `json:"kind"`
	Module string `json:"module"`
	Member string `json:"member,omitempty"`
	Line   int    `json:"line"`
	File   string `json:"file,omitempty"`
}

func validateStandards(p Policy) error {
	ids := map[string]bool{}
	idPattern := regexp.MustCompile(`^STD\.[A-Z0-9_]+$`)
	for _, s := range p.Standards {
		if !idPattern.MatchString(s.ID) || ids[s.ID] || strings.TrimSpace(s.Instruction) == "" || strings.TrimSpace(s.Reason) == "" {
			return fmt.Errorf("invalid/duplicate standard %q: require STD.*, instruction and reason", s.ID)
		}
		ids[s.ID] = true
		if s.Severity != "advisory" && s.Severity != "acceptance" && !validSeverity(s.Severity) {
			return fmt.Errorf("standard %s: invalid severity", s.ID)
		}
		for _, g := range append(append([]string(nil), s.Paths...), s.Except...) {
			if !validGlob(g) {
				return fmt.Errorf("standard %s: invalid path %q", s.ID, g)
			}
		}
		checkIDs := map[string]bool{}
		for _, c := range p.ValidationChecks {
			checkIDs[c.ID] = true
		}
		seen := map[string]bool{}
		for _, id := range s.RequiresChecks {
			if !checkIDs[id] || seen[id] {
				return fmt.Errorf("standard %s: unknown or duplicate validation check %q", s.ID, id)
			}
			seen[id] = true
		}
		if s.Severity == "advisory" || s.Severity == "acceptance" {
			if s.Severity == "advisory" && len(s.RequiresChecks) > 0 || s.Severity == "acceptance" && len(s.RequiresChecks) == 0 {
				return fmt.Errorf("standard %s: acceptance requires checks; advisory cannot require checks", s.ID)
			}
			if len(s.RequireAny)+len(s.RequireAll)+len(s.WhenAny)+len(s.Forbid) > 0 || s.RequireScope {
				return fmt.Errorf("standard %s: advisory/acceptance-only standard cannot contain static checks", s.ID)
			}
			continue
		}
		if len(s.Paths) == 0 || len(s.RequireAny)+len(s.RequireAll)+len(s.Forbid) == 0 {
			return fmt.Errorf("standard %s: enforcement requires paths and checks", s.ID)
		}
		if s.Per != "" && s.Per != "file" && s.Per != "scope" {
			return fmt.Errorf("standard %s: per must be file or scope", s.ID)
		}
		enabled := containsString(p.Analysis.Languages, s.Language)
		for _, plugin := range p.Analysis.Plugins {
			enabled = enabled || plugin.Language == s.Language
		}
		if !enabled {
			return fmt.Errorf("standard %s: enable its native analysis language %q", s.ID, s.Language)
		}
		for _, v := range append(append(append(append([]EvidencePattern(nil), s.RequireAny...), s.RequireAll...), s.WhenAny...), s.Forbid...) {
			if !containsString([]string{"import", "call", "jsx"}, v.Kind) || v.ModuleRegex == "" {
				return fmt.Errorf("standard %s: invalid evidence kind/module", s.ID)
			}
			if v.Kind != "import" && v.MemberRegex == "" {
				return fmt.Errorf("standard %s: call/jsx requires member_regex", s.ID)
			}
			for _, rx := range []string{v.ModuleRegex, v.MemberRegex} {
				if _, err := regexp.Compile(rx); err != nil {
					return fmt.Errorf("standard %s: %w", s.ID, err)
				}
			}
		}
	}
	return nil
}

// StandardEvaluation makes applicability and validation gaps visible. Findings
// include waived diagnostics; the final report still shows enforcement outcome.
type StandardEvaluation struct {
	ID                 string   `json:"id"`
	Severity           string   `json:"severity"`
	Status             string   `json:"status"`
	SelectedFiles      int      `json:"selected_files"`
	EvaluatedUnits     int      `json:"evaluated_units"`
	ConditionSkipped   int      `json:"condition_skipped"`
	ChangedOnlySkipped int      `json:"changed_only_skipped"`
	ParserFailures     int      `json:"parser_failures"`
	Findings           int      `json:"findings"`
	RequiresChecks     []string `json:"requires_checks,omitempty"`
}

type compiledEvidence struct {
	pattern        EvidencePattern
	module, member *regexp.Regexp
}

func compileEvidence(ps []EvidencePattern) []compiledEvidence {
	out := make([]compiledEvidence, 0, len(ps))
	for _, p := range ps {
		out = append(out, compiledEvidence{p, regexp.MustCompile(p.ModuleRegex), regexp.MustCompile(p.MemberRegex)})
	}
	return out
}
func (p compiledEvidence) matches(u Usage) bool {
	return p.pattern.Kind == u.Kind && p.module.MatchString(u.Module) && p.member.MatchString(u.Member)
}
func anyUsage(patterns []compiledEvidence, usages []Usage) bool {
	for _, p := range patterns {
		for _, u := range usages {
			if p.matches(u) {
				return true
			}
		}
	}
	return false
}
func (e *engine) scanStandards(idx Index) {
	if len(e.p.Standards) == 0 {
		return
	}
	byFile := map[string][]Usage{}
	for _, u := range idx.Usages {
		byFile[u.File] = append(byFile[u.File], u)
	}
	failed := map[string]bool{}
	for _, d := range idx.Errors {
		failed[d.Path] = true
	}
	for _, s := range e.p.Standards {
		ev := StandardEvaluation{ID: s.ID, Severity: s.Severity, Status: "not_applicable", RequiresChecks: s.RequiresChecks}
		if s.Severity == "advisory" || s.Severity == "acceptance" {
			ev.Status = "advisory"
			if s.Severity == "acceptance" {
				ev.Status = "pending_acceptance"
			}
			e.r.Standards = append(e.r.Standards, ev)
			continue
		}
		before := len(e.r.Diagnostics)
		required, all, when, forbidden := compileEvidence(s.RequireAny), compileEvidence(s.RequireAll), compileEvidence(s.WhenAny), compileEvidence(s.Forbid)
		count := 0
		var scope []Usage
		scopeFailed := false
		evaluate := func(f string, usages []Usage, force bool) {
			if !force && e.opts.ChangedOnly && !e.changed[f] {
				ev.ChangedOnlySkipped++
				return
			}
			if len(when) > 0 && !anyUsage(when, usages) {
				ev.ConditionSkipped++
				return
			}
			ev.EvaluatedUnits++
			for _, u := range usages {
				for _, v := range forbidden {
					if v.matches(u) {
						e.add(s.ID, s.Severity, u.File, u.Line, fmt.Sprintf("Forbidden %s: %s %s. %s", u.Kind, u.Module, u.Member, s.Reason), s.Instruction, "forbid:"+u.Kind+":"+u.Module+":"+u.Member, force)
						break
					}
				}
			}
			if len(required) > 0 && !anyUsage(required, usages) {
				raw, _ := json.Marshal(s.RequireAny)
				e.add(s.ID, s.Severity, f, 1, "Missing one of the required syntax patterns. "+s.Reason, s.Instruction, "require-any:"+string(raw), force)
			}
			for _, r := range all {
				if !anyUsage([]compiledEvidence{r}, usages) {
					raw, _ := json.Marshal(r.pattern)
					e.add(s.ID, s.Severity, f, 1, "Missing required syntax pattern: "+string(raw)+". "+s.Reason, s.Instruction, "require-all:"+string(raw), force)
				}
			}
		}
		for _, f := range e.now.Paths() {
			if ignored(e.p, f) || !scoped(s.Paths, s.Except, f) || analysisLanguage(e.p.Analysis, f) != s.Language {
				continue
			}
			count++
			if failed[f] || failed["."] {
				ev.ParserFailures++
				scopeFailed = true
				continue
			} // SYS.ADAPTER already fails closed.
			if s.Per == "scope" {
				scope = append(scope, byFile[f]...)
			} else {
				evaluate(f, byFile[f], false)
			}
		}
		if s.RequireScope && count == 0 {
			e.add(s.ID, s.Severity, ".", 1, "No source files match the required standard scope. "+s.Reason, s.Instruction, "scope:"+strings.Join(s.Paths, ","), true)
		}
		if s.Per == "scope" && count > 0 && !scopeFailed {
			evaluate(".", scope, true)
		}
		ev.SelectedFiles = count
		ev.Findings = len(e.r.Diagnostics) - before
		switch {
		case ev.ParserFailures > 0 || failed["."]:
			ev.Status = "incomplete"
		case ev.Findings > 0:
			ev.Status = "findings"
		case ev.EvaluatedUnits > 0:
			ev.Status = "static_pass"
		case ev.ChangedOnlySkipped > 0:
			ev.Status = "not_checked"
		}
		e.r.Standards = append(e.r.Standards, ev)
	}
}

// StandardsMarkdown generates agent-facing instructions directly from approved
// policy. It never writes files or labels advisory guidelines as enforced.
func StandardsMarkdown(p Policy, file string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Engineering standards — %s\n\n", p.Project)
	b.WriteString("Source: selected GoGuardian policy. Static checks do not prove runtime behavior. Run project tests and independent acceptance checks.\n\n")
	for _, s := range p.Standards {
		if file != "" && !scoped(s.Paths, s.Except, file) {
			continue
		}
		fmt.Fprintf(&b, "## %s (%s)\n\n%s\n\nWhy: %s\n\n", s.ID, s.Severity, s.Instruction, s.Reason)
		if len(s.Paths) > 0 {
			fmt.Fprintf(&b, "Scope: `%s`\n\n", strings.Join(s.Paths, "`, `"))
		}
		if len(s.Except) > 0 {
			fmt.Fprintf(&b, "Excluded: `%s`\n\n", strings.Join(s.Except, "`, `"))
		}
		if s.Severity == "advisory" {
			b.WriteString("Advisory only; no automatic enforcement.\n\n")
			continue
		}
		if len(s.RequiresChecks) > 0 {
			fmt.Fprintf(&b, "Independent acceptance checks: `%s`\n\n", strings.Join(s.RequiresChecks, "`, `"))
		}
		if s.Severity == "acceptance" {
			b.WriteString("Enforced by independent acceptance evidence, not by static syntax checks.\n\n")
			continue
		}
		for _, item := range []struct {
			label string
			ps    []EvidencePattern
		}{{"When any", s.WhenAny}, {"Require all", s.RequireAll}, {"Require any", s.RequireAny}, {"Forbid", s.Forbid}} {
			if len(item.ps) == 0 {
				continue
			}
			raw, _ := json.Marshal(item.ps)
			per := s.Per
			if per == "" {
				per = "file"
			}
			fmt.Fprintf(&b, "%s per %s: `%s`\n\n", item.label, per, raw)
		}
	}
	if len(p.Components) > 0 {
		b.WriteString("## Component contracts\n\nConsult the approved contracts before creating components. `guardgo plan --query ...` returns full definitions.\n\n")
		for _, c := range p.Components {
			fmt.Fprintf(&b, "### %s (%s)\n\nRoots: `%s`\n\n", c.ID, c.severity(), strings.Join(c.Roots, "`, `"))
			for _, req := range c.Required {
				raw, _ := json.Marshal(req)
				fmt.Fprintf(&b, "- `%s`: `%s`\n", req.ID, raw)
			}
			if c.IsolateImports {
				fmt.Fprintf(&b, "\nComponent imports restricted to the component and approved shared paths: `%s`.\n", strings.Join(c.SharedImports, "`, `"))
			}
			for _, check := range c.Content {
				raw, _ := json.Marshal(check)
				fmt.Fprintf(&b, "- Content `%s`: `%s`\n", check.ID, raw)
			}
			b.WriteString("\n")
		}
	}
	if len(p.ValidationChecks) > 0 {
		b.WriteString("## Mandatory external validation\n\nThese checks require independent execution; a static check alone is not task acceptance.\n\n")
		for _, c := range p.ValidationChecks {
			raw, _ := json.Marshal(c.Command)
			fmt.Fprintf(&b, "- **%s**: %s — `%s`\n", c.ID, c.Description, raw)
		}
	}
	if len(p.Layers) > 0 {
		b.WriteString("## Approved architecture layers\n\n")
		for _, layer := range p.Layers {
			raw, _ := json.Marshal(layer)
			fmt.Fprintf(&b, "- `%s`\n", raw)
		}
	}
	b.WriteString("\n## Completion requirements\n\nUse guardgo plan before implementation, then check the candidate against the independently approved policy. Do not edit the policy, protected tests or acceptance evidence to obtain a pass. A local static pass is not approval; the independent acceptance gate must succeed.\n")
	return b.String()
}
