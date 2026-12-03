// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/aliasdata"
)

func TestAliasDataRelative(t *testing.T) {
	for _, tc := range []struct {
		input   string
		want    any
		failure string
	}{
		{"a: *.b\nb: 42", map[string]any{"a": 42, "b": 42}, ""},
		{"[*.1, 42]", []any{42, 42}, ""},
		{"a: *.b\nb: *.c\nc: false", map[string]any{"a": false, "b": false, "c": false}, ""},
		{"[1, *.]", []any{1, []any{1}}, ""},
		{"[1, [*^]]", []any{1, []any{[]any{1}}}, ""},
		{"[*.2, *., 42]", []any{42, []any{42}, 42}, ""},
		{"[42, [[*^^.0]]]", []any{42, []any{[]any{42}}}, ""},
		{"a: *.b\nb: *.a", nil, "cyclic"},
		{"a: *^", nil, "ancestor depth"},
		{"a: *.missing", nil, "missing mapping key"},
		{"a: *.a", nil, "cyclic"},
		{"[6, *.-1, *.+2, 7, 42]", []any{6, 6, 42, 7, 42}, ""},
		{"[null, *.-1, false, *.-1]", []any{nil, nil, false, false}, ""},
		{"[*.+1, *.+1, 42]", []any{42, 42, 42}, ""},
		{"[42, [*^.-1]]", []any{42, []any{42}}, ""},
		{"[[[*^^.+1]], 42]", []any{[]any{[]any{42}}, 42}, ""},
		{"[0, 42, [[*^^.1]]]", []any{0, 42, []any{[]any{42}}}, ""},
		{"[0, *.+2, *., 42]", []any{0, 42, []any{0, 42}, 42}, ""},
		{"['42', *.-1]", []any{"42", "42"}, ""},
		{"[42, *.-2]", nil, "out of range"},
		{"[*.+2, 42]", nil, "out of range"},
		{"[42, *.+0]", nil, "cyclic"},
		{"[42, *.-0]", nil, "cyclic"},
		{"[*.+1, *.-1]", nil, "cyclic"},
		{"[42, *.-01]", nil, "leading zeros"},
		{"[*.+01, 42]", nil, "leading zeros"},
		{"[*.+999999999999999999999999]", nil, "out of range"},
		{"[*.-999999999999999999999999]", nil, "out of range"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			p := newAliasPlugin(t, aliasdata.WithRelative(true))
			var got any
			err := yaml.Load([]byte(tc.input), &got, yaml.WithPlugin(p))
			if tc.failure != "" {
				if err == nil || !strings.Contains(err.Error(), tc.failure) {
					t.Fatalf("error: %v", err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, %v; want %#v", got, err, tc.want)
			}
		})
	}
}

func TestAliasDataRelativeOptions(t *testing.T) {
	if _, err := aliasdata.NewFromYAML(map[string]any{"parent": true}); err == nil || !strings.Contains(err.Error(), `unknown key "parent"`) {
		t.Fatalf("old option was not rejected: %v", err)
	}
	if _, err := aliasdata.NewFromYAML(map[string]any{"disable": true, "parent": true}); err != nil {
		t.Fatalf("disabled policy validated saved settings: %v", err)
	}
	for _, config := range []map[string]any{
		{"relative": true}, {"relative": true, "path": false, "stream": false},
	} {
		p, err := aliasdata.NewFromYAML(config)
		if err != nil {
			t.Fatal(err)
		}
		var got []any
		err = yaml.Load([]byte("[*.1, null]"), &got, yaml.WithPlugin(p))
		if err != nil || !reflect.DeepEqual(got, []any{nil, nil}) {
			t.Fatalf("%#v: %v", got, err)
		}
	}
	if _, err := aliasdata.NewFromYAML(map[string]any{"relative": "true"}); err == nil {
		t.Fatal("accepted nonboolean relative")
	}
	p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithPath(true))
	var got any
	err := yaml.Load([]byte("root: &r {a: *.b, b: {v: 42}}\ncopy: *r.a.v\n"), &got, yaml.WithPlugin(p))
	if err != nil {
		t.Fatal(err)
	}
	if got.(map[string]any)["copy"] != 42 {
		t.Fatalf("%#v", got)
	}
}

func TestAliasDataSiblingOptionIsolation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options []aliasdata.Option
		input   string
		failure string
	}{
		{
			"relative disabled",
			[]aliasdata.Option{aliasdata.WithRelative(false)},
			"[42, *.-1]", "unknown anchor",
		},
		{
			"aliases disabled",
			[]aliasdata.Option{aliasdata.WithRelative(true), aliasdata.WithDisable(true)},
			"[42, *.-1]", "disabled",
		},
		{
			"named paths unchanged",
			[]aliasdata.Option{aliasdata.WithRelative(true), aliasdata.WithPath(true)},
			"[&a [42], *a.-1]", "sequence index",
		},
		{
			"later path segments absolute",
			[]aliasdata.Option{aliasdata.WithRelative(true)},
			"[[42], *.-1.-1]", "sequence index",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newAliasPlugin(t, tc.options...)
			var value any
			err := yaml.Load([]byte(tc.input), &value, yaml.WithPlugin(p))
			if err == nil || !strings.Contains(err.Error(), tc.failure) {
				t.Fatalf("got %v, want %s", err, tc.failure)
			}
		})
	}
}

func TestAliasDataSnapshotTypes(t *testing.T) {
	p := newAliasPlugin(t, aliasdata.WithRelative(true))
	input := []byte("[{1: value, text: '001', flag: true}, *.]\n")
	var values []any
	if err := yaml.Load(input, &values, yaml.WithPlugin(p)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(values[0], values[1].([]any)[0]) {
		t.Fatalf("snapshot changed types: %#v", values)
	}
	var doc yaml.Node
	if err := yaml.Load(input, &doc, yaml.WithPlugin(p)); err != nil {
		t.Fatal(err)
	}
	original := doc.Content[0].Content[0]
	copied := doc.Content[0].Content[1].Alias.Content[0]
	if original == copied || copied.Tag != "!!map" {
		t.Fatalf("snapshot mapping: %#v", copied)
	}
	for i, n := range original.Content {
		c := copied.Content[i]
		if n == c || n.Tag != c.Tag || n.Value != c.Value || n.Style != c.Style {
			t.Fatalf("snapshot child %d: %#v vs %#v", i, n, c)
		}
	}
}

func TestAliasDataRelativeGraphCycles(t *testing.T) {
	for _, mode := range []aliasdata.PathFail{aliasdata.PathFailError, aliasdata.PathFailNil, aliasdata.PathFailString} {
		p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithPathFail(mode))
		for _, input := range []string{"a: *.b\nb: {self: *^.a}", "a: *.b.x\nb: {x: *^.a}", "a: *.b\nb: *.a"} {
			var node yaml.Node
			if err := yaml.Load([]byte(input), &node, yaml.WithPlugin(p)); err == nil || !strings.Contains(err.Error(), "cyclic") {
				t.Fatalf("%s: %v", input, err)
			}
		}
	}
}
