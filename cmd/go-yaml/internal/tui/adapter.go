// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Package tui connects the embedded CLI definition to go-yaml's processor.
package tui

import (
	_ "embed"
	"fmt"
	"os"

	climit "github.com/climit-cc/climit"
	"github.com/climit-cc/climit/profile"
	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/pluginconfig"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/processor"
	"go.yaml.in/yaml/v4/internal/libyaml"
)

//go:embed definition.yaml
var definition []byte

var (
	RepositoryURL      = "https://github.com/yaml/go-yaml"
	ShareBaseURL       = "https://yaml.github.io/go-yaml/"
	OpenSessionBrowser = climit.OpenBrowser
)

type StartOptions = profile.Options

var App = func() *profile.Profile {
	p, err := profile.New(definition, profile.Services{
		Defaults: defaults,
		Validate: func(f climit.FieldValues) error {
			if name, _ := f["type"].(string); name != "" {
				if _, err := processor.ResolveType(name); err != nil {
					return fmt.Errorf("type: %w", err)
				}
			}
			return nil
		},
		Registry: func() []climit.PluginInfo {
			var list []climit.PluginInfo
			for _, r := range yaml.RegisteredPlugins() {
				list = append(list, climit.PluginInfo{API: r.API, Name: r.Name, Version: r.Version, Default: r.Default})
			}
			return list
		},
		ParsePlugins:   pluginconfig.Parse,
		ResolvePlugins: pluginconfig.Resolve,
		ReadPluginFile: pluginconfig.FileMapping,
		ValidatePlugins: func(m map[string]any) error {
			b, err := yaml.Dump(map[string]any{"plugin": m})
			if err != nil {
				return err
			}
			_, err = yaml.OptsYAML(string(b))
			return err
		},
	})
	if err != nil {
		panic(err)
	}
	return p
}()

func defaults(fields climit.FieldValues, config string) (climit.FieldValues, error) {
	if path, _ := fields["config"].(string); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		config = string(b)
	}
	var flags []string
	if preset, _ := fields["version-defaults"].(string); preset != "" && preset != "none" {
		flags = []string{preset}
	}
	opts, err := processor.BuildOptions([]byte(config), flags)
	if err != nil {
		return nil, err
	}
	v, err := libyaml.ApplyOptions(opts...)
	if err != nil {
		return nil, err
	}
	return climit.FieldValues{
		"indent":             v.Indent,
		"line-width":         v.LineWidth,
		"compact-seq-indent": v.CompactSeqIndent,
		"unicode":            v.Unicode,
		"unique-keys":        v.UniqueKeys,
		"line-break":         map[yaml.LineBreak]string{yaml.LineBreakLN: "ln", yaml.LineBreakCR: "cr", yaml.LineBreakCRLN: "crln"}[v.LineBreak],
		"quote-preference":   map[yaml.QuoteStyle]string{yaml.QuoteSingle: "single", yaml.QuoteDouble: "double", yaml.QuoteLegacy: "legacy"}[v.QuotePreference],
	}, nil
}

func Start(args []string, opt StartOptions) error {
	opt.RepositoryURL, opt.ShareBaseURL = RepositoryURL, ShareBaseURL
	return App.Start(args, opt)
}

func ShareInput(data []byte, fresh bool) (string, error) {
	return App.ShareInput(data, fresh, ShareBaseURL)
}
