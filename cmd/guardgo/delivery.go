package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

const deliveryFile = localDir + "/delivery.json"

type pullEvidence struct {
	Number   int     `json:"number"`
	State    string  `json:"state"`
	Draft    bool    `json:"draft"`
	MergedAt *string `json:"merged_at"`
	MergeSHA string  `json:"merge_commit_sha"`
	User     gitUser `json:"user"`
	Merger   gitUser `json:"merged_by"`
	Head     struct {
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		SHA  string `json:"sha"`
		Ref  string `json:"ref"`
		Repo struct {
			FullName string `json:"full_name"`
		} `json:"repo"`
	} `json:"base"`
}
type gitUser struct {
	Login string `json:"login"`
}
type deliveryReport struct {
	Version    int                           `json:"version"`
	Mode       string                        `json:"mode"`
	Generated  string                        `json:"generated_at"`
	Repository string                        `json:"repository"`
	Commit     string                        `json:"commit"`
	PolicyRef  string                        `json:"policy_ref,omitempty"`
	PolicySHA  string                        `json:"policy_sha256,omitempty"`
	PR         int                           `json:"pull_request,omitempty"`
	Submitted  string                        `json:"submitted_commit,omitempty"`
	Merged     string                        `json:"merged_commit,omitempty"`
	BaseBranch string                        `json:"base_branch,omitempty"`
	Facts      map[string]guard.DeliveryFact `json:"facts"`
	Trace      guard.DeliveryTrace           `json:"trace"`
	Checks     *ReviewData                   `json:"checks,omitempty"`
	Problem    string                        `json:"problem,omitempty"`
}

var repoPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*/[A-Za-z0-9_.-]+$`)

func repoFromRemote(root string) string {
	c := exec.Command("git", "-C", root, "config", "--get", "remote.origin.url")
	b, _ := c.Output()
	remote := strings.TrimSuffix(strings.TrimSpace(string(b)), ".git")
	for _, prefix := range []string{"https://github.com/", "ssh://git@github.com/", "git@github.com:"} {
		if strings.HasPrefix(remote, prefix) {
			return strings.TrimPrefix(remote, prefix)
		}
	}
	return ""
}

type deliveryAPI struct {
	client      *http.Client
	base, token string
}

func (a deliveryAPI) get(ctx context.Context, path string, v any) error {
	req, e := http.NewRequestWithContext(ctx, "GET", a.base+path, nil)
	if e != nil {
		return e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "GoGuardian/"+version)
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	res, e := a.client.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("GitHub returned %d for %s; check repository access and GH_TOKEN", res.StatusCode, path)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(v)
}
func (a deliveryAPI) pull(ctx context.Context, repo, sha, phase string, number int) (*pullEvidence, error) {
	base := "/repos/" + repo
	matches := func(p pullEvidence) bool {
		return strings.EqualFold(p.Base.Repo.FullName, repo) && (p.Head.SHA == sha || phase == "after" && p.MergedAt != nil && p.MergeSHA == sha)
	}
	if number == 0 {
		var options []pullEvidence
		if e := a.get(ctx, base+"/commits/"+sha+"/pulls?per_page=100", &options); e != nil {
			return nil, e
		}
		for _, p := range options {
			if matches(p) {
				if number != 0 {
					return nil, fmt.Errorf("more than one matching pull request; select --pr NUMBER")
				}
				number = p.Number
			}
		}
		if number == 0 {
			return nil, nil
		}
	}
	var pr pullEvidence
	if e := a.get(ctx, base+"/pulls/"+strconv.Itoa(number), &pr); e != nil {
		return nil, e
	}
	if !matches(pr) || pr.Number != number {
		return nil, fmt.Errorf("pull request #%d does not identify this exact commit in %s", number, repo)
	}
	return &pr, nil
}
func deliveryCommand(args []string, out, errOut io.Writer) int {
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	return deliveryWithAPI(args, out, errOut, deliveryAPI{base: "https://api.github.com", token: token, client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}})
}
func deliveryWithAPI(args []string, out, errOut io.Writer, api deliveryAPI) int {
	f := flag.NewFlagSet("delivery", flag.ContinueOnError)
	f.SetOutput(errOut)
	dir := f.String("root", ".", "project directory")
	head := f.String("head", "HEAD", "exact candidate commit or local Git ref")
	ref := f.String("policy-ref", "", "trusted target revision (pre-merge defaults to GitHub PR base)")
	repo := f.String("repo", "", "GitHub owner/repository (default origin)")
	number := f.Int("pr", 0, "pull request number (default discover by commit)")
	phase := f.String("phase", "before", "before or after merge")
	format := f.String("format", "text", "text or json")
	dest := f.String("out", "", "report path (default .guardgo/local/delivery.json)")
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	if e := f.Parse(args); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if f.NArg() != 0 || (*phase != "before" && *phase != "after") || (*format != "text" && *format != "json") || *number < 0 {
		return fail(fmt.Errorf("use guardgo delivery --help for valid arguments"))
	}
	root, g, e := projectRoot(*dir)
	if e != nil {
		return fail(e)
	}
	if !g {
		return fail(fmt.Errorf("delivery needs a Git checkout and a committed revision"))
	}
	sha, e := guard.Resolve(root, *head)
	if e != nil {
		return fail(fmt.Errorf("commit your changes first: %w", e))
	}
	if *repo == "" {
		*repo = repoFromRemote(root)
	}
	if !repoPattern.MatchString(*repo) || strings.HasSuffix(*repo, "/.") || strings.HasSuffix(*repo, "/..") {
		return fail(fmt.Errorf("set a GitHub origin or provide --repo OWNER/REPOSITORY"))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	r := deliveryReport{Version: 1, Mode: "delivery", Generated: time.Now().UTC().Format(time.RFC3339), Repository: *repo, Commit: sha, Facts: map[string]guard.DeliveryFact{}}
	r.Facts["commit"] = guard.DeliveryFact{Met: true, Detail: "Checked Git commit " + sha}
	r.Facts["pull_request"] = guard.DeliveryFact{Detail: "No matching pull request for this exact commit."}
	r.Facts["merged"] = guard.DeliveryFact{Detail: "No verified merge of this delivery."}
	r.Facts["ready_for_review"] = guard.DeliveryFact{Detail: "No pull request ready for review."}
	r.Facts["policy"] = guard.DeliveryFact{Detail: "No trusted target-branch policy was available."}
	problem := func(e error) {
		if r.Problem != "" {
			r.Problem += " · "
		}
		r.Problem += e.Error()
	}
	pr, e := api.pull(ctx, *repo, sha, *phase, *number)
	if e != nil {
		problem(e)
	}
	if pr != nil {
		merged := pr.MergedAt != nil
		opened := pr.State == "open" || *phase == "after" && merged
		r.PR = pr.Number
		r.Submitted = pr.Head.SHA
		r.BaseBranch = pr.Base.Ref
		if merged {
			r.Merged = pr.MergeSHA
		}
		r.Facts["pull_request"] = guard.DeliveryFact{Met: opened, Actor: pr.User.Login, Detail: fmt.Sprintf("PR #%d is %s · opened by %s", pr.Number, pr.State, pr.User.Login)}
		r.Facts["ready_for_review"] = guard.DeliveryFact{Met: opened && !pr.Draft, Detail: fmt.Sprintf("PR #%d · draft: %t", pr.Number, pr.Draft)}
		if merged {
			r.Facts["merged"] = guard.DeliveryFact{Met: true, Actor: pr.Merger.Login, Detail: fmt.Sprintf("PR #%d merged by %s · %s", pr.Number, pr.Merger.Login, pr.MergeSHA)}
		}
		if *phase == "after" && merged && sha != pr.MergeSHA {
			problem(fmt.Errorf("after-merge audits must check the actual merged revision %s", pr.MergeSHA))
		}
		if *ref == "" && *phase == "before" && pr.State == "open" {
			*ref = pr.Base.SHA
		}
	}
	// A GitHub merge commit records the previous target as its first parent.
	// Use it only when the second parent is the exact submitted PR head.
	if *phase == "after" && pr != nil && pr.MergedAt != nil && pr.MergeSHA == sha && (*ref == "" || *ref == sha) {
		parents, err := exec.Command("git", "-C", root, "rev-list", "--parents", "-n", "1", sha).Output()
		p := strings.Fields(string(parents))
		if err == nil && len(p) == 3 && p[0] == sha && p[2] == pr.Head.SHA && p[1] != pr.Head.SHA {
			*ref = p[1]
		}
	}
	var authors struct {
		Author    gitUser `json:"author"`
		Committer gitUser `json:"committer"`
		Commit    struct {
			Verification struct {
				Verified bool   `json:"verified"`
				Reason   string `json:"reason"`
			} `json:"verification"`
		} `json:"commit"`
		SHA string `json:"sha"`
	}
	submitted := sha
	if r.Submitted != "" {
		submitted = r.Submitted
	}
	if e := api.get(ctx, "/repos/"+*repo+"/commits/"+url.PathEscape(submitted), &authors); e != nil {
		problem(e)
	} else if authors.SHA != submitted {
		problem(fmt.Errorf("GitHub commit identity did not match"))
	} else {
		r.Facts["commit"] = guard.DeliveryFact{Met: true, Actor: authors.Committer.Login, Detail: "Submitted commit " + submitted + " · author " + displayAccount(authors.Author.Login) + " · committer " + displayAccount(authors.Committer.Login)}
	}
	r.Facts["signed_commit"] = guard.DeliveryFact{Met: authors.Commit.Verification.Verified, Detail: "GitHub signature verification: " + authors.Commit.Verification.Reason}
	flow := guard.DefaultDeliveryFlow()
	if *ref != "" {
		e = func() error {
			trust, e := guard.Resolve(root, *ref)
			if e != nil {
				return e
			}
			if trust == sha || pr != nil && trust == pr.Head.SHA {
				return fmt.Errorf("the submitted or merged revision cannot supply its own delivery policy")
			}
			r.PolicyRef = trust
			s, e := guard.NewSnapshot(root, "commit", trust, true)
			if e != nil {
				return e
			}
			defer s.Close()
			raw, e := s.Read(activeFile)
			if e != nil {
				return fmt.Errorf("the trusted branch needs %s before the delivery gate can run: %w", activeFile, e)
			}
			p, e := guard.DecodePolicy(bytes.NewReader(raw))
			if e != nil {
				return e
			}
			if len(p.Analysis.Plugins) > 0 {
				return fmt.Errorf("delivery refuses executable policy plugins")
			}
			if p.Delivery != nil {
				flow = *p.Delivery
			}
			r.PolicySHA = guard.SHA256(raw)
			cmp, e := exec.Command("git", "-C", root, "merge-base", trust, sha).Output()
			if e != nil {
				return fmt.Errorf("fetch full Git history for both revisions: %w", e)
			}
			var stdout, stderr bytes.Buffer
			code := run([]string{"check", "--root", root, "--head", sha, "--base", strings.TrimSpace(string(cmp)), "--policy-ref", trust, "--format", "json"}, &stdout, &stderr)
			if code == 2 {
				return fmt.Errorf("checking project rules: %s", strings.TrimSpace(stderr.String()))
			}
			var check ReviewData
			if e = json.Unmarshal(stdout.Bytes(), &check); e != nil {
				return e
			}
			check.Index = nil
			check.Packages = nil
			check.Edges = nil
			r.Checks = &check
			r.Facts["policy"] = guard.DeliveryFact{Met: code == 0 && completePreview(check.Report), Detail: fmt.Sprintf("%d errors, %d warnings across %d files", check.Errors, check.Warnings, check.Files)}
			if !completePreview(check.Report) {
				return fmt.Errorf("project analysis incomplete; see SYS diagnostics")
			}
			return nil
		}()
		if e != nil {
			problem(e)
		}
	} else if pr != nil && (*phase == "after" || pr.State == "open") {
		problem(fmt.Errorf("provide --policy-ref with the trusted revision from before the merge"))
	}
	r.Trace, e = flow.Evaluate(*phase, r.Facts)
	if e != nil {
		return fail(e)
	}
	if r.Problem != "" {
		r.Trace.Allowed = false
		r.Trace.Reason = r.Problem
	}
	body, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return fail(e)
	}
	body = append(body, '\n')
	output := *dest
	if output == "" {
		if e = localFiles(root); e != nil {
			return fail(e)
		}
		output, e = workspacePath(root, deliveryFile, true)
		if e != nil {
			return fail(e)
		}
	} else {
		output, e = filepath.Abs(output)
		if e != nil {
			return fail(e)
		}
	}
	if e = replaceFile(output, body, 0600); e != nil {
		return fail(e)
	}
	if *format == "json" {
		_, _ = out.Write(body)
	} else {
		fmt.Fprintf(out, "Delivery %s merge · %s · %s\n", *phase, *repo, sha)
		for _, step := range r.Trace.Steps {
			fmt.Fprintf(out, "  %-5s %s · %s\n", map[bool]string{true: "YES", false: "NO"}[step.Met], step.Node, step.Detail)
		}
		fmt.Fprintln(out, map[bool]string{true: "ALLOW", false: "HOLD"}[r.Trace.Allowed], "·", r.Trace.Reason)
		fmt.Fprintln(out, "Report:", output)
	}
	if r.Problem != "" {
		return 2
	}
	if !r.Trace.Allowed {
		return 1
	}
	return 0
}
func displayAccount(s string) string {
	if s == "" {
		return "(unlinked)"
	}
	return s
}
