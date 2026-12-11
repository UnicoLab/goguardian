package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

// The browser selects one of the read-only operations below. There is no
// general command runner, shell interpolation or access to arbitrary OS paths.
type studioToolRequest struct {
	Action      string          `json:"action"`
	Query       string          `json:"query"`
	File        string          `json:"file"`
	Sample      string          `json:"sample"`
	Mode        string          `json:"mode"`
	Base        string          `json:"base"`
	Head        string          `json:"head"`
	APIKey      string          `json:"api_key"`
	Provider    string          `json:"provider"`
	Endpoint    string          `json:"endpoint"`
	Model       string          `json:"model"`
	Minimum     int             `json:"minimum"`
	Document    json.RawMessage `json:"document"`
	Changed     []string        `json:"changed"`
	IncludeCode bool            `json:"include_code"`
}
type toolRow struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
}
type studioToolOutput struct {
	Title     string    `json:"title"`
	Note      string    `json:"note,omitempty"`
	Rows      []toolRow `json:"rows,omitempty"`
	Total     int       `json:"total"`
	Models    []string  `json:"models,omitempty"`
	Matches   bool      `json:"matches"`
	Download  string    `json:"download,omitempty"`
	Extension string    `json:"extension,omitempty"`
}

func (v *studioToolOutput) add(label, text string) {
	v.Total++
	if len(v.Rows) < 120 {
		v.Rows = append(v.Rows, toolRow{label, text})
	}
}

func (s *liveStudio) workbench(parent context.Context, raw []byte, q studioToolRequest) (o studioToolOutput, err error) {
	if len(q.APIKey) > 8192 || len(q.Query) > 4096 || len(q.Sample) > 32<<10 || len(q.File) > 4096 || len(q.Base) > 256 || len(q.Head) > 256 || len(q.Endpoint) > 2048 || len(q.Model) > 512 {
		return o, fmt.Errorf("input is too long")
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	defer cancel()
	if q.Action == "pattern" {
		if q.Query == "" {
			return o, fmt.Errorf("enter a pattern")
		}
		rx, e := regexp.Compile(q.Query)
		if e != nil {
			return o, e
		}
		o.Matches = rx.MatchString(q.Sample)
		return o, nil
	}
	lm := guard.LocalModel{Provider: q.Provider, Endpoint: q.Endpoint, Model: q.Model}
	// Credentials from the process belong only to its operator-selected endpoint.
	// An explicitly entered token belongs to this single browser request.
	if q.Provider == "openai" {
		lm.APIKey = q.APIKey
		trusted := os.Getenv("GUARDGO_STUDIO_MODEL_ENDPOINT")
		if trusted == "" {
			trusted = "http://127.0.0.1:8000/v1"
		}
		endpoint := q.Endpoint
		if endpoint == "" {
			endpoint = "http://127.0.0.1:8000/v1"
		}
		if lm.APIKey == "" && strings.TrimSuffix(endpoint, "/") == strings.TrimSuffix(trusted, "/") {
			lm.APIKey = os.Getenv("GUARDGO_MODEL_API_KEY")
		}
	}
	if q.Action == "models" {
		o.Title = "Available models"
		ids, e := lm.Models(ctx)
		if e != nil {
			return o, e
		}
		for _, id := range ids {
			o.add(id, "Available on this local server")
		}
		o.Models = ids[:min(120, len(ids))]
		return o, nil
	}
	p, _, e := importPolicy(raw, "draft.json")
	if e != nil {
		return o, e
	}
	switch q.Action {
	case "task-preview":
		t, e := guard.DecodeTask(q.Document)
		if e != nil {
			return o, e
		}
		if len(q.Changed) > 500 {
			return o, fmt.Errorf("choose up to 500 example paths")
		}
		changes := map[string]bool{}
		for _, f := range q.Changed {
			changes[f] = true
		}
		if violations := guard.RequiredCheckViolations(p, t); len(violations) > 0 {
			return o, fmt.Errorf("%s", strings.Join(violations, ", "))
		}
		r := guard.EvaluateTask(t, changes)
		o.Title = "Sample changes fit the task scope"
		if !r.Pass {
			o.Title = "Sample changes break the task scope"
		}
		for _, v := range r.Violations {
			o.add("Scope finding", v)
		}
		o.Note = "This is a practice scope check. Acceptance also checks the actual commit and signed evidence."
		return o, nil
	case "lab-preview":
		m, e := guard.DecodeLab(q.Document)
		if e != nil {
			return o, e
		}
		o.Title = "Fixture plan is valid"
		for _, v := range m.Cases {
			o.add(v.Name, v.Fixture)
		}
		return o, nil
	case "simulate":
		if !s.git {
			return o, fmt.Errorf("open a Git project to simulate a commit")
		}
		commit, e := guard.Resolve(s.root, q.Head)
		if e != nil || q.Head == "" {
			return o, fmt.Errorf("choose an existing candidate commit")
		}
		b, _, e := workspaceRead(s.root, activeFile)
		if e != nil {
			return o, e
		}
		if b == nil {
			return o, fmt.Errorf("save a project policy first to compare it with the draft")
		}
		active, e := guard.DecodePolicy(bytes.NewReader(b))
		if e != nil {
			return o, e
		}
		if len(active.Analysis.Plugins)+len(p.Analysis.Plugins) > 0 {
			return o, fmt.Errorf("executable parsers require the trusted CLI")
		}
		snap, e := guard.NewSnapshot(s.root, "commit", commit, true)
		if e != nil {
			return o, e
		}
		defer snap.Close()
		opts := guard.Options{StaticOnly: true, Today: time.Now().UTC()}
		before, after := guard.Run(active, snap, nil, nil, opts), guard.Run(p, snap, nil, nil, opts)
		delta := guard.CompareFindings(before.Diagnostics, after.Diagnostics)
		o.Title = fmt.Sprintf("%d introduced · %d removed · %d unchanged", len(delta.Introduced), len(delta.Resolved), delta.Unchanged)
		o.Note = "Both policies checked the same commit " + commit + "."
		if !completePreview(before) || !completePreview(after) {
			o.Note = "Analysis incomplete. " + o.Note
		}
		for _, d := range delta.Introduced {
			o.add("Added · "+d.Rule, d.Path+" · "+d.Message)
		}
		for _, d := range delta.Resolved {
			o.add("Removed · "+d.Rule, d.Path+" · "+d.Message)
		}
		return o, nil
	case "doctor":
		o.Title = "Tool readiness"
		for _, v := range guard.Readiness(s.root, p) {
			status := "Needs setup"
			if v.Ready {
				status = "Ready"
			}
			o.add(v.ID, status+" · "+v.Detail)
		}
		return o, nil
	case "standards":
		o.Title = "Contributor guidance"
		o.Note = guard.StandardsMarkdown(p, q.File)
		return o, nil
	case "validation-plan":
		o.Title = "Independent tests in this draft"
		for _, v := range p.ValidationChecks {
			o.add(v.Description, strings.Join(v.Command, " ")+" · "+v.ID)
		}
		o.Note = "These commands still require independent runner evidence."
		return o, nil
	case "explain":
		o.Title = q.Query
		for _, v := range p.Standards {
			if v.ID == q.Query {
				o.add(v.Instruction, v.Reason)
				o.add("Enforcement", v.Severity)
				o.add("Paths", strings.Join(v.Paths, ", "))
				return o, nil
			}
		}
		for _, v := range p.Components {
			if v.ID == q.Query {
				o.add("Component folders", strings.Join(v.Roots, ", "))
				for _, r := range v.Required {
					o.add(r.ID, strings.Join(r.AnyOf, " or "))
				}
				return o, nil
			}
		}
		for _, v := range p.ValidationChecks {
			if v.ID == q.Query {
				o.add(v.Description, strings.Join(v.Command, " "))
				return o, nil
			}
		}
		for _, v := range p.FileRules {
			if v.ID == q.Query {
				o.add(v.Message, "Allowed name · "+v.NameRegex)
				o.add("Paths", strings.Join(v.Paths, ", "))
				return o, nil
			}
		}
		for _, v := range append(append([]guard.TextRule{}, p.TextRules...), p.NewTextRules...) {
			if v.ID == q.Query {
				o.add(v.Message, "Flag matching text · "+v.Regex)
				o.add("Paths", strings.Join(v.Paths, ", "))
				return o, nil
			}
		}
		return o, fmt.Errorf("choose a configured rule in this draft")
	case "git-check":
		return s.workbenchGit(p, q)
	case "report", "inventory", "advise", "policy-diff", "scaffold", "rule-lab", "templates", "index", "map", "plan", "similar", "impact", "duplicates", "brain", "semantic", "semantic-duplicates":
	default:
		return o, fmt.Errorf("unknown project tool")
	}
	snap, e := guard.NewSnapshot(s.root, "worktree", "", s.git)
	if e != nil {
		return o, e
	}
	defer snap.Close()
	if q.Action == "report" {
		if len(p.Analysis.Plugins) > 0 {
			return o, fmt.Errorf("executable parsers require the trusted CLI")
		}
		rep := guard.Run(p, snap, nil, nil, guard.Options{StaticOnly: true, Today: time.Now().UTC()})
		data := ReviewData{Report: rep, Context: reportContext(raw, "", "", true, false, false, "")}
		var out bytes.Buffer
		switch q.Mode {
		case "json":
			e = json.NewEncoder(&out).Encode(data)
			o.Extension = "json"
		case "html", "sarif", "markdown":
			e = renderReview(&out, q.Mode, viewFor(data))
			o.Extension = q.Mode
			if q.Mode == "markdown" {
				o.Extension = "md"
			}
		default:
			return o, fmt.Errorf("choose a supported report format")
		}
		if e != nil {
			return o, e
		}
		o.Download = out.String()
		o.Title = fmt.Sprintf("Report ready · %d errors and %d warnings", rep.Errors, rep.Warnings)
		o.Note = "Static draft report for the working files. Independent checks remain pending."
		if !completePreview(rep) {
			o.Note = "Analysis incomplete. " + o.Note
		}
		return o, nil
	}
	if q.Action == "rule-lab" {
		file, e := workspacePath(s.root, q.File, false)
		entry, ok := snap.Files[q.File]
		if e != nil || !ok || (entry.Mode != "100644" && entry.Mode != "100755") {
			return o, fmt.Errorf("choose a checked regular manifest in this project")
		}
		b, e := snap.Read(q.File)
		if e != nil {
			return o, e
		}
		manifest, e := guard.DecodeLab(b)
		if e != nil {
			return o, e
		}
		for _, c := range manifest.Cases {
			resolved, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), filepath.FromSlash(c.Fixture)))
			if err != nil {
				return o, err
			}
			relative, err := filepath.Rel(s.root, resolved)
			if err != nil {
				return o, err
			}
			for _, part := range strings.Split(filepath.ToSlash(relative), "/") {
				if strings.EqualFold(part, ".git") {
					return o, fmt.Errorf("choose a project fixture outside Git metadata")
				}
			}
		}
		rs, e := guard.RunLab(filepath.Dir(file), p, manifest)
		if e != nil {
			return o, e
		}
		o.Title = "Rule fixture results"
		for _, r := range rs {
			label := "Failed"
			if r.Passed {
				label = "Passed"
			}
			o.add(r.Name, label+" · "+fmt.Sprint(r.Actual)+" "+r.Error)
		}
		for _, r := range guard.EvaluateLabCoverage(manifest, rs) {
			o.add("Coverage · "+r.Rule, fmt.Sprintf("Passed %t · positive cases %d · negative cases %d", r.Covered, len(r.Positive), len(r.Negative)))
		}
		return o, nil
	}
	if q.Action == "scaffold" {
		plan, e := guard.Scaffold(p, snap, q.Query, q.File)
		if e != nil {
			return o, e
		}
		o.Title = "Blueprint for " + plan.Component
		o.Note = plan.Note
		for _, v := range plan.Requirements {
			o.add(strings.Join(v.Alternatives, " or "), fmt.Sprintf("Minimum %d · found %d · %s", v.Min, len(v.Existing), v.Note))
		}
		return o, nil
	}
	d := guard.Discover(snap)
	switch q.Action {
	case "inventory":
		o.Title = "Project inventory"
		names := make([]string, 0, len(d.Languages))
		for k := range d.Languages {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			o.add(k, fmt.Sprintf("%d files", d.Languages[k]))
		}
		for _, k := range d.Frameworks {
			o.add(k, "Detected framework")
		}
		for _, k := range d.Manifests {
			o.add(k, "Dependency manifest")
		}
		for _, k := range d.Directories {
			o.add(k.Path, fmt.Sprintf("%d source files", k.SourceFiles))
		}
		return o, nil
	case "advise":
		o.Title = "Metadata prompt"
		o.Note, e = guard.AdvicePrompt(d)
		return o, e
	case "policy-diff":
		active := guard.Propose(d)
		b, _, e := workspaceRead(s.root, activeFile)
		if e != nil {
			return o, e
		}
		if b != nil {
			active, e = guard.DecodePolicy(bytes.NewReader(b))
			if e != nil {
				return o, e
			}
		}
		o.Title = "Changes from the project policy"
		o.Note = "These changes affect your draft. The project keeps its current rules until you apply it."
		for _, v := range guard.PolicyDiff(active, p) {
			detail := fmt.Sprintf("%s → %s", policyValueSummary(v.Before), policyValueSummary(v.After))
			for _, change := range []struct {
				name string
				ids  []string
			}{{"Added", v.Added}, {"Edited", v.Modified}, {"Removed", v.Removed}} {
				if n := len(change.ids); n > 0 {
					detail += " · " + change.name + " " + strings.Join(change.ids[:min(n, 6)], ", ")
					if n > 6 {
						detail += fmt.Sprintf(" and %d more", n-6)
					}
				}
			}
			o.add(strings.ReplaceAll(v.Section, "_", " "), detail)
		}

		return o, nil
	}
	if len(p.Analysis.Plugins) > 0 {
		return o, fmt.Errorf("this draft uses an executable parser. Use the trusted CLI for this analysis")
	}
	if len(p.Analysis.Languages) == 0 {
		p.Analysis.Languages = guard.DeepProposal(snap, d).Analysis.Languages
		o.Note = "Using detected source languages for this read-only analysis."
	}
	idx := guard.BuildIndex(ctx, snap, p)
	if len(idx.Errors) > 0 {
		return o, fmt.Errorf("analysis incomplete at %s: %s", idx.Errors[0].Path, idx.Errors[0].Message)
	}
	matches := func(rows []guard.MatchResult) {
		for _, m := range rows {
			o.add(m.Symbol.Name, fmt.Sprintf("%s:%d · %s", m.Symbol.File, m.Symbol.Line, m.Reason))
		}
	}
	switch q.Action {
	case "index":
		o.Title = "Symbols in this project"
		for _, v := range idx.Symbols {
			o.add(v.Name, fmt.Sprintf("%s:%d · %s", v.File, v.Line, v.Kind))
		}
	case "map":
		o.Title = "Import connections"
		for _, v := range idx.Links {
			target := v.To
			if target == "" {
				target = v.Specifier
			}
			o.add(v.From+" → "+target, v.Status)
		}
	case "templates":
		o.Title = "Suggested layouts"
		for _, v := range guard.Templates(snap, d, idx).Templates {
			o.add(v.Name, strings.Join(v.Evidence, " · ")+"\n"+strings.Join(v.SuggestedOrganization, " · "))
		}
	case "plan", "similar", "semantic":
		if strings.TrimSpace(q.Query) == "" {
			return o, fmt.Errorf("describe your change or enter a search phrase")
		}
		if q.Action == "plan" {
			o.Title = "Change plan"
			v := guard.MakePlan(p, idx, q.Query)
			matches(v.Reuse)
			for _, path := range v.RelatedFiles {
				o.add(path, "Related file")
			}
			for _, r := range v.Restrictions {
				o.add(r, "Protected path")
			}
			for _, r := range v.Standards {
				o.add(r.Instruction, r.ID)
			}
			for _, r := range v.ValidationChecks {
				o.add(r.Description, "Independent test · "+r.ID)
			}
		} else if q.Action == "similar" {
			o.Title = "Matching symbols"
			matches(idx.Search(q.Query, 25))
		} else {
			o.Title = "Semantic matches"
			v, e := lm.Similar(ctx, snap, idx, q.Query, false, 24)
			if e != nil {
				return o, e
			}
			matches(v)
		}
	case "impact":
		if _, ok := snap.Files[q.File]; !ok {
			return o, fmt.Errorf("choose a checked file inside this project")
		}
		o.Title = "Files affected by " + q.File
		for _, v := range idx.Impact(q.File) {
			o.add(v, "Depends on the selected file")
		}
	case "duplicates", "semantic-duplicates":
		if q.Minimum < 1 {
			return o, fmt.Errorf("choose a positive minimum syntax size")
		}
		var dups guard.DuplicateReport
		if q.Action == "duplicates" {
			dups = guard.StructuralDuplicates(idx, q.Minimum, 100)
		} else {
			if !q.IncludeCode {
				return o, fmt.Errorf("explicit consent to send bounded code snippets is required")
			}
			dups, e = lm.SemanticDuplicates(ctx, snap, idx, q.Minimum, 24, 0.85)
			if e != nil {
				return o, e
			}
		}
		o.Title = "Possible duplicates"
		o.Note = dups.Note
		for _, v := range dups.Pairs {
			o.add(v.Left.Name+" ↔ "+v.Right.Name, fmt.Sprintf("%s:%d and %s:%d", v.Left.File, v.Left.Line, v.Right.File, v.Right.Line))
		}
	case "brain":
		rep, e := lm.Advise(ctx, snap, p, idx, d)
		if e != nil {
			return o, e
		}
		o.Title = "Architecture advice for review"
		o.Note = rep.Summary
		for _, v := range rep.Suggestions {
			o.add(v.Title, v.Rationale+" · "+strings.Join(v.Evidence, ", "))
		}
		for _, v := range rep.Uncertainty {
			o.add("Uncertainty", v)
		}
	}
	return o, nil
}

func policyValueSummary(raw []byte) string {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return "Unknown"
	}
	switch x := v.(type) {
	case nil:
		return "None set"
	case []any:
		if len(x) == 1 {
			return "1 entry"
		}
		return fmt.Sprintf("%d entries", len(x))
	case map[string]any:
		if len(x) == 1 {
			return "1 setting"
		}
		return fmt.Sprintf("%d settings", len(x))
	default:
		return fmt.Sprint(x)
	}
}

func (s *liveStudio) workbenchGit(p guard.Policy, q studioToolRequest) (o studioToolOutput, err error) {
	if !s.git {
		return o, fmt.Errorf("open a Git project to compare revisions")
	}
	if len(p.Analysis.Plugins) > 0 {
		return o, fmt.Errorf("executable parsers require the trusted CLI")
	}
	if q.Mode != "worktree" && q.Mode != "staged" && q.Mode != "commit" {
		return o, fmt.Errorf("choose working files, staged files or a commit")
	}
	base, e := guard.Resolve(s.root, q.Base)
	if e != nil || q.Base == "" {
		return o, fmt.Errorf("choose an existing base commit or branch")
	}
	head := ""
	if q.Mode == "commit" {
		if q.Head == "" {
			return o, fmt.Errorf("choose a candidate commit")
		}
		head, e = guard.Resolve(s.root, q.Head)
		if e != nil {
			return o, fmt.Errorf("candidate commit was not found")
		}
	}
	a, e := guard.NewSnapshot(s.root, "commit", base, true)
	if e != nil {
		return o, e
	}
	defer a.Close()
	b, e := guard.NewSnapshot(s.root, q.Mode, head, true)
	if e != nil {
		return o, e
	}
	defer b.Close()
	changed, e := guard.Changes(b, a, base, true)
	if e != nil {
		return o, e
	}
	rep := guard.Run(p, b, a, changed, guard.Options{BaseRef: base, Today: time.Now().UTC()})
	o.Title = fmt.Sprintf("%d errors · %d warnings · %d changed files", rep.Errors, rep.Warnings, len(changed))
	target := map[string]string{"worktree": "Working files", "staged": "Staged files", "commit": "Commit " + head}[q.Mode]
	o.Note = fmt.Sprintf("%s compared with %s using the editor draft. %d independent tests pending. Final delivery checks the approved policy.", target, base, len(rep.PendingChecks))
	if !completePreview(rep) {
		o.Note = "Analysis incomplete. " + o.Note
	}
	for _, d := range rep.Diagnostics {
		status := d.Severity
		if d.Suppressed != "" {
			status = "Waived"
		}
		o.add(d.Rule+" · "+d.Path, status+" · "+d.Message)
	}
	return o, nil
}
