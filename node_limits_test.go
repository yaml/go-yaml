// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

// Keep expansion bounded so a missing alias check fails without hanging.
func nodeAliasLimitYAML(levels int) []byte {
	var data strings.Builder
	data.WriteString("a: &a {k: v}\n")
	for level := 0; level < levels; level++ {
		name := byte('b' + level)
		fmt.Fprintf(&data, "%c: &%c [*%c, *%c, *%c, *%c]\n",
			name, name, name-1, name-1, name-1, name-1)
	}
	return []byte(data.String())
}

func TestNodeDefaultAliasLimits(t *testing.T) {
	for _, levels := range []int{2, 7} {
		var node yaml.Node
		if err := yaml.Unmarshal(nodeAliasLimitYAML(levels), &node); err != nil {
			t.Fatal(err)
		}
		for _, method := range []struct {
			name string
			load func(any) error
		}{
			{"Decode", node.Decode},
			{"Load", func(out any) error { return node.Load(out) }},
		} {
			t.Run(fmt.Sprintf("%s/levels=%d", method.name, levels), func(t *testing.T) {
				var out any
				err := method.load(&out)
				if levels == 7 {
					if err == nil || !strings.Contains(err.Error(), "excessive aliasing") {
						t.Fatalf("got %v, want excessive aliasing", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				mapping, ok := out.(map[string]any)
				if !ok || len(mapping) != levels+1 {
					t.Fatalf("unexpected decoded value: %#v", out)
				}
			})
		}
	}
}

type nodeDecodeLimitUnmarshaler struct{ value any }

func (u *nodeDecodeLimitUnmarshaler) UnmarshalYAML(node *yaml.Node) error {
	return node.Decode(&u.value)
}

func TestNodeDecodeAliasLimitsInUnmarshaler(t *testing.T) {
	for _, method := range []struct {
		name string
		load func([]byte, any) error
	}{
		{"Unmarshal", yaml.Unmarshal},
		{"Decoder", func(data []byte, out any) error {
			return yaml.NewDecoder(bytes.NewReader(data)).Decode(out)
		}},
		{"Load", func(data []byte, out any) error { return yaml.Load(data, out) }},
	} {
		for _, levels := range []int{2, 7} {
			t.Run(fmt.Sprintf("%s/levels=%d", method.name, levels), func(t *testing.T) {
				var out nodeDecodeLimitUnmarshaler
				err := method.load(nodeAliasLimitYAML(levels), &out)
				if levels == 7 {
					if err == nil || !strings.Contains(err.Error(), "excessive aliasing") {
						t.Fatalf("got %v, want excessive aliasing", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				mapping, ok := out.value.(map[string]any)
				if !ok || len(mapping) != levels+1 {
					t.Fatalf("unexpected decoded value: %#v", out.value)
				}
			})
		}
	}
}

func TestNodeLoadAliasLimitOverrides(t *testing.T) {
	var node yaml.Node
	if err := yaml.Unmarshal(nodeAliasLimitYAML(7), &node); err != nil {
		t.Fatal(err)
	}
	var out any
	if err := node.Load(&out,
		yaml.WithPlugin(loaderlimits.New(loaderlimits.AliasNone()))); err != nil {
		t.Fatalf("explicitly disabled alias limit: %v", err)
	}
	err := node.Load(&out,
		yaml.WithPlugin(loaderlimits.New(loaderlimits.AliasValue(0))))
	if err == nil || !strings.Contains(err.Error(), "exceeded max alias count of 0") {
		t.Fatalf("custom alias limit: got %v", err)
	}
}

type cyclicDecodeUnmarshaler struct {
	X *cyclicDecodeUnmarshaler `yaml:"x"`
}

func (u *cyclicDecodeUnmarshaler) UnmarshalYAML(value *yaml.Node) error {
	type plain cyclicDecodeUnmarshaler
	return value.Decode((*plain)(u))
}

type cyclicLoadUnmarshaler struct {
	X *cyclicLoadUnmarshaler `yaml:"x"`
}

func (u *cyclicLoadUnmarshaler) UnmarshalYAML(value *yaml.Node) error {
	type plain cyclicLoadUnmarshaler
	return value.Load((*plain)(u))
}

func TestNodeDecodeSelfAliasCycleInUnmarshaler(t *testing.T) {
	const payload = "x: &a\n  x: *a\n"
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{
			name: "Unmarshal/Decode",
			run: func() error {
				var out cyclicDecodeUnmarshaler
				return yaml.Unmarshal([]byte(payload), &out)
			},
		},
		{
			name: "Load/Decode",
			run: func() error {
				var out cyclicDecodeUnmarshaler
				return yaml.Load([]byte(payload), &out)
			},
		},
		{
			name: "Decoder/Decode",
			run: func() error {
				var out cyclicDecodeUnmarshaler
				return yaml.NewDecoder(
					bytes.NewReader([]byte(payload)),
				).Decode(&out)
			},
		},
		{
			name: "NodeDecode/Decode",
			run: func() error {
				var n yaml.Node
				if err := yaml.Unmarshal([]byte(payload), &n); err != nil {
					return err
				}
				var out cyclicDecodeUnmarshaler
				return n.Decode(&out)
			},
		},
		{
			name: "Unmarshal/Load",
			run: func() error {
				var out cyclicLoadUnmarshaler
				return yaml.Unmarshal([]byte(payload), &out)
			},
		},
		{
			name: "NodeLoad/Load",
			run: func() error {
				var n yaml.Node
				if err := yaml.Unmarshal([]byte(payload), &n); err != nil {
					return err
				}
				var out cyclicLoadUnmarshaler
				return n.Load(&out)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if err == nil || !strings.Contains(err.Error(), "contains itself") {
				t.Fatalf("got %v, want circular alias error", err)
			}
		})
	}
}

type childDecodeCycleUnmarshaler struct {
	X *childDecodeCycleUnmarshaler `yaml:"x"`
}

func (u *childDecodeCycleUnmarshaler) UnmarshalYAML(value *yaml.Node) error {
	for i := 0; i+1 < len(value.Content); i += 2 {
		if value.Content[i].Value == "x" {
			return value.Content[i+1].Decode(&u.X)
		}
	}
	return nil
}

func TestNodeDecodeChildCycleInUnmarshaler(t *testing.T) {
	var out childDecodeCycleUnmarshaler
	err := yaml.Unmarshal([]byte("x: &a\n  x: *a\n"), &out)
	if err == nil || !strings.Contains(err.Error(), "contains itself") {
		t.Fatalf("got %v, want circular alias error", err)
	}
}

type nodeIdentityHook struct {
	seen map[*yaml.Node]bool
	val  string
}

func (h *nodeIdentityHook) UnmarshalYAML(value *yaml.Node) error {
	if h.seen[value] {
		return fmt.Errorf("duplicate node pointer")
	}
	h.seen[value] = true
	h.val = value.Value
	value.Value = "mutated"
	return nil
}

func TestNodeDecodePreservesPointerIdentityAndMutation(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("k: orig\n"), &doc); err != nil {
		t.Fatal(err)
	}
	target := doc.Content[0].Content[1]
	seen := map[*yaml.Node]bool{}
	hook := nodeIdentityHook{seen: seen}
	if err := target.Decode(&hook); err != nil {
		t.Fatal(err)
	}
	if !seen[target] || hook.val != "orig" || target.Value != "mutated" {
		t.Fatalf("identity/mutation mismatch: seen=%v val=%q target=%q", seen[target], hook.val, target.Value)
	}
}

type keptItemsHook struct {
	kept *yaml.Node
}

func (h *keptItemsHook) UnmarshalYAML(value *yaml.Node) error {
	h.kept = value
	return nil
}

type keptSvcHook struct {
	Items *keptItemsHook `yaml:"items"`
}

func (h *keptSvcHook) UnmarshalYAML(value *yaml.Node) error {
	type plain keptSvcHook
	return value.Decode((*plain)(h))
}

type freshLoadLimitHook struct {
	out any
}

func (h *freshLoadLimitHook) UnmarshalYAML(value *yaml.Node) error {
	return value.Load(&h.out, yaml.WithPlugin(loaderlimits.New(loaderlimits.AliasValue(10))))
}

func TestNodeDecodeKeptNodeAndFreshLoadLimits(t *testing.T) {
	const data = "base: &b\n  items: [a, b, c]\nsvc: *b\n"
	var out struct {
		Base keptSvcHook `yaml:"base"`
		Svc  keptSvcHook `yaml:"svc"`
	}
	if err := yaml.Unmarshal([]byte(data), &out); err != nil {
		t.Fatal(err)
	}
	kept := out.Svc.Items.kept
	for i := 0; i < 1000; i++ {
		var items []string
		if err := kept.Decode(&items); err != nil {
			t.Fatalf("kept.Decode iteration %d: %v", i, err)
		}
	}

	// An explicit Load limit inside an UnmarshalYAML hook must start fresh,
	// independent of aliases already expanded elsewhere in the document.
	var docWithPriorAliases strings.Builder
	docWithPriorAliases.WriteString("p: &p 1\n")
	docWithPriorAliases.WriteString("prior: [")
	for i := 0; i < 12; i++ {
		if i > 0 {
			docWithPriorAliases.WriteString(", ")
		}
		docWithPriorAliases.WriteString("*p")
	}
	docWithPriorAliases.WriteString("]\n")
	docWithPriorAliases.WriteString("sub:\n  q: &q 2\n  items: [*q, *q]\n")

	var loaded struct {
		Prior []int              `yaml:"prior"`
		Sub   freshLoadLimitHook `yaml:"sub"`
	}
	if err := yaml.Load([]byte(docWithPriorAliases.String()), &loaded); err != nil {
		t.Fatalf("fresh Load limit inside hook failed: %v", err)
	}
}

type sharedSiblingValue struct {
	K string `yaml:"k"`
}

func (s *sharedSiblingValue) UnmarshalYAML(value *yaml.Node) error {
	type plain sharedSiblingValue
	return value.Decode((*plain)(s))
}

func TestNodeDecodeSharedSiblingsAndConcurrentNodes(t *testing.T) {
	const data = "a: &s\n  k: ok\nb: *s\nc: *s\n"
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(data), &root); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out map[string]*sharedSiblingValue
			if err := root.Decode(&out); err != nil {
				errs <- err
				return
			}
			for _, key := range []string{"a", "b", "c"} {
				if out[key] == nil || out[key].K != "ok" {
					errs <- fmt.Errorf("key %q = %#v, want ok", key, out[key])
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

func TestNodeDecodeReassignedCyclicAlias(t *testing.T) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte("x: &a\n  x: *a\n"), &doc); err != nil {
		t.Fatal(err)
	}
	alias := doc.Content[0].Content[1].Content[1]
	alias.Alias = &yaml.Node{Kind: yaml.ScalarNode, Value: "ok"}
	var v any
	if err := doc.Decode(&v); err != nil {
		t.Fatalf("expected reassigned alias to decode without cycle error, got: %v", err)
	}
}
