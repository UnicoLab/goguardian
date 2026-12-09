package main

import (
	"encoding/json"
	"github.com/UnicoLab/goguardian/internal/guard"
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGuidedFormsAndTerminal(t *testing.T) {
	base := guard.Policy{Version: 1, Project: "Example"}
	for _, recipe := range guard.Recipes() {
		vals := map[string]string{}
		for _, f := range recipe.Fields {
			vals[f.Key] = f.Value
		}
		p, err := recipe.Create(base, vals)
		if err != nil {
			t.Fatalf("%s: %v", recipe.Title, err)
		}
		base = p
	}
	if len(base.Standards) != 2 || len(base.ValidationChecks) != 1 || base.ValidationChecks[0].Command[2] != "./..." {
		t.Fatal(base)
	}
	root := t.TempDir()
	ui := terminalUI{p: guard.Policy{Version: 1, Project: "Terminal sample"}, root: root, target: filepath.Join(root, "draft.json"), recipes: guard.Recipes()}
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(80, 24)
	key := func(k tcell.Key, r rune) { ui.key(tcell.NewEventKey(k, r, tcell.ModNone)); ui.draw(screen) }
	key(tcell.KeyEnter, 0)
	key(tcell.KeyEnter, 0)
	if !ui.dirty || len(ui.p.RequiredPaths) != 1 {
		t.Fatal("form did not update draft")
	}
	key(tcell.KeyRune, '3')
	key(tcell.KeyRune, '/')
	key(tcell.KeyRune, 'R')
	key(tcell.KeyEnter, 0)
	if len(ui.rows()) != 1 {
		t.Fatal("search")
	}
	key(tcell.KeyRune, 'e')
	key(tcell.KeyEnter, 0)
	b, err := os.ReadFile(ui.target)
	if err != nil || !json.Valid(b) || ui.dirty {
		t.Fatal("export failed", err)
	}
	key(tcell.KeyRune, 'e')
	key(tcell.KeyEnter, 0)
	if ui.mode != "export" || !strings.Contains(ui.message, "Export failed") {
		t.Fatal("overwrote draft")
	}
	key(tcell.KeyEsc, 0)
	key(tcell.KeyRune, 'u')
	if len(ui.p.RequiredPaths) != 0 {
		t.Fatal("undo")
	}
	key(tcell.KeyRune, 'q')
	if ui.mode != "quit" {
		t.Fatal("no exit confirmation")
	}
}
