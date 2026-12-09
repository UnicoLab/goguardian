package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type ReportContext struct {
	Version          string `json:"tool_version"`
	Generated        string `json:"generated_at"`
	PolicySHA        string `json:"policy_sha256"`
	PolicyRef        string `json:"policy_ref,omitempty"`
	Head             string `json:"head,omitempty"`
	StaticOnly       bool   `json:"static_only"`
	ChangedOnly      bool   `json:"changed_only"`
	WarningsAsErrors bool   `json:"warnings_as_errors"`
	Baseline         string `json:"baseline,omitempty"`
	BaselineSHA      string `json:"baseline_sha256,omitempty"`
}
type ReviewData struct {
	guard.Report
	Context ReportContext `json:"context"`
}
type FindingGroup struct {
	Rule                            string
	Count, Errors, Warnings, Waived int
	Example                         string
	Hint                            string
}
type AcceptanceDetails struct {
	TaskSHA     string             `json:"task_sha256"`
	Required    []string           `json:"required_tests"`
	Verified    bool               `json:"evidence_verified"`
	EvidenceSHA string             `json:"evidence_sha256,omitempty"`
	IssuedAt    string             `json:"issued_at,omitempty"`
	Results     []guard.TestResult `json:"verified_results,omitempty"`
}
type ReviewView struct {
	ReviewData
	Outcome, OutcomeClass, Explanation, TrustLabel, ScopeLabel string
	Groups                                                     []FindingGroup
	Pending                                                    int
	StandardCount                                              int
	TaskID                                                     string
	TaskStatus                                                 string
	TaskViolations                                             []string
	Accepted                                                   bool
	TaskEvaluated                                              bool
	Acceptance                                                 AcceptanceDetails
}

func viewFor(r ReviewData) ReviewView {
	v := ReviewView{ReviewData: r, Pending: len(r.PendingChecks), StandardCount: len(r.Standards), Outcome: "Static checks passed", OutcomeClass: "ok", Explanation: "No task acceptance claim. Independent tests and human review remain separate.", TrustLabel: "Local policy (not independently pinned)", ScopeLabel: "Full selected snapshot"}
	if r.Context.PolicyRef != "" {
		v.TrustLabel = "Pinned policy: " + r.Context.PolicyRef
	}
	if r.Context.ChangedOnly {
		v.ScopeLabel = "Change-focused checks (not a full audit)"
	}
	if r.Context.StaticOnly {
		v.ScopeLabel += " · static-only; integrity checks disabled"
	} else if r.Base == "" {
		v.ScopeLabel += " · no comparison base"
	}
	if r.Errors > 0 || r.Context.WarningsAsErrors && r.Warnings > 0 {
		v.Outcome = "Blocked"
		v.OutcomeClass = "bad"
		v.Explanation = "Configured mandatory checks did not pass. Fix the active findings before acceptance."
	} else if len(r.PendingChecks) > 0 {
		v.Outcome = "Independent checks pending"
		v.OutcomeClass = "pending"
		v.Explanation = "Configured static checks passed; required independent validation evidence has not been evaluated by this report."
	}
	if r.Suppressed > 0 {
		v.Explanation += fmt.Sprintf(" %d findings are waived; review the exceptions.", r.Suppressed)
	}
	groups := map[string]*FindingGroup{}
	for _, d := range r.Diagnostics {
		g := groups[d.Rule]
		if g == nil {
			g = &FindingGroup{Rule: d.Rule, Example: d.Message, Hint: d.Hint}
			groups[d.Rule] = g
		}
		g.Count++
		if d.Suppressed != "" {
			g.Waived++
		} else if d.Severity == "error" {
			g.Errors++
		} else {
			g.Warnings++
		}
	}
	for _, g := range groups {
		v.Groups = append(v.Groups, *g)
	}
	sort.Slice(v.Groups, func(i, j int) bool {
		a, b := v.Groups[i], v.Groups[j]
		if a.Errors != b.Errors {
			return a.Errors > b.Errors
		}
		if a.Warnings != b.Warnings {
			return a.Warnings > b.Warnings
		}
		return a.Rule < b.Rule
	})
	return v
}
func withTask(v ReviewView, t guard.TaskReport, pass bool, details AcceptanceDetails) ReviewView {
	v.Acceptance = details
	v.TaskEvaluated = true
	v.TaskID = t.Task
	v.TaskViolations = t.Violations
	v.Accepted = pass
	if pass {
		v.Outcome = "Accepted for this task"
		v.OutcomeClass = "ok"
		v.Explanation = "The configured acceptance gate passed for the exact candidate and approved policy. This is not a guarantee of defect-free software."
		v.TaskStatus = "Passed"
	} else {
		v.Outcome = "Task rejected"
		v.OutcomeClass = "bad"
		v.Explanation = "The configured acceptance gate did not pass."
		v.TaskStatus = "Rejected"
	}
	return v
}
func statusFor(d guard.Diagnostic) string {
	if d.Suppressed != "" {
		return "waived"
	}
	return d.Severity
}
func markdownSafe(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\\", "\\\\", "|", "\\|", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "#", "\\#").Replace(s)
}
func markdownReport(w io.Writer, v ReviewView) error {
	var b strings.Builder
	p := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }
	p("# GoGuardian · %s\n\n**%s**\n\n%s\n\n", markdownSafe(v.Project), v.Outcome, markdownSafe(v.Explanation))
	p("| Errors | Warnings | Waived | Files | Changed |\n|---:|---:|---:|---:|---:|\n| %d | %d | %d | %d | %d |\n\n", v.Errors, v.Warnings, v.Suppressed, v.Files, v.ChangedFiles)
	p("- Scope: %s (%s)\n- Policy: %s\n- Policy SHA-256: `%s`\n", markdownSafe(v.ScopeLabel), markdownSafe(v.Snapshot), markdownSafe(v.TrustLabel), v.Context.PolicySHA)
	if v.Context.Head != "" {
		p("- Candidate: `%s`\n", v.Context.Head)
	}
	if v.Base != "" {
		p("- Base: `%s`\n", markdownSafe(v.Base))
	}
	if v.Context.Baseline != "" {
		p("- Baseline: %s\n- Baseline SHA-256: `%s`\n", markdownSafe(v.Context.Baseline), v.Context.BaselineSHA)
	}
	p("- Generated: %s · v%s\n\n", v.Context.Generated, v.Context.Version)
	if v.TaskEvaluated {
		p("## Acceptance · %s\n\n%s\n\n", markdownSafe(v.TaskID), v.TaskStatus)
		p("- Task SHA-256: `%s`\n", v.Acceptance.TaskSHA)
		if v.Acceptance.Verified {
			p("- Verified evidence SHA-256: `%s`\n- Issued: %s\n\n", v.Acceptance.EvidenceSHA, markdownSafe(v.Acceptance.IssuedAt))
			p("| Verified check | Passed | Evidence SHA-256 |\n|---|---|---|\n")
			for _, r := range v.Acceptance.Results {
				p("| %s | %v | `%s` |\n", markdownSafe(r.ID), r.Passed, r.EvidenceSHA256)
			}
			p("\n")
		} else if len(v.Acceptance.Required) > 0 {
			p("- Required evidence not verified: %s\n", markdownSafe(strings.Join(v.Acceptance.Required, ", ")))
		} else {
			p("- No independent tests required by this task.\n")
		}
		p("\n")
		for _, msg := range v.TaskViolations {
			p("- %s\n", markdownSafe(msg))
		}
		p("\n")
	}
	if len(v.PendingChecks) > 0 {
		if v.TaskEvaluated && v.Accepted {
			p("## Independent validation obligations covered by acceptance\n\n")
		} else {
			p("## Independent validation obligations (not verified by static checks)\n\n")
		}
		for _, id := range v.PendingChecks {
			p("- %s\n", markdownSafe(id))
		}
		p("\n")
	}
	if len(v.Groups) > 0 {
		p("## Prioritized findings\n\n| Rule | Errors | Warnings | Waived |\n|---|---:|---:|---:|\n")
		for _, g := range v.Groups {
			p("| %s | %d | %d | %d |\n", markdownSafe(g.Rule), g.Errors, g.Warnings, g.Waived)
		}
		p("\n## Remediation\n\n")
		for _, d := range v.Diagnostics {
			p("- **%s · %s** — %s:%d — %s\n", strings.ToUpper(statusFor(d)), markdownSafe(d.Rule), markdownSafe(d.Path), d.Line, markdownSafe(d.Message))
			if d.Hint != "" {
				p("  - Fix: %s\n", markdownSafe(d.Hint))
			}
			if d.Suppressed != "" {
				p("  - Waiver: %s\n", markdownSafe(d.Suppressed))
			}
		}
		p("\n")
	}
	if len(v.Standards) > 0 {
		p("## Standards evidence\n\n| Standard | Status | Selected files | Evaluated units | Findings |\n|---|---|---:|---:|---:|\n")
		for _, s := range v.Standards {
			p("| %s | %s | %d | %d | %d |\n", markdownSafe(s.ID), markdownSafe(s.Status), s.SelectedFiles, s.EvaluatedUnits, s.Findings)
		}
	}
	_, e := io.WriteString(w, b.String())
	return e
}
func writeSARIF(w io.Writer, v ReviewView) error {
	rules := map[string]bool{}
	var defs []map[string]any
	results := []map[string]any{}
	for _, d := range v.Diagnostics {
		if !rules[d.Rule] {
			rules[d.Rule] = true
			defs = append(defs, map[string]any{"id": d.Rule, "shortDescription": map[string]string{"text": d.Rule}})
		}
		level := "warning"
		if d.Severity == "error" {
			level = "error"
		}
		message := d.Message
		if d.Hint != "" {
			message += " Fix: " + d.Hint
		}
		r := map[string]any{"ruleId": d.Rule, "level": level, "message": map[string]string{"text": message}, "partialFingerprints": map[string]string{"guardgo/v1": d.Fingerprint}}
		if d.Path != "" && !strings.ContainsAny(d.Path, "*?[]") {
			u := (&url.URL{Path: d.Path}).String()
			loc := map[string]any{"artifactLocation": map[string]string{"uri": u}}
			if d.Line > 0 {
				loc["region"] = map[string]int{"startLine": d.Line}
			}
			r["locations"] = []any{map[string]any{"physicalLocation": loc}}
		}
		if d.Suppressed != "" {
			r["suppressions"] = []any{map[string]string{"kind": "external", "justification": d.Suppressed}}
		}
		results = append(results, r)
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i]["id"].(string) < defs[j]["id"].(string) })
	if defs == nil {
		defs = []map[string]any{}
	}
	run := map[string]any{"tool": map[string]any{"driver": map[string]any{"name": "GoGuardian", "version": v.Context.Version, "rules": defs}}, "results": results, "properties": map[string]any{"context": v.Context, "pendingValidationChecks": v.PendingChecks, "outcome": v.Outcome, "standards": v.Standards}}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{"version": "2.1.0", "$schema": "https://json.schemastore.org/sarif-2.1.0.json", "runs": []any{run}})
}
func reportContext(raw []byte, trust, head string, static, changed, warnings bool, baseline string) ReportContext {
	return ReportContext{Version: version, Generated: time.Now().UTC().Format(time.RFC3339), PolicySHA: guard.SHA256(raw), PolicyRef: trust, Head: head, StaticOnly: static, ChangedOnly: changed, WarningsAsErrors: warnings, Baseline: baseline}
}
func renderReview(w io.Writer, format string, v ReviewView) error {
	switch format {
	case "html":
		return reviewTemplate.Execute(w, v)
	case "markdown":
		return markdownReport(w, v)
	case "sarif":
		return writeSARIF(w, v)
	}
	return fmt.Errorf("unsupported report format %q", format)
}

//go:embed ui/review.html
var reviewHTML string

var reviewTemplate = template.Must(template.New("review").Funcs(template.FuncMap{"status": statusFor}).Parse(reviewHTML))
