// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package yaml_test

import (
	"testing"

	"go.yaml.in/yaml/v4"
)

// Dumping a caller-owned *yaml.Node must not modify that node tree, so the
// tree can be reused after serialization.
func TestMarshalDoesNotMutateNodeTree(t *testing.T) {
	n := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!int",
		Value: "1",
	}
	if _, err := yaml.Marshal(n); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if n.Tag != "!!int" {
		t.Fatalf("Marshal mutated node tag: got %q, want %q", n.Tag, "!!int")
	}
}

// A subtree reachable through two parents must come out of Marshal
// unmodified, and must still be serialized at both positions.
func TestMarshalDoesNotMutateSharedSubtree(t *testing.T) {
	shared := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Tag:   "!!int",
		Value: "1",
	}
	root := &yaml.Node{
		Kind:    yaml.SequenceNode,
		Tag:     "!!seq",
		Content: []*yaml.Node{shared, shared},
	}
	out, err := yaml.Marshal(root)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := "- 1\n- 1\n"; string(out) != want {
		t.Fatalf("Marshal output: got %q, want %q", out, want)
	}
	if shared.Tag != "!!int" {
		t.Fatalf("Marshal mutated shared node tag: got %q, want %q",
			shared.Tag, "!!int")
	}
	if root.Tag != "!!seq" {
		t.Fatalf("Marshal mutated root tag: got %q, want %q", root.Tag, "!!seq")
	}
}

// Alias targets are not reachable through Content, so the dump walk does
// not visit them. The target the caller holds must keep its tag.
func TestMarshalDoesNotMutateAliasTarget(t *testing.T) {
	target := &yaml.Node{
		Kind:   yaml.ScalarNode,
		Tag:    "!!int",
		Value:  "1",
		Anchor: "x",
	}
	alias := &yaml.Node{
		Kind:  yaml.AliasNode,
		Value: "x",
		Alias: target,
	}
	key := func(s string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
	}
	root := &yaml.Node{
		Kind: yaml.MappingNode,
		Tag:  "!!map",
		Content: []*yaml.Node{
			key("a"), target,
			key("b"), alias,
		},
	}
	if _, err := yaml.Marshal(root); err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if target.Tag != "!!int" {
		t.Fatalf("Marshal mutated alias target tag: got %q, want %q",
			target.Tag, "!!int")
	}
}
