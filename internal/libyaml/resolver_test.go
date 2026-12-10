// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the Resolver stage

package libyaml

import (
	"math"
	"strconv"
	"testing"
)

func TestResolver(t *testing.T) {
	RunTestCases(t, "resolver.yaml", map[string]TestHandler{
		"resolve-default": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Create node from test case
			node := &Node{
				Tag:   tc.Node.Tag,
				Value: tc.Node.Value,
			}

			// Parse kind
			switch tc.Node.Kind {
			case "Scalar":
				node.Kind = ScalarNode
			case "Sequence":
				node.Kind = SequenceNode
			case "Mapping":
				node.Kind = MappingNode
			default:
				node.Kind = ScalarNode // default
			}

			// Parse style
			switch tc.Node.Style {
			case "Single":
				node.Style = SingleQuotedStyle
			case "Double":
				node.Style = DoubleQuotedStyle
			case "Literal":
				node.Style = LiteralStyle
			case "Folded":
				node.Style = FoldedStyle
			case "Flow":
				node.Style = FlowStyle
			case "Tagged":
				node.Style = TaggedStyle
			}

			// Resolve the node
			r := NewResolver(nil)
			r.Resolve(node)

			// Extract want fields
			wantMap := tc.Want.(map[string]any)
			wantTag := wantMap["tag"].(string)

			// Check tag
			if node.Tag != wantTag {
				t.Fatalf("got tag %q; want %q", node.Tag, wantTag)
			}
		},

		"resolve-infer": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Create scalar node from test case
			node := &Node{
				Kind:  ScalarNode,
				Tag:   tc.Node.Tag,
				Value: tc.Node.Value,
			}

			// Resolve the node
			r := NewResolver(nil)
			r.Resolve(node)

			// Extract want fields
			wantMap := tc.Want.(map[string]any)
			wantTag := wantMap["tag"].(string)

			// Check tag
			if node.Tag != wantTag {
				t.Fatalf("got tag %q; want %q", node.Tag, wantTag)
			}
		},

		"resolve-preserve": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Create scalar node with pre-existing tag
			node := &Node{
				Kind:  ScalarNode,
				Tag:   tc.Node.Tag,
				Value: tc.Node.Value,
			}

			// Resolve the node
			r := NewResolver(nil)
			r.Resolve(node)

			// Extract want fields
			wantMap := tc.Want.(map[string]any)
			wantTag := wantMap["tag"].(string)

			// Check tag is preserved
			if node.Tag != wantTag {
				t.Fatalf("got tag %q; want %q (tag should be preserved)", node.Tag, wantTag)
			}
		},
	})
}

func TestResolveIntRange(t *testing.T) {
	// Values that fit in int resolve to int; wider values stay int64.
	fitsInt := func(v int64) bool {
		return v >= math.MinInt && v <= math.MaxInt
	}
	tests := []struct {
		in   string
		want int64
	}{
		{"123", 123},
		{"-42", -42},
		{"2147483647", math.MaxInt32},
		{"-2147483648", math.MinInt32},
		{"2147483648", math.MaxInt32 + 1},
		{"-2147483649", math.MinInt32 - 1},
		{"9223372036854775807", math.MaxInt64},
		{"-9223372036854775808", math.MinInt64},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			tag, out := resolve("", tt.in, nil)
			if tag != intTag {
				t.Fatalf("got tag %q; want %q", tag, intTag)
			}
			if fitsInt(tt.want) {
				got, ok := out.(int)
				if !ok || int64(got) != tt.want {
					t.Fatalf("got %T(%v); want int(%d) with %d-bit int",
						out, out, tt.want, strconv.IntSize)
				}
				return
			}
			got, ok := out.(int64)
			if !ok || got != tt.want {
				t.Fatalf("got %T(%v); want int64(%d) with %d-bit int",
					out, out, tt.want, strconv.IntSize)
			}
		})
	}
}
