// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for cloneNodeTree, which keeps the Desolver from mutating caller trees

package libyaml

import "testing"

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
		t.Fatalf("cloned scalar: got tag %q value %q", c.Content[0].Tag, c.Content[0].Value)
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
