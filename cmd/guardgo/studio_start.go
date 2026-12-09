package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var errStudioProjectFolder = errors.New("choose a project folder with guardgo studio --root PATH; Studio does not scan an entire home folder, Desktop, Documents, Downloads, Library or filesystem root")

func studioProjectRoot(dir string) (string, bool, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false, err
	}
	if real, err := filepath.EvalSymlinks(home); err == nil {
		home = real
	}
	equal := func(a, b string) bool {
		if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
			return strings.EqualFold(a, b)
		}
		return a == b
	}
	excluded := func(path string) bool {
		path = filepath.Clean(path)
		if filepath.Dir(path) == path {
			return true
		}
		for p := home; ; p = filepath.Dir(p) {
			if equal(path, p) {
				return true
			}
			if filepath.Dir(p) == p {
				break
			}
		}
		for _, name := range []string{"Desktop", "Documents", "Downloads", "Library"} {
			if equal(path, filepath.Join(home, name)) {
				return true
			}
		}
		return false
	}
	return projectRootWithin(dir, excluded)
}

func newStudioPlayground() (string, error) {
	root, err := os.MkdirTemp("", "goguardian-playground-")
	if err != nil {
		return "", err
	}
	for name, content := range map[string]string{
		"README.md": "# GoGuardian playground\n\nChoose Test draft in Studio. Add CONTRIBUTING.md here and test again to clear the finding.\n",
		activeFile:  "{\n  \"version\": 1,\n  \"project\": \"GoGuardian Playground\",\n  \"required_paths\": [\"README.md\", \"CONTRIBUTING.md\"]\n}\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			os.RemoveAll(root)
			return "", err
		}
	}
	return root, nil
}
