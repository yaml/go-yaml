// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Package pluginconfig parses CLI plugin selections and YAML mappings.
package pluginconfig

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"
	registry "go.yaml.in/yaml/v4/internal/plugin"
)

func Parse(spec string) (map[string]any, error) {
	result := map[string]any{}
	if strings.HasPrefix(strings.TrimSpace(spec), "#") || strings.HasPrefix(strings.TrimSpace(spec), "{") || strings.ContainsAny(spec, ":\n") {
		if err := decodeMapping([]byte(spec), &result); err != nil {
			return nil, err
		}
		if result == nil {
			return nil, errors.New("plugin configuration must be a mapping")
		}
		for api, value := range result {
			switch value.(type) {
			case bool, string, map[string]any:
			default:
				return nil, fmt.Errorf("plugin %s must be a boolean, selector, or mapping", api)
			}
		}
		return result, nil
	}
	selections, err := registry.ParseSelectors(spec)
	if err != nil {
		return nil, err
	}
	for _, s := range selections {
		switch {
		case s.Version != "":
			v := map[string]any{"version": s.Version}
			if s.Name != "" {
				v["name"] = s.Name
			}
			result[s.API] = v
		case s.Name != "":
			result[s.API] = s.Name
		default:
			result[s.API] = true
		}
	}
	return result, nil
}

// Extract removes plugin flags while respecting other flags' values.
func Extract(args []string) ([]string, map[string]any, error) {
	var kept []string
	merged := map[string]any{}
	values := map[string]bool{"-o": true, "--option": true, "-C": true, "--config": true, "--type": true, "-f": true, "--from": true}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			kept = append(kept, args[i:]...)
			break
		}
		key, value, has := strings.Cut(arg, "=")
		if key == "--plugin" || key == "-plugin" {
			if !has {
				i++
				if i == len(args) {
					return nil, nil, errors.New("--plugin requires a value")
				}
				value = args[i]
			}
			parsed, err := Parse(value)
			if err != nil {
				return nil, nil, err
			}
			for api, v := range parsed {
				merged[api] = v
			}
		} else {
			kept = append(kept, arg)
			if values[key] && !has && i+1 < len(args) {
				i++
				kept = append(kept, args[i])
			}
		}
	}
	return kept, merged, nil
}

func decodeMapping(data []byte, result *map[string]any) error {
	loader, err := yaml.NewLoader(bytes.NewReader(data), yaml.WithUniqueKeys(), yaml.WithSingleDocument(false))
	if err != nil {
		return err
	}
	if err = loader.Load(result); err != nil {
		if err == io.EOF {
			*result = map[string]any{}
			return nil
		}
		return err
	}
	var extra any
	if err = loader.Load(&extra); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("plugin configuration must contain exactly one document")
	}
	return nil
}

func Mapping(data []byte) (map[string]any, error) {
	var mapping map[string]any
	if err := decodeMapping(data, &mapping); err != nil {
		return nil, err
	}
	if mapping == nil {
		return nil, errors.New("plugin configuration must be a mapping")
	}
	encoded, err := yaml.Dump(mapping)
	if err != nil {
		return nil, err
	}
	return Parse(string(encoded))
}

// Resolve reads imports relative to the containing configuration, then applies
// local API entries as complete overrides. It never changes the source mapping.
func Resolve(mapping map[string]any, base string) (map[string]any, error) {
	return resolve(mapping, base, map[string]bool{}, 0)
}

func resolve(mapping map[string]any, base string, seen map[string]bool, depth int) (map[string]any, error) {
	if depth > 32 {
		return nil, errors.New("plugin import nesting exceeds 32")
	}
	result := map[string]any{}
	if raw, ok := mapping["import"]; ok {
		path, ok := raw.(string)
		if !ok || strings.TrimSpace(path) == "" {
			return nil, errors.New("plugin import must be a nonempty filename")
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(base, path)
		}
		path, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		if canonical, e := filepath.EvalSymlinks(path); e == nil {
			path = canonical
		}
		if seen[path] {
			return nil, fmt.Errorf("plugin import cycle at %s", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("plugin import: %w", err)
		}
		parent, err := FileMapping(data)
		if err != nil {
			return nil, fmt.Errorf("plugin import %s: %w", path, err)
		}
		seen[path] = true
		result, err = resolve(parent, filepath.Dir(path), seen, depth+1)
		delete(seen, path)
		if err != nil {
			return nil, err
		}
	}
	for api, value := range mapping {
		if api != "import" {
			result[api] = value
		}
	}
	return result, nil
}

// FileMapping accepts a standalone plugin mapping or a full CLI config.
func FileMapping(data []byte) (map[string]any, error) {
	var mapping map[string]any
	if err := decodeMapping(data, &mapping); err != nil {
		return nil, err
	}
	if value, ok := mapping["plugins"]; ok {
		section, ok := value.(map[string]any)
		if !ok {
			return nil, errors.New("imported plugins must be a mapping")
		}
		mapping = section
	}
	encoded, err := yaml.Dump(mapping)
	if err != nil {
		return nil, err
	}
	return Mapping(encoded)
}
