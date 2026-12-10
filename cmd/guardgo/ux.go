package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type packFlags []string

func (p *packFlags) String() string     { return strings.Join(*p, ",") }
func (p *packFlags) Set(s string) error { *p = append(*p, s); return nil }

func uxCommand(args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	rootArg := f.String("root", ".", "repository root")
	cfg := f.String("config", ".guardgo.json", "policy path")
	refArg := f.String("policy-ref", "", "trusted policy commit/ref (scaffold, explain, doctor, studio, policy-diff, simulate)")
	headArg := f.String("head", "", "exact commit to inspect (simulate requires Git; default HEAD)")
	format := f.String("format", "text", "text or json")
	from := f.String("from", "", "old policy file (policy-diff, simulate); read from --policy-ref if supplied")
	failOnChange := f.Bool("fail-on-change", false, "exit 1 for any decoded-policy change (policy-diff/simulate only)")
	to := f.String("to", "", "proposed policy file (policy-diff, simulate)")
	withResults := f.Bool("with-results", false, "include a static result snapshot in standalone Studio HTML")
	serve := f.Bool("serve", false, "serve interactive Studio on loopback and print its URL")
	openPage := f.Bool("open", false, "open the local Policy Studio in your default browser")
	view := f.String("view", "", "starting view for live Studio: overview, structure, workbench or flow")
	output := f.String("out", "", "new output file for onboard, studio or tui (never overwrite)")
	lab := f.String("manifest", "", "rule lab manifest JSON; fixtures relative to its directory")
	rule := f.String("rule", "", "standard ID, component ID, check ID (explain)")
	contract := f.String("contract", "", "component contract ID (scaffold)")
	component := f.String("component", "", "new or existing repository-relative component root")
	deep := f.Bool("deep", true, "enable native language analysis in onboarding draft")
	var packs packFlags
	f.Var(&packs, "pack", "explicit builtin:<name> or file to compose (onboard; repeatable)")
	if e := f.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if (cmd == "simulate" || cmd == "policy-diff") && f.NArg() == 1 && *to == "" {
		*to = f.Arg(0)
	} else if f.NArg() != 0 {
		return fail(fmt.Errorf("unexpected positional arguments"))
	}
	if cmd == "studio" && *format == "json" {
		return fail(fmt.Errorf("studio renders HTML, not JSON"))
	}
	if *view != "" && (cmd != "studio" || (*view != "overview" && *view != "structure" && *view != "workbench" && *view != "flow")) {
		return fail(fmt.Errorf("--view is for Studio; choose overview, structure, workbench or flow"))
	}
	if *format != "text" && *format != "json" && !(cmd == "studio" && *format == "html") {
		return fail(fmt.Errorf("format must be text or json"))
	}
	if *output != "" && cmd != "onboard" && cmd != "tui" && cmd != "studio" || *openPage && cmd != "studio" || len(packs) > 0 && cmd != "onboard" {
		return fail(fmt.Errorf("--out requires onboard, studio or tui; --open requires studio; --pack requires onboard"))
	}
	if *refArg != "" && !strings.Contains("|doctor|scaffold|explain|studio|tui|policy-diff|simulate|", "|"+cmd+"|") {
		return fail(fmt.Errorf("--policy-ref unsupported for %s", cmd))
	}
	if *failOnChange && cmd != "policy-diff" && cmd != "simulate" {
		return fail(fmt.Errorf("--fail-on-change is only for policy-diff/simulate"))
	}
	if *headArg != "" && (cmd == "policy-diff" || cmd == "rule-lab") {
		return fail(fmt.Errorf("--head unsupported for %s", cmd))
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	emit := func(v any) int {
		if e := enc.Encode(v); e != nil {
			return fail(e)
		}
		return 0
	}
	if *withResults && cmd != "studio" {
		return fail(fmt.Errorf("--with-results is for studio"))
	}
	if *serve && cmd != "studio" {
		return fail(fmt.Errorf("--serve is for studio"))
	}
	var root string
	var inGit bool
	var e error
	if cmd == "studio" {
		writable := !*withResults && *output == "" && *refArg == "" && *headArg == "" && *cfg == activeFile && *format == "text"
		if *serve && !writable {
			return fail(fmt.Errorf("--serve uses the working directory and its project policy; omit snapshot, output and config options"))
		}
		dst, _ := out.(*os.File)
		terminal := dst != nil && term.IsTerminal(int(dst.Fd()))
		live := writable && (*serve || *openPage || terminal)
		if *view != "" && !live {
			return fail(fmt.Errorf("--view requires live Studio; use --open or --serve without snapshot or output options"))
		}
		if live {
			if e := serveStudio(*rootArg, *view, *openPage || (!*serve && terminal), out, errOut); e != nil {
				return fail(e)
			}
			return 0
		}
		root, inGit, e = studioProjectRoot(*rootArg)
	} else {
		root, inGit, e = projectRoot(*rootArg)
	}
	if e != nil {
		return fail(e)
	}
	local := func(p string) string {
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(root, p)
	}
	load := func(file string) (guard.Policy, []byte, error) {
		raw, e := os.ReadFile(local(file))
		if e != nil {
			return guard.Policy{}, nil, e
		}
		p, e := guard.DecodePolicy(strings.NewReader(string(raw)))
		return p, raw, e
	}
	if cmd == "policy-diff" || cmd == "simulate" {
		if *from == "" {
			*from = activeFile
		}
		if *to == "" {
			*to = draftFile
		}
		var a guard.Policy
		var ar []byte
		approvedRef := ""
		if *refArg != "" {
			if !inGit {
				return fail(fmt.Errorf("Git required for --policy-ref"))
			}
			approvedRef, e = guard.Resolve(root, *refArg)
			if e != nil {
				return fail(e)
			}
			s, e := guard.NewSnapshot(root, "commit", approvedRef, true)
			if e != nil {
				return fail(e)
			}
			defer s.Close()
			ar, e = s.Read(filepath.ToSlash(*from))
			if e != nil {
				return fail(e)
			}
			a, e = guard.DecodePolicy(strings.NewReader(string(ar)))
			if e != nil {
				return fail(e)
			}
		} else {
			a, ar, e = load(*from)
			if e != nil {
				return fail(e)
			}
		}
		b, br, e := load(*to)
		if e != nil {
			return fail(e)
		}
		delta := guard.PolicyDiff(a, b)
		type comparison struct {
			FromSHA        string                 `json:"from_sha256"`
			FromRef        string                 `json:"from_policy_ref,omitempty"`
			ToSHA          string                 `json:"to_sha256"`
			Changes        []guard.PolicyDelta    `json:"changes"`
			ReviewRequired bool                   `json:"review_required"`
			Commit         string                 `json:"commit,omitempty"`
			Before         *guard.Report          `json:"before,omitempty"`
			After          *guard.Report          `json:"after,omitempty"`
			Findings       *guard.DiagnosticDelta `json:"findings,omitempty"`
			Note           string                 `json:"note"`
		}
		r := comparison{FromRef: approvedRef, FromSHA: guard.SHA256(ar), ToSHA: guard.SHA256(br), Changes: delta, ReviewRequired: len(delta) > 0, Note: "Review aid only; no policy is activated or approved."}
		if cmd == "simulate" {
			if !inGit {
				return fail(fmt.Errorf("simulate requires Git and an immutable commit"))
			}
			if len(a.Analysis.Plugins)+len(b.Analysis.Plugins) > 0 {
				return fail(fmt.Errorf("simulation refuses executable analysis plugins"))
			}
			ref := *headArg
			if ref == "" {
				ref = "HEAD"
			}
			r.Commit, e = guard.Resolve(root, ref)
			if e != nil {
				return fail(e)
			}
			s, e := guard.NewSnapshot(root, "commit", r.Commit, true)
			if e != nil {
				return fail(e)
			}
			defer s.Close()
			today := time.Now().UTC()
			ra := guard.Run(a, s, nil, map[string]bool{}, guard.Options{StaticOnly: true, Today: today})
			rb := guard.Run(b, s, nil, map[string]bool{}, guard.Options{StaticOnly: true, Today: today})
			ra.Index = nil
			rb.Index = nil
			r.Before = &ra
			r.After = &rb
			findings := guard.CompareFindings(ra.Diagnostics, rb.Diagnostics)
			r.Findings = &findings
			r.Note = "Same immutable candidate, static-only, no baseline or external checks. Findings removed by policy changes are NOT code fixes. Review all changes before approval."
		}
		if *format == "json" {
			if c := emit(r); c != 0 {
				return c
			}
		} else {
			fmt.Fprintf(out, "GoGuardian policy review\nFrom %s\nTo   %s\n\n", r.FromSHA, r.ToSHA)
			if r.FromRef != "" {
				fmt.Fprintln(out, "Approved comparison source:", r.FromRef)
			} else {
				fmt.Fprintln(out, "Both policy files are local; no independently pinned baseline.")
			}
			if len(delta) == 0 {
				fmt.Fprintln(out, "No decoded-policy section changes.")
			} else {
				for _, d := range delta {
					fmt.Fprintf(out, "REVIEW %s\n", d.Section)
					if len(d.Added) > 0 {
						fmt.Fprintln(out, "  Added:", strings.Join(d.Added, ", "))
					}
					if len(d.Removed) > 0 {
						fmt.Fprintln(out, "  Removed:", strings.Join(d.Removed, ", "))
					}
					if len(d.Modified) > 0 {
						fmt.Fprintln(out, "  Modified:", strings.Join(d.Modified, ", "))
					}
					fmt.Fprintf(out, "  Before: %s\n  After:  %s\n", d.Before, d.After)
				}
			}
			if r.Findings != nil {
				fmt.Fprintf(out, "\nCommit %s\nBefore: %d errors, %d warnings, %d waived\nAfter:  %d errors, %d warnings, %d waived\n%d introduced | %d removed | %d unchanged findings\n", r.Commit, r.Before.Errors, r.Before.Warnings, r.Before.Suppressed, r.After.Errors, r.After.Warnings, r.After.Suppressed, len(r.Findings.Introduced), len(r.Findings.Resolved), r.Findings.Unchanged)
				for _, d := range r.Findings.Introduced {
					fmt.Fprintf(out, "  + %s %s:%d %s\n", d.Rule, d.Path, d.Line, d.Message)
				}
				for _, d := range r.Findings.Resolved {
					fmt.Fprintf(out, "  - %s %s:%d %s\n", d.Rule, d.Path, d.Line, d.Message)
				}
			}
			fmt.Fprintln(out, "\n"+r.Note)
		}
		if r.Findings != nil {
			for _, rep := range []*guard.Report{r.Before, r.After} {
				for _, d := range rep.Diagnostics {
					if strings.HasPrefix(d.Rule, "SYS.") {
						fmt.Fprintln(errOut, "Analysis incomplete: SYS.* diagnostic; do not approve based on simulation.")
						return 2
					}
				}
			}
		}
		if *failOnChange && len(delta) > 0 {
			return 1
		}
		return 0
	}
	var trust *guard.Snapshot
	policyCommit := ""
	if *refArg != "" {
		if !inGit {
			return fail(fmt.Errorf("Git required for --policy-ref"))
		}
		policyCommit, e = guard.Resolve(root, *refArg)
		if e != nil {
			return fail(e)
		}
		trust, e = guard.NewSnapshot(root, "commit", policyCommit, true)
		if e != nil {
			return fail(e)
		}
		defer trust.Close()
	}
	readPolicy := func() (guard.Policy, []byte, error) {
		if trust == nil {
			return load(*cfg)
		}
		raw, e := trust.Read(filepath.ToSlash(*cfg))
		if e != nil {
			return guard.Policy{}, nil, e
		}
		p, e := guard.DecodePolicy(strings.NewReader(string(raw)))
		return p, raw, e
	}
	if cmd == "rule-lab" {
		if *lab == "" {
			return fail(fmt.Errorf("--manifest required"))
		}
		p, _, e := readPolicy()
		if e != nil {
			return fail(e)
		}
		manifestFile := local(*lab)
		raw, e := os.ReadFile(manifestFile)
		if e != nil {
			return fail(e)
		}
		m, e := guard.DecodeLab(raw)
		if e != nil {
			return fail(e)
		}
		results, e := guard.RunLab(filepath.Dir(manifestFile), p, m)
		if e != nil {
			return fail(e)
		}
		ok := true
		for _, r := range results {
			ok = ok && r.Passed
		}
		coverage := guard.EvaluateLabCoverage(m, results)
		for _, v := range coverage {
			ok = ok && v.Covered
		}
		if *format == "json" {
			if c := emit(map[string]any{"pass": ok, "cases": results, "coverage": coverage, "note": "Static fixture checks only; no external validation commands run."}); c != 0 {
				return c
			}
		} else {
			for _, r := range results {
				label := "PASS"
				if !r.Passed {
					label = "FAIL"
				}
				fmt.Fprintf(out, "%s %s — expected %v, actual %v %s\n", label, r.Name, r.Expected, r.Actual, r.Error)
				if !r.Passed {
					for _, d := range r.Diagnostics {
						fmt.Fprintf(out, "  %s %s:%d %s\n", d.Rule, d.Path, d.Line, d.Message)
					}
				}
			}
			for _, v := range coverage {
				label := "COVERED"
				if !v.Covered {
					label = "GAP"
				}
				fmt.Fprintf(out, "%s %s — positive: %v; negative: %v\n", label, v.Rule, v.Positive, v.Negative)
			}
			fmt.Fprintln(out, "Rule lab checks static fixture behavior, not project acceptance.")
		}
		if !ok {
			return 1
		}
		return 0
	}
	kind, head := "worktree", ""
	if *headArg != "" {
		if !inGit {
			return fail(fmt.Errorf("Git required for --head"))
		}
		kind = "commit"
		head, e = guard.Resolve(root, *headArg)
		if e != nil {
			return fail(e)
		}
	}
	s, e := guard.NewSnapshot(root, kind, head, inGit)
	if e != nil {
		return fail(e)
	}
	defer s.Close()
	d := guard.Discover(s)
	if cmd == "onboard" {
		p := guard.Propose(d)
		if *deep {
			p = guard.DeepProposal(s, d)
		}
		selected := []guard.RulePack{}
		for _, name := range packs {
			var pack guard.RulePack
			var e error
			if strings.HasPrefix(name, "builtin:") {
				pack, e = guard.BuiltinPack(strings.TrimPrefix(name, "builtin:"))
			} else {
				var b []byte
				b, e = os.ReadFile(local(name))
				if e == nil {
					pack, e = guard.DecodePack(b)
				}
			}
			if e != nil {
				return fail(e)
			}
			selected = append(selected, pack)
		}
		p, e = guard.ComposePolicy(p, selected)
		if e != nil {
			return fail(e)
		}
		recommend := guard.RecommendPacks(d)
		ready := guard.Readiness(root, p)
		if *output != "" {
			b, e := json.MarshalIndent(p, "", "  ")
			if e != nil {
				return fail(e)
			}
			if e = writeNew(local(*output), append(b, '\n')); e != nil {
				return fail(e)
			}
		}
		if *format == "json" {
			return emit(map[string]any{"inventory": d, "recommendations": recommend, "selected_packs": packs, "draft_policy": p, "readiness": ready, "draft_written": *output, "approved": false, "note": "Review scopes and policy before adoption; no hooks installed or repository code executed."})
		}
		fmt.Fprintf(out, "GoGuardian onboarding · %s\n\n", d.Project)
		fmt.Fprintf(out, "Observed source: %v\nFrameworks: %s\nTest files: %d\n\nRecommended packs (not activated):\n", d.Languages, strings.Join(d.Frameworks, ", "), d.TestFiles)
		for _, r := range recommend {
			fmt.Fprintf(out, "  %s — %s\n    %s\n", r.Name, strings.Join(r.Evidence, "; "), r.Note)
		}
		if len(recommend) == 0 {
			fmt.Fprintln(out, "  No stack-specific preset recommendation. Generic governance remains available.")
		}
		fmt.Fprintf(out, "\nSelected packs: %s\nDraft: %d standards, %d component contracts, %d validation commands\n", strings.Join(packs, ", "), len(p.Standards), len(p.Components), len(p.ValidationChecks))
		for _, r := range ready {
			label := "READY"
			if !r.Ready {
				label = "CHECK"
			}
			fmt.Fprintf(out, "  %s %s — %s\n", label, r.ID, r.Detail)
		}
		if *output != "" {
			fmt.Fprintln(out, "\nDraft written:", local(*output))
		} else {
			fmt.Fprintln(out, "\nUse --out draft.guardgo.json to write the reviewable draft (no overwrite).")
		}
		fmt.Fprintln(out, "Next: customize scopes, run policy-diff/simulate or review --static-only, then approve and commit separately.")
		return 0
	}
	p, raw, e := readPolicy()
	if cmd == "studio" || cmd == "tui" {
		source, sha := "Working-tree policy; all edits are drafts", ""
		if e != nil {
			if trust != nil || !os.IsNotExist(e) {
				return fail(e)
			}
			p = guard.DeepProposal(s, d)
			if err := p.Validate(); err != nil {
				return fail(err)
			}
			source = "Discovered repository draft"
		} else {
			sha = guard.SHA256(raw)
			if trust != nil {
				source = "Pinned policy " + policyCommit + "; all edits are drafts"
			}
		}
		if cmd == "tui" {
			if *format != "text" {
				return fail(fmt.Errorf("tui requires an interactive terminal"))
			}
			target := *output
			if target == "" {
				target = "draft.guardgo.json"
				if trust == nil && *headArg == "" && *cfg == activeFile {
					target = draftFile
				}
			}
			err := runTerminal(p, d, s, root, local(target), source)
			if err != nil {
				return fail(err)
			}
			return 0
		}
		var preview *guard.Report
		if *withResults {
			if len(p.Analysis.Plugins) > 0 {
				return fail(fmt.Errorf("standalone previews cannot run executable analysis plugins"))
			}
			rep := guard.Run(p, s, nil, nil, guard.Options{StaticOnly: true})
			rep.Index = nil
			rep.Edges = nil
			rep.Packages = nil
			preview = &rep
		}
		if *openPage || *output != "" {
			var html bytes.Buffer
			if e := studioPage(&html, p, d, source, sha, nil, preview); e != nil {
				return fail(e)
			}
			var name string
			if *output == "" {
				dir, err := os.MkdirTemp("", "guardgo-studio-")
				if err != nil {
					return fail(err)
				}
				name = filepath.Join(dir, "studio.html")
			} else {
				name = local(*output)
			}
			if e := writeNew(name, html.Bytes()); e != nil {
				return fail(e)
			}
			fmt.Fprintln(out, name)
			if *openPage {
				if err := openBrowser(name); err != nil {
					return fail(err)
				}
			}
			return 0
		}
		if e := studioPage(out, p, d, source, sha, nil, preview); e != nil {
			return fail(e)
		}
		return 0
	}
	if e != nil {
		return fail(e)
	}
	if cmd == "doctor" {
		results := guard.Readiness(root, p)
		ok := true
		for _, r := range results {
			ok = ok && r.Ready
		}
		if *format == "json" {
			if c := emit(map[string]any{"ready": ok, "project": p.Project, "policy_sha256": guard.SHA256(raw), "policy_ref": policyCommit, "tools": results, "note": "Path presence only; no tool, plugin or test executed. Independent isolation and trust still required."}); c != 0 {
				return c
			}
		} else {
			fmt.Fprintf(out, "GoGuardian doctor · %s\n", p.Project)
			for _, r := range results {
				label := "READY"
				if !r.Ready {
					label = "MISSING / REVIEW"
				}
				fmt.Fprintf(out, "  %s %s — %s\n", label, r.ID, r.Detail)
			}
			fmt.Fprintln(out, "Path presence only. This is not a successful validation run.")
		}
		if !ok {
			return 1
		}
		return 0
	}
	if cmd == "scaffold" {
		if *contract == "" || *component == "" {
			return fail(fmt.Errorf("--contract and --component required"))
		}
		r, e := guard.Scaffold(p, s, *contract, *component)
		if e != nil {
			return fail(e)
		}
		if *format == "json" {
			if c := emit(r); c != 0 {
				return c
			}
		} else {
			fmt.Fprintf(out, "Component blueprint · %s\nContract: %s | name allowed: %v\n", r.Component, r.Contract, r.NameOK)
			for _, v := range r.Requirements {
				status := "MISSING"
				if !v.ConditionMet {
					status = "CONDITIONAL"
				} else if len(v.Existing) >= v.Min && (v.Max == nil || len(v.Existing) <= *v.Max) {
					status = "PRESENT"
				}
				fmt.Fprintf(out, "  %s %s: %s (minimum %d, non-empty %v)\n", status, v.ID, strings.Join(v.Alternatives, " OR "), v.Min, v.NonEmpty)
				if len(v.ConditionalOn) > 0 {
					fmt.Fprintln(out, "    When:", strings.Join(v.ConditionalOn, ", "))
				}
				if len(v.Existing) > 0 {
					fmt.Fprintln(out, "    Found:", strings.Join(v.Existing, ", "))
				}
			}
			fmt.Fprintf(out, "Allowed: %v\nForbidden: %v\nIsolate imports: %v\nShared imports: %v\n", r.Allowed, r.Forbidden, r.IsolateImports, r.SharedImports)
			for _, v := range r.Content {
				fmt.Fprintf(out, "Content %s: %v; require %v; forbid %v\n", v.ID, v.Paths, v.RequireRegex, v.ForbidRegex)
			}
			fmt.Fprintln(out, r.Note)
		}
		if !r.NameOK {
			return 1
		}
		return 0
	}
	if cmd == "explain" {
		if *rule == "" {
			return fail(fmt.Errorf("--rule required"))
		}
		matches := []map[string]any{}
		for _, v := range p.Standards {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "standard", "definition": v})
			}
		}
		for _, v := range p.Components {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "component", "definition": v})
			}
		}
		for _, v := range p.ValidationChecks {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "validation-check", "definition": v})
			}
		}
		for _, v := range p.FileRules {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "file-rule", "definition": v})
			}
		}
		for _, v := range p.TextRules {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "text-rule", "definition": v})
			}
		}
		for _, v := range p.NewTextRules {
			if v.ID == *rule {
				matches = append(matches, map[string]any{"kind": "new-text-rule", "definition": v})
			}
		}
		if len(matches) == 0 {
			return fail(fmt.Errorf("no configured rule named %q; built-in diagnostic families are documented in docs/RULES.md", *rule))
		}
		return emit(map[string]any{"rule": *rule, "policy_sha256": guard.SHA256(raw), "policy_ref": policyCommit, "matches": matches})
	}
	return fail(fmt.Errorf("unknown UX command %q", cmd))
}
