package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/UnicoLab/goguardian/internal/guard"
)

type liveInfo struct {
	Active string `json:"active_revision"`
	Draft  string `json:"draft_revision"`
}
type liveStudio struct {
	root, host, prefix string
	git                bool
	mu                 sync.Mutex
}

func serveStudio(root string, inGit, open bool, out, errOut io.Writer) error {
	var secret [32]byte
	if _, e := rand.Read(secret[:]); e != nil {
		return e
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer ln.Close()
	srv := &liveStudio{root: root, host: ln.Addr().String(), prefix: "/s/" + base64.RawURLEncoding.EncodeToString(secret[:]) + "/", git: inGit}
	url := "http://" + srv.host + srv.prefix
	fmt.Fprintln(out, url)
	fmt.Fprintln(errOut, "Studio is running for", root, "· Ctrl+C to close. Keep this local session link private.")
	if open {
		if e = openBrowser(url); e != nil {
			fmt.Fprintln(errOut, "Open the link above in your browser.")
		}
	}
	h := &http.Server{Handler: srv, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	return h.Serve(ln)
}
func (s *liveStudio) load() (guard.Policy, guard.Discovery, *liveInfo, string, error) {
	var p guard.Policy
	var d guard.Discovery
	snap, e := guard.NewSnapshot(s.root, "worktree", "", s.git)
	if e != nil {
		return p, d, nil, "", e
	}
	defer snap.Close()
	d = guard.Discover(snap)
	active, a, e := workspaceRead(s.root, activeFile)
	if e != nil {
		return p, d, nil, "", e
	}
	draft, b, e := workspaceRead(s.root, draftFile)
	if e != nil {
		return p, d, nil, "", e
	}
	state := &liveInfo{a, b}
	source := "Discovered project defaults"
	p = guard.Propose(d)
	if draft != nil {
		p, e = guard.DecodePolicy(bytes.NewReader(draft))
		source = "Saved project draft"
	} else if active != nil {
		p, e = guard.DecodePolicy(bytes.NewReader(active))
		source = "Current project policy"
	}
	return p, d, state, source, e
}
func (s *liveStudio) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	if r.Host != s.host || !strings.HasPrefix(r.URL.Path, s.prefix) {
		http.NotFound(w, r)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, s.prefix)
	if action == "" && r.Method == "GET" {
		p, d, state, source, e := s.load()
		if e != nil {
			http.Error(w, e.Error(), 422)
			return
		}
		var buf bytes.Buffer
		if e = studioPage(&buf, p, d, source, state.Active, state); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(buf.Bytes())
		return
	}
	if !strings.HasPrefix(action, "api/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	problem := func(code int, msg string) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
	}
	if r.Method != "POST" {
		problem(405, "Use POST.")
		return
	}
	if r.Header.Get("Origin") != "http://"+s.host || r.Header.Get("X-GuardGo-Studio") != "1" {
		problem(403, "Open this session from the local Studio link.")
		return
	}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct != "application/json" {
		problem(415, "Expected a JSON request.")
		return
	}
	var req struct {
		Phase    string                        `json:"phase"`
		Facts    map[string]guard.DeliveryFact `json:"facts"`
		Policy   json.RawMessage               `json:"policy"`
		Revision string                        `json:"revision"`
		Name     string                        `json:"name"`
		Content  string                        `json:"content"`
		Compare  bool                          `json:"compare"`
	}
	reader := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2*maxPolicyBytes))
	reader.DisallowUnknownFields()
	if e := reader.Decode(&req); e != nil || reader.Decode(new(any)) != io.EOF {
		problem(400, "Invalid or oversized request.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var result any
	var e error
	switch action {
	case "api/last-delivery":
		file, err := workspacePath(s.root, deliveryFile, false)
		if err != nil {
			e = err
			break
		}
		f, err := os.Open(file)
		if err != nil {
			e = fmt.Errorf("no saved delivery report; run guardgo delivery in this project first")
			break
		}
		defer f.Close()
		var rep deliveryReport
		e = json.NewDecoder(io.LimitReader(f, 32<<20)).Decode(&rep)
		if e == nil && (rep.Mode != "delivery" || rep.Version != 1) {
			e = fmt.Errorf("invalid local delivery report")
		}
		result = rep
	case "api/flow":
		p, _, err := importPolicy(req.Policy, "draft.json")
		if err != nil {
			e = err
			break
		}
		flow := guard.DefaultDeliveryFlow()
		if p.Delivery != nil {
			flow = *p.Delivery
		}
		var trace guard.DeliveryTrace
		trace, e = flow.Evaluate(req.Phase, req.Facts)
		result = map[string]any{"mode": "simulation", "trace": trace}
	case "api/import":
		_, b, err := importPolicy([]byte(req.Content), req.Name)
		e = err
		if err == nil {
			result = map[string]any{"policy": json.RawMessage(b)}
		}
	case "api/ci":
		var raw []byte
		raw, _, e = workspaceRead(s.root, activeFile)
		if e == nil && raw == nil {
			e = fmt.Errorf("Use the draft as the project policy before adding CI.")
		}
		if e == nil {
			_, e = guard.DecodePolicy(bytes.NewReader(raw))
		}
		if e == nil {
			var msg string
			msg, e = installProjectCI(s.root)
			result = map[string]string{"message": msg}
		}
	case "api/test", "api/save", "api/apply":
		var p guard.Policy
		var b []byte
		p, b, e = importPolicy(req.Policy, "draft.json")
		if e != nil {
			break
		}
		if action == "api/test" {
			if len(p.Analysis.Plugins) > 0 {
				e = fmt.Errorf("Studio previews cannot run executable analysis plugins.")
				break
			}
			var snap *guard.Snapshot
			snap, e = guard.NewSnapshot(s.root, "worktree", "", s.git)
			if e != nil {
				break
			}
			defer snap.Close()
			opts := guard.Options{StaticOnly: true, Today: time.Now().UTC()}
			rep := guard.Run(p, snap, nil, nil, opts)
			rep.Index = nil
			rep.Edges = nil
			rep.Packages = nil
			response := map[string]any{"report": rep, "complete": completePreview(rep), "policy_sha256": guard.SHA256(b)}
			if req.Compare {
				previous, _, err := workspaceRead(s.root, activeFile)
				if err != nil {
					e = err
					break
				}
				if previous == nil {
					e = fmt.Errorf("Save a project policy first to compare against it.")
					break
				}
				prior, err := guard.DecodePolicy(bytes.NewReader(previous))
				if err != nil {
					e = err
					break
				}
				if len(prior.Analysis.Plugins) > 0 {
					e = fmt.Errorf("The current policy uses an executable plugin. Run a draft test without comparison.")
					break
				}
				before := guard.Run(prior, snap, nil, nil, opts)
				response["delta"] = guard.CompareFindings(before.Diagnostics, rep.Diagnostics)
				response["complete"] = completePreview(before) && completePreview(rep)
			}
			result = response
		} else {
			rel := draftFile
			if action == "api/apply" {
				rel = activeFile
			}
			var rev, backup string
			rev, backup, e = savePolicy(s.root, rel, b, req.Revision)
			result = map[string]string{"revision": rev, "backup": backup, "path": rel}
		}
	default:
		problem(404, "Unknown Studio action.")
		return
	}
	if e != nil {
		code := 422
		if errors.Is(e, errConflict) {
			code = 409
		}
		if os.IsPermission(e) {
			code = 403
		}
		problem(code, e.Error())
		return
	}
	_ = json.NewEncoder(w).Encode(result)
}
func completePreview(rep guard.Report) bool {
	for _, d := range rep.Diagnostics {
		if strings.HasPrefix(d.Rule, "SYS.") {
			return false
		}
	}
	return true
}
