// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package processor

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/pluginconfig"
)

// BrowserRequest parses pane arguments and rejects host-dependent settings.
func BrowserRequest(args []string) (Request, error) {
	r := Request{}
	var options, plugins []string
	formats := map[string]string{"y": "yaml", "Y": "yaml-preserved", "j": "json", "J": "json-pretty", "t": "tokens", "T": "tokens-detailed", "e": "events", "E": "events-detailed", "n": "nodes", "N": "nodes-detailed", "yaml": "yaml", "YAML": "yaml-preserved", "json": "json", "JSON": "json-pretty", "token": "tokens", "TOKEN": "tokens-detailed", "event": "events", "EVENT": "events-detailed", "node": "nodes", "NODE": "nodes-detailed"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			return r, errors.New("file operands are unavailable in the browser")
		}
		key, value, has := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		if format, ok := formats[key]; ok {
			if !has || value == "true" {
				r.Formats = append(r.Formats, format)
			}
			continue
		}
		var flag *bool
		switch key {
		case "l", "long":
			flag = &r.Long
		case "unmarshal":
			flag = &r.Unmarshal
		case "decode":
			flag = &r.Decode
		case "marshal":
			flag = &r.Marshal
		case "encode":
			flag = &r.Encode
		}
		if flag != nil {
			if !has {
				value = "true"
			}
			b, err := strconv.ParseBool(value)
			if err != nil {
				return r, err
			}
			*flag = b
			continue
		}
		switch key {
		case "o", "option", "plugin", "type", "f", "from":
			if !has {
				i++
				if i == len(args) {
					return r, fmt.Errorf("%s requires a value", arg)
				}
				value = args[i]
			}
		default:
			return r, fmt.Errorf("%s is unavailable in the browser", arg)
		}
		switch key {
		case "o", "option":
			options = append(options, value)
		case "plugin":
			mapping, err := pluginconfig.Parse(value)
			if err != nil {
				return r, err
			}
			if _, ok := mapping["import"]; ok {
				return r, errors.New("plugin imports are unavailable in the browser; inline the configuration")
			}
			if cfg, ok := mapping["alias-data"].(map[string]any); ok {
				if env := cfg["env"]; env != nil && env != false {
					return r, errors.New("alias-data env is unavailable in the browser; use inline data")
				}
				if _, ok := cfg["file"]; ok {
					return r, errors.New("alias-data file is unavailable in the browser; use inline data")
				}
			}
			plugins = append(plugins, value)
		case "type":
			var err error
			r.DestinationType, err = ResolveType(value)
			if err != nil {
				return r, err
			}
		case "f", "from":
			r.From = value
		}
	}
	if len(r.Formats) == 0 {
		r.Formats = []string{"yaml"}
	}
	if r.DestinationType != nil {
		for _, format := range r.Formats {
			if format != "yaml" && format != "json" && format != "json-pretty" {
				return r, errors.New("--type requires YAML or JSON output")
			}
		}
	}
	if r.Marshal || r.Encode {
		for _, format := range r.Formats {
			if format != "yaml" && format != "yaml-preserved" {
				return r, errors.New("marshal/encode requires YAML output")
			}
		}
	}
	if r.Unmarshal {
		for _, format := range r.Formats {
			if format == "yaml-preserved" {
				return r, errors.New("unmarshal cannot preserve YAML")
			}
		}
	}
	var err error
	r.Options, err = BuildOptions(nil, options, plugins...)
	return r, err
}
