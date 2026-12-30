// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for cloneNodeTree, which keeps the Desolver from mutating caller trees

package libyaml

import (
	"errors"
	"testing"
)

func TestCloneNodeTreePreservesSharing(t *testing.T) {
	shared := &Node{Kind: ScalarNode, Tag: "!!int", Value: "1"}
	root := &Node{Kind: SequenceNode, Content: []*Node{shared, shared}}

	c := cloneNodeTree(root)
	if c == root {
		t.Fatal("cloneNodeTree returned the original root")
	}
	if c.Content[0] == shared {
		t.Fatal("cloneNodeTree kept the original child pointer")
	}
	if c.Content[0] != c.Content[1] {
		t.Fatal("cloneNodeTree split a shared subtree into two copies")
	}
	if c.Content[0].Tag != "!!int" || c.Content[0].Value != "1" {
		t.Fatalf("cloned scalar: got tag %q value %q",
			c.Content[0].Tag, c.Content[0].Value)
	}
}

func TestCloneNodeTreeHandlesCycles(t *testing.T) {
	root := &Node{Kind: SequenceNode, Tag: "!!seq"}
	root.Content = []*Node{root}

	c := cloneNodeTree(root)
	if c.Content[0] != c {
		t.Fatal("cyclic Content edge was not mapped to the cloned root")
	}
	if root.Content[0] != root {
		t.Fatal("cloneNodeTree changed the original cycle")
	}
}

func TestCloneNodeTreeNil(t *testing.T) {
	if cloneNodeTree(nil) != nil {
		t.Fatal("cloneNodeTree(nil) should return nil")
	}
}

// An Alias edge into a node that is also in Content must point at the same
// copy, so alias identity survives the clone.
func TestCloneNodeTreeKeepsAliasIdentity(t *testing.T) {
	target := &Node{Kind: ScalarNode, Tag: "!!int", Value: "1", Anchor: "a"}
	alias := &Node{Kind: AliasNode, Value: "a", Alias: target}
	root := &Node{Kind: SequenceNode, Content: []*Node{target, alias}}

	c := cloneNodeTree(root)
	if c.Content[1].Alias != c.Content[0] {
		t.Fatal("cloned alias does not point at the cloned target")
	}
	if c.Content[1].Alias == target {
		t.Fatal("cloned alias points at the original target")
	}
	if alias.Alias != target {
		t.Fatal("cloneNodeTree changed the original alias edge")
	}
}

// Alias edges that form a cycle must terminate.
func TestCloneNodeTreeAliasCycle(t *testing.T) {
	root := &Node{Kind: MappingNode, Tag: "!!map"}
	alias := &Node{Kind: AliasNode, Value: "r", Alias: root}
	root.Content = []*Node{alias}

	c := cloneNodeTree(root)
	if c.Content[0].Alias != c {
		t.Fatal("cyclic Alias edge was not mapped to the cloned root")
	}
}

// NewNode copies a Go value that holds an anchored node and an alias to it.
// The alias must still point at the anchored node in the result, and a depth
// limit of 1 must accept the input, as it did before Represent cloned nodes.
func TestAliasDataNewNodeKeepsAliasIdentityUnderDepthLimit(t *testing.T) {
	anchored := &Node{Kind: ScalarNode, Tag: "!!int", Value: "1", Anchor: "a"}
	alias := &Node{Kind: AliasNode, Value: "a", Alias: anchored}
	opts := &Options{
		DepthCheck: func(depth int, _ *DepthContext) error {
			if depth > 1 {
				return errors.New("too deep")
			}
			return nil
		},
	}
	node, err := aliasDataServices(opts).NewNode([]any{anchored, alias})
	if err != nil {
		t.Fatalf("NewNode: %v", err)
	}
	if len(node.Content) != 2 {
		t.Fatalf("NewNode: got %d items, want 2", len(node.Content))
	}
	if node.Content[1].Alias != node.Content[0] {
		t.Fatal("NewNode split the alias target from its anchored node")
	}
}
