// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/pluginconfig"
)

func parsePluginFile(data []byte) (map[string]any, error) {
	return pluginconfig.FileMapping(data)
}

func (w *workbench) resolvePlugins(slot int) (map[string]any, error) {
	o := w.settings.Outputs[slot+1]
	_, result, err := pluginconfig.Extract(o.Args)
	if err != nil {
		return nil, err
	}
	var mapping map[string]any
	base := filepath.Dir(w.sessionPath)
	switch source := o.Plugin.(type) {
	case nil:
	case string:
		if w.host != nil {
			return nil, errors.New("plugin file references are unavailable in the browser; import settings instead")
		}
		path := w.pluginPath(source)
		base = filepath.Dir(path)
		data, e := os.ReadFile(path)
		if e != nil {
			return nil, fmt.Errorf("plugin file %s: %w", path, e)
		}
		mapping, err = parsePluginFile(data)
		if err != nil {
			return nil, fmt.Errorf("plugin file %s: %w", path, err)
		}
	case map[string]any:
		mapping = source
	default:
		return nil, errors.New("plugin must be a mapping or filename")
	}
	if w.host != nil {
		if _, ok := mapping["import"]; ok {
			return nil, errors.New("plugin imports are unavailable in the browser; inline the configuration")
		}
	}
	mapping, err = pluginconfig.Resolve(mapping, base)
	if err != nil {
		return nil, err
	}
	for api, v := range mapping {
		result[api] = v
	}
	data, err := yaml.Dump(result)
	if err != nil {
		return nil, err
	}
	return parsePluginFile(data)
}

func (w *workbench) pluginArgs(slot int, args []string) ([]string, error) {
	kept, legacy, err := pluginconfig.Extract(args)
	if err != nil {
		return nil, err
	}
	source := w.settings.Outputs[slot+1].Plugin
	if source == nil && len(legacy) == 0 {
		return args, nil
	}
	mapping, err := w.resolvePlugins(slot)
	if err != nil {
		return nil, err
	}
	for api, v := range mapping {
		legacy[api] = v
	}
	data, err := yaml.Dump(legacy)
	if err != nil {
		return nil, err
	}
	return append(kept, "--plugin", string(data)), nil
}
