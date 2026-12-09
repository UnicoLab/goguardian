package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/UnicoLab/goguardian/internal/guard"
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

type termRow struct {
	title, detail string
	index         int
}
type terminalUI struct {
	p                            guard.Policy
	snapshot                     *guard.Snapshot
	source, root, target         string
	draftRevision                string
	sharedDraft                  bool
	packs                        []guard.RulePack
	recipes                      []guard.Recipe
	recommended                  map[string]bool
	history                      []guard.Policy
	report                       *guard.Report
	tab, cursor                  int
	filter, message, mode, input string
	recipe, field                int
	values                       map[string]string
	fresh, dirty                 bool
}

var tabs = []string{"Setup", "Packs", "Draft", "Readiness", "Findings"}

func runTerminal(p guard.Policy, d guard.Discovery, s *guard.Snapshot, root, target, source string) error {
	packs, err := guard.BuiltinPacks()
	if err != nil {
		return err
	}
	t := terminalUI{p: p, root: root, snapshot: s, target: target, source: source, packs: packs, recipes: guard.Recipes(), recommended: map[string]bool{}, message: "Choose a guided action to start. Your approved policy stays unchanged."}
	if filepath.Clean(target) == filepath.Join(root, draftFile) {
		raw, revision, e := workspaceRead(root, draftFile)
		if e != nil {
			return e
		}
		if raw != nil {
			saved, e := guard.DecodePolicy(strings.NewReader(string(raw)))
			if e != nil {
				return e
			}
			t.p = saved
			t.source = "Saved project draft"
		}
		t.sharedDraft = true
		t.draftRevision = revision
	}
	for _, r := range guard.RecommendPacks(d) {
		t.recommended[r.Name] = true
	}
	sort.SliceStable(t.packs, func(i, j int) bool { return t.recommended[t.packs[i].Name] && !t.recommended[t.packs[j].Name] })
	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("open an interactive terminal or use guardgo studio: %w", err)
	}
	if err = screen.Init(); err != nil {
		return fmt.Errorf("initialize terminal: %w", err)
	}
	defer screen.Fini()
	for {
		t.draw(screen)
		switch e := screen.PollEvent().(type) {
		case nil:
			return nil
		case *tcell.EventResize:
			screen.Sync()
		case *tcell.EventKey:
			if t.key(e) {
				return nil
			}
		}
	}
}

func (t *terminalUI) rows() []termRow {
	out := []termRow{}
	add := func(title, detail string, index int) {
		if strings.Contains(strings.ToLower(title+" "+detail), strings.ToLower(t.filter)) {
			out = append(out, termRow{title, detail, index})
		}
	}
	switch t.tab {
	case 0:
		for i, r := range t.recipes {
			add(r.Title, r.Description, i)
		}
	case 1:
		for i, p := range t.packs {
			label := p.Name
			if t.recommended[p.Name] {
				label += "  • suggested"
			}
			add(label, fmt.Sprintf("%d standards, %d component definitions, %d independent checks. Enter adds this pack to the draft.", len(p.Standards), len(p.Components), len(p.Checks)), i)
		}
	case 2:
		for _, v := range t.p.RequiredPaths {
			add("Require  "+v, "The repository must contain a matching file.", 0)
		}
		for _, v := range t.p.Protected {
			add("Protect  "+v, "Changes are checked against the selected base snapshot.", 0)
		}
		for _, v := range t.p.Standards {
			add(v.ID, v.Instruction+"  •  "+v.Severity+"  •  "+v.Reason, 0)
		}
		for _, v := range t.p.Components {
			add(v.ID, "Component roots: "+strings.Join(v.Roots, ", "), 0)
		}
		for _, v := range t.p.ValidationChecks {
			add(v.ID, v.Description+"  •  "+strings.Join(v.Command, " "), 0)
		}
		for _, v := range t.p.Layers {
			add(v.Name, strings.Join(v.Paths, ", ")+"  •  May import: "+strings.Join(v.MayImport, ", "), 0)
		}
	case 3:
		for _, v := range guard.Readiness(t.root, t.p) {
			status := "Missing"
			if v.Ready {
				status = "Ready"
			}
			add(status+"  "+v.ID, v.Detail, 0)
		}
	case 4:
		if t.report != nil {
			for _, d := range t.report.Diagnostics {
				add(d.Severity+"  "+d.Rule, fmt.Sprintf("%s:%d   %s   %s", d.Path, d.Line, d.Message, d.Hint), 0)
			}
		}
	}
	return out
}

func (t *terminalUI) change(next guard.Policy) {
	t.history = append(t.history, t.p)
	t.p = next
	t.dirty = true
	t.report = nil
}
func (t *terminalUI) beginRecipe(i int) {
	t.recipe, t.field, t.mode = i, 0, "form"
	t.values = map[string]string{}
	for _, f := range t.recipes[i].Fields {
		t.values[f.Key] = f.Value
	}
	t.loadField()
}
func (t *terminalUI) loadField() {
	f := t.recipes[t.recipe].Fields[t.field]
	t.input = t.values[f.Key]
	t.fresh = true
	t.message = f.Label
}
func (t *terminalUI) applyInput() {
	switch t.mode {
	case "search":
		t.filter = t.input
		t.cursor = 0
		t.mode = ""
		t.message = "Search applied. Press / to change it or Esc to clear."
	case "export":
		name := strings.TrimSpace(t.input)
		if name == "" {
			t.message = "Enter a destination filename."
			return
		}
		if !filepath.IsAbs(name) {
			name = filepath.Join(t.root, name)
		}
		if filepath.Base(name) == ".guardgo.json" {
			t.message = "Choose a draft filename. The approved policy is reserved."
			return
		}
		if err := t.p.Validate(); err != nil {
			t.message = err.Error()
			return
		}
		b, err := json.MarshalIndent(t.p, "", "  ")
		if err == nil {
			data := append(b, '\n')
			if t.sharedDraft && filepath.Clean(name) == filepath.Join(t.root, draftFile) {
				var rev string
				rev, _, err = savePolicy(t.root, draftFile, data, t.draftRevision)
				if err == nil {
					t.draftRevision = rev
				}
			} else {
				err = writeNew(name, data)
			}
		}
		if err != nil {
			t.message = "Export failed: " + err.Error()
			return
		}
		t.mode = ""
		t.dirty = false
		t.message = "Validated and exported " + name
	case "form":
		r := t.recipes[t.recipe]
		f := r.Fields[t.field]
		if !f.Optional && strings.TrimSpace(t.input) == "" {
			t.message = f.Label + " is required."
			return
		}
		t.values[f.Key] = t.input
		if t.field+1 < len(r.Fields) {
			t.field++
			t.loadField()
			return
		}
		next, err := r.Create(t.p, t.values)
		if err != nil {
			t.message = err.Error()
			return
		}
		t.change(next)
		t.mode = ""
		t.message = "Added to the draft. Press 3 to inspect, u to undo, or e to export."
	}
}
func (t *terminalUI) scan() {
	if len(t.p.Analysis.Plugins) > 0 {
		t.message = "Terminal preview cannot run external plugins."
		return
	}
	s := t.snapshot
	if s != nil && s.Kind == "worktree" {
		_, e := guard.GitRoot(t.root)
		latest, err := guard.NewSnapshot(t.root, "worktree", "", e == nil)
		if err != nil {
			t.message = err.Error()
			return
		}
		defer latest.Close()
		s = latest
	}
	r := guard.Run(t.p, s, nil, map[string]bool{}, guard.Options{StaticOnly: true, Today: time.Now().UTC()})
	t.tab, t.cursor, t.filter, t.report = 4, 0, "", &r
	t.message = fmt.Sprintf("Static preview: %d errors, %d warnings. External validation checks were not run.", r.Errors, r.Warnings)
}
func (t *terminalUI) key(k *tcell.EventKey) bool {
	if k.Key() == tcell.KeyCtrlC {
		return true
	}
	if t.mode == "quit" {
		if k.Rune() == 'y' {
			return true
		}
		t.mode = ""
		t.message = "Kept the current draft."
		return false
	}
	if t.mode != "" {
		field := guard.RecipeField{}
		if t.mode == "form" {
			field = t.recipes[t.recipe].Fields[t.field]
		}
		switch k.Key() {
		case tcell.KeyEsc:
			t.mode = ""
			t.message = "Cancelled."
		case tcell.KeyEnter:
			t.applyInput()
		case tcell.KeyBacktab:
			if t.mode == "form" && t.field > 0 {
				t.values[field.Key] = t.input
				t.field--
				t.loadField()
			}
		case tcell.KeyLeft, tcell.KeyRight, tcell.KeyUp, tcell.KeyDown:
			if n := len(field.Options); n > 0 {
				delta := 1
				if k.Key() == tcell.KeyLeft || k.Key() == tcell.KeyUp {
					delta = -1
				}
				for i, v := range field.Options {
					if v == t.input {
						t.input = field.Options[(i+delta+n)%n]
						break
					}
				}
			}
		case tcell.KeyCtrlU:
			if len(field.Options) == 0 {
				t.input = ""
				t.fresh = false
			}
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			if len(field.Options) == 0 {
				r := []rune(t.input)
				if len(r) > 0 {
					t.input = string(r[:len(r)-1])
				}
				t.fresh = false
			}
		case tcell.KeyRune:
			if len(field.Options) == 0 && unicode.IsPrint(k.Rune()) && len(t.input) < 2048 {
				if t.fresh {
					t.input = ""
					t.fresh = false
				}
				t.input += string(k.Rune())
			}
		}
		return false
	}
	moveTab := func(i int) { t.tab = (i + len(tabs)) % len(tabs); t.cursor = 0; t.filter = ""; t.message = "" }
	rows := t.rows()
	if k.Key() == tcell.KeyRune {
		switch r := k.Rune(); {
		case r >= '1' && r <= '5':
			moveTab(int(r - '1'))
		case r == 'q':
			if !t.dirty {
				return true
			}
			t.mode = "quit"
			t.message = "Discard unexported changes and quit? y / n"
		case r == 'e':
			t.mode, t.input, t.fresh = "export", t.target, true
			t.message = "Export a new, validated draft. Existing files are never overwritten."
		case r == '/':
			t.mode, t.input, t.fresh = "search", t.filter, true
			t.message = "Filter this list"
		case r == 'u':
			if n := len(t.history); n > 0 {
				t.p = t.history[n-1]
				t.history = t.history[:n-1]
				t.cursor = 0
				t.report = nil
				t.dirty = true
				t.message = "Undid the last change."
			}
		case r == 'r':
			t.scan()
		case r == 'j':
			if t.cursor+1 < len(rows) {
				t.cursor++
			}
		case r == 'k':
			if t.cursor > 0 {
				t.cursor--
			}
		}
		return false
	}
	switch k.Key() {
	case tcell.KeyTab, tcell.KeyRight:
		moveTab(t.tab + 1)
	case tcell.KeyBacktab, tcell.KeyLeft:
		moveTab(t.tab - 1)
	case tcell.KeyEsc:
		t.filter = ""
		t.cursor = 0
		t.message = ""
	case tcell.KeyUp:
		if t.cursor > 0 {
			t.cursor--
		}
	case tcell.KeyDown:
		if t.cursor+1 < len(rows) {
			t.cursor++
		}
	case tcell.KeyPgDn:
		t.cursor = min(max(0, len(rows)-1), t.cursor+8)
	case tcell.KeyPgUp:
		t.cursor = max(0, t.cursor-8)
	case tcell.KeyEnter:
		if t.cursor < len(rows) {
			row := rows[t.cursor]
			switch t.tab {
			case 0:
				t.beginRecipe(row.index)
			case 1:
				next, err := guard.ComposePolicy(t.p, []guard.RulePack{t.packs[row.index]})
				if err != nil {
					t.message = err.Error()
				} else {
					t.change(next)
					t.message = "Added " + t.packs[row.index].Name + " to the draft."
				}
			default:
				t.message = row.detail
			}
		} else if t.tab == 4 {
			t.scan()
		}
	}
	return false
}

func (t *terminalUI) draw(s tcell.Screen) {
	w, h := s.Size()
	bg := tcell.ColorDefault
	base := tcell.StyleDefault.Background(bg)
	hi := base.Foreground(tcell.ColorLightGreen).Bold(true)
	muted := base.Foreground(tcell.ColorSilver)
	selected := base.Foreground(tcell.ColorWhite).Background(tcell.NewHexColor(0x235b49))
	s.Clear()
	s.HideCursor()
	line := func(y int, str string, style tcell.Style) {
		if y < 0 || y >= h {
			return
		}
		x := 1
		for _, r := range str {
			if !unicode.IsPrint(r) {
				r = ' '
			}
			width := runewidth.RuneWidth(r)
			if width < 1 {
				continue
			}
			if x+width > w-1 {
				break
			}
			s.SetContent(x, y, r, nil, style)
			x += width
		}
	}
	line(0, "GoGuardian   /   Policy Studio", hi)
	line(1, t.p.Project+"   ·   Local draft", muted)
	line(3, fmt.Sprintf("%d / %s    Tab or 1–5 to switch", t.tab+1, tabs[t.tab]), hi)
	line(4, "1 Setup    2 Packs    3 Draft    4 Readiness    5 Findings", muted)
	lines := func(y, last int, str string, style tcell.Style) int {
		var words []string
		size := 0
		for _, word := range strings.Fields(str) {
			if y >= last {
				break
			}
			n := runewidth.StringWidth(word)
			if size+n+1 > w-3 && len(words) > 0 {
				line(y, strings.Join(words, " "), style)
				y++
				words = nil
				size = 0
			}
			words = append(words, word)
			size += n + 1
		}
		if y < last && len(words) > 0 {
			line(y, strings.Join(words, " "), style)
			y++
		}
		return y
	}
	if t.mode == "form" || t.mode == "search" || t.mode == "export" {
		title := "Filter list"
		if t.mode == "export" {
			title = "Export draft"
		}
		if t.mode == "form" {
			r := t.recipes[t.recipe]
			title = fmt.Sprintf("%s   •   %d/%d", r.Title, t.field+1, len(r.Fields))
		}
		line(6, title, hi)
		y := lines(8, h-5, t.message, base)
		line(y+1, "› "+t.input, selected)
		hint := "Type to replace  ·  Enter continue  ·  Shift+Tab back  ·  Esc cancel"
		if t.mode == "form" && len(t.recipes[t.recipe].Fields[t.field].Options) > 0 {
			hint = "← → choose  ·  Enter continue  ·  Esc cancel"
		}
		line(h-2, hint, muted)
	} else {
		rows := t.rows()
		n := max(1, h-15)
		start := max(0, t.cursor-n+1)
		for i := start; i < len(rows) && i < start+n; i++ {
			prefix := "  "
			style := base
			if i == t.cursor {
				prefix = "› "
				style = selected
			}
			line(6+i-start, prefix+rows[i].title, style)
		}
		if len(rows) == 0 {
			hint := "No matching items."
			if t.tab == 4 && t.report == nil {
				hint = "Press r to run a static preview of the draft."
			} else if t.tab == 4 && len(t.report.Diagnostics) == 0 {
				hint = "No static findings. Independent tests remain separate."
			}
			line(6, hint, muted)
		}
		if t.cursor < len(rows) {
			lines(h-8, h-5, rows[t.cursor].detail, muted)
		}
		lines(h-5, h-2, t.message, hi)
		line(h-2, "↑↓ move   Enter choose   / filter   r review   u undo   e export   q quit", muted)
	}
	s.Show()
}
