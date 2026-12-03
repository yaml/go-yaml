// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"io"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/aliasdata"
)

func TestAliasDataRootPaths(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  any
	}{
		{"a: */later\nlater: 42", map[string]any{"a": 42, "later": 42}},
		{"[*/1.foo, {foo: 42}]", []any{42, map[string]any{"foo": 42}}},
		{"'123': found\nnested: {v: */'123'}", map[string]any{"123": "found", "nested": map[string]any{"v": "found"}}},
		{"base: {x: 42}\nitem: {<<: */base}", map[string]any{"base": map[string]any{"x": 42}, "item": map[string]any{"x": 42}}},
		{"a: */b\nb: {x: 42, y: */a.x}", map[string]any{"a": map[string]any{"x": 42, "y": 42}, "b": map[string]any{"x": 42, "y": 42}}},
		{"*//", []any{}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithStream(false))
			var got any
			err := yaml.Load([]byte(tc.input), &got, yaml.WithPlugin(p))
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, %v; want %#v", got, err, tc.want)
			}
		})
	}
}

func TestAliasDataRootFailures(t *testing.T) {
	for _, mode := range []aliasdata.PathFail{aliasdata.PathFailError, aliasdata.PathFailNil, aliasdata.PathFailString} {
		p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithPathFail(mode))
		for _, alias := range []string{"*/.foo", "*//.0", "*///foo", "*//+1", "*//-0", "*//01", "*//-01", "*//9999999999999999999999", "*//0", "*//-1", "*/missing", "*/0"} {
			var got map[string]any
			err := yaml.Load([]byte("value: "+alias), &got, yaml.WithPlugin(p))
			if mode == aliasdata.PathFailError {
				if err == nil {
					t.Fatalf("accepted %s", alias)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%s: %v", alias, err)
			}
			var want any
			if mode == aliasdata.PathFailString {
				want = alias
			}
			if got["value"] != want {
				t.Fatalf("%s: %#v", alias, got)
			}
		}
		for _, input := range []string{"*/", "self: */", "a: */b\nb: */a"} {
			var node yaml.Node
			if err := yaml.Load([]byte(input), &node, yaml.WithPlugin(p)); err == nil || !strings.Contains(err.Error(), "cyclic") {
				t.Fatalf("%s: %v", input, err)
			}
		}
	}
}

func TestAliasDataRootHistory(t *testing.T) {
	p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithStream(false))
	input := "--- 42\n---\n--- [red, blue]\n---\nfirst: *//0\nempty: *//1\nlast: *//-1.1\nall: *//\n--- *//-1.last\n"
	want := []any{42, nil, []any{"red", "blue"}, map[string]any{"first": 42, "empty": nil, "last": "blue", "all": []any{42, nil, []any{"red", "blue"}}}, "blue"}
	var all []any
	if err := yaml.Load([]byte(input), &all, yaml.WithPlugin(p), yaml.WithAllDocuments()); err != nil || !reflect.DeepEqual(all, want) {
		t.Fatalf("%#v, %v", all, err)
	}
	loader, err := yaml.NewLoader(strings.NewReader(input), yaml.WithPlugin(p))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range want {
		var got any
		if err := loader.Load(&got); err != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("%#v, %v", got, err)
		}
	}
	var extra any
	if err := loader.Load(&extra); err != io.EOF {
		t.Fatal(err)
	}
	// Reusing the same plugin does not carry history into a fresh loader.
	if err := yaml.Load([]byte("*//0"), &extra, yaml.WithPlugin(p)); err == nil {
		t.Fatal("history leaked")
	}
}
