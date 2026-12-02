// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/internal/libyaml"
)

var tuiOutputNames = []string{"yaml", "yaml-preserved", "json", "json-pretty", "tokens", "tokens-detailed", "events", "events-detailed", "nodes", "nodes-detailed"}

type tuiSavedSession struct {
	Defaults string           `yaml:"version-defaults"`
	Width    *int             `yaml:"line-width"`
	Indent   *int             `yaml:"indent"`
	Version  int              `yaml:"version"`
	Layout   string           `yaml:"layout"`
	Output   string           `yaml:"output"`
	Live     bool             `yaml:"live"`
	Split    float64          `yaml:"split,omitempty"`
	Args     []string         `yaml:"args,omitempty"`
	Options  map[string]*bool `yaml:"options"`
}

func tuiChoice(value string, choices []string) (int, error) {
	for i, c := range choices {
		if value == c {
			return i, nil
		}
	}
	return 0, fmt.Errorf("invalid choice %q; choose %s", value, strings.Join(choices, ", "))
}

func tuiLayoutNames() []string {
	var names []string
	for _, n := range tuiLayouts {
		names = append(names, strings.ToLower(n))
	}
	return names
}

func decodeTUISession(data []byte) (tuiSession, error) {
	var header struct {
		Version int `yaml:"version"`
	}
	if err := yaml.Load(data, &header); err != nil {
		return tuiSession{}, err
	}
	if header.Version == 1 {
		var s tuiSession
		err := yaml.Load(data, &s, yaml.WithKnownFields(), yaml.WithSingleDocument(), yaml.WithUniqueKeys())
		if s.Layout == 4 {
			s.Layout = 3
		}
		return s, err
	}
	if header.Version != 0 && header.Version != 2 {
		return tuiSession{}, fmt.Errorf("unsupported session version %d", header.Version)
	}
	var saved tuiSavedSession
	if err := yaml.Load(data, &saved, yaml.WithKnownFields(), yaml.WithSingleDocument(), yaml.WithUniqueKeys()); err != nil {
		return tuiSession{}, err
	}
	if saved.Layout == "focus" {
		saved.Layout = "grid"
	}
	if saved.Layout == "" {
		saved.Layout = "columns"
	}
	if saved.Output == "" {
		saved.Output = "yaml"
	}
	layout, err := tuiChoice(saved.Layout, tuiLayoutNames())
	if err != nil {
		return tuiSession{}, err
	}
	output, err := tuiChoice(saved.Output, tuiOutputNames)
	if err != nil {
		return tuiSession{}, err
	}
	s := tuiSession{Version: 1, Layout: layout, Split: saved.Split, Live: saved.Live, Args: append([]string{tuiModes[output]}, saved.Args...)}
	if saved.Defaults != "" && saved.Defaults != "none" {
		if _, err := tuiChoice(saved.Defaults, []string{"v2", "v3", "v4"}); err != nil {
			return s, err
		}
		s.Args = append([]string{tuiModes[output], "-o", saved.Defaults}, saved.Args...)
	}
	if saved.Width != nil {
		s.Args = append(s.Args, "-o", "line-width="+strconv.Itoa(*saved.Width))
	}
	if saved.Indent != nil {
		if *saved.Indent < 2 || *saved.Indent > 9 {
			return s, errors.New("indent must be between 2 and 9")
		}
		s.Args = append(s.Args, "-o", "indent="+strconv.Itoa(*saved.Indent))
	}
	for name := range saved.Options {
		if _, err := tuiChoice(name, tuiBooleans); err != nil {
			return s, err
		}
	}
	for _, name := range tuiBooleans {
		if value := saved.Options[name]; value != nil {
			arg := name
			if !*value {
				arg = "no-" + name
			}
			s.Args = append(s.Args, "-o", arg)
		}
	}
	return s, nil
}

func encodeTUISession(s tuiSession) ([]byte, error) {
	if s.Layout < 0 || s.Layout >= len(tuiLayouts) {
		return nil, fmt.Errorf("invalid layout %d", s.Layout)
	}
	saved := tuiSavedSession{Version: 2, Layout: tuiLayoutNames()[s.Layout], Output: "yaml", Live: s.Live, Split: s.Split, Options: map[string]*bool{}}
	for _, name := range tuiBooleans {
		saved.Options[name] = nil
	}
	for i := 0; i < len(s.Args); i++ {
		arg := s.Args[i]
		mode := -1
		for j, flag := range tuiModes {
			if arg == flag || arg == []string{"--yaml", "--YAML", "--json", "--JSON", "--token", "--TOKEN", "--event", "--EVENT", "--node", "--NODE"}[j] {
				mode = j
			}
		}
		if mode >= 0 {
			saved.Output = tuiOutputNames[mode]
			continue
		}
		if (arg == "-o" || arg == "--option") && i+1 < len(s.Args) {
			i++
			var rest []string
			for _, opt := range strings.Split(s.Args[i], ",") {
				name := strings.TrimSpace(opt)
				if strings.HasPrefix(name, "line-width=") || strings.HasPrefix(name, "width=") {
					_, raw, _ := strings.Cut(name, "=")
					value, err := strconv.Atoi(raw)
					if err != nil {
						return nil, errors.New("line-width requires an integer")
					}
					saved.Width = &value
					continue
				}
				if strings.HasPrefix(name, "indent=") {
					value, err := strconv.Atoi(strings.TrimPrefix(name, "indent="))
					if err != nil || value < 2 || value > 9 {
						return nil, errors.New("indent must be between 2 and 9")
					}
					saved.Indent = &value
					continue
				}
				if name == "v2" || name == "v3" || name == "v4" {
					saved.Indent = nil
					saved.Width = nil
					saved.Defaults = name
					for _, key := range []string{"compact-seq-indent", "unicode", "unique-keys"} {
						saved.Options[key] = nil
					}
					continue
				}
				value := true
				if strings.HasPrefix(name, "no-") {
					name = strings.TrimPrefix(name, "no-")
					value = false
				}
				if key, v, ok := strings.Cut(name, "="); ok && (v == "true" || v == "false") {
					name = key
					value = v == "true"
				}
				aliases := map[string]string{"compact": "compact-seq-indent", "unique": "unique-keys", "single": "single-document", "all": "all-documents", "stream": "stream-nodes"}
				if canonical, ok := aliases[name]; ok {
					name = canonical
				}
				if name == "explicit" {
					a, b := value, value
					saved.Options["explicit-start"] = &a
					saved.Options["explicit-end"] = &b
					continue
				}
				if _, ok := saved.Options[name]; ok {
					v := value
					saved.Options[name] = &v
				} else {
					rest = append(rest, opt)
				}
			}
			if len(rest) > 0 {
				saved.Args = append(saved.Args, "-o", strings.Join(rest, ","))
			}
			continue
		}
		saved.Args = append(saved.Args, arg)
	}
	// Render the editable settings in a stable, self-documenting order.
	options := saved.Options
	var out strings.Builder
	out.WriteString("### go-yaml session configuration\n#\n" +
		"# Boolean values:\n" +
		"#   true  → enabled   `+`\n" +
		"#   false → disabled  `-`\n" +
		"#   blank → default\n###\n\n")
	fmt.Fprintf(&out, "live: %t\n\nlayout: %s\n", saved.Live, saved.Layout)
	out.WriteString("# Layout choices:\n")
	for _, name := range tuiLayoutNames() {
		fmt.Fprintf(&out, "#   %s\n", name)
	}
	fmt.Fprintf(&out, "\noutput: %s\n# Output choices:\n", saved.Output)
	for i, name := range tuiOutputNames {
		fmt.Fprintf(&out, "#   %-18s (%s)\n", name, tuiModes[i])
	}
	if saved.Split != 0 || len(saved.Args) != 0 {
		extra := struct {
			Split float64  `yaml:"split,omitempty"`
			Args  []string `yaml:"args,omitempty"`
		}{saved.Split, saved.Args}
		data, err := yaml.Dump(extra)
		if err != nil {
			return nil, err
		}
		out.WriteByte('\n')
		out.Write(data)
	}
	out.WriteString("\n# Version defaults: none, v2, v3, v4; blank = none\nversion-defaults:")
	if saved.Defaults == "" {
		saved.Defaults = "none"
	}
	fmt.Fprintf(&out, " %s", saved.Defaults)
	out.WriteString("\n# Line width: integer; -1 = unlimited; blank = default\nline-width:")
	if saved.Width != nil {
		fmt.Fprintf(&out, " %d", *saved.Width)
	}
	out.WriteByte('\n')
	out.WriteString("\n# Indent choices: 2-9; blank = default\nindent:")
	if saved.Indent != nil {
		fmt.Fprintf(&out, " %d", *saved.Indent)
	}
	out.WriteString("\n\noptions:\n")
	for _, name := range tuiBooleans {
		fmt.Fprintf(&out, "  %s:", name)
		if v := options[name]; v != nil {
			fmt.Fprintf(&out, " %t", *v)
		}
		out.WriteByte('\n')
	}
	return []byte(out.String()), nil
}

// tuiIndent follows option order, including version defaults.
func tuiIndent(args []string) int {
	indent := 2
	for i := 0; i < len(args); i++ {
		if (args[i] != "-o" && args[i] != "--option") || i+1 == len(args) {
			continue
		}
		i++
		for _, option := range strings.Split(args[i], ",") {
			option = strings.TrimSpace(option)
			switch option {
			case "v2", "v4":
				indent = 2
			case "v3":
				indent = 4
			default:
				if strings.HasPrefix(option, "indent=") {
					if n, err := strconv.Atoi(strings.TrimPrefix(option, "indent=")); err == nil && n >= 2 && n <= 9 {
						indent = n
					}
				}
			}
		}
	}
	return indent
}

func tuiDefaults(args []string) string {
	data, err := encodeTUISession(tuiSession{Args: args})
	if err != nil {
		return "none"
	}
	var saved tuiSavedSession
	if yaml.Load(data, &saved) != nil || saved.Defaults == "" {
		return "none"
	}
	return saved.Defaults
}

func tuiWidth(args []string) int {
	data, err := encodeTUISession(tuiSession{Args: args})
	if err != nil {
		return 80
	}
	var saved tuiSavedSession
	if yaml.Load(data, &saved) != nil || saved.Width == nil {
		return 80
	}
	return *saved.Width
}

func tuiSetDefaults(args []string, preset string) []string {
	var result []string
	for i := 0; i < len(args); i++ {
		if (args[i] == "-o" || args[i] == "--option") && i+1 < len(args) {
			i++
			var rest []string
			for _, option := range strings.Split(args[i], ",") {
				switch strings.TrimSpace(option) {
				case "v2", "v3", "v4":
				default:
					rest = append(rest, option)
				}
			}
			if len(rest) > 0 {
				result = append(result, "-o", strings.Join(rest, ","))
			}
		} else {
			result = append(result, args[i])
		}
	}
	if preset == "none" {
		return result
	}
	option := map[string]yaml.Option{"v2": yaml.WithV2Defaults(), "v3": yaml.WithV3Defaults(), "v4": yaml.WithV4Defaults()}[preset]
	opts, err := libyaml.ApplyOptions(option)
	if err != nil {
		return result
	}
	result = append(result, "-o", preset, "-o", fmt.Sprintf("indent=%d,line-width=%d", opts.Indent, opts.LineWidth))
	for _, item := range []struct {
		name  string
		value bool
	}{
		{"compact-seq-indent", opts.CompactSeqIndent}, {"unicode", opts.Unicode}, {"unique-keys", opts.UniqueKeys},
	} {
		name := item.name
		if !item.value {
			name = "no-" + name
		}
		result = append(result, "-o", name)
	}
	return result
}

// tuiIndentLabel distinguishes an explicit width from version defaults.
func tuiIndentLabel(args []string) string {
	data, err := encodeTUISession(tuiSession{Args: args})
	if err != nil {
		return "default"
	}
	var saved tuiSavedSession
	if yaml.Load(data, &saved) != nil || saved.Indent == nil {
		return "default"
	}
	return strconv.Itoa(*saved.Indent)
}

func tuiSetIndent(args []string, value string) []string {
	var result []string
	for i := 0; i < len(args); i++ {
		if (args[i] == "-o" || args[i] == "--option") && i+1 < len(args) {
			i++
			var rest []string
			for _, option := range strings.Split(args[i], ",") {
				if !strings.HasPrefix(strings.TrimSpace(option), "indent=") {
					rest = append(rest, option)
				}
			}
			if len(rest) > 0 {
				result = append(result, "-o", strings.Join(rest, ","))
			}
		} else {
			result = append(result, args[i])
		}
	}
	if value != "default" {
		result = append(result, "-o", "indent="+value)
	}
	return result
}
