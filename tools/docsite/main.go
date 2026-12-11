// docsite prepares Hugo sources and publishes an explicit catalog of immutable
// documentation snapshots. It is a maintainer tool, not a runtime dependency.
package main

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

const repository = "https://github.com/UnicoLab/goguardian"

var versionRE = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?$`)
var pageRE = regexp.MustCompile(`^docs/(?:[a-z0-9-]+/)*[a-z0-9-]+$`)
var markdownLink = regexp.MustCompile(`\]\(([^\s()]+)\)`)
var relrefRE = regexp.MustCompile(`\{\{<\s*relref\s+"([^"#]+)(?:#[^"]*)?"\s*>\}\}`)
var shaRE = regexp.MustCompile(`^[0-9a-f]{40}(?:[0-9a-f]{24})?$`)

type Version struct {
	Version string `json:"version"`
	Ref     string `json:"ref"`
	Commit  string `json:"commit,omitempty"`
}

type Catalog struct {
	Latest   string    `json:"latest"`
	Versions []Version `json:"versions"`
}

type Reference struct {
	Source string `json:"source"`
	Page   string `json:"page"`
	Title  string `json:"title"`
	Weight int    `json:"weight"`
}

func readJSON(filename string, value any) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, value); err != nil {
		return fmt.Errorf("%s: %w", filename, err)
	}
	return nil
}

func writeJSON(filename string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, append(data, '\n'), 0o644)
}

func normalizeBase(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || u.RawPath != "" {
		return "", fmt.Errorf("base URL must be an absolute HTTP(S) URL with no credentials, query, fragment or encoded path")
	}
	if strings.Contains(u.Path, "\\") || strings.Contains(u.Path, "//") || (u.Path != "" && path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") && u.Path != "/") {
		return "", fmt.Errorf("base URL must use a clean path")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/"
	return u.String(), nil
}

func loadCatalog(repo string) (Catalog, error) {
	var c Catalog
	if err := readJSON(filepath.Join(repo, "site", "versions.json"), &c); err != nil {
		return c, err
	}
	seen := map[string]bool{}
	for _, v := range c.Versions {
		if !versionRE.MatchString(v.Version) || v.Ref != "docs/"+v.Version || seen[v.Version] || (v.Commit != "" && !shaRE.MatchString(v.Commit)) {
			return c, fmt.Errorf("invalid/duplicate version entry: %+v (expected docs/<version> tag)", v)
		}
		seen[v.Version] = true
	}
	if !seen[c.Latest] {
		return c, errors.New("latest must name an explicitly listed version")
	}
	return c, nil
}

func git(repo string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, stderr.String())
	}
	return data, nil
}

func resolve(repo, ref string) (string, error) {
	data, err := git(repo, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	sha := strings.TrimSpace(string(data))
	if !shaRE.MatchString(sha) {
		return "", errors.New("invalid Git commit identity")
	}
	return sha, nil
}

// A source archive has no .git directory. Preview it using the recorded source
// identity, but keep the visible preview label; immutable builds still require Git.
func previewIdentity(repo string, c Catalog) (string, error) {
	if _, err := os.Lstat(filepath.Join(repo, ".git")); err == nil {
		return resolve(repo, "HEAD")
	} else if !os.IsNotExist(err) {
		return "", err
	}
	// GitHub source archives expand this marker even for the first snapshot,
	// whose own commit cannot be embedded in the catalog before it exists.
	if raw, err := os.ReadFile(filepath.Join(repo, "site", "archive-commit")); err == nil {
		if sha := strings.TrimSpace(string(raw)); shaRE.MatchString(sha) {
			return sha, nil
		}
	}
	for _, v := range c.Versions {
		if v.Version == c.Latest && shaRE.MatchString(v.Commit) {
			return v.Commit, nil
		}
	}
	return "", errors.New("source-only preview requires a pinned latest commit in site/versions.json")
}

// extract accepts only ordinary files and directories within the temporary
// destination. No symlink, hardlink, device or traversal can enter the site.
func extract(r io.Reader, dst string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(h.Name, "/")
		if !fs.ValidPath(name) || name == "." || !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\:") {
			return fmt.Errorf("invalid archive path: %q", name)
		}
		if h.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		target := filepath.Join(dst, filepath.FromSlash(name))
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if h.Size > 32<<20 {
				return fmt.Errorf("documentation input exceeds 32 MiB: %s", name)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(f, tr)
			closeErr := f.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		default:
			return fmt.Errorf("non-regular archive input: %s", name)
		}
	}
}

func copySite(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		// Only explicit source trees and config/module manifests are staged.
		first := strings.Split(filepath.ToSlash(rel), "/")[0]
		allowed := map[string]bool{"assets": true, "content": true, "layouts": true, "static": true, "i18n": true, "hugo.json": true, "go.mod": true, "go.sum": true}
		if !allowed[first] {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("non-regular site input: %s", p)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func writePage(dst, page, title string, weight int, text string) error {
	if !pageRE.MatchString(page) && page != "versions/_index" {
		return fmt.Errorf("invalid page: %q", page)
	}
	file := filepath.Join(dst, "content", filepath.FromSlash(page)+".md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	quoted, _ := json.Marshal(title)
	data := fmt.Sprintf("---\ntitle: %s\nweight: %d\n---\n\n%s\n", quoted, weight, text)
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.WriteString(f, data)
	return err
}

func escapedPath(p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func convertReference(src, sha, siteBase string, refs map[string]string, body string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		lines = lines[1:]
	}
	var problem error
	fence := ""
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			mark := trim[:3]
			if fence == "" {
				fence = mark
			} else if fence == mark {
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		lines[i] = markdownLink.ReplaceAllStringFunc(line, func(m string) string {
			target := markdownLink.FindStringSubmatch(m)[1]
			u, err := url.Parse(target)
			if err != nil {
				problem = err
				return m
			}
			if u.IsAbs() || u.Host != "" || u.Path == "" {
				return m
			}
			if strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "\\") {
				problem = fmt.Errorf("invalid local reference: %s", target)
				return m
			}
			local := path.Clean(path.Join("docs", u.Path))
			if !fs.ValidPath(local) || local == "." {
				problem = fmt.Errorf("reference escapes repo: %s", target)
				return m
			}
			if page, ok := refs[local]; ok && u.RawQuery == "" {
				return `]({{< relref "/` + page + `" >}}` + func() string {
					if u.Fragment != "" {
						return "#" + u.EscapedFragment()
					}
					return ""
				}() + `)`
			}
			info, err := os.Stat(filepath.Join(src, filepath.FromSlash(local)))
			if err != nil {
				problem = fmt.Errorf("missing local reference %s: %w", local, err)
				return m
			}
			kind := "blob"
			if info.IsDir() {
				kind = "tree"
			}
			link := repository + "/" + kind + "/" + sha + "/" + escapedPath(local)
			if asset, ok := strings.CutPrefix(local, "site/static/"); ok && info.Mode().IsRegular() {
				link = siteBase + escapedPath(asset)
			}
			if u.RawQuery != "" {
				link += "?" + u.RawQuery
			}
			if u.Fragment != "" {
				link += "#" + u.EscapedFragment()
			}
			return "](" + link + ")"
		})
		if problem != nil {
			return "", problem
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}

func checkRefs(dst string) error {
	content := filepath.Join(dst, "content")
	return filepath.WalkDir(content, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range relrefRE.FindAllStringSubmatch(string(data), -1) {
			name := strings.TrimPrefix(m[1], "/")
			if !fs.ValidPath(name) {
				return fmt.Errorf("invalid relref %q in %s", m[1], p)
			}
			file := filepath.Join(content, filepath.FromSlash(name))
			found := false
			for _, candidate := range []string{file, file + ".md", filepath.Join(file, "_index.md")} {
				if st, e := os.Stat(candidate); e == nil && st.Mode().IsRegular() {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("missing relref %q in %s", m[1], p)
			}
		}
		return nil
	})
}

func prepare(src, dst, siteBase, rootBase string, v Version, c Catalog, preview bool) error {
	if err := os.Mkdir(dst, 0o755); err != nil {
		return err
	}
	if err := copySite(filepath.Join(src, "site"), dst); err != nil {
		return err
	}
	var entries []Reference
	if err := readJSON(filepath.Join(src, "site", "references.json"), &entries); err != nil {
		return err
	}
	refs := map[string]string{}
	pages := map[string]bool{}
	for _, entry := range entries {
		if filepath.Base(entry.Source) != entry.Source || !strings.HasSuffix(entry.Source, ".md") || !pageRE.MatchString(entry.Page) || entry.Title == "" || pages[entry.Page] || refs["docs/"+entry.Source] != "" {
			return fmt.Errorf("invalid reference entry: %+v", entry)
		}
		refs["docs/"+entry.Source] = entry.Page
		pages[entry.Page] = true
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(src, "docs", entry.Source))
		if err != nil {
			return err
		}
		text, err := convertReference(src, v.Commit, siteBase, refs, string(data))
		if err != nil {
			return fmt.Errorf("%s: %w", entry.Source, err)
		}
		if err := writePage(dst, entry.Page, entry.Title, entry.Weight, text); err != nil {
			return err
		}
	}
	var config map[string]any
	if err := readJSON(filepath.Join(dst, "hugo.json"), &config); err != nil {
		return err
	}
	config["baseURL"] = siteBase
	params, ok := config["params"].(map[string]any)
	if !ok {
		return errors.New("hugo params must be an object")
	}
	label := v.Version
	if preview {
		label += " (local preview)"
	}
	params["docsversion"] = label
	params["docscommit"] = v.Commit
	menu, ok := config["menu"].(map[string]any)
	if !ok {
		return errors.New("hugo menu must be an object")
	}
	mainMenu, ok := menu["main"].([]any)
	if !ok {
		return errors.New("hugo menu.main must be an array")
	}
	found := false
	for _, item := range mainMenu {
		m, ok := item.(map[string]any)
		if !ok {
			return errors.New("invalid main menu item")
		}
		if m["identifier"] == "versions" {
			m["name"] = label
			found = true
			if !preview {
				delete(m, "pageRef")
			}
		}
	}
	if !found {
		return errors.New("missing versions menu")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "You are reading **%s**.\n\nSource commit: `%s`.\n\n", label, v.Commit)
	if preview {
		b.WriteString("This local preview uses the working tree, which can differ from the tagged release. No other version is built in preview mode.\n")
	} else {
		b.WriteString("Each release has its own static pages, assets and search index. The latest alias redirects to the explicitly selected release.\n\n")
		mainMenu = append(mainMenu, map[string]any{"identifier": "docs-latest", "name": "Latest (selected release)", "parent": "versions", "url": rootBase + "latest/", "weight": 1})
		fmt.Fprintf(&b, "- [Latest documentation](%slatest/)\n", rootBase)
		for i, release := range c.Versions {
			link := rootBase + "versions/" + release.Version + "/"
			name := release.Version
			if release.Version == v.Version {
				name += " (current)"
			}
			if release.Version == c.Latest {
				name += " · latest"
			}
			mainMenu = append(mainMenu, map[string]any{"identifier": "docs-version-" + release.Version, "name": name, "parent": "versions", "url": link, "weight": i + 2})
			fmt.Fprintf(&b, "- [%s](%s) — `%s`\n", name, link, release.Commit)
		}
		mainMenu = append(mainMenu, map[string]any{"identifier": "docs-version-index", "name": "All versions & source commits", "parent": "versions", "pageRef": "/versions", "weight": len(c.Versions) + 2})
	}
	menu["main"] = mainMenu
	if err := writePage(dst, "versions/_index", "Documentation versions", 3, b.String()); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dst, "hugo.json"), config); err != nil {
		return err
	}
	return checkRefs(dst)
}

func newDirectory(p string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(p, 0o755); err != nil {
		return fmt.Errorf("output directory must be new: %w", err)
	}
	return nil
}

type renderer func(src, dst string) error

func renderHugo(src, dst string) error {
	// The theme is pinned in the separate docs module; checksums are resolved by
	// the Go module checksum database on first build. Never modify the engine module.
	mod := exec.Command("go", "mod", "download")
	mod.Dir = src
	mod.Env = append(os.Environ(), "GOWORK=off")
	mod.Stdout = os.Stderr
	mod.Stderr = os.Stderr
	if err := mod.Run(); err != nil {
		return fmt.Errorf("download pinned Hugo module: %w", err)
	}
	cmd := exec.Command("hugo", "--source", src, "--destination", dst, "--gc", "--minify", "--printPathWarnings")
	cmd.Env = append(os.Environ(), "GOWORK=off", "HUGO_ENVIRONMENT=production")
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Hugo rendering failed: %w", err)
	}
	return verifyRendered(dst)
}

func verifyRendered(dst string) error {
	for _, name := range []string{"index.html", "docs/index.html", "docs/start/quickstart/index.html", "docs/reference/rules/index.html", "showcase/index.html", "versions/index.html", "images/policy-studio-preview.png", "images/validation-cockpit-preview.png"} {
		st, err := os.Stat(filepath.Join(dst, filepath.FromSlash(name)))
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return fmt.Errorf("missing/empty rendered artifact %s", name)
		}
	}
	return nil
}

var redirectTemplate = template.Must(template.New("redirect").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="robots" content="noindex"><meta name="viewport" content="width=device-width, initial-scale=1"><title>GoGuardian documentation</title><link rel="canonical" href="{{.}}"><meta http-equiv="refresh" content="0; url={{.}}"></head><body><p>Continue to <a href="{{.}}">GoGuardian documentation</a>.</p><script>location.replace({{.}} + location.search + location.hash);</script></body></html>`))

func redirect(file, destination string) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	return redirectTemplate.Execute(f, destination)
}

func aliases(out, base, latest string) error {
	versionDir := filepath.Join(out, "versions", latest)
	versionURL := base + "versions/" + latest + "/"
	if err := redirect(filepath.Join(out, "index.html"), versionURL); err != nil {
		return err
	}
	if err := filepath.WalkDir(versionDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".html") {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("invalid rendered file: %s", p)
		}
		rel, err := filepath.Rel(versionDir, p)
		if err != nil {
			return err
		}
		relURL := strings.TrimSuffix(filepath.ToSlash(rel), "index.html")
		// Only index.html as the final path segment is a directory URL.
		if filepath.Base(rel) != "index.html" {
			relURL = filepath.ToSlash(rel)
		}
		return redirect(filepath.Join(out, "latest", rel), versionURL+escapedPath(relURL))
	}); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(out, ".nojekyll"), nil, 0o644)
}

func build(repo, out, base string, c Catalog, render renderer) error {
	// Resolve all tags once before any rendering. Never let a moving ref change
	// the content partway through a build.
	for i, v := range c.Versions {
		sha, err := resolve(repo, "refs/tags/"+v.Ref)
		if err != nil {
			return err
		}
		if v.Commit == "" || v.Commit != sha {
			return fmt.Errorf("documentation tag %s must match the pinned commit in site/versions.json (got %s, expected %s)", v.Ref, sha, v.Commit)
		}
		c.Versions[i].Commit = sha
	}
	if err := newDirectory(out); err != nil {
		return err
	}
	for _, v := range c.Versions {
		fmt.Fprintf(os.Stderr, "Building %s from %s\n", v.Version, v.Commit)
		err := func() error {
			work, err := os.MkdirTemp("", "goguardian-docs-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(work)
			archive, err := git(repo, "archive", "--format=tar", v.Commit, "site", "docs", "examples", "integrations")
			if err != nil {
				return err
			}
			source := filepath.Join(work, "source")
			if err := os.Mkdir(source, 0o755); err != nil {
				return err
			}
			if err := extract(bytes.NewReader(archive), source); err != nil {
				return err
			}
			site := filepath.Join(work, "site")
			if err := prepare(source, site, base+"versions/"+v.Version+"/", base, v, c, false); err != nil {
				return err
			}
			dest := filepath.Join(out, "versions", v.Version)
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			return render(site, dest)
		}()
		if err != nil {
			return fmt.Errorf("%s: %w", v.Version, err)
		}
	}
	if err := aliases(out, base, c.Latest); err != nil {
		return err
	}
	return writeJSON(filepath.Join(out, "versions.json"), c)
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: docsite prepare|preview|build|lint [--repo .] [--out NEW_DIR] [--base-url URL]")
	}
	mode := args[0]
	f := flag.NewFlagSet(mode, flag.ContinueOnError)
	repoFlag := f.String("repo", ".", "GoGuardian repository root")
	outFlag := f.String("out", "", "new output directory")
	baseFlag := f.String("base-url", "http://localhost:1313/", "root site URL including Pages project path")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	repo, err := filepath.Abs(*repoFlag)
	if err != nil {
		return err
	}
	base, err := normalizeBase(*baseFlag)
	if err != nil {
		return err
	}
	c, err := loadCatalog(repo)
	if err != nil {
		return err
	}
	if mode == "lint" {
		work, err := os.MkdirTemp("", "goguardian-docs-lint-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(work)
		sha, err := previewIdentity(repo, c)
		if err != nil {
			return err
		}
		return prepare(repo, filepath.Join(work, "site"), base, base, Version{Version: c.Latest, Commit: sha}, c, true)
	}
	if *outFlag == "" {
		return errors.New("--out is required and must be a new directory")
	}
	out, err := filepath.Abs(*outFlag)
	if err != nil {
		return err
	}
	if mode == "build" {
		return build(repo, out, base, c, renderHugo)
	}
	if mode != "prepare" && mode != "preview" {
		return fmt.Errorf("unknown mode %q", mode)
	}
	sha, err := previewIdentity(repo, c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if mode == "prepare" {
		return prepare(repo, out, base, base, Version{Version: c.Latest, Commit: sha}, c, true)
	}
	work, err := os.MkdirTemp("", "goguardian-docs-preview-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	site := filepath.Join(work, "site")
	if err := prepare(repo, site, base, base, Version{Version: c.Latest, Commit: sha}, c, true); err != nil {
		return err
	}
	if err := newDirectory(out); err != nil {
		return err
	}
	return renderHugo(site, out)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "docsite:", err)
		os.Exit(1)
	}
}
