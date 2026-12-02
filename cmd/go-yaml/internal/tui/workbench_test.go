// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/textarea"
)

func TestWorkspaceSettings(t *testing.T) {
	s := defaultWorkspace()
	s.Input = "foo: bar\n\n"
	o := s.Outputs[1]
	text := "result\n"
	o.Text = &text
	s.Outputs[1] = o
	data, err := encodeWorkspace(s)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "output-count:") || !strings.Contains(string(data), "  2:") {
		t.Fatal(string(data))
	}
	got, err := decodeWorkspace(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, got) {
		t.Fatalf("roundtrip: %#v", got)
	}
	for _, bad := range []string{"outputs: {}", "outputs: {2: {}}", "outputs: {1: {}, 3: {}}"} {
		if _, err := decodeWorkspace([]byte("layout: columns\n" + bad)); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestWorkspaceMigration(t *testing.T) {
	for _, data := range []string{"version: 1\nargs: [-J, -o, unicode]\nlive: true\nlayout: 1\n", "live: true\nlayout: stacked\noutput: json-pretty\noptions:\n  unicode: true\n"} {
		s, err := decodeWorkspace([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		if s.Count != 1 || s.Layout != "stacked" || s.Outputs[1].Format != "json-pretty" || s.Outputs[1].Options["unicode"] == nil || !*s.Outputs[1].Options["unicode"] {
			t.Fatalf("migration: %+v", s)
		}
		if len(s.Outputs) != 1 {
			t.Fatal("changed hidden slot")
		}
	}
}

func testWorkbench(t *testing.T) *workbench {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	base := &tuiModel{input: textarea.New(), config: textarea.New()}
	base.input.CharLimit = 0
	base.config.CharLimit = 0
	base.input.SetValue("foo: bar\n")
	data, _ := encodeTUISession(tuiSession{Version: 1, Args: []string{"-y"}, Live: true})
	base.config.SetValue(string(data))
	w := newWorkbench(base, StartOptions{OutputFormats: []string{"yaml"}})
	for i := 2; i <= 6; i++ {
		w.settings.Outputs[i] = defaultOutput()
	}
	w.width = 300
	w.height = 60
	w.geometry()
	t.Cleanup(w.stop)
	return w
}

func TestWorkspaceIndependentOutputs(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 6
	w.settings.Live = false
	w.sync()
	w.setFocus(workFocus{"output", 4})
	w.openSide("output")
	w.panes[4].editor.controls.selected = 1
	if cmd := w.activateSide(); cmd == nil {
		t.Fatal("option edit should run even with live off")
	}
	if w.settings.Outputs[5].Options[tuiBooleans[0]] == nil {
		t.Fatal("option not changed")
	}
	for i := range w.panes {
		if i != 4 && w.panes[i].generation != 0 {
			t.Fatalf("ran unrelated slot %d", i)
		}
	}
	w.Update(paneResult{4, w.panes[4].generation, "fifth"})
	w.Update(paneResult{4, w.panes[4].generation - 1, "stale"})
	if !strings.Contains(w.panes[4].view.View(), "fifth") {
		t.Fatal("stale result overwrote output")
	}
	w.menu = "format"
	w.choice = 3
	w.selectMenu()
	if w.settings.Outputs[5].Format != "json-pretty" || w.settings.Outputs[1].Format != "yaml" {
		t.Fatal("format leaked")
	}
	w.menu = "count"
	w.choice = 1
	w.selectMenu()
	if w.active != 1 || w.sidebar != "" {
		t.Fatal("hidden active slot not repaired")
	}
	w.Update(paneResult{4, w.panes[4].generation, "hidden"})
	if strings.Contains(w.panes[4].view.View(), "hidden") {
		t.Fatal("accepted hidden result")
	}
	w.menu = "count"
	w.choice = 5
	cmd := w.selectMenu()
	if cmd == nil {
		t.Fatal("new visible slots not run")
	}
	if w.settings.Outputs[5].Format != "yaml" {
		t.Fatal("new pane did not clone remaining configuration")
	}
	w.setFocus(workFocus{"output", 4})
	w.resetOutput()
	data, err := os.ReadFile(".go-yaml.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "  5:") {
		t.Fatal("reset slot not compact")
	}
}

func TestWorkspaceGeometry(t *testing.T) {
	w := testWorkbench(t)
	for _, layout := range tuiLayoutNames() {
		for count := 1; count <= 6; count++ {
			for _, size := range [][2]int{{240, 80}, {120, 40}, {60, 20}, {20, 8}} {
				for _, side := range []string{"", "global", "output", "help"} {
					w.settings.Layout = layout
					w.settings.Count = count
					w.width, w.height = size[0], size[1]
					w.sidebar = side
					w.geometry()
					rects := []tuiRect{w.inputRect, w.sideRect}
					for i := 0; i < count; i++ {
						rects = append(rects, w.panes[i].rect)
					}
					for i, r := range rects {
						if r.w == 0 {
							continue
						}
						if r.x < 0 || r.y < 1 || r.x+r.w > w.width || r.y+r.h > w.height-2 {
							t.Fatalf("out of bounds %s %v: %+v", layout, size, r)
						}
						for j, q := range rects {
							if i != 1 && j != 1 && j < i && q.w > 0 && r.x < q.x+q.w && q.x < r.x+r.w && r.y < q.y+q.h && q.y < r.y+r.h {
								t.Fatal("overlapping panes")
							}
						}
					}
					view := strings.Split(w.View(), "\n")
					if len(view) != w.height {
						t.Fatalf("view height %d, want %d", len(view), w.height)
					}
					for _, line := range view {
						if ansi.StringWidth(line) > w.width {
							t.Fatal("view overflow")
						}
					}
				}
			}
		}
	}
	if gridColumns(120, 30, 6) == gridColumns(60, 60, 6) {
		t.Fatal("grid should adapt to aspect ratio")
	}
}

func TestWorkspaceNavigationAndMenus(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 6
	w.sync()
	seen := map[workFocus]bool{}
	for range w.targets() {
		seen[w.focus] = true
		w.navigate(false)
	}
	for i := 0; i < 6; i++ {
		for _, kind := range []string{"output", "format", "pane-config"} {
			if !seen[workFocus{kind, i}] {
				t.Fatalf("unreachable %s %d", kind, i)
			}
		}
	}
	w.setFocus(workFocus{"output", 2})
	w.openSide("output")
	w.setFocus(workFocus{"output", 4})
	if w.sidebar != "output" || !strings.Contains(w.View(), "OPTIONS OUTPUT-5") {
		t.Fatal("output config did not follow focus")
	}
	w.openSide("global")
	w.setFocus(workFocus{"output", 1})
	if w.sidebar != "global" {
		t.Fatal("global config followed output")
	}
	w.sidebar = ""
	w.geometry()
	r := w.panes[1].rect
	w.mouse(tea.MouseMsg{X: r.x + 10, Y: r.y + 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if w.menu != "format" || w.active != 1 {
		t.Fatal("format mouse target")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if w.menu != "" {
		t.Fatal("Esc did not close menu")
	}
	w.openSide("output")
	w.panes[1].editor.controls.selected = 0
	w.activateSide()
	if w.menu != "option" {
		t.Fatal("version menu did not open")
	}
	w.choice = 2
	w.selectMenu()
	if w.settings.Outputs[2].Defaults != "v3" {
		t.Fatal("preset not applied")
	}
	if w.settings.Outputs[2].Indent == nil || *w.settings.Outputs[2].Indent != 4 {
		t.Fatal("preset options not populated")
	}
}

func TestWorkspaceConfigEditRecoveryAndReset(t *testing.T) {
	w := testWorkbench(t)
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	before := w.settings
	if err := os.WriteFile(".go-yaml.yaml", []byte("outputs: [invalid]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	w.Update(workEditor{config: true})
	if w.invalid == "" || !reflect.DeepEqual(before, w.settings) {
		t.Fatal("invalid edit changed state")
	}
	w.Update(workTick(w.revision))
	data, _ := os.ReadFile(".go-yaml.yaml")
	if string(data) != "outputs: [invalid]\n" {
		t.Fatal("invalid edit was overwritten")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	if w.invalid != "" {
		t.Fatal("discard failed")
	}
	generation := w.panes[0].generation
	next := defaultWorkspace()
	next.Outputs[1] = w.settings.Outputs[1]
	next.Input = w.base.input.Value()
	next.Count = 3
	o := next.Outputs[3]
	o.Format = "events"
	next.Outputs[3] = o
	data, _ = encodeWorkspace(next)
	if err := os.WriteFile(".go-yaml.yaml", data, 0o600); err != nil {
		t.Fatal(err)
	}
	w.Update(workEditor{config: true})
	if w.settings.Count != 3 || w.settings.Outputs[3].Format != "events" {
		t.Fatal("valid edit not applied")
	}
	if w.panes[0].generation != generation || w.panes[2].generation == 0 {
		t.Fatal("edit ran wrong slots")
	}
	w.sidebar = "global"
	w.globalRow = 5
	w.activateSide()
	if w.settings.Count != 2 || w.base.input.Value() != exampleInput {
		t.Fatal("global reset")
	}
	var example map[string]any
	if err := yaml.Load([]byte(exampleInput), &example); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceCommandUsesLastActiveOutput(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 6
	o := w.settings.Outputs[5]
	o.Format = "json-pretty"
	w.settings.Outputs[5] = o
	w.sync()
	w.setFocus(workFocus{"output", 4})
	w.setFocus(workFocus{kind: "input"})
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if cmd == nil || !strings.Contains(w.modal, " -J") || !strings.HasPrefix(w.title, "Run OUTPUT-5 as CLI.") {
		t.Fatalf("wrong command: %s / %s", w.title, w.modal)
	}
	w.Update(workCopy{w.copyGeneration, nil})
	if w.title != "Run OUTPUT-5 as CLI. Cmd copied to clipboard." {
		t.Fatal(w.title)
	}
	w.Update(tea.KeyMsg{Type: tea.KeyEsc})
	w.Update(workCopy{w.copyGeneration - 1, nil})
	if w.modal != "" {
		t.Fatal("late clipboard callback reopened modal")
	}
	w.openSide("global")
	w.menu = "count"
	w.choice = 1
	w.selectMenu()
	if w.sidebar != "global" || w.active != 1 || w.focus.kind != "side" {
		t.Fatal("count change closed global config")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !w.quitPending {
		t.Fatal("quit did not prompt")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyTab})
	if w.quitPending {
		t.Fatal("navigation did not cancel quit")
	}
}

func TestWorkspaceHeaderConfigAndOutsideMenu(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 6
	w.sync()
	w.setFocus(workFocus{"output", 0})
	w.openSide("output")
	w.geometry()
	w.mouse(tea.MouseMsg{X: 0, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if w.sidebar != "" || w.active != 0 {
		t.Fatal("outside click should dismiss without activating background")
	}
	w.setFocus(workFocus{"output", 1})
	w.openSide("output")
	w.panes[1].editor.controls.selected = 0
	w.activateSide()
	w.mouse(tea.MouseMsg{X: w.width - 1, Y: w.height - 1, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if w.menu != "" || w.panes[1].editor.controls.dropdown {
		t.Fatal("outside click left dropdown active")
	}
	w.panes[1].editor.controls.selected = 1
	w.activateSide()
	if w.settings.Outputs[2].Options[tuiBooleans[0]] == nil {
		t.Fatal("control stopped responding after dropdown dismiss")
	}
}

func TestSingleFileBytesAndMigration(t *testing.T) {
	w := testWorkbench(t)
	for _, input := range []string{"", "x", "x\n", "x\n\n", "x\r\n", "\x00\xff"} {
		s := defaultWorkspace()
		s.Input = input
		o := s.Outputs[1]
		o.Text = &input
		s.Outputs[1] = o
		data, err := encodeWorkspace(s)
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeWorkspace(data)
		if err != nil {
			t.Fatalf("%q: %v\n%s", input, err, data)
		}
		if got.Input != input || *got.Outputs[1].Text != input {
			t.Fatalf("lost bytes %q: %q / %q", input, got.Input, *got.Outputs[1].Text)
		}
	}
	if err := os.Mkdir(".go-yaml", 0o700); err != nil {
		t.Fatal(err)
	}
	old, _ := encodeTUISession(tuiSession{Version: 1, Args: []string{"-J"}, Live: false})
	if err := os.WriteFile(".go-yaml/session.yaml", old, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".go-yaml/input.yaml", []byte("hello: world\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspace(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(".go-yaml.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeWorkspace(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.Count != 1 || got.Input != "hello: world\n" || got.Outputs[1].Format != "json-pretty" {
		t.Fatal(got)
	}
	if _, err = os.Stat(".go-yaml.backup/input.yaml"); err != nil {
		t.Fatal(err)
	}
	w.settings = got
}

func TestOutputScalarField(t *testing.T) {
	for _, field := range []string{"output", "text"} {
		data := []byte("layout: columns\noutputs:\n  1:\n    " + field + ": |\n      saved result\n")
		session, err := decodeWorkspace(data)
		if err != nil {
			t.Fatal(err)
		}
		if session.Outputs[1].Text == nil || *session.Outputs[1].Text != "saved result\n" {
			t.Fatal("lost saved result")
		}
		encoded, err := encodeWorkspace(session)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(encoded), "    output: |\n") || strings.Contains(string(encoded), "    text:") {
			t.Fatal(string(encoded))
		}
	}
}

func TestFlatOutputOptions(t *testing.T) {
	for _, options := range []string{"    unicode: false\n    canonical: true\n", "    options:\n      unicode: false\n      canonical: true\n"} {
		data := []byte("layout: columns\noutputs:\n  1:\n" + options + "  2:\n    format: json\n")
		session, err := decodeWorkspace(data)
		if err != nil {
			t.Fatal(err)
		}
		if session.Outputs[1].Options["unicode"] == nil || *session.Outputs[1].Options["unicode"] || !*session.Outputs[1].Options["canonical"] {
			t.Fatal("lost boolean values")
		}
		encoded, err := encodeWorkspace(session)
		if err != nil {
			t.Fatal(err)
		}
		text := string(encoded)
		if strings.Contains(text, "    options:") || !strings.Contains(text, "    unicode: false\n") {
			t.Fatal(text)
		}
		second := strings.SplitN(text, "  2:\n", 2)[1]
		if strings.Contains(second, "#") {
			t.Fatal("comments repeated in second pane")
		}
		for _, name := range tuiBooleans {
			if tuiOptionComments[name] == "" {
				t.Fatalf("missing comment for %s", name)
			}
		}
		again, err := decodeWorkspace(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(session, again) {
			t.Fatal("flat session did not roundtrip")
		}
	}
}

func TestSessionFileRename(t *testing.T) {
	testWorkbench(t)
	original := []byte("layout: columns\noutputs: {1: {}}\n")
	if err := os.WriteFile(".go-yaml", original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspace(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(".go-yaml.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(original) {
		t.Fatal("migration changed contents")
	}
	if _, err := os.Stat(".go-yaml"); !os.IsNotExist(err) {
		t.Fatal("old filename remains")
	}
	if err := os.WriteFile(".go-yaml", []byte("older session"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspace(); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(".go-yaml.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(original) {
		t.Fatal("overwrote current session")
	}
}

func TestColumnsGridAndNarrowSidebar(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 4
	w.settings.Layout = "columns"
	w.geometry()
	for i := 0; i < 4; i++ {
		r := w.panes[i].rect
		if r.y != w.inputRect.y || r.h != w.inputRect.h || r.w != w.inputRect.w {
			t.Fatal("columns are not equal full-height panes")
		}
	}
	w.settings.Layout = "grid"
	w.width = 180
	w.geometry()
	if w.panes[2].rect.y <= w.panes[0].rect.y {
		t.Fatal("grid did not form rows")
	}
	w.settings.Layout = "grid"
	w.width = 60
	w.setFocus(workFocus{kind: "input"})
	for _, side := range []string{"global", "output", "help"} {
		w.openSide(side)
		w.geometry()
		if w.sideRect.w == 0 || w.inputRect.w == 0 || w.sideRect.x != (w.width-w.sideRect.w)/2 {
			t.Fatal("sidebar replaced focused input")
		}
	}
	w.setFocus(workFocus{"output", 2})
	w.setFocus(workFocus{kind: "side"})
	w.geometry()
	if w.sideRect.w == 0 || w.panes[2].rect.w == 0 {
		t.Fatal("sidebar replaced focused output")
	}
}

func TestColumnsRemainVisibleWithSidebar(t *testing.T) {
	w := testWorkbench(t)
	w.width, w.height = 174, 47
	w.settings.Layout = "columns"
	for count := 1; count <= 6; count++ {
		w.settings.Count = count
		for _, side := range []string{"global", "output", "help"} {
			w.sidebar = side
			w.setFocus(workFocus{kind: "side"})
			w.geometry()
			if w.single || w.inputRect.w < 3 || w.sideRect.w == 0 {
				t.Fatalf("%d outputs with %s collapsed", count, side)
			}
			last := w.inputRect.x + w.inputRect.w
			for i := 0; i < count; i++ {
				r := w.panes[i].rect
				if r.w < 3 || r.x != last || r.y != w.inputRect.y || r.h != w.inputRect.h {
					t.Fatalf("missing column %d: %+v", i+1, r)
				}
				last = r.x + r.w
			}
			if last != w.width {
				t.Fatal("columns do not fill available width")
			}
		}
	}
}

func TestSessionSourcesAndTemplateIsolation(t *testing.T) {
	base := testWorkbench(t).base
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	templatePath := home + "/.go-yaml/session.yaml"
	if err = os.MkdirAll(home+"/.go-yaml", 0o700); err != nil {
		t.Fatal(err)
	}
	template := defaultWorkspace()
	template.GoYAML = "v4.0.0"
	template.Input = "from: home\n"
	template.Layout = "grid"
	template.Live = false
	data, err := encodeWorkspace(template)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(templatePath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	originalInput := base.input.Value()
	plain := newWorkbench(base)
	if plain.loadError != nil || plain.base.input.Value() != originalInput {
		t.Fatal("implicit TUI startup used the home template")
	}
	w := newWorkbench(base, StartOptions{UseHomeTemplate: true})
	if w.loadError != nil || w.invalid != "" || w.base.input.Value() != template.Input || w.settings.Layout != "grid" {
		t.Fatalf("template not loaded: %+v", w.settings)
	}
	w.base.input.SetValue("from: local\n")
	if err = w.save(); err != nil {
		t.Fatal(err)
	}
	unchanged, err := os.ReadFile(templatePath)
	if err != nil || string(unchanged) != string(data) {
		t.Fatal("template overwritten")
	}
	local := newWorkbench(base, StartOptions{UseHomeTemplate: true})
	if local.base.input.Value() != "from: local\n" {
		t.Fatal("local session did not win")
	}
	named := template
	named.Input = "from: named\n"
	namedData, _ := encodeWorkspace(named)
	if err = os.WriteFile("custom.yaml", namedData, 0o600); err != nil {
		t.Fatal(err)
	}
	custom := newWorkbench(base, StartOptions{Session: "custom.yaml", UseHomeTemplate: true})
	if custom.base.input.Value() != named.Input {
		t.Fatal("named session did not win")
	}
	custom.base.input.SetValue("edited: named\n")
	if err = custom.save(); err != nil {
		t.Fatal(err)
	}
	saved, _ := os.ReadFile("custom.yaml")
	decoded, err := decodeWorkspace(saved)
	if err != nil || decoded.Input != "edited: named\n" {
		t.Fatal("named save failed")
	}
	localData, _ := os.ReadFile(".go-yaml.yaml")
	decoded, err = decodeWorkspace(localData)
	if err != nil || decoded.Input != "from: local\n" {
		t.Fatal("named save changed local session")
	}
	missing := newWorkbench(base, StartOptions{Session: "missing.yaml"})
	if missing.loadError == nil {
		t.Fatal("missing named file silently accepted")
	}
	if err = os.Remove(".go-yaml.yaml"); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(templatePath, []byte("outputs: [broken]"), 0o600); err != nil {
		t.Fatal(err)
	}
	plain = newWorkbench(base)
	if plain.loadError != nil || plain.invalid != "" {
		t.Fatal("implicit TUI startup read an invalid home template")
	}
	invalid := newWorkbench(base, StartOptions{UseHomeTemplate: true})
	if invalid.loadError == nil {
		t.Fatal("invalid home template silently accepted")
	}
}

func TestDocumentedSessionStyle(t *testing.T) {
	s := defaultWorkspace()
	s.GoYAML = "v4.0.0"
	s.Count = 2
	s.Outputs[2] = s.Outputs[1]
	text := "result\n\n"
	o := s.Outputs[1]
	o.Text = &text
	o.Args = []string{"-o", "width=80"}
	s.Outputs[1] = o
	encoded, err := encodeWorkspace(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"### go-yaml session configuration and state\n",
		"~/.go-yaml/session.yaml", "--session=my-session.yaml",
		"cmd/go-yaml/internal/tui/README.md", "go-yaml: v4.0.0\n\n",
		"    # Output format:\n    # - yaml\n",
		"    format: yaml-preserved\n\n    # Version defaults: v2, v3, v4\n",
		"    # For boolean values: blank = default, true = +, false = -\n",
		"    # Allow unescaped Unicode characters (boolean)\n",
	} {
		if !strings.Contains(string(encoded), expected) {
			t.Fatalf("missing %q", expected)
		}
	}
	second := strings.SplitN(string(encoded), "  2:\n", 2)[1]
	if strings.Contains(second, "#") || strings.Contains(second, "\n\n") {
		t.Fatal("later panes should remain compact")
	}
	decoded, err := decodeWorkspace(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if *decoded.Outputs[1].Text != text {
		t.Fatal("formatting changed cached result bytes")
	}
}

func TestStartupInputStartsAtFirstLine(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Live = false
	input := "FIRST LINE\n" + strings.Repeat("more lines\n", 50)
	w.base.input.SetValue(input)
	w.Init()
	w.Update(tea.WindowSizeMsg{Width: 100, Height: 18})
	if w.base.input.Line() != 0 || !strings.Contains(w.base.input.View(), "FIRST LINE") {
		t.Fatal("startup input is scrolled below line one")
	}
	if w.base.input.Value() != input {
		t.Fatal("startup changed input")
	}
}

func TestEditorReturnRestoresMouse(t *testing.T) {
	for _, kind := range []string{"input unchanged", "input changed", "input failed", "input missing", "config valid", "config invalid", "config failed"} {
		t.Run(kind, func(t *testing.T) {
			w := testWorkbench(t)
			w.settings.Live = false
			if err := w.save(); err != nil {
				t.Fatal(err)
			}
			w.editorPath = "editor-input.yaml"
			input := w.base.input.Value()
			if kind == "input changed" {
				input = "changed: true\n"
			}
			if kind != "input missing" {
				if err := os.WriteFile(w.editorPath, []byte(input), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			result := workEditor{config: strings.HasPrefix(kind, "config")}
			if strings.HasSuffix(kind, "failed") {
				result.err = os.ErrPermission
			}
			if kind == "config invalid" {
				if err := os.WriteFile(w.sessionPath, []byte("outputs: [invalid]"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, cmd := w.Update(result)
			if cmd == nil {
				t.Fatal("no mouse restoration command")
			}
			msg := cmd()
			if batch, ok := msg.(tea.BatchMsg); ok {
				msg = batch[0]()
			}
			if reflect.TypeOf(msg) != reflect.TypeOf(tea.EnableMouseCellMotion()) {
				t.Fatalf("expected mouse restoration, got %T", msg)
			}
		})
	}
}

func TestMouseSupportToggle(t *testing.T) {
	w := testWorkbench(t)
	w.sidebar = "global"
	w.globalRow = 1
	w.setFocus(workFocus{kind: "side"})
	rows := w.sideRows()
	if !strings.Contains(rows[2], "Mouse support") {
		t.Fatal("mouse toggle must follow live run")
	}
	cmd := w.activateSide()
	if w.settings.Mouse || cmd == nil || reflect.TypeOf(cmd()) != reflect.TypeOf(tea.DisableMouse()) {
		t.Fatal("mouse reporting not disabled")
	}
	data, err := os.ReadFile(w.sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := decodeWorkspace(data)
	if err != nil || saved.Mouse {
		t.Fatal("disabled setting not persisted")
	}
	w.Update(tea.MouseMsg{X: 20, Y: 0, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
	if w.sidebar != "global" {
		t.Fatal("disabled mouse event changed UI")
	}
	_, cmd = w.Update(workEditor{config: true, err: os.ErrPermission})
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		msg = batch[0]()
	}
	if reflect.TypeOf(msg) != reflect.TypeOf(tea.DisableMouse()) {
		t.Fatal("editor return enabled disabled mouse")
	}
	w.invalid = ""
	_, cmd = w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !w.settings.Mouse || reflect.TypeOf(cmd()) != reflect.TypeOf(tea.EnableMouseCellMotion()) {
		t.Fatal("keyboard could not re-enable mouse")
	}
	old := strings.Replace(string(data), "mouse: false\n", "", 1)
	migrated, err := decodeWorkspace([]byte(old))
	if err != nil || !migrated.Mouse {
		t.Fatal("older sessions should enable mouse")
	}
}

func TestHelpSidebarFitsAndWraps(t *testing.T) {
	w := testWorkbench(t)
	w.width = 174
	w.height = 60
	w.sidebar = "help"
	w.setFocus(workFocus{kind: "side"})
	w.geometry()
	for _, line := range w.sideRows() {
		if ansi.StringWidth(line) > w.sideRect.w-2 {
			t.Fatalf("help text clipped: %q", line)
		}
	}
	view := ansi.Strip(w.View())
	if !strings.Contains(view, "Ctrl-X — toggle max view for current pane") {
		t.Fatal("wide help is clipped")
	}
	w.width = 60
	view = ansi.Strip(w.View())
	if !strings.Contains(view, "terminals.") {
		t.Fatal("narrow help should wrap instead of truncate")
	}
	if w.inputRect.w == 0 {
		t.Fatal("help replaced the workspace")
	}
}

func TestOutputExternalEditDiscardsChanges(t *testing.T) {
	for _, failed := range []bool{false, true} {
		t.Run(strconv.FormatBool(failed), func(t *testing.T) {
			w := testWorkbench(t)
			w.settings.Count = 2
			w.sync()
			output := "first\n" + strings.Repeat("output line\n", 100) + "last\n"
			o := w.settings.Outputs[2]
			o.Text = &output
			w.settings.Outputs[2] = o
			w.panes[1].view.SetContent(output)
			w.panes[1].view.GotoBottom()
			w.setFocus(workFocus{"output", 1})
			input := w.base.input.Value()
			generation := w.panes[1].generation
			visible := w.panes[1].view.View()
			_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
			if cmd == nil {
				t.Fatal("output editor did not launch")
			}
			path := w.editorPath
			t.Cleanup(func() { os.Remove(path) })
			data, err := os.ReadFile(path)
			if err != nil || string(data) != output {
				t.Fatal("editor must receive full raw output")
			}
			before, err := os.ReadFile(w.sessionPath)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(path, []byte("user changed the output"), 0o600); err != nil {
				t.Fatal(err)
			}
			result := workEditor{discardPath: path}
			if failed {
				result.err = os.ErrPermission
			}
			_, cmd = w.Update(result)
			if reflect.TypeOf(cmd()) != reflect.TypeOf(tea.EnableMouseCellMotion()) {
				t.Fatal("mouse not restored")
			}
			if _, err = os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("temporary output file retained")
			}
			after, err := os.ReadFile(w.sessionPath)
			if err != nil || string(after) != string(before) {
				t.Fatal("output edit changed saved session")
			}
			if *w.settings.Outputs[2].Text != output || w.base.input.Value() != input || w.panes[1].generation != generation || w.panes[1].view.View() != visible {
				t.Fatal("output edit changed processing or displayed content")
			}
		})
	}
}

func TestEveryPaneScrolls(t *testing.T) {
	w := testWorkbench(t)
	w.width = 120
	w.height = 12
	content := "FIRST\n" + strings.Repeat("middle\n", 40) + "LAST"
	w.base.input.SetValue(content)
	w.base.input.GotoTop()
	w.panes[0].view.SetContent(content)
	w.View()
	wheel := func(r tuiRect) {
		for i := 0; i < 20; i++ {
			w.Update(tea.MouseMsg{X: r.x + 1, Y: r.y + 2, Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
			w.View()
		}
	}
	wheel(w.inputRect)
	if !strings.Contains(w.base.input.View(), "LAST") {
		t.Fatal("input wheel did not scroll")
	}
	w.Update(nil)
	if !strings.Contains(w.base.input.View(), "LAST") {
		t.Fatal("input scroll snapped back")
	}
	wheel(w.panes[0].rect)
	if !strings.Contains(w.panes[0].view.View(), "LAST") {
		t.Fatal("output wheel did not scroll")
	}
	for _, side := range []string{"global", "output", "help"} {
		w.sidebar = side
		w.scroll = 0
		w.sideScrollManual = false
		w.setFocus(workFocus{kind: "side"})
		w.View()
		wheel(w.sideRect)
		if w.scroll == 0 {
			t.Fatalf("%s sidebar did not scroll", side)
		}
		before := w.scroll
		w.Update(tea.KeyMsg{Type: tea.KeyPgUp})
		w.View()
		if w.scroll >= before {
			t.Fatalf("%s Page Up did not scroll", side)
		}
		w.Update(tea.KeyMsg{Type: tea.KeyPgDown})
		w.View()
		if w.scroll == 0 {
			t.Fatalf("%s Page Down did not scroll", side)
		}
	}
	if w.base.input.Value() != content {
		t.Fatal("scroll changed input")
	}
}

func TestMaximizePaneRestoresLayout(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 3
	w.settings.Layout = "grid"
	w.sidebar = "global"
	targets := []workFocus{{kind: "input"}, {kind: "output", slot: 1}, {kind: "side"}}
	for _, target := range targets {
		w.setFocus(target)
		w.geometry()
		input, side := w.inputRect, w.sideRect
		output := [6]tuiRect{}
		for i := range w.panes {
			output[i] = w.panes[i].rect
		}
		w.toggleMaximize()
		expected := tuiRect{0, 1, w.width, w.height - 3}
		switch target.kind {
		case "input":
			if w.inputRect != expected || w.sideRect.w == 0 {
				t.Fatal("input not maximized")
			}
		case "output":
			if w.panes[1].rect != expected || w.inputRect.w != 0 {
				t.Fatal("output not maximized")
			}
		case "side":
			if w.sideRect != expected {
				t.Fatal("sidebar not maximized")
			}
		}
		if w.settings.Layout != "grid" {
			t.Fatal("maximize changed saved layout")
		}
		w.toggleMaximize()
		if w.inputRect != input || w.sideRect != side {
			t.Fatal("layout not restored")
		}
		for i := range w.panes {
			if w.panes[i].rect != output[i] {
				t.Fatal("output layout not restored")
			}
		}
	}
	w.toggleMaximize()
	w.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if w.maximized || w.sidebar != "global" {
		t.Fatal("Esc should restore layout before closing sidebar")
	}
}

func TestConditionalPaneScrollbars(t *testing.T) {
	if got := paneScrollbar("short", 20, 5, 0, 1); got != "short" {
		t.Fatal("short content should not have a scrollbar")
	}
	top := strings.Split(ansi.Strip(paneScrollbar("content", 20, 5, 0, 20)), "\n")
	bottom := strings.Split(ansi.Strip(paneScrollbar("content", 20, 5, 15, 20)), "\n")
	if !strings.HasSuffix(top[0], "┃") || !strings.HasSuffix(bottom[4], "┃") {
		t.Fatal("scrollbar thumb does not follow position")
	}
	for _, line := range top {
		if ansi.StringWidth(line) != 20 {
			t.Fatal("scrollbar exceeds pane width")
		}
	}
	w := testWorkbench(t)
	w.height = 12
	if w.base.input.Prompt != "" {
		t.Fatal("input prompt still resembles a scrollbar")
	}
	if strings.Contains(ansi.Strip(w.View()), "┃") {
		t.Fatal("short panes show a scrollbar")
	}
	w.base.input.SetValue(strings.Repeat("line\n", 40))
	w.base.input.GotoTop()
	w.panes[0].view.SetContent(strings.Repeat("result\n", 40))
	view := strings.Split(ansi.Strip(w.View()), "\n")
	for _, r := range []tuiRect{w.inputRect, w.panes[0].rect} {
		if []rune(view[r.y+2])[r.x+r.w-2] != '┃' {
			t.Fatal("overflowing pane lacks a right-edge scrollbar")
		}
	}
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if !w.maximized || w.inputRect.w != w.width {
		t.Fatal("Ctrl-X did not maximize input")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if !w.maximized {
		t.Fatal("Enter should not toggle maximization")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	if w.maximized {
		t.Fatal("Ctrl-X did not restore layout")
	}
}

func TestGridInputMatchesOutputColumnWidth(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Layout = "grid"
	w.height = 60
	for _, width := range []int{180, 181, 240} {
		w.width = width
		for _, side := range []string{"", "global", "help"} {
			w.sidebar = side
			for count := 1; count <= 6; count++ {
				w.settings.Count = count
				w.geometry()
				if w.single {
					t.Fatal("expected grid to fit")
				}
				for i := 0; i < count; i++ {
					delta := w.panes[i].rect.w - w.inputRect.w
					if delta < -1 || delta > 1 {
						t.Fatalf("width %d, %s, count %d: input %d, output %d", width, side, count, w.inputRect.w, w.panes[i].rect.w)
					}
				}
			}
		}
	}
}

func TestRemovedFocusLayoutMigration(t *testing.T) {
	for _, layout := range tuiLayoutNames() {
		if layout == "focus" {
			t.Fatal("Focus is still selectable")
		}
	}
	for _, data := range []string{
		"layout: focus\noutputs: {1: {}}\n",
		"layout: focus\noutput: yaml\n",
		"version: 1\nlayout: 3\nargs: [-y]\n",
		"version: 1\nlayout: 4\nargs: [-y]\n",
	} {
		s, err := decodeWorkspace([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		if s.Layout != "grid" {
			t.Fatalf("old layout should migrate to grid: %s", s.Layout)
		}
		encoded, err := encodeWorkspace(s)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), "focus") {
			t.Fatal("removed layout written to session")
		}
	}
}

func TestHelpExternalEditor(t *testing.T) {
	w := testWorkbench(t)
	w.openSide("help")
	expected := strings.Join(w.sideRows(), "\n") + "\n"
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlV})
	if cmd == nil {
		t.Fatal("Help editor did not launch")
	}
	path := w.editorPath
	t.Cleanup(func() { os.Remove(path) })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != expected {
		t.Fatal("editor did not receive complete Help text")
	}
	if err = os.WriteFile(path, []byte("modified help"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, cmd = w.Update(workEditor{discardPath: path})
	if reflect.TypeOf(cmd()) != reflect.TypeOf(tea.EnableMouseCellMotion()) {
		t.Fatal("mouse not restored")
	}
	if strings.Join(w.sideRows(), "\n")+"\n" != expected {
		t.Fatal("Help text changed")
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("temporary Help file retained")
	}
}

func TestCommandPopupClosesOnAnyKey(t *testing.T) {
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("a")},
		{Type: tea.KeyEnter},
		{Type: tea.KeyEsc},
		{Type: tea.KeyCtrlQ},
		{Type: tea.KeyCtrlC},
	} {
		w := testWorkbench(t)
		w.modal = "./go-yaml -y"
		input := w.base.input.Value()
		if !strings.Contains(w.View(), "[Close]") {
			t.Fatal("missing dismissal hint")
		}
		_, cmd := w.Update(key)
		if w.modal != "" || cmd != nil || w.quitPending {
			t.Fatalf("key %s did not just dismiss popup", key.String())
		}
		if w.base.input.Value() != input {
			t.Fatal("dismissal key edited input")
		}
	}
}

func TestStartupOutputDefaultsAndCount(t *testing.T) {
	base := testWorkbench(t).base
	w := newWorkbench(base)
	if w.settings.Count != 2 || w.settings.Outputs[1].Format != "yaml-preserved" ||
		w.settings.Outputs[2].Format != "json-pretty" {
		t.Fatal("incorrect startup output defaults")
	}
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	for count := 1; count <= 6; count++ {
		formats := make([]string, count)
		for i := range formats {
			formats[i] = "events"
		}
		w = newWorkbench(base, StartOptions{OutputFormats: formats})
		if w.settings.Count != count || len(w.settings.Outputs) != count {
			t.Fatalf("incorrect output count for %d formats", count)
		}
		for _, output := range w.settings.Outputs {
			if output.Format != "events" || output.Text != nil {
				t.Fatalf("%d formats did not reset format and cached output", count)
			}
		}
	}
}

func TestSuspendAndResume(t *testing.T) {
	w := testWorkbench(t)
	before := w.base.input.Value()
	w.quitPending = true
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	if cmd == nil {
		t.Fatal("Ctrl-Z did not suspend")
	}
	if _, ok := cmd().(tea.SuspendMsg); !ok {
		t.Fatal("Ctrl-Z did not return a suspend command")
	}
	if w.quitPending || w.base.input.Value() != before {
		t.Fatal("suspend changed input or retained quit confirmation")
	}
	for _, mouse := range []bool{false, true} {
		w.settings.Mouse = mouse
		_, cmd = w.Update(tea.ResumeMsg{})
		if cmd == nil || !reflect.DeepEqual(cmd(), w.mouseCommand()()) {
			t.Fatal("resume did not restore mouse preference")
		}
	}
}

func TestSuspendFromCommandPopup(t *testing.T) {
	w := testWorkbench(t)
	input := w.base.input.Value()
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if w.modal == "" {
		t.Fatal("Ctrl-S did not open command popup")
	}
	generation := w.copyGeneration
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlZ})
	if cmd == nil {
		t.Fatal("Ctrl-Z only closed the popup instead of suspending")
	}
	if _, ok := cmd().(tea.SuspendMsg); !ok {
		t.Fatal("Ctrl-Z did not suspend from command popup")
	}
	if w.modal != "" || w.copyGeneration == generation {
		t.Fatal("suspending did not dismiss popup and invalidate callbacks")
	}
	w.Update(workCopy{generation, nil})
	w.Update(tea.ResumeMsg{})
	if w.modal != "" || w.base.input.Value() != input {
		t.Fatal("resume changed input or reopened command popup")
	}
}

func TestWrappedOutputScrollsToEnd(t *testing.T) {
	w := testWorkbench(t)
	w.width, w.height = 90, 20
	w.geometry()
	p := &w.panes[0]
	raw := strings.Repeat("event: "+strings.Repeat("long value ", 12)+"\n", 30) + "STREAM-END"
	p.setContent(raw)
	if p.view.TotalLineCount() <= 31 {
		t.Fatal("wrapped rows not counted for scrolling")
	}
	p.view.GotoBottom()
	if !strings.Contains(p.view.View(), "STREAM-END") {
		t.Fatal("last event inaccessible")
	}
	w.width = 150
	w.geometry()
	p.view.GotoBottom()
	if !strings.Contains(p.view.View(), "STREAM-END") || p.rawOutput != raw {
		t.Fatal("resize lost final event or changed raw output")
	}
}

func TestDefaultInputKeepsSessionOptions(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Layout = "rows"
	w.settings.Live = false
	o := w.settings.Outputs[1]
	o.Format = "events"
	w.settings.Outputs[1] = o
	if err := w.save(); err != nil {
		t.Fatal(err)
	}
	reset := newWorkbench(w.base, StartOptions{DefaultInput: true})
	if reset.base.input.Value() != exampleInput ||
		reset.settings.Outputs[1].Format != "events" ||
		reset.settings.Layout != "rows" || reset.settings.Live {
		t.Fatal("default input changed saved options")
	}
}

func TestPluginSessionAndFile(t *testing.T) {
	w := testWorkbench(t)
	o := w.settings.Outputs[1]
	o.Plugin = map[string]any{"tab-indent": map[string]any{"mode": "tabs"}}
	w.settings.Outputs[1] = o
	data, err := encodeWorkspace(w.settings)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := decodeWorkspace(data)
	if err != nil || !reflect.DeepEqual(restored.Outputs[1].Plugin, o.Plugin) {
		t.Fatalf("plugin roundtrip: %v", err)
	}
	if err := os.WriteFile("plugins.yaml", []byte("tab-indent: {mode: tabs}"), 0o600); err != nil {
		t.Fatal(err)
	}
	o.Plugin = "plugins.yaml"
	w.settings.Outputs[1] = o
	args, err := w.pluginArgs(0, []string{"-y"})
	if err != nil || len(args) != 3 || !strings.Contains(args[2], "tabs") {
		t.Fatalf("plugin file: %v %v", args, err)
	}
}

func TestOptionsShortcutUsesFocusedPane(t *testing.T) {
	w := testWorkbench(t)
	w.settings.Count = 2
	for _, kind := range []string{"output", "format", "pane-config"} {
		w.setFocus(workFocus{kind, 1})
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		if w.sidebar != "output" || w.active != 1 || w.focus.kind != "side" {
			t.Fatalf("%s did not open output 2 options", kind)
		}
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		if w.sidebar != "" || w.focus != (workFocus{"output", 1}) {
			t.Fatal("Ctrl-O did not close output options")
		}
	}
	for _, kind := range []string{"input", "config"} {
		w.setFocus(workFocus{kind: kind})
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		if w.sidebar != "global" {
			t.Fatalf("%s did not open global options", kind)
		}
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
		if w.sidebar != "" {
			t.Fatal("global options did not toggle closed")
		}
	}
}

func TestDropdownAnchors(t *testing.T) {
	w := testWorkbench(t)
	w.width, w.height = 180, 60
	w.openSide("global")
	w.geometry()
	for _, row := range []int{2, 3} {
		w.globalRow = row
		w.activateSide()
		r := w.menuRect()
		if r.y != w.sideRect.y+3+row*2 {
			t.Fatalf("global row %d: %+v", row, r)
		}
	}
	w.menu = ""
	w.openSide("output")
	w.geometry()
	for _, index := range []int{0, len(tuiBooleans) + 1, len(tuiBooleans) + 2, len(tuiBooleans) + 3} {
		w.panes[w.active].editor.controls.selected = index
		w.scroll = 2
		w.activateSide()
		r := w.menuRect()
		want := w.sideRect.y + 3 + w.outputControlRow(index) - w.scroll
		if r.y != want {
			t.Fatalf("output control %d: got %d want %d", index, r.y, want)
		}
		w.menu = ""
	}
	w.menu = "format"
	r := w.menuRect()
	if r.y != w.panes[w.active].rect.y+2 {
		t.Fatal("format anchor", r)
	}
	w.menu = "plugin"
	w.pluginUI.control = pluginControl{choices: []string{"one", "two"}}
	w.panes[w.active].editor.controls.selected = len(tuiBooleans) + 3
	anchor := w.sideRect.y + 2 + w.outputControlRow(len(tuiBooleans)+3) - w.scroll
	w.height = anchor + 4
	r = w.menuRect()
	if r.y+r.h != anchor {
		t.Fatal("menu should open above button", r, anchor)
	}
}

func TestOutputToInput(t *testing.T) {
	for _, live := range []bool{false, true} {
		for _, key := range []tea.KeyType{tea.KeyCtrlG} {
			for _, raw := range []string{"", "name: value\nlist:\n- one\n- two\n"} {
				w := testWorkbench(t)
				w.settings.Live = live
				w.settings.Count = 2
				w.base.input.SetValue("old input")
				w.panes[0].setContent("wrong output")
				w.panes[1].setContent(raw)
				w.setFocus(workFocus{"output", 1})
				revision := w.revision
				_, cmd := w.Update(tea.KeyMsg{Type: key})
				if w.base.input.Value() != raw || w.focus.kind != "input" {
					t.Fatal("output was not copied and focused", w.base.input.Value())
				}
				if cmd == nil || w.revision != revision+1 {
					t.Fatal("input change was not scheduled")
				}
				for i := 0; i < 2; i++ {
					if w.panes[i].status != "Stale" {
						t.Fatal("output not marked stale")
					}
				}
				_, run := w.Update(workTick(w.revision))
				if (run != nil) != live {
					t.Fatal("live/manual run behavior changed")
				}
				w.stop()
			}
		}
	}
}

func TestOutputToInputNavigation(t *testing.T) {
	for _, focus := range []string{"input", "format", "pane-config", "output"} {
		w := testWorkbench(t)
		w.base.input.SetValue("keep input")
		w.panes[0].setContent("output")
		w.setFocus(workFocus{focus, 0})
		key := tea.KeyTab
		if focus == "output" {
			key = tea.KeyShiftTab
		}
		w.Update(tea.KeyMsg{Type: key})
		if w.base.input.Value() != "keep input" || w.focus.kind == focus {
			t.Fatal("navigation changed", focus, w.focus)
		}
	}
	for _, overlay := range []string{"modal", "menu"} {
		w := testWorkbench(t)
		w.base.input.SetValue("keep input")
		w.panes[0].setContent("output")
		w.setFocus(workFocus{"output", 0})
		if overlay == "modal" {
			w.modal = "message"
		} else {
			w.menu = "count"
		}
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
		if w.base.input.Value() != "keep input" {
			t.Fatal("copied through overlay", overlay)
		}
	}
}

func TestOutputTabDisplay(t *testing.T) {
	w := testWorkbench(t)
	p := &w.panes[0]
	p.view.Width = 20
	p.view.Height = 5
	raw := "a:\n\tb:\n\t\tc: 1\n"
	p.setContent(raw)
	view := ansi.Strip(p.view.View())
	if !strings.Contains(view, "⟶ b:") || !strings.Contains(view, "⟶ ⟶ c: 1") {
		t.Fatal("missing output tab markers", view)
	}
	p.view.Width = 5
	p.setContent(p.rawOutput)
	if p.rawOutput != raw {
		t.Fatal("display modified raw output")
	}
	for _, line := range strings.Split(p.view.View(), "\n") {
		if ansi.StringWidth(line) > 5 {
			t.Fatal("expanded tabs exceeded viewport width", line)
		}
	}
	w.setFocus(workFocus{kind: "output"})
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlG})
	if w.base.input.Value() != raw {
		t.Fatal("copy to input lost literal tabs")
	}
}

func TestTabTraversesAllOutputs(t *testing.T) {
	for _, key := range []tea.KeyType{tea.KeyTab, tea.KeyShiftTab} {
		w := testWorkbench(t)
		w.settings.Count = 3
		w.base.input.SetValue("keep input")
		w.setFocus(workFocus{kind: "input"})
		seen := map[int]bool{}
		for i := 0; i < len(w.targets()); i++ {
			w.Update(tea.KeyMsg{Type: key})
			if w.focus.kind == "output" {
				seen[w.focus.slot] = true
			}
		}
		if len(seen) != 3 || w.focus.kind != "input" {
			t.Fatal("Tab did not cycle through every output", seen, w.focus)
		}
		if w.base.input.Value() != "keep input" {
			t.Fatal("Tab changed input")
		}
	}
}

func TestControlTInsertsHardTab(t *testing.T) {
	w := testWorkbench(t)
	w.base.input.SetValue("ab")
	w.base.input.SetCursor(1)
	w.setFocus(workFocus{kind: "input"})
	revision := w.revision
	_, cmd := w.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if w.base.input.Value() != "a\tb" || cmd == nil || w.revision != revision+1 {
		t.Fatal("hard tab was not inserted", w.base.input.Value())
	}
	w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if w.base.input.Value() != "a\txb" {
		t.Fatal("cursor did not advance past tab", w.base.input.Value())
	}
	w.Update(tea.KeyMsg{Type: tea.KeyTab})
	if w.focus.kind != "output" || w.base.input.Value() != "a\txb" {
		t.Fatal("Tab navigation changed")
	}
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if w.base.input.Value() != "a\txb" {
		t.Fatal("Ctrl-T changed input from output")
	}
	w.setFocus(workFocus{kind: "input"})
	w.menu = "count"
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlT})
	if w.base.input.Value() != "a\txb" {
		t.Fatal("Ctrl-T inserted through menu")
	}
}

func TestPanePrefixFocus(t *testing.T) {
	for _, sidebar := range []string{"help", "global", "output"} {
		for pane := 0; pane <= 6; pane++ {
			w := testWorkbench(t)
			w.settings.Count = 6
			w.openSide(sidebar)
			before := w.base.input.Value()
			w.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
			if !w.panePending {
				t.Fatal("prefix not active")
			}
			w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{rune('0' + pane)}})
			want := workFocus{kind: "input"}
			if pane > 0 {
				want = workFocus{kind: "output", slot: pane - 1}
			}
			if w.focus != want || w.panePending || w.base.input.Value() != before {
				t.Fatal(sidebar, pane, w.focus)
			}
		}
	}
	w := testWorkbench(t)
	w.settings.Count = 1
	w.setFocus(workFocus{kind: "input"})
	w.base.input.SetValue("")
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyEsc},
		{Type: tea.KeyRunes, Runes: []rune{'6'}},
	} {
		w.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
		w.Update(key)
		if w.panePending || w.focus.kind != "input" || w.base.input.Value() != "" {
			t.Fatal("cancellation or missing output changed input")
		}
	}
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if w.panePending || w.base.input.Value() != "x" {
		t.Fatal("normal key swallowed")
	}
	w.menu = "count"
	w.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	if w.panePending {
		t.Fatal("prefix activated inside menu")
	}
}

func TestControlVEditsFocusedPane(t *testing.T) {
	for _, key := range []tea.KeyType{tea.KeyCtrlV} {
		w := testWorkbench(t)
		w.setFocus(workFocus{kind: "input"})
		w.base.input.SetValue("original\tinput\n")
		_, cmd := w.Update(tea.KeyMsg{Type: key})
		if cmd == nil || w.editorPath == "" {
			t.Fatal("input editor not launched")
		}
		if err := os.WriteFile(w.editorPath, []byte("edited\tinput\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		path := w.editorPath
		w.Update(workEditor{})
		if w.base.input.Value() != "edited\tinput\n" {
			t.Fatal("input not imported")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("temporary input retained")
		}
		w.editorPath = ""
		w.openSide("output")
		_, cmd = w.Update(tea.KeyMsg{Type: key})
		if cmd == nil || !w.editing || w.editorPath != "" {
			t.Fatal("Options did not open session")
		}
		w.Update(workEditor{config: true})
		w.setFocus(workFocus{kind: "output"})
		_, cmd = w.Update(tea.KeyMsg{Type: key})
		if cmd == nil || w.editorPath == "" || w.editing {
			t.Fatal("output did not open snapshot")
		}
		w.Update(workEditor{discardPath: w.editorPath})
	}
}

func TestLayoverOptionsToggleAndPersistence(t *testing.T) {
	w := testWorkbench(t)
	w.width, w.height = 160, 50
	w.geometry()
	input := w.inputRect
	w.openSide("global")
	if w.inputRect != input || w.sideRect.x == 0 {
		t.Fatal("default overlay rearranged the workspace")
	}
	w.globalRow = 4
	w.activateSide()
	if w.settings.Layover || w.inputRect.x == 0 || w.sideRect.x != 0 {
		t.Fatal("disabling layover did not restore side panes")
	}
	data, err := encodeWorkspace(w.settings)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := decodeWorkspace(data)
	if err != nil || saved.Layover {
		t.Fatal("layover setting did not round trip", err)
	}
	w.activateSide()
	if !w.settings.Layover || w.inputRect != input {
		t.Fatal("enabling layover did not restore overlay")
	}
}

func TestPhoneMaximizeFocusedPane(t *testing.T) {
	for _, orientation := range []string{"portrait", "landscape"} {
		t.Run(orientation, func(t *testing.T) {
			w := testWorkbench(t)
			w.host = &BrowserHost{PhoneOrientation: func() string {
				return orientation
			}}
			for _, focus := range []workFocus{{kind: "input"}, {kind: "output", slot: 2}} {
				w.setFocus(focus)
				w.geometry()
				input, output := w.inputRect, w.panes[2].rect
				w.toggleMaximize()
				full := tuiRect{0, 1, w.width, w.height - 3}
				if focus.kind == "input" {
					if w.inputRect != full || w.panes[2].rect.w != 0 {
						t.Fatal("input did not maximize")
					}
				} else if w.panes[2].rect != full || w.inputRect.w != 0 {
					t.Fatal("output did not maximize")
				}
				w.toggleMaximize()
				if w.inputRect != input || w.panes[2].rect != output {
					t.Fatal("phone layout was not restored")
				}
			}
		})
	}
}

func TestCommandCloseClick(t *testing.T) {
	w := testWorkbench(t)
	w.modal = "./go-yaml -y"
	view := ansi.Strip(w.View())
	for y, line := range strings.Split(view, "\n") {
		if x := strings.Index(line, "[Close]"); x >= 0 {
			x = ansi.StringWidth(line[:x])
			w.mouse(tea.MouseMsg{X: x + 2, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
			if w.modal != "" {
				t.Fatal("close did not dismiss")
			}
			return
		}
	}
	t.Fatal("missing Close")
}
