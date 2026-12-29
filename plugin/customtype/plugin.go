// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Package customtype loads and dumps Go types with functions registered from
// outside of those types.
//
// This supports types which cannot have methods of their own, such as
// interfaces whose concrete type is named in the YAML.
//
//	shapeType := reflect.TypeOf((*Shape)(nil)).Elem()
//	plugin := customtype.New(
//	    customtype.WithUnmarshaler(shapeType, unmarshalShape),
//	    customtype.WithMarshaler(shapeType, marshalShape))
//	err := yaml.Load(input, &shapes, yaml.WithPlugin(plugin))
//
// Functions cannot be written in YAML, so this plugin has no named
// implementation for [yaml.OptsYAML].
package customtype

import (
	"reflect"

	"go.yaml.in/yaml/v4"
)

// Plugin registers functions for Go types.
type Plugin struct {
	types []yaml.CustomType
}

var _ yaml.CustomTypePlugin = (*Plugin)(nil)

// Option configures a [Plugin].
type Option func(*Plugin)

// New creates a custom-type plugin.
func New(opts ...Option) *Plugin {
	p := &Plugin{}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// WithMarshaler registers a function which marshals values of typ.
// See [yaml.CustomType] for the types which can be registered.
func WithMarshaler(typ reflect.Type, fn yaml.CustomMarshaler) Option {
	return func(p *Plugin) {
		p.types = append(p.types, yaml.CustomType{Type: typ, Marshal: fn})
	}
}

// WithUnmarshaler registers a function which unmarshals values of typ.
// See [yaml.CustomType] for the types which can be registered.
func WithUnmarshaler(typ reflect.Type, fn yaml.CustomUnmarshaler) Option {
	return func(p *Plugin) {
		p.types = append(p.types, yaml.CustomType{Type: typ, Unmarshal: fn})
	}
}

// CustomTypes implements [yaml.CustomTypePlugin].
func (p *Plugin) CustomTypes() []yaml.CustomType {
	return p.types
}
