package guard

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
)

type Task struct {
	Version             int      `json:"version"`
	ID                  string   `json:"id"`
	Description         string   `json:"description"`
	Allowed             []string `json:"allowed_paths"`
	Forbidden           []string `json:"forbidden_paths"`
	RequiredChanges     []string `json:"required_changes"`
	RequiredTests       []string `json:"required_tests"`
	MaxChangedFiles     int      `json:"max_changed_files"`
	PublicKey           string   `json:"public_key,omitempty"`
	MaxEvidenceAgeHours int      `json:"max_evidence_age_hours,omitempty"`
}
type TestResult struct {
	ID             string `json:"id"`
	Passed         bool   `json:"passed"`
	EvidenceSHA256 string `json:"evidence_sha256"`
}
type Evidence struct {
	Version      int          `json:"version"`
	PolicySHA256 string       `json:"policy_sha256,omitempty"`
	TaskSHA256   string       `json:"task_sha256"`
	Base         string       `json:"base"`
	Head         string       `json:"head"`
	IssuedAt     string       `json:"issued_at"`
	Results      []TestResult `json:"results"`
	Signature    string       `json:"signature,omitempty"`
}
type TaskReport struct {
	Task         string   `json:"task"`
	ChangedFiles []string `json:"changed_files"`
	Violations   []string `json:"violations"`
	Pass         bool     `json:"pass"`
}

func strictJSON(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing JSON data")
	}
	return nil
}
func DecodeTask(raw []byte) (Task, error) {
	var t Task
	if e := strictJSON(raw, &t); e != nil {
		return t, e
	}
	if t.Version != 1 || !regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`).MatchString(t.ID) || t.Description == "" || len(t.Allowed) == 0 || t.MaxChangedFiles < 0 || t.MaxEvidenceAgeHours < 0 || t.MaxEvidenceAgeHours > 720 {
		return t, fmt.Errorf("invalid task fields")
	}
	for _, ps := range [][]string{t.Allowed, t.Forbidden, t.RequiredChanges} {
		for _, p := range ps {
			if !validGlob(p) {
				return t, fmt.Errorf("invalid task glob %q", p)
			}
		}
	}
	seen := map[string]bool{}
	for _, id := range t.RequiredTests {
		if id == "" || seen[id] {
			return t, fmt.Errorf("invalid or duplicate test ID")
		}
		seen[id] = true
	}
	if len(t.RequiredTests) > 0 {
		b, e := base64.StdEncoding.DecodeString(t.PublicKey)
		if e != nil || len(b) != ed25519.PublicKeySize || t.MaxEvidenceAgeHours < 1 {
			return t, fmt.Errorf("required tests need an Ed25519 public key and evidence max age (1..720 hours)")
		}
	}
	return t, nil
}
func GenerateKey() (string, string, error) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return "", "", e
	}
	return base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(priv), nil
}
func EvidencePayload(e Evidence) []byte {
	e.Signature = ""
	b, _ := json.Marshal(e)
	return append([]byte("goguardian-task-evidence-v1\x00"), b...)
}
func SignEvidence(raw []byte, base, head string, results []TestResult, private string, now time.Time) (Evidence, error) {
	return signEvidence(raw, nil, base, head, results, private, now)
}
func SignEvidenceForPolicy(raw, policy []byte, base, head string, results []TestResult, private string, now time.Time) (Evidence, error) {
	if len(policy) == 0 {
		return Evidence{}, fmt.Errorf("empty policy")
	}
	return signEvidence(raw, policy, base, head, results, private, now)
}
func signEvidence(raw, policy []byte, base, head string, results []TestResult, private string, now time.Time) (Evidence, error) {
	t, e := DecodeTask(raw)
	if e != nil {
		return Evidence{}, e
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(private))
	if e != nil || len(key) != ed25519.PrivateKeySize {
		return Evidence{}, fmt.Errorf("invalid private key")
	}
	pub := ed25519.PrivateKey(key).Public().(ed25519.PublicKey)
	if base64.StdEncoding.EncodeToString(pub) != t.PublicKey {
		return Evidence{}, fmt.Errorf("private key does not match trusted task key")
	}
	v := Evidence{Version: 1, TaskSHA256: digest(string(raw)), Base: base, Head: head, IssuedAt: now.UTC().Format(time.RFC3339), Results: results}
	if len(policy) > 0 {
		v.PolicySHA256 = digest(string(policy))
	}
	v.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.PrivateKey(key), EvidencePayload(v)))
	if e = VerifyEvidence(raw, base, head, v, now); e != nil {
		return Evidence{}, e
	}
	return v, nil
}
func DecodeEvidence(raw []byte) (Evidence, error) {
	var v Evidence
	e := strictJSON(raw, &v)
	return v, e
}
func VerifyEvidenceForPolicy(raw, policy []byte, base, head string, v Evidence, now time.Time) error {
	if v.PolicySHA256 != digest(string(policy)) {
		return fmt.Errorf("evidence is not bound to approved policy")
	}
	return VerifyEvidence(raw, base, head, v, now)
}
func VerifyEvidence(raw []byte, base, head string, v Evidence, now time.Time) error {
	t, e := DecodeTask(raw)
	if e != nil {
		return e
	}
	if v.Version != 1 || v.TaskSHA256 != digest(string(raw)) || v.Base != base || v.Head != head || !regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`).MatchString(base) || !regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`).MatchString(head) {
		return fmt.Errorf("evidence is not bound to exact task/base/head")
	}
	issued, e := time.Parse(time.RFC3339, v.IssuedAt)
	if e != nil || issued.After(now.Add(time.Minute)) || now.Sub(issued) > time.Duration(t.MaxEvidenceAgeHours)*time.Hour {
		return fmt.Errorf("evidence is expired or has invalid timestamp")
	}
	key, e := base64.StdEncoding.DecodeString(t.PublicKey)
	sig, err := base64.StdEncoding.DecodeString(v.Signature)
	if e != nil || err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(ed25519.PublicKey(key), EvidencePayload(v), sig) {
		return fmt.Errorf("invalid evidence signature")
	}
	seen := map[string]bool{}
	for _, r := range v.Results {
		if r.ID == "" || seen[r.ID] || !r.Passed || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(r.EvidenceSHA256) {
			return fmt.Errorf("failed, duplicate or invalid test result %q", r.ID)
		}
		seen[r.ID] = true
	}
	for _, id := range t.RequiredTests {
		if !seen[id] {
			return fmt.Errorf("missing required test evidence %q", id)
		}
	}
	return nil
}
func EvaluateTask(t Task, changed map[string]bool) TaskReport {
	r := TaskReport{Task: t.ID, ChangedFiles: []string{}, Violations: []string{}}
	for f := range changed {
		r.ChangedFiles = append(r.ChangedFiles, f)
	}
	sort.Strings(r.ChangedFiles)
	for _, f := range r.ChangedFiles {
		if !matches(t.Allowed, f) || matches(t.Forbidden, f) {
			r.Violations = append(r.Violations, "out-of-scope change: "+f)
		}
	}
	if t.MaxChangedFiles > 0 && len(changed) > t.MaxChangedFiles {
		r.Violations = append(r.Violations, "too many changed files")
	}
	for _, p := range t.RequiredChanges {
		found := false
		for f := range changed {
			if Match(p, f) {
				found = true
				break
			}
		}
		if !found {
			r.Violations = append(r.Violations, "missing required change: "+p)
		}
	}
	r.Pass = len(r.Violations) == 0
	return r
}
func DecodeResults(raw []byte) ([]TestResult, error) {
	var r []TestResult
	e := strictJSON(raw, &r)
	return r, e
}
