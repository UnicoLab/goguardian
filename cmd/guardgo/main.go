package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/UnicoLab/goguardian/internal/guard"
)

const version = "1.2.0"

// Local builds may identify themselves without changing the public release
// used by generated CI workflows.
var buildSuffix string

func displayVersion() string { return version + buildSuffix }

const starter = `{
  "version": 1,
  "project": "my-project",
  "ignore": ["**/vendor/**", "**/node_modules/**", "**/.next/**", "**/dist/**"],
  "protected_paths": [".guardgo.json", ".guardgo-baseline.json", ".github/workflows/**", ".claude/settings.json", ".codex/hooks.json", "AGENTS.md", "CLAUDE.md", "scripts/guardgo-*"],
  "protected_test_paths": ["**/*.test.ts", "**/*.test.tsx", "**/*.spec.ts", "**/*.spec.tsx"],
  "dependency_files": ["**/go.mod", "**/go.sum", "**/go.work", "**/go.work.sum", "**/package.json", "**/package-lock.json", "**/pnpm-lock.yaml", "**/yarn.lock"],
  "go": {"forbid_cgo": true, "protect_existing_tests": true, "forbid_test_skips": true, "forbid_new_suppressions": true},
  "quality": {"max_file_lines": 500, "max_function_lines": 80, "max_complexity": 15, "severity": "warning"}
}
`

type baseline struct {
	Version int            `json:"version"`
	Counts  map[string]int `json:"counts"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
func run(args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		if len(args) < 2 || args[1] != "all" {
			fmt.Fprintln(out, `GoGuardian · project rules for the current directory

  guardgo check           Check the project and show findings
  guardgo setup           Save a project policy (add --ci for GitHub Actions)
  guardgo studio          Design rules, test changes and save in your browser
  guardgo report          Save a named HTML report (add --open to view)
  guardgo import FILE     Load a YAML or JSON policy as a draft
  guardgo simulate        Compare your saved draft with the active rules on HEAD
  guardgo apply           Use the saved draft as the project policy
  guardgo delivery        Trace the agent delivery gate for this commit and PR
  guardgo tui             Open the keyboard-driven editor

Use guardgo help all for the full command list or guardgo COMMAND --help for options.`)
			return 0
		}
		fmt.Fprintln(out, `GuardGo — deterministic architecture and engineering checks
Usage: guardgo check|map|baseline|init|inspect|propose|advise|index|plan|impact|similar|brain|accept|attest|keygen|mcp|agent-hook|version [flags]
  check      Validate source and changes; 0=pass, 1=violations, 2=tool/config error
  review     Check with a maintainer-ready Markdown report (or HTML/SARIF)
  onboard    Discover repository, recommend packs, emit an unapproved draft
  studio     Generate a guided offline policy editor (HTML)
  tui        Open the interactive terminal policy workspace
  doctor     Check parser/tool availability without executing repository code
  policy-diff Compare policy sections and rule IDs (review required)
  simulate   Compare two policies on the same immutable Git commit
  rule-lab   Test static rules on good/bad fixtures, exact finding counts
  scaffold   Plan a new component from an approved contract (read-only)
  explain    Show a configured standard, component or validation check
  map        Print package dependency map (JSON or text)
  baseline   Record explicitly eligible existing static violations; never overwrites
  init       Create starter .guardgo.json; use --auto to discover and propose
  inspect    Discover languages, frameworks, manifests, tests and Go import evidence
  propose    Print a conservative repository-specific JSON policy (review before use)
  advise     Print a metadata-only prompt for a local SLM/LLM
  agent-hook Read a Stop/PostToolUse JSON event; report failures with hook semantics
  packs      List built-in reviewable rule packs
  pack       Export one built-in pack (--name)
  compose    Compose additive reusable rule packs into a reviewable policy
  validate-policy  Validate config schema and cross-rule references
  standards  Render engineering guidelines from selected policy (--file optional)
  validation-plan  List mandatory external validation checks
  run-checks Execute trusted checks on exact commit (external isolation required)
  templates  Evidence-based repository organization and policy candidates
  duplicates Normalized AST or local embedding duplicate candidates
  index      Native AST symbol and import index
  plan       Pre-implementation advice, existing symbols and impacted files
  impact     Transitive reverse dependency search
  similar    Lexical or local embedding-based reuse search
  models     List installed models on a local Ollama or OpenAI-compatible server
  brain      Get reviewable architecture advice from a local model
  accept     Trusted task scope + architecture + signed test evidence gate
  attest     Sign independent test results for exact base/head/task
  keygen     Create Ed25519 signing key (private file, public stdout)
  mcp        Read-only MCP stdio server bound to one repository
  preflight  Check an intended edit against trusted path restrictions
  pre-edit-hook   Read a supported PreToolUse edit event and deny protected paths
  release-sign / release-verify   Sign and verify a release checksum manifest
  version    Print version
Run guardgo check --help for snapshot and policy options.`)
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintln(out, displayVersion())
		return 0
	}
	if args[0] == "agent-hook" {
		return agentHook(args[1:], os.Stdin, out, errOut)
	}
	cmd := args[0]
	isReview := cmd == "review"
	if isReview {
		cmd = "check"
	}
	switch cmd {
	case "delivery":
		return deliveryCommand(args[1:], out, errOut)
	case "setup", "ci", "import", "report", "apply":
		return everyday(args, out, errOut)
	case "onboard", "studio", "tui", "doctor", "policy-diff", "simulate", "rule-lab", "scaffold", "explain":
		return uxCommand(args, out, errOut)
	case "packs", "pack", "compose", "validate-policy":
		return policyCommand(args, out, errOut)
	case "standards", "validation-plan", "run-checks", "index", "templates", "duplicates", "plan", "impact", "similar", "brain", "models", "accept", "attest", "keygen":
		return advanced(args, out, errOut)
	case "preflight", "pre-edit-hook":
		return preflightCommand(args[1:], os.Stdin, out, errOut, cmd == "pre-edit-hook")
	case "release-sign", "release-verify":
		return releaseCommand(args, out, errOut)
	case "mcp":
		return mcpCommand(args[1:], os.Stdin, out, errOut)
	}
	if cmd != "check" && cmd != "map" && cmd != "baseline" && cmd != "init" && cmd != "inspect" && cmd != "propose" && cmd != "advise" {
		return fail(fmt.Errorf("unknown command %q", cmd))
	}
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	rootArg := f.String("root", ".", "repository root (auto-detect Git root)")
	cfg := f.String("config", ".guardgo.json", "policy path (relative to root, or absolute)")
	policyRef := f.String("policy-ref", "", "read policy and optional baseline from this trusted Git commit")
	baseArg := f.String("base", "", "comparison commit/ref (default HEAD; use none to disable comparison)")
	head := f.String("head", "", "inspect exact Git commit, not working tree")
	staged := f.Bool("staged", false, "inspect the Git index, not working tree")
	changedOnly := f.Bool("changed", false, "only report changed-file static violations and impacted package violations")
	defaultFormat := "text"
	if isReview {
		defaultFormat = "markdown"
	}
	format := f.String("format", defaultFormat, "text, json, markdown, html or sarif (check/review)")
	baselinePath := f.String("baseline", "", "optional baseline path (must exist; same trust source as policy)")
	auto := f.Bool("auto", false, "discover repository and create conservative policy (init only)")
	deep := f.Bool("deep", false, "enable native language adapters in discovery/proposed policy")
	output := f.String("out", ".guardgo-baseline.json", "output path for baseline command")
	staticOnly := f.Bool("static-only", false, "audit static rules only; disables change-integrity checks (not for enforcement)")
	warnings := f.Bool("warnings-as-errors", false, "fail on unsuppressed warnings")
	if e := f.Parse(args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if f.NArg() == 1 && cmd == "check" && *rootArg == "." {
		*rootArg = f.Arg(0)
	} else if f.NArg() != 0 {
		return fail(fmt.Errorf("unexpected positional arguments: %v", f.Args()))
	}
	if *format != "text" && *format != "json" && !(cmd == "check" && (*format == "markdown" || *format == "html" || *format == "sarif")) {
		return fail(fmt.Errorf("unsupported format for %s", cmd))
	}
	root, inGit, e := projectRoot(*rootArg)
	if e != nil {
		return fail(e)
	}
	localPath := func(p string) string {
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(root, p)
	}
	if cmd == "init" && !*auto {
		if e := writeNew(localPath(*cfg), []byte(starter)); e != nil {
			return fail(e)
		}
		fmt.Fprintln(out, "Created", localPath(*cfg), "— review before committing.")
		return 0
	}
	if *staged && *head != "" {
		return fail(fmt.Errorf("--staged and --head are mutually exclusive"))
	}
	if *head != "" && *baseArg == "" && cmd == "check" {
		return fail(fmt.Errorf("--head requires an explicit --base (or --base none)"))
	}
	if !inGit && (*staged || *head != "" || *changedOnly || *policyRef != "" || (*baseArg != "" && *baseArg != "none")) {
		return fail(fmt.Errorf("snapshot/comparison options require a Git repository"))
	}
	kind, headRef := "worktree", ""
	if *staged {
		kind = "staged"
	}
	if *head != "" {
		kind = "commit"
		headRef, e = guard.Resolve(root, *head)
		if e != nil {
			return fail(e)
		}
	}
	now, e := guard.NewSnapshot(root, kind, headRef, inGit)
	if e != nil {
		return fail(e)
	}
	defer now.Close()
	if cmd == "inspect" || cmd == "propose" || cmd == "advise" || cmd == "init" {
		d := guard.Discover(now)
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		switch cmd {
		case "inspect":
			if *deep {
				p := guard.DeepProposal(now, d)
				idx := guard.BuildIndex(context.Background(), now, p)
				if e := enc.Encode(map[string]any{"inventory": d, "index": idx, "draft_policy": p}); e != nil {
					return fail(e)
				}
				if len(idx.Errors) > 0 {
					return 2
				}
				return 0
			}
			if e := enc.Encode(d); e != nil {
				return fail(e)
			}
		case "propose":
			p := guard.Propose(d)
			if *deep {
				p = guard.DeepProposal(now, d)
			}
			if e := p.Validate(); e != nil {
				return fail(e)
			}
			if e := enc.Encode(p); e != nil {
				return fail(e)
			}
		case "advise":
			prompt, e := guard.AdvicePrompt(d)
			if e != nil {
				return fail(e)
			}
			fmt.Fprint(out, prompt)
		case "init":
			if kind != "worktree" {
				return fail(fmt.Errorf("init --auto requires working tree"))
			}
			p := guard.Propose(d)
			if *deep {
				p = guard.DeepProposal(now, d)
			}
			if e := p.Validate(); e != nil {
				return fail(e)
			}
			raw, e := json.MarshalIndent(p, "", "  ")
			if e != nil {
				return fail(e)
			}
			if e = writeNew(localPath(*cfg), append(raw, '\n')); e != nil {
				return fail(e)
			}
			fmt.Fprintln(out, "Created", localPath(*cfg), "from discovered metadata — review before committing.")
		}
		return 0
	}
	var base *guard.Snapshot
	baseRef := ""
	if inGit && *baseArg != "none" && cmd == "check" {
		ref := *baseArg
		if ref == "" {
			ref = "HEAD"
		}
		baseRef, e = guard.Resolve(root, ref)
		if e != nil && *baseArg != "" {
			return fail(e)
		}
		if e == nil {
			base, e = guard.NewSnapshot(root, "commit", baseRef, true)
			if e != nil {
				return fail(e)
			}
			defer base.Close()
		}
	}
	var trusted *guard.Snapshot
	trustRef := ""
	if *policyRef != "" {
		ref, e := guard.Resolve(root, *policyRef)
		if e != nil {
			return fail(e)
		}
		trustRef = ref
		trusted, e = guard.NewSnapshot(root, "commit", ref, true)
		if e != nil {
			return fail(e)
		}
		defer trusted.Close()
	}
	readConfig := func(p string) ([]byte, error) {
		if trusted != nil {
			if filepath.IsAbs(p) {
				return nil, fmt.Errorf("--policy-ref requires relative policy/baseline paths")
			}
			return trusted.Read(filepath.ToSlash(p))
		}
		return os.ReadFile(localPath(p))
	}
	raw, e := readConfig(*cfg)
	explicitConfig := false
	f.Visit(func(opt *flag.Flag) {
		if opt.Name == "config" {
			explicitConfig = true
		}
	})
	if os.IsNotExist(e) && !explicitConfig && cmd == "check" && trusted == nil && kind == "worktree" && *baseArg == "" && *baselinePath == "" && !*changedOnly {
		fmt.Fprintln(errOut, "Using discovered project defaults. Run guardgo setup to save and customize them.")
		raw, e = json.Marshal(guard.Propose(guard.Discover(now)))
	}
	if e != nil {
		return fail(fmt.Errorf("policy: %w", e))
	}
	p, e := guard.DecodePolicy(bytes.NewReader(raw))
	if e != nil {
		return fail(fmt.Errorf("invalid policy: %w", e))
	}
	// The selected trusted policy/baseline files are protected even if omitted from their own policy.
	if trusted != nil {
		p.Protected = append(p.Protected, filepath.ToSlash(*cfg), ".guardgo/tasks/**", ".guardgo/keys/**")
		if *baselinePath != "" {
			p.Protected = append(p.Protected, filepath.ToSlash(*baselinePath))
		}
	}
	var counts map[string]int
	baselineSHA := ""
	if *baselinePath != "" {
		if cmd == "baseline" {
			return fail(fmt.Errorf("cannot create a baseline while applying another baseline"))
		}
		raw, e := readConfig(*baselinePath)
		if e != nil {
			return fail(fmt.Errorf("baseline: %w", e))
		}
		baselineSHA = guard.SHA256(raw)
		b, e := decodeBaseline(raw)
		if e != nil {
			return fail(e)
		}
		counts = b.Counts
	}
	changed, e := guard.Changes(now, base, baseRef, inGit)
	if e != nil {
		return fail(e)
	}
	report := guard.Run(p, now, base, changed, guard.Options{ChangedOnly: *changedOnly && cmd == "check", StaticOnly: cmd != "check" || *staticOnly, BaseRef: baseRef, Baseline: counts})
	if cmd == "baseline" {
		b := baseline{Version: 1, Counts: map[string]int{}}
		n := 0
		for _, d := range report.Diagnostics {
			if strings.HasPrefix(d.Rule, "SYS.") {
				return fail(fmt.Errorf("cannot create baseline with analysis failures: %s: %s", d.Path, d.Message))
			}
			if guard.BaselineEligible(d.Rule) && d.Suppressed == "" {
				b.Counts[d.Fingerprint]++
				n++
			}
		}
		raw, e := json.MarshalIndent(b, "", "  ")
		if e != nil {
			return fail(e)
		}
		if e = writeNew(localPath(*output), append(raw, '\n')); e != nil {
			return fail(e)
		}
		fmt.Fprintf(out, "Recorded %d eligible static violations in %s. Review before committing; other rule families cannot be baselined.\n", n, localPath(*output))
		return 0
	}
	reviewData := ReviewData{Report: report, Context: reportContext(raw, trustRef, headRef, *staticOnly, *changedOnly, *warnings, *baselinePath)}
	reviewData.Context.BaselineSHA = baselineSHA
	if *format == "markdown" || *format == "html" || *format == "sarif" {
		if e := renderReview(out, *format, viewFor(reviewData)); e != nil {
			return fail(e)
		}
	} else if *format == "json" {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if e := enc.Encode(reviewData); e != nil {
			return fail(e)
		}
	} else if cmd == "map" {
		fmt.Fprintf(out, "%s — %d packages, %d internal import edges\n", p.Project, len(report.Packages), len(report.Edges))
		for _, pkg := range report.Packages {
			fmt.Fprintf(out, "  %s [%s] (%d Go, %d test files)\n", pkg.Path, pkg.Layer, pkg.GoFiles, pkg.TestFiles)
		}
		for _, x := range report.Edges {
			fmt.Fprintf(out, "  %s -> %s (%s:%d)\n", x.From, x.To, x.File, x.Line)
		}
		for _, d := range report.Diagnostics {
			if strings.HasPrefix(d.Rule, "SYS.") {
				fmt.Fprintf(errOut, "%s:%d %s %s\n", d.Path, d.Line, d.Rule, d.Message)
			}
		}
	} else {
		printReport(out, report)
	}
	if cmd == "map" {
		for _, d := range report.Diagnostics {
			if strings.HasPrefix(d.Rule, "SYS.") {
				return 2
			}
		}
		return 0
	}
	if *warnings && report.Warnings > 0 && report.Errors == 0 && *format == "text" {
		fmt.Fprintln(out, "FAIL — warnings-as-errors enabled.")
	}
	if report.Errors > 0 || (*warnings && report.Warnings > 0) {
		return 1
	}
	return 0
}
func printReport(out io.Writer, r guard.Report) {
	fmt.Fprintf(out, "GuardGo %s | %s | %s | %d repository files, %d changed\n", version, r.Project, r.Snapshot, r.Files, r.ChangedFiles)
	for _, d := range r.Diagnostics {
		sev := strings.ToUpper(d.Severity)
		if d.Suppressed != "" {
			sev = "WAIVED"
		}
		fmt.Fprintf(out, "%s [%s] %s:%d — %s\n", sev, d.Rule, d.Path, d.Line, d.Message)
		if d.Hint != "" {
			fmt.Fprintln(out, "  Fix:", d.Hint)
		}
		fmt.Fprintln(out, "  Fingerprint:", d.Fingerprint)
		if d.Suppressed != "" {
			fmt.Fprintln(out, "  Approved:", d.Suppressed)
		}
	}
	for _, s := range r.Standards {
		fmt.Fprintf(out, "STANDARD [%s] %s | %d selected, %d evaluated, %d condition-skipped, %d unchanged-skipped, %d findings\n", s.ID, s.Status, s.SelectedFiles, s.EvaluatedUnits, s.ConditionSkipped, s.ChangedOnlySkipped, s.Findings)
	}
	if len(r.PendingChecks) > 0 {
		fmt.Fprintf(out, "PENDING independent validation: %s (static check is not task acceptance).\n", strings.Join(r.PendingChecks, ", "))
	}
	fmt.Fprintf(out, "%d errors | %d warnings | %d suppressed\n", r.Errors, r.Warnings, r.Suppressed)
	if r.Errors > 0 {
		fmt.Fprintln(out, "FAIL — fix violations before completion.")
	} else {
		fmt.Fprintln(out, "PASS — configured error-level checks passed.")
	}
}
func writeNew(p string, data []byte) error {
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	_, w := f.Write(data)
	c := f.Close()
	if w != nil {
		return w
	}
	return c
}
func decodeBaseline(raw []byte) (baseline, error) {
	var b baseline
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if e := d.Decode(&b); e != nil {
		return b, e
	}
	if e := d.Decode(new(any)); e != io.EOF {
		return b, fmt.Errorf("invalid trailing baseline data")
	}
	if b.Version != 1 || b.Counts == nil {
		return b, fmt.Errorf("invalid baseline version or counts")
	}
	rx := regexp.MustCompile(`^[0-9a-f]{64}$`)
	keys := make([]string, 0, len(b.Counts))
	for k := range b.Counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !rx.MatchString(k) || b.Counts[k] <= 0 {
			return b, fmt.Errorf("invalid baseline fingerprint/count %q", k)
		}
	}
	return b, nil
}
func agentHook(args []string, in io.Reader, out, errOut io.Writer) int {
	var event struct {
		Cwd    string `json:"cwd"`
		Name   string `json:"hook_event_name"`
		Active bool   `json:"stop_hook_active"`
	}
	if e := json.NewDecoder(io.LimitReader(in, 1<<20)).Decode(&event); e != nil {
		fmt.Fprintln(errOut, "Invalid hook payload:", e)
		return 2
	}
	if event.Cwd == "" {
		fmt.Fprintln(errOut, "Missing cwd in hook payload")
		return 2
	}
	var b, stderr bytes.Buffer
	runArgs := append([]string{"check", "--root", event.Cwd, "--changed"}, args...)
	code := run(runArgs, &b, &stderr)
	if code == 0 {
		fmt.Fprintln(out, "{}")
		return 0
	}
	reason := strings.TrimSpace(b.String() + "\n" + stderr.String())
	if event.Active && (event.Name == "Stop" || event.Name == "SubagentStop") {
		fmt.Fprintln(errOut, "GuardGo still failing; avoid infinite agent retry. Git/CI must reject this change:\n"+reason)
		fmt.Fprintln(out, "{}")
		return 0
	}
	if len(reason) > 14000 {
		reason = reason[:14000] + "\n[truncated; run guardgo check --changed for full diagnostics]"
	}
	fmt.Fprintln(errOut, reason)
	return 2
}
