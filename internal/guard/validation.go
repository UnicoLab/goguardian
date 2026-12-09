package guard

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ValidationCheck is a mandatory external test obligation. It is selected from
// the trusted policy, never from candidate code or model recommendations.
// A command is an argv vector, not an interpolated shell string.
type ValidationCheck struct {
	ID               string   `json:"id"`
	Description      string   `json:"description"`
	Command          []string `json:"command"`
	WorkingDirectory string   `json:"working_directory,omitempty"`
	TimeoutSeconds   int      `json:"timeout_seconds,omitempty"`
}

func validateChecks(p Policy) error {
	seen := map[string]bool{}
	for _, c := range p.ValidationChecks {
		if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`).MatchString(c.ID) || seen[c.ID] || strings.TrimSpace(c.Description) == "" || len(c.Command) == 0 || strings.TrimSpace(c.Command[0]) == "" {
			return fmt.Errorf("invalid or duplicate validation check %q", c.ID)
		}
		seen[c.ID] = true
		if c.TimeoutSeconds < 0 || c.TimeoutSeconds > 7200 {
			return fmt.Errorf("validation check %s: timeout must be 0..7200 seconds", c.ID)
		}
		if c.WorkingDirectory != "" && c.WorkingDirectory != "." && !safePath(c.WorkingDirectory) {
			return fmt.Errorf("validation check %s: working directory must be repository-relative", c.ID)
		}
		for _, arg := range c.Command {
			if strings.ContainsRune(arg, 0) {
				return fmt.Errorf("validation check %s: NUL in command", c.ID)
			}
		}
	}
	return nil
}

// RequiredCheckViolations prevents a task author from dropping mandatory
// project checks. The task signature binds evidence to the exact candidate.
func RequiredCheckViolations(p Policy, t Task) []string {
	var out []string
	for _, c := range p.ValidationChecks {
		if !containsString(t.RequiredTests, c.ID) {
			out = append(out, "task omits mandatory project check: "+c.ID)
		}
	}
	return out
}

// checkLog hashes complete combined output but only retains a bounded prefix.
// A timeout and WaitDelay bound the direct process; they are NOT an OS sandbox.
type checkLog struct {
	preview bytes.Buffer
	hash    io.Writer
	limit   int
}

func (l *checkLog) Write(b []byte) (int, error) {
	_, _ = l.hash.Write(b)
	n := l.limit - l.preview.Len()
	if n > len(b) {
		n = len(b)
	}
	if n > 0 {
		_, _ = l.preview.Write(b[:n])
	}
	return len(b), nil
}

// materializeCandidate copies only exact regular blobs; it deliberately does not
// follow symlinks, initialize submodules, run filters, or copy .git metadata.
func materializeCandidate(s *Snapshot, dir string) error {
	const totalLimit = 512 << 20
	total := 0
	for _, f := range s.Paths() {
		if !safePath(f) || strings.EqualFold(strings.Split(f, "/")[0], ".git") {
			return fmt.Errorf("unsafe candidate path %q", f)
		}
		b, err := s.Read(f)
		if err != nil {
			return err
		}
		total += len(b)
		if total > totalLimit {
			return fmt.Errorf("candidate exceeds 512 MiB materialization limit")
		}
		name := filepath.Join(dir, filepath.FromSlash(f))
		if err = os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		mode := os.FileMode(0600)
		if s.Files[f].Mode == "100755" {
			mode = 0700
		}
		if err = os.WriteFile(name, b, mode); err != nil {
			return err
		}
	}
	return nil
}

// RunValidationChecks is for a trusted operator INSIDE an externally isolated,
// disposable runner with no credentials. It does not sandbox processes, attest
// results, or prove that candidate-controlled tests are trustworthy.
func RunValidationChecks(ctx context.Context, p Policy, s *Snapshot, log io.Writer) ([]TestResult, error) {
	if s.Kind != "commit" {
		return nil, fmt.Errorf("validation runner requires an exact commit snapshot")
	}
	if len(p.ValidationChecks) == 0 {
		return nil, fmt.Errorf("no validation_checks in selected policy")
	}
	results := make([]TestResult, 0, len(p.ValidationChecks))
	for _, c := range p.ValidationChecks {
		if err := ctx.Err(); err != nil {
			return results, err
		}
		result, err := runValidationCheck(ctx, c, s, log)
		if err != nil {
			return results, fmt.Errorf("check %s: %w", c.ID, err)
		}
		results = append(results, result)
	}
	return results, nil
}
func runValidationCheck(ctx context.Context, c ValidationCheck, s *Snapshot, log io.Writer) (TestResult, error) {
	// Resolve trusted tool before changing directories. Do not execute a binary
	// checked into the candidate project. PATH and installation remain operator trust.
	exe, err := trustedExecutable(c.Command[0])
	if err != nil {
		return TestResult{}, err
	}
	if err = outsideRepository(s.Root, exe); err != nil {
		return TestResult{}, err
	}
	tmp, err := os.MkdirTemp("", "guardgo-check-")
	if err != nil {
		return TestResult{}, err
	}
	defer os.RemoveAll(tmp)
	dir := filepath.Join(tmp, "checkout")
	if err = os.Mkdir(dir, 0700); err != nil {
		return TestResult{}, err
	}
	if err = materializeCandidate(s, dir); err != nil {
		return TestResult{}, err
	}
	home := filepath.Join(tmp, "home")
	if err = os.Mkdir(home, 0700); err != nil {
		return TestResult{}, err
	}
	seconds := c.TimeoutSeconds
	if seconds == 0 {
		seconds = 300
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(seconds)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, c.Command[1:]...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = filepath.Join(dir, filepath.FromSlash(c.WorkingDirectory))
	for _, key := range []string{"PATH", "SYSTEMROOT", "WINDIR", "LANG", "LC_ALL"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.Env = append(cmd.Env, "HOME="+home, "USERPROFILE="+home, "TMPDIR="+tmp, "TEMP="+tmp, "TMP="+tmp)
	h := sha256.New()
	l := &checkLog{hash: h, limit: 64 << 10}
	cmd.Stdout = l
	cmd.Stderr = l
	fmt.Fprintf(log, "[CHECK %s] %s\n", c.ID, c.Description)
	err = cmd.Run()
	passed := err == nil
	fmt.Fprintf(log, "%s\n", l.preview.String())
	status := "PASS"
	if !passed {
		status = "FAIL"
		fmt.Fprintf(log, "%v\n", err)
	}
	fmt.Fprintf(log, "[%s %s]\n", status, c.ID)
	// Bind the output hash to outcome and identifier; attestation additionally
	// binds this result to a task, base and candidate commit.
	_, _ = io.WriteString(h, "\x00"+c.ID+"\x00"+status)
	return TestResult{ID: c.ID, Passed: passed, EvidenceSHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

// ValidationReceipt is unsigned runner output. The independent signer must
// authenticate its source, not trust a candidate-supplied receipt.
type ValidationReceipt struct {
	Version      int          `json:"version"`
	Base         string       `json:"base"`
	Head         string       `json:"head"`
	PolicySHA256 string       `json:"policy_sha256"`
	Results      []TestResult `json:"results"`
}

func NewValidationReceipt(raw []byte, base, head string, rs []TestResult) ValidationReceipt {
	return ValidationReceipt{1, base, head, digest(string(raw)), rs}
}
func ReadValidationResults(raw, policy []byte, base, head string, requireBound bool) ([]TestResult, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("empty validation results")
	}
	if bytes.TrimSpace(raw)[0] == '[' {
		if requireBound {
			return nil, fmt.Errorf("mandatory project checks require a bound validation receipt")
		}
		return DecodeResults(raw)
	}
	var r ValidationReceipt
	if err := strictJSON(raw, &r); err != nil {
		return nil, err
	}
	if r.Version != 1 || r.Base != base || r.Head != head || r.PolicySHA256 != digest(string(policy)) {
		return nil, fmt.Errorf("validation receipt does not match exact base/head/policy")
	}
	return r.Results, nil
}
