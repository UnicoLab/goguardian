package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

func advanced(args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	rootArg := f.String("root", ".", "repository root")
	cfg := f.String("config", ".guardgo.json", "policy path")
	trusted := f.String("policy-ref", "", "trusted policy/task ref")
	head := f.String("head", "", "exact candidate commit")
	base := f.String("base", "", "comparison base")
	staged := f.Bool("staged", false, "Git index snapshot")
	query := f.String("query", "", "task or search query")
	file := f.String("file", "", "repository-relative impact target")
	model := f.String("model", "", "chat or embedding model ID (see guardgo models)")
	provider := f.String("provider", "ollama", "local model API: ollama or openai (including oMLX)")
	endpoint := f.String("endpoint", "", "loopback API base URL (openai defaults to http://127.0.0.1:8000/v1)")
	code := f.Bool("include-code", false, "explicitly send bounded code snippets to local embedding model")
	limit := f.Int("limit", 64, "maximum semantic candidates (1..128)")
	minimum := f.Int("min-nodes", 30, "minimum normalized AST nodes for duplicate search")
	threshold := f.Float64("threshold", 0.85, "minimum embedding cosine similarity")
	task := f.String("task", "", "trusted task manifest path")
	evidence := f.String("evidence", "", "signed evidence file")
	results := f.String("results", "", "trusted runner results JSON")
	key := f.String("key", "", "private key file (outside candidate repository)")
	isolated := f.Bool("isolated-runner", false, "explicitly acknowledge candidate code runs in externally isolated, credential-free runner")
	baseline := f.String("baseline", "", "trusted baseline path")
	format := f.String("format", "json", "json, markdown or html (accept only)")
	if e := f.Parse(args[1:]); e != nil {
		if e == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 {
		return fail(fmt.Errorf("unexpected arguments"))
	}
	if *format != "json" && !(cmd == "accept" && (*format == "markdown" || *format == "html")) {
		return fail(fmt.Errorf("unsupported format for %s", cmd))
	}
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	lm := guard.LocalModel{Provider: *provider, Endpoint: *endpoint, Model: *model}
	if *provider == "openai" {
		lm.APIKey = os.Getenv("GUARDGO_MODEL_API_KEY")
	}
	if cmd == "models" {
		ids, err := lm.Models(context.Background())
		if err != nil {
			return fail(err)
		}
		if err := enc.Encode(ids); err != nil {
			return fail(err)
		}
		return 0
	}
	if cmd == "keygen" {
		if *key == "" {
			return fail(fmt.Errorf("--key required; private key file must be outside candidate repository"))
		}
		pub, priv, e := guard.GenerateKey()
		if e != nil {
			return fail(e)
		}
		fd, e := os.OpenFile(*key, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return fail(e)
		}
		_, e = fmt.Fprintln(fd, priv)
		closeErr := fd.Close()
		if e != nil {
			return fail(e)
		}
		if closeErr != nil {
			return fail(closeErr)
		}
		fmt.Fprintln(out, pub)
		return 0
	}
	root, e := filepath.Abs(*rootArg)
	if e != nil {
		return fail(e)
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		return fail(e)
	}
	g, ge := guard.GitRoot(root)
	inGit := ge == nil
	if inGit {
		root = g
	}
	if *staged && *head != "" {
		return fail(fmt.Errorf("--head and --staged are exclusive"))
	}
	kind, ref := "worktree", ""
	if *staged {
		kind = "staged"
	}
	if *head != "" {
		kind = "commit"
		ref, e = guard.Resolve(root, *head)
		if e != nil {
			return fail(e)
		}
	}
	if !inGit && (kind != "worktree" || *trusted != "") {
		return fail(fmt.Errorf("Git required for snapshot/ref"))
	}
	s, e := guard.NewSnapshot(root, kind, ref, inGit)
	if e != nil {
		return fail(e)
	}
	defer s.Close()
	var trust *guard.Snapshot
	trustRef := ""
	if *trusted != "" {
		trustRef, e = guard.Resolve(root, *trusted)
		if e != nil {
			return fail(e)
		}
		trust, e = guard.NewSnapshot(root, "commit", trustRef, true)
		if e != nil {
			return fail(e)
		}
		defer trust.Close()
	}
	readTrusted := func(p string) ([]byte, error) {
		if trust == nil {
			return nil, fmt.Errorf("--policy-ref required")
		}
		if filepath.IsAbs(p) || strings.HasPrefix(p, "../") {
			return nil, fmt.Errorf("trusted path must be relative")
		}
		return trust.Read(filepath.ToSlash(p))
	}
	if cmd == "accept" || cmd == "attest" {
		if trust == nil || *task == "" || kind != "commit" || *base == "" {
			return fail(fmt.Errorf("--policy-ref, --task, --head and --base are required"))
		}
		baseRef, e := guard.Resolve(root, *base)
		if e != nil {
			return fail(e)
		}
		raw, e := readTrusted(*task)
		if e != nil {
			return fail(e)
		}
		t, e := guard.DecodeTask(raw)
		if e != nil {
			return fail(e)
		}
		policyBytes, e := readTrusted(*cfg)
		if e != nil {
			return fail(e)
		}
		approved, e := guard.DecodePolicy(strings.NewReader(string(policyBytes)))
		if e != nil {
			return fail(e)
		}
		obligations := guard.RequiredCheckViolations(approved, t)
		if cmd == "attest" && len(obligations) > 0 {
			return fail(fmt.Errorf("%s", strings.Join(obligations, "; ")))
		}
		if cmd == "attest" {
			if *results == "" || *key == "" {
				return fail(fmt.Errorf("--results and --key required; sign only independent trusted results"))
			}
			keyPath, e := filepath.Abs(*key)
			if e != nil {
				return fail(e)
			}
			keyPath, e = filepath.EvalSymlinks(keyPath)
			if e != nil {
				return fail(e)
			}
			rel, e := filepath.Rel(root, keyPath)
			if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return fail(fmt.Errorf("signing key must be outside candidate repository"))
			}
			b, e := os.ReadFile(*results)
			if e != nil {
				return fail(e)
			}
			rs, e := guard.ReadValidationResults(b, policyBytes, baseRef, ref, len(approved.ValidationChecks) > 0)
			if e != nil {
				return fail(e)
			}
			k, e := os.ReadFile(keyPath)
			if e != nil {
				return fail(e)
			}
			v, e := guard.SignEvidenceForPolicy(raw, policyBytes, baseRef, ref, rs, string(k), time.Now().UTC())
			if e != nil {
				return fail(e)
			}
			if e = enc.Encode(v); e != nil {
				return fail(e)
			}
			return 0
		}
		bs, e := guard.NewSnapshot(root, "commit", baseRef, true)
		if e != nil {
			return fail(e)
		}
		defer bs.Close()
		changed, e := guard.Changes(s, bs, baseRef, true)
		if e != nil {
			return fail(e)
		}
		r := guard.EvaluateTask(t, changed)
		r.Violations = append(r.Violations, obligations...)
		if changed[*task] {
			r.Violations = append(r.Violations, "trusted task manifest changed")
		}
		details := AcceptanceDetails{TaskSHA: guard.SHA256(raw), Required: t.RequiredTests}
		if len(t.RequiredTests) > 0 {
			if *evidence == "" {
				r.Violations = append(r.Violations, "missing signed test evidence")
			} else {
				b, e := os.ReadFile(*evidence)
				if e != nil {
					return fail(e)
				}
				v, e := guard.DecodeEvidence(b)
				if e == nil {
					e = guard.VerifyEvidenceForPolicy(raw, policyBytes, baseRef, ref, v, time.Now().UTC())
				}
				if e != nil {
					r.Violations = append(r.Violations, e.Error())
				} else {
					details.Verified = true
					details.EvidenceSHA = guard.SHA256(b)
					details.IssuedAt = v.IssuedAt
					details.Results = v.Results
				}
			}
		}
		r.Pass = len(r.Violations) == 0
		var rep json.RawMessage
		var checkOut, checkErr strings.Builder
		flags := []string{"check", "--root", root, "--config", *cfg, "--policy-ref", trustRef, "--head", ref, "--base", baseRef, "--format", "json"}
		if *baseline != "" {
			flags = append(flags, "--baseline", *baseline)
		}
		c := run(flags, &checkOut, &checkErr)
		if c == 2 {
			return fail(fmt.Errorf("%s", checkErr.String()))
		}
		rep = json.RawMessage(checkOut.String())
		if *format == "json" {
			if e = enc.Encode(map[string]any{"pass": r.Pass && c == 0, "task": r, "architecture": rep, "evidence": details}); e != nil {
				return fail(e)
			}
		} else {
			var rd ReviewData
			if e = json.Unmarshal(rep, &rd); e != nil {
				return fail(e)
			}
			if e = renderReview(out, *format, withTask(viewFor(rd), r, r.Pass && c == 0, details)); e != nil {
				return fail(e)
			}
		}
		if !r.Pass || c != 0 {
			return 1
		}
		return 0
	}
	// Advisor commands use the existing policy if present, or an explicit discovered deep draft.
	d := guard.Discover(s)
	p := guard.DeepProposal(s, d)
	var raw []byte
	if trust != nil {
		raw, e = readTrusted(*cfg)
	} else {
		local := *cfg
		if !filepath.IsAbs(local) {
			local = filepath.Join(root, local)
		}
		raw, e = os.ReadFile(local)
	}
	if e == nil {
		p, e = guard.DecodePolicy(strings.NewReader(string(raw)))
		if e != nil {
			return fail(e)
		}
		if len(p.Analysis.Languages) == 0 && len(p.Analysis.Plugins) == 0 {
			p.Analysis = guard.DeepProposal(s, d).Analysis
		}
	} else if trust != nil || !os.IsNotExist(e) {
		return fail(e)
	}
	if cmd == "validation-plan" || cmd == "run-checks" {
		if len(raw) == 0 {
			return fail(fmt.Errorf("explicit policy required"))
		}
		if cmd == "validation-plan" {
			if e = enc.Encode(p.ValidationChecks); e != nil {
				return fail(e)
			}
			return 0
		}
		if trust == nil || kind != "commit" || !*isolated || *base == "" {
			return fail(fmt.Errorf("run-checks requires --policy-ref, --head, --base and --isolated-runner; use a disposable externally isolated runner without credentials"))
		}
		baseRef, e := guard.Resolve(root, *base)
		if e != nil {
			return fail(e)
		}
		rs, e := guard.RunValidationChecks(context.Background(), p, s, errOut)
		if e != nil {
			return fail(e)
		}
		if e = enc.Encode(guard.NewValidationReceipt(raw, baseRef, ref, rs)); e != nil {
			return fail(e)
		}
		for _, r := range rs {
			if !r.Passed {
				return 1
			}
		}
		return 0
	}
	if cmd == "standards" {
		if len(raw) == 0 {
			return fail(fmt.Errorf("standards requires an existing explicit policy"))
		}
		fmt.Fprint(out, guard.StandardsMarkdown(p, *file))
		return 0
	}
	if e = p.Validate(); e != nil {
		return fail(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	idx := guard.BuildIndex(ctx, s, p)
	if len(idx.Errors) > 0 {
		_ = enc.Encode(idx)
		return 2
	}
	var result any
	switch cmd {
	case "index":
		result = idx
	case "templates":
		result = guard.Templates(s, d, idx)
	case "duplicates":
		if *minimum < 1 {
			return fail(fmt.Errorf("--min-nodes must be positive"))
		}
		if *model == "" {
			result = guard.StructuralDuplicates(idx, *minimum, 100)
		} else {
			if !*code {
				return fail(fmt.Errorf("semantic duplicate search requires explicit --include-code"))
			}
			result, e = lm.SemanticDuplicates(ctx, s, idx, *minimum, *limit, *threshold)
		}
	case "plan":
		if strings.TrimSpace(*query) == "" {
			return fail(fmt.Errorf("--query required"))
		}
		result = guard.MakePlan(p, idx, *query)
	case "impact":
		if _, ok := s.Files[*file]; !ok {
			return fail(fmt.Errorf("unknown --file"))
		}
		result = idx.Impact(*file)
	case "similar":
		if *query == "" {
			return fail(fmt.Errorf("--query required"))
		}
		if *model == "" {
			result = idx.Search(*query, 20)
		} else {
			result, e = lm.Similar(ctx, s, idx, *query, *code, *limit)
		}
	case "brain":
		if *model == "" {
			return fail(fmt.Errorf("--model required"))
		}
		result, e = lm.Advise(ctx, s, p, idx, d)
	default:
		return fail(fmt.Errorf("unknown command"))
	}
	if e != nil {
		return fail(e)
	}
	if e = enc.Encode(result); e != nil {
		return fail(e)
	}
	return 0
}
