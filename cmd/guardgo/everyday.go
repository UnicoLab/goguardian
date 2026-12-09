package main

import (
	"bytes"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/UnicoLab/goguardian/internal/guard"
)

//go:embed assets/project-ci.yml
var projectCI string

func installProjectCI(root string) (string, error) {
	path, e := workspacePath(root, workflowFile, true)
	if e != nil {
		return "", e
	}
	body := []byte(strings.ReplaceAll(projectCI, "__VERSION__", version))
	e = writeNew(path, body)
	if os.IsExist(e) {
		old, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if bytes.Equal(old, body) {
			return "Already set up " + workflowFile, nil
		}
		return "", fmt.Errorf("%s already exists and differs. Your workflow was kept", workflowFile)
	}
	return "Created " + workflowFile, e
}

func openBrowser(name string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", name)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", name)
	default:
		c = exec.Command("xdg-open", name)
	}
	if e := c.Start(); e != nil {
		return e
	}
	return c.Process.Release()
}
func everyday(args []string, out, errOut io.Writer) int {
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(errOut)
	dir := f.String("root", ".", "project directory")
	var ci, open, useDraft, static bool
	format := "html"
	switch cmd {
	case "setup":
		f.BoolVar(&ci, "ci", false, "also add GitHub Actions checks")
	case "report":
		f.BoolVar(&open, "open", false, "open the saved HTML report")
		f.BoolVar(&useDraft, "draft", false, "preview the saved draft")
		f.BoolVar(&static, "static-only", false, "check static rules only")
		f.StringVar(&format, "format", "html", "html, json, sarif or markdown")
	}
	fail := func(e error) int { fmt.Fprintln(errOut, "GuardGo:", e); return 2 }
	if e := f.Parse(args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if (cmd == "import" && f.NArg() != 1) || (cmd != "import" && f.NArg() != 0) {
		return fail(fmt.Errorf("use guardgo %s%s", cmd, map[bool]string{true: " team.yaml"}[cmd == "import"]))
	}
	root, inGit, e := projectRoot(*dir)
	if e != nil {
		return fail(e)
	}
	switch cmd {
	case "setup", "ci":
		if cmd == "setup" {
			b, _, e := workspaceRead(root, activeFile)
			if e != nil {
				return fail(e)
			}
			if b == nil {
				s, e := guard.NewSnapshot(root, "worktree", "", inGit)
				if e != nil {
					return fail(e)
				}
				defer s.Close()
				p := guard.Propose(guard.Discover(s))
				var buf bytes.Buffer
				if e = guard.WritePolicy(&buf, p); e != nil {
					return fail(e)
				}
				if _, _, e = savePolicy(root, activeFile, buf.Bytes(), ""); e != nil {
					return fail(e)
				}
				fmt.Fprintln(out, "Created", activeFile, "for", p.Project)
			} else {
				if _, e := guard.DecodePolicy(bytes.NewReader(b)); e != nil {
					return fail(e)
				}
				fmt.Fprintln(out, "Using existing", activeFile)
			}
		}
		if ci || cmd == "ci" {
			b, _, e := workspaceRead(root, activeFile)
			if e != nil {
				return fail(e)
			}
			if b == nil {
				return fail(fmt.Errorf("run guardgo setup --ci to create the policy and workflow together"))
			}
			if _, e := guard.DecodePolicy(bytes.NewReader(b)); e != nil {
				return fail(e)
			}
			m, e := installProjectCI(root)
			if e != nil {
				return fail(e)
			}
			fmt.Fprintln(out, m)
			fmt.Fprintln(out, "Commit the workflow and policy to your default branch to start checking pull requests.")
		}
		if cmd == "setup" {
			fmt.Fprintln(out, "Next: guardgo check  ·  guardgo studio  ·  guardgo report")
		}
	case "import":
		file, e := os.Open(f.Arg(0))
		if e != nil {
			return fail(e)
		}
		defer file.Close()
		st, e := file.Stat()
		if e != nil || !st.Mode().IsRegular() {
			return fail(fmt.Errorf("choose a regular policy file"))
		}
		b, e := readLimited(file)
		if e != nil {
			return fail(e)
		}
		_, body, e := importPolicy(b, f.Arg(0))
		if e != nil {
			return fail(e)
		}
		_, sha, e := workspaceRead(root, draftFile)
		if e != nil {
			return fail(e)
		}
		_, bak, e := savePolicy(root, draftFile, body, sha)
		if e != nil {
			return fail(e)
		}
		fmt.Fprintln(out, "Imported draft into", draftFile)
		if bak != "" {
			fmt.Fprintln(out, "Previous draft:", bak)
		}
		fmt.Fprintln(out, "Try guardgo report --draft or guardgo simulate. Use guardgo apply to adopt it.")
	case "apply":
		raw, _, e := workspaceRead(root, draftFile)
		if e != nil {
			return fail(e)
		}
		if raw == nil {
			return fail(fmt.Errorf("no saved draft; import a policy or save one in Studio first"))
		}
		if _, e = guard.DecodePolicy(bytes.NewReader(raw)); e != nil {
			return fail(e)
		}
		_, sha, e := workspaceRead(root, activeFile)
		if e != nil {
			return fail(e)
		}
		_, bak, e := savePolicy(root, activeFile, raw, sha)
		if e != nil {
			return fail(e)
		}
		fmt.Fprintln(out, "Using draft as", activeFile)
		if bak != "" {
			fmt.Fprintln(out, "Previous policy:", bak)
		}
	case "report":
		ext := map[string]string{"html": "html", "json": "json", "markdown": "md", "sarif": "sarif"}[format]
		if ext == "" || open && ext != "html" {
			return fail(fmt.Errorf("use html, json, sarif or markdown; --open needs HTML"))
		}
		ca := []string{"check", "--root", root, "--format", format}
		if useDraft {
			b, _, e := workspaceRead(root, draftFile)
			if e != nil {
				return fail(e)
			}
			if b == nil {
				return fail(fmt.Errorf("no saved draft; import a policy or save one in Studio first"))
			}
			p, e := guard.DecodePolicy(bytes.NewReader(b))
			if e != nil {
				return fail(e)
			}
			if len(p.Analysis.Plugins) > 0 {
				return fail(fmt.Errorf("draft previews cannot run executable analysis plugins"))
			}
			ca = append(ca, "--config", draftFile)
			static = true
		}
		if static {
			ca = append(ca, "--static-only")
		}
		var buf bytes.Buffer
		code := run(ca, &buf, errOut)
		if code == 2 {
			return 2
		}
		if e = localFiles(root); e != nil {
			return fail(e)
		}
		rel := localDir + "/report." + ext
		if useDraft {
			rel = localDir + "/draft-report." + ext
		}
		path, e := workspacePath(root, rel, true)
		if e != nil {
			return fail(e)
		}
		if e = replaceFile(path, buf.Bytes(), 0600); e != nil {
			return fail(e)
		}
		fmt.Fprintf(out, "%s · %s\n", map[bool]string{true: "Findings", false: "Passed"}[code == 1], path)
		if open {
			if e = openBrowser(path); e != nil {
				return fail(e)
			}
		}
		return code
	}
	return 0
}
