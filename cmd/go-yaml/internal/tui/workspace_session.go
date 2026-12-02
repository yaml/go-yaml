// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/pluginconfig"
)

const exampleInput = `# Welcome to the go-yaml CLI TUI!

name: go-yaml
description: >
  Edit this input and compare independently configured outputs.
  Use Options to select one to six output panes.

shortcuts:
  help: Ctrl-H
  layout: Ctrl-N
  options: Ctrl-O
  edit: Ctrl-V
  command: Ctrl-S

features: [YAML, JSON, tokens, events, nodes]
enabled: true
empty:
quoted: "A quoted string"
literal: |
  YAML preserves these lines.
  Try different output formats.

defaults: &defaults
  language: YAML
  greeting: 'Hello, 世界'
reference: *defaults

# See: https://github.com/yaml/go-yaml/blob/main/cmd/go-yaml/internal/tui/README.md
`

type outputSettings struct {
	Plugin        any              `yaml:"plugins"`
	LegacyPlugin  any              `yaml:"plugin,omitempty"`
	Text          *string          `yaml:"output,omitempty"`
	LegacyText    *string          `yaml:"text,omitempty"`
	Format        string           `yaml:"format"`
	Defaults      string           `yaml:"version-defaults"`
	Indent        *int             `yaml:"indent"`
	Width         *int             `yaml:"line-width"`
	Options       map[string]*bool `yaml:",inline"`
	LegacyOptions map[string]*bool `yaml:"options,omitempty"`
	Args          []string         `yaml:"args,omitempty"`
}
type workspaceSettings struct {
	GoYAML  string                 `yaml:"go-yaml,omitempty"`
	Input   string                 `yaml:"input"`
	Layover bool                   `yaml:"layover-options"`
	Mouse   bool                   `yaml:"mouse"`
	Live    bool                   `yaml:"live"`
	Layout  string                 `yaml:"layout"`
	Count   int                    `yaml:"output-count"`
	Split   float64                `yaml:"split,omitempty"`
	Outputs map[int]outputSettings `yaml:"outputs"`
}

func settingsFromSession(s tuiSession) (outputSettings, error) {
	data, err := encodeTUISession(s)
	if err != nil {
		return outputSettings{}, err
	}
	var old tuiSavedSession
	if err = yaml.Load(data, &old); err != nil {
		return outputSettings{}, err
	}
	o := outputSettings{Format: old.Output, Defaults: old.Defaults, Indent: old.Indent, Width: old.Width, Options: old.Options, Args: old.Args}
	return o, o.normalizePlugins()
}

func (s outputSettings) session(live bool, layout int) (tuiSession, error) {
	old := tuiSavedSession{Output: s.Format, Defaults: s.Defaults, Indent: s.Indent, Width: s.Width, Options: s.Options, Args: s.Args, Live: live, Layout: tuiLayoutNames()[layout]}
	data, err := yaml.Dump(old)
	if err != nil {
		return tuiSession{}, err
	}
	return decodeTUISession(data)
}

func defaultOutput() outputSettings {
	s, _ := settingsFromSession(tuiSession{Version: 1, Args: []string{"-y"}, Live: true})
	return s
}

func defaultWorkspace() workspaceSettings {
	s := workspaceSettings{GoYAML: "unknown", Layover: true, Mouse: true, Live: true, Layout: "grid", Count: 2, Outputs: map[int]outputSettings{}}
	s.Outputs[1] = defaultOutput()
	s.Outputs[2] = defaultOutput()
	first, second := s.Outputs[1], s.Outputs[2]
	first.Format, second.Format = "yaml-preserved", "json-pretty"
	s.Outputs[1], s.Outputs[2] = first, second
	return s
}

func decodeWorkspace(data []byte) (workspaceSettings, error) {
	var header map[string]yaml.Node
	if err := yaml.Load(data, &header); err != nil {
		return workspaceSettings{}, err
	}
	if _, ok := header["outputs"]; !ok {
		old, err := decodeTUISession(data)
		if err != nil {
			return workspaceSettings{}, err
		}
		s := defaultWorkspace()
		s.Count = 1
		delete(s.Outputs, 2)
		if old.Layout < 0 || old.Layout >= len(tuiLayouts) {
			return s, errors.New("invalid layout")
		}
		s.Live, s.Layout, s.Split = old.Live, tuiLayoutNames()[old.Layout], old.Split
		s.Outputs[1], err = settingsFromSession(old)
		if err != nil {
			return s, err
		}
		migrated, err := encodeWorkspace(s)
		if err != nil {
			return s, err
		}
		return decodeWorkspace(migrated)
	}
	outputs := header["outputs"]
	for i := 1; i < len(outputs.Content); i += 2 {
		entry := outputs.Content[i]
		var singular, plural bool
		for j := 0; j+1 < len(entry.Content); j += 2 {
			singular = singular || entry.Content[j].Value == "plugin"
			plural = plural || entry.Content[j].Value == "plugins"
		}
		if singular && plural {
			return workspaceSettings{}, fmt.Errorf("output %s contains both plugin and plugins", outputs.Content[i-1].Value)
		}
	}
	s := workspaceSettings{Layover: true, Mouse: true}
	err := yaml.Load(data, &s, yaml.WithKnownFields(), yaml.WithSingleDocument(), yaml.WithUniqueKeys())
	if err != nil {
		return s, err
	}
	if s.GoYAML == "" {
		s.GoYAML = "unknown"
	}
	if s.Count == 0 {
		s.Count = len(s.Outputs)
	} else {
		for i := s.Count + 1; i <= 6; i++ {
			delete(s.Outputs, i)
		}
	}
	if s.Count < 1 || s.Count > 6 {
		return s, errors.New("output-count must be 1-6")
	}
	if s.Layout == "focus" {
		s.Layout = "grid"
	}
	layout, err := tuiChoice(s.Layout, tuiLayoutNames())
	if err != nil {
		return s, err
	}
	if len(s.Outputs) != s.Count {
		return s, errors.New("outputs must contain keys 1 through 6")
	}
	if s.Split != 0 && !(s.Split >= 0.2 && s.Split <= 0.8) {
		return s, errors.New("invalid split")
	}
	for i := 1; i <= s.Count; i++ {
		o, ok := s.Outputs[i]
		if !ok {
			return s, fmt.Errorf("missing output %d", i)
		}
		if o.LegacyText != nil {
			if o.Text != nil {
				return s, fmt.Errorf("output %d contains both output and legacy text fields", i)
			}
			o.Text = o.LegacyText
			o.LegacyText = nil
		}
		if o.Format == "" {
			o.Format = "yaml"
		}
		if o.Defaults == "" {
			o.Defaults = "none"
		}
		if o.Options == nil {
			o.Options = map[string]*bool{}
		}
		for name, value := range o.LegacyOptions {
			if _, exists := o.Options[name]; exists {
				return s, fmt.Errorf("output %d specifies %s both directly and under options", i, name)
			}
			o.Options[name] = value
		}
		o.LegacyOptions = nil
		for _, name := range tuiBooleans {
			if _, ok := o.Options[name]; !ok {
				o.Options[name] = nil
			}
		}
		if o.LegacyPlugin != nil {
			o.Plugin = o.LegacyPlugin
			o.LegacyPlugin = nil
		}
		switch o.Plugin.(type) {
		case nil, string, map[string]any:
		default:
			return s, fmt.Errorf("output %d: plugins must be a mapping or filename", i)
		}
		if err := o.normalizePlugins(); err != nil {
			return s, err
		}
		s.Outputs[i] = o
		if _, err = tuiChoice(o.Format, tuiOutputNames); err != nil {
			return s, err
		}
		session, e := o.session(s.Live, layout)
		if e != nil {
			return s, fmt.Errorf("output %d: %w", i, e)
		}
		_, operand, e := splitInputArgs(session.Args)
		if e != nil {
			return s, e
		}
		if operand != "" && operand != "-" {
			return s, fmt.Errorf("output %d contains an input file", i)
		}
	}
	return s, nil
}

func encodeWorkspace(s workspaceSettings) ([]byte, error) {
	// Build entries in numeric order and retain the existing option documentation.
	var out strings.Builder
	out.WriteString(sessionHeader)
	version := s.GoYAML
	if version == "" {
		version = "unknown"
	}
	encodedVersion, err := yaml.Dump(version)
	if err != nil {
		return nil, err
	}
	out.WriteString("go-yaml: " + string(encodedVersion) + "\n")
	fmt.Fprintf(&out, "# Display Help and Options over the workspace\nlayover-options: %t\n\n", s.Layover)
	fmt.Fprintf(&out, "# Auto-update output panes for input and config changes\nlive: %t\n\n# Enable mouse interaction; disable for terminal text selection\nmouse: %t\n\n# Layout choices: columns, stacked, rows, grid\nlayout: %s\n", s.Live, s.Mouse, s.Layout)

	if s.Split != 0 {
		fmt.Fprintf(&out, "split: %g\n", s.Split)
	}
	input := sessionScalar(s.Input)
	// A keep-chomped literal may already end with the required blank line.
	if !strings.HasSuffix(input, "\n\n") {
		input += "\n"
	}
	out.WriteString("\ninput: " + input + "outputs:\n")
	for i := 1; i <= s.Count; i++ {
		o := s.Outputs[i]

		if i > 1 && !strings.HasSuffix(out.String(), "\n\n") {
			out.WriteByte('\n')
		}
		fmt.Fprintf(&out, "  %d:\n", i)
		comment := func(text string) {
			if i == 1 {
				if !strings.HasSuffix(out.String(), "\n\n") {
					out.WriteByte('\n')
				}
				out.WriteString("    # " + text + "\n")
			}
		}
		if i == 1 {
			out.WriteString("    # Output format:\n")
			for _, name := range tuiOutputNames {
				out.WriteString("    # - " + name + "\n")
			}
		}
		fmt.Fprintf(&out, "    format: %s\n", o.Format)
		comment("Version defaults: v2, v3, v4")
		out.WriteString("    version-defaults:")
		if o.Defaults != "" && o.Defaults != "none" {
			fmt.Fprintf(&out, " %s", o.Defaults)
		}
		out.WriteByte('\n')
		comment("Indent: blank for default, or 2-9 spaces")
		out.WriteString("    indent:")
		if o.Indent != nil {
			fmt.Fprintf(&out, " %d", *o.Indent)
		}
		out.WriteByte('\n')
		comment("Line width: blank for default, -1 for unlimited, or an integer")
		out.WriteString("    line-width:")
		if o.Width != nil {
			fmt.Fprintf(&out, " %d", *o.Width)
		}
		out.WriteByte('\n')
		comment("For boolean values: blank = default, true = +, false = -")
		for _, name := range tuiBooleans {
			comment(tuiOptionComments[name] + " (boolean)")
			fmt.Fprintf(&out, "    %s:", name)
			if value := o.Options[name]; value != nil {
				fmt.Fprintf(&out, " %t", *value)
			}
			out.WriteByte('\n')
		}
		{
			if i == 1 {
				out.WriteString("\n    # See: https://github.com/yaml/go-yaml/blob/main/docs/plugin.md#yaml-configuration\n")
			}
			plugins := o.Plugin
			if plugins == nil {
				plugins = map[string]any{}
			}
			data, err := yaml.Dump(map[string]any{"plugins": plugins})
			if err != nil {
				return nil, err
			}
			for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
				out.WriteString("    " + line + "\n")
			}
		}
		if o.Text != nil {
			comment("Latest output for this pane")
			out.WriteString("    output: " + nestedSessionScalar(*o.Text))
		}
		if len(o.Args) > 0 {
			comment("Additional CLI arguments")
			data, err := yaml.Dump(struct {
				Args []string `yaml:"args"`
			}{o.Args})
			if err != nil {
				return nil, err
			}
			for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
				out.WriteString("    " + line + "\n")
			}
		}

	}
	return []byte(out.String()), nil
}

func sessionScalar(value string) string {
	if !utf8.ValidString(value) {
		return "!!binary " + base64.StdEncoding.EncodeToString([]byte(value)) + "\n"
	}
	node := yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: yaml.LiteralStyle}
	if strings.ContainsAny(value, "\r\x00") {
		node.Style = yaml.DoubleQuotedStyle
	}
	data, err := yaml.Dump(&node)
	if err != nil {
		return "\"\"\n"
	}
	return string(data)
}

func migrateWorkspace() error {
	if _, err := os.Stat(".go-yaml.yaml"); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	info, err := os.Stat(".go-yaml")
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return os.Rename(".go-yaml", ".go-yaml.yaml")
	}
	// The home template directory is not a legacy working session.
	if home, e := os.UserHomeDir(); e == nil {
		if cwd, e := os.Getwd(); e == nil && filepath.Clean(home) == cwd {
			return nil
		}
	}
	data, err := os.ReadFile(".go-yaml/session.yaml")
	if err != nil {
		return err
	}
	s, err := decodeWorkspace(data)
	if err != nil {
		return err
	}
	input, err := os.ReadFile(".go-yaml/input.yaml")
	if err != nil {
		return err
	}
	s.Input = string(input)
	data, err = encodeWorkspace(s)
	if err != nil {
		return err
	}
	backup := ".go-yaml.backup"
	for n := 1; ; n++ {
		if _, err := os.Stat(backup); os.IsNotExist(err) {
			break
		}
		backup = fmt.Sprintf(".go-yaml.backup.%d", n)
	}
	if err = os.Rename(".go-yaml", backup); err != nil {
		return err
	}
	if err = atomicTUIFile(".go-yaml.yaml", data); err != nil {
		os.Rename(backup, ".go-yaml")
		return err
	}
	return nil
}

func ignoreWorkspace() error {
	path, err := exec.Command("git", "rev-parse", "--git-path", "info/exclude").Output()
	if err != nil {
		return nil
	}
	name := strings.TrimSpace(string(path))
	data, err := os.ReadFile(name)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(data)
	for _, pattern := range []string{".go-yaml.yaml", ".go-yaml", ".go-yaml.backup*"} {
		if !strings.Contains("\n"+text, "\n"+pattern+"\n") {
			text += "\n" + pattern + "\n"
		}
	}
	if text == string(data) {
		return nil
	}
	if err = os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	return os.WriteFile(name, []byte(text), 0o600)
}

var tuiOptionComments = map[string]string{
	"compact-seq-indent": "Count '- ' as sequence indentation",
	"unicode":            "Allow unescaped Unicode characters",
	"unique-keys":        "Detect duplicate mapping keys",
	"canonical":          "Use canonical YAML output",
	"explicit-start":     "Emit the document start marker (---)",
	"explicit-end":       "Emit the document end marker (...)",
	"flow-simple-coll":   "Use flow style for simple collections",
	"known-fields":       "Require known struct fields when loading",
	"single-document":    "Process only the first document",
	"all-documents":      "Enable multi-document mode",
	"stream-nodes":       "Include stream boundary nodes",
}

const sessionHeader = "### go-yaml session configuration and state\n" +
	"#\n" +
	"# This file contains the complete configuration and cached state for a\n" +
	"# `go-yaml` CLI TUI session.\n" +
	"#\n" +
	"# You can build and run the go-yaml TUI with:\n" +
	"#\n" +
	"#   git clone https://github.com/yaml/go-yaml && \\\n" +
	"#   cd go-yaml && make cli && ./go-yaml\n" +
	"#\n" +
	"# You can use this program to find, reproduce and analyze bugs and anomalies\n" +
	"# of the go-yaml library.\n" +
	"# You can share this state file with reported bugs and pull requests.\n" +
	"#\n" +
	"# Save a custom copy of this file as ~/.go-yaml/session.yaml for new session\n" +
	"# defaults when starting with explicit --tui (not with no arguments).\n" +
	"#\n" +
	"# Use `./go-yaml --session=my-session.yaml` to play a custom session.\n" +
	"#\n" +
	"# Full TUI guide:\n" +
	"# https://github.com/yaml/go-yaml/blob/main/cmd/go-yaml/internal/tui/README.md\n" +
	"####\n" +
	"\n"

func nestedSessionScalar(value string) string {
	lines := strings.Split(strings.TrimSuffix(sessionScalar(value), "\n"), "\n")
	for i := 1; i < len(lines); i++ {
		if lines[i] != "" {
			lines[i] = "    " + lines[i]
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func (s *outputSettings) normalizePlugins() error {
	args, legacy, err := pluginconfig.Extract(s.Args)
	if err != nil {
		return err
	}
	if mapping, ok := s.Plugin.(map[string]any); ok {
		if len(mapping) == 0 {
			s.Plugin = nil
		}
		data, err := yaml.Dump(mapping)
		if err != nil {
			return err
		}
		if _, err = pluginconfig.Parse(string(data)); err != nil {
			return err
		}
		for api, value := range mapping {
			legacy[api] = value
		}
	}
	if _, file := s.Plugin.(string); !file && len(legacy) > 0 {
		s.Plugin = legacy
	}
	s.Args = args
	return nil
}
