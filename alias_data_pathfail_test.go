// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/aliasdata"
)

func TestAliasDataPathFail(t *testing.T) {
	for _, input := range []string{
		"*.missing", "*.0", "*.-1", "*.+2", "*.foo..bar", "*^.x",
		"*missing.foo", "*missing.'word'", "*^.00",
	} {
		for _, mode := range []aliasdata.PathFail{aliasdata.PathFailError, aliasdata.PathFailNil, aliasdata.PathFailString} {
			t.Run(input+"/"+string(mode), func(t *testing.T) {
				p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithPath(true), aliasdata.WithPathFail(mode))
				var got map[string]any
				err := yaml.Load([]byte("foo: "+input+"\n"), &got, yaml.WithPlugin(p))
				if mode == aliasdata.PathFailError {
					if err == nil {
						t.Fatal("expected error")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				var want any
				if mode == aliasdata.PathFailString {
					want = input
				}
				if got["foo"] != want {
					t.Fatalf("got %#v want %#v", got, want)
				}
			})
		}
	}
	for _, mode := range []aliasdata.PathFail{aliasdata.PathFailNil, aliasdata.PathFailString} {
		p := newAliasPlugin(t, aliasdata.WithRelative(true), aliasdata.WithPath(true), aliasdata.WithPathFail(mode))
		for _, input := range []string{"a: *.b\nb: *.a", "a: *unknown"} {
			var got any
			if err := yaml.Load([]byte(input), &got, yaml.WithPlugin(p)); err == nil {
				t.Fatalf("accepted %s", input)
			}
		}
		var got map[string]any
		err := yaml.Load([]byte("a: *.b.x\nb: *.missing\n"), &got, yaml.WithPlugin(p))
		if err != nil {
			t.Fatal(err)
		}
		if mode == aliasdata.PathFailString && got["a"] != "*.b.x" {
			t.Fatalf("%#v", got)
		}
	}
}

func TestAliasDataPathFailConfig(t *testing.T) {
	for _, value := range []any{"nil", "error", "string", nil, "null", "other", true} {
		_, err := aliasdata.NewFromYAML(map[string]any{"pathfail": value})
		valid := value == "nil" || value == "error" || value == "string"
		if (err == nil) != valid {
			t.Fatalf("%#v: %v", value, err)
		}
	}
	if _, err := aliasdata.New(aliasdata.WithPathFail("bad")); err == nil || !strings.Contains(err.Error(), "pathfail") {
		t.Fatal(err)
	}
}
