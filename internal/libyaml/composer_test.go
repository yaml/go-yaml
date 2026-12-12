// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the Composer stage

package libyaml

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// checkComposedNode recursively validates a composed node against expected structure
func checkComposedNode(t *testing.T, node *Node, wantMap map[string]any, path string) {
	t.Helper()

	// Check kind
	if kindStr, ok := wantMap["kind"].(string); ok {
		var expectedKind Kind
		switch kindStr {
		case "Scalar":
			expectedKind = ScalarNode
		case "Sequence":
			expectedKind = SequenceNode
		case "Mapping":
			expectedKind = MappingNode
		}
		if node.Kind != expectedKind {
			t.Fatalf("%s: got kind %v; want %v", path, node.Kind, expectedKind)
		}
	}

	// Check tag
	if wantTag, ok := wantMap["tag"].(string); ok {
		if node.Tag != wantTag {
			t.Fatalf("%s: got tag %q; want %q", path, node.Tag, wantTag)
		}
	}

	// Check value (for scalars)
	if wantValue, ok := wantMap["value"].(string); ok {
		if node.Value != wantValue {
			t.Fatalf("%s: got value %q; want %q", path, node.Value, wantValue)
		}
	}

	// Check style
	if wantStyle, ok := wantMap["style"].(string); ok {
		var expectedStyle Style
		switch wantStyle {
		case "Single":
			expectedStyle = SingleQuotedStyle
		case "Double":
			expectedStyle = DoubleQuotedStyle
		case "Literal":
			expectedStyle = LiteralStyle
		case "Folded":
			expectedStyle = FoldedStyle
		case "Flow":
			expectedStyle = FlowStyle
		}
		if expectedStyle != 0 && node.Style&expectedStyle == 0 {
			t.Fatalf("%s: expected style %v but got %v", path, expectedStyle, node.Style)
		}
	}

	// Check content (for collections)
	if wantContent, ok := wantMap["content"].([]any); ok {
		if len(node.Content) != len(wantContent) {
			t.Fatalf("%s: got %d children; want %d", path, len(node.Content), len(wantContent))
		}
		for i, wantChild := range wantContent {
			if wantChildMap, ok := wantChild.(map[string]any); ok {
				childPath := fmt.Sprintf("%s[%d]", path, i)
				checkComposedNode(t, node.Content[i], wantChildMap, childPath)
			}
		}
	}
}

func TestComposer(t *testing.T) {
	RunTestCases(t, "composer.yaml", map[string]TestHandler{
		"compose-scalar": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Parse YAML from tc.From (YAML input string)
			yaml := tc.From.(string)
			c := NewComposer([]byte(yaml), nil)
			defer c.Destroy()

			// Get document node
			doc := c.Compose()
			if doc == nil || doc.Kind != DocumentNode {
				t.Fatal("expected DocumentNode")
			}
			if len(doc.Content) == 0 {
				t.Fatal("expected content in document")
			}
			node := doc.Content[0]

			// Check node against want spec
			wantMap := tc.Want.(map[string]any)
			checkComposedNode(t, node, wantMap, "root")
		},

		"compose-collection": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Parse YAML from tc.From (YAML input string)
			yaml := tc.From.(string)
			c := NewComposer([]byte(yaml), nil)
			defer c.Destroy()

			// Get document node
			doc := c.Compose()
			if doc == nil || doc.Kind != DocumentNode {
				t.Fatal("expected DocumentNode")
			}
			if len(doc.Content) == 0 {
				t.Fatal("expected content in document")
			}
			node := doc.Content[0]

			// Check node against want spec
			wantMap := tc.Want.(map[string]any)
			checkComposedNode(t, node, wantMap, "root")
		},

		"compose-style": func(t *testing.T, tc TestCase) {
			t.Helper()

			// Parse YAML from tc.From (YAML input string)
			yaml := tc.From.(string)
			c := NewComposer([]byte(yaml), nil)
			defer c.Destroy()

			// Get document node
			doc := c.Compose()
			if doc == nil || doc.Kind != DocumentNode {
				t.Fatal("expected DocumentNode")
			}
			if len(doc.Content) == 0 {
				t.Fatal("expected content in document")
			}
			node := doc.Content[0]

			// Check node against want spec
			wantMap := tc.Want.(map[string]any)
			checkComposedNode(t, node, wantMap, "root")
		},
	})
}

func TestComposerKnownFields(t *testing.T) {
	input := []byte("a: [b, c]\n")
	tests := []struct {
		name string
		new  func(t *testing.T, opts *Options) *Composer
	}{
		{"from bytes", func(_ *testing.T, opts *Options) *Composer {
			return NewComposer(input, opts)
		}},
		{"from reader", func(_ *testing.T, opts *Options) *Composer {
			return NewComposerFromReader(bytes.NewReader(input), opts)
		}},
		{"from events", func(t *testing.T, opts *Options) *Composer {
			t.Helper()
			events, ok := parseEventsDetailed(string(input))
			if !ok {
				t.Fatal("parsing events failed")
			}
			return NewComposerFromEvents(events, opts)
		}},
	}
	for _, tt := range tests {
		for _, known := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/known=%v", tt.name, known), func(t *testing.T) {
				opts, err := ApplyOptions(WithKnownFields(known))
				if err != nil {
					t.Fatal(err)
				}
				c := tt.new(t, opts)
				defer c.Destroy()
				doc := c.Compose()
				var walk func(n *Node)
				count := 0
				walk = func(n *Node) {
					count++
					if got := nodeKnownFields(n); got != known {
						t.Errorf("node kind %v: known fields = %v; want %v", n.Kind, got, known)
					}
					if !known && n.loaderOpts != nil {
						t.Errorf("node kind %v: default load has loaderOpts", n.Kind)
					}
					if n.loaderOpts != doc.loaderOpts {
						t.Errorf("node kind %v: loaderOpts differ within one load", n.Kind)
					}
					for _, child := range n.Content {
						walk(child)
					}
				}
				walk(doc)
				if count < 5 {
					t.Errorf("checked %d nodes; want at least 5", count)
				}

				// Loads must not share loaderOpts.
				c2 := tt.new(t, opts)
				defer c2.Destroy()
				if other := c2.Compose(); known && other.loaderOpts == doc.loaderOpts {
					t.Error("loaderOpts are shared between loads")
				}
			})
		}
	}
}

func TestComposerSetLegacyKnownFields(t *testing.T) {
	// Each document is composed after the setting was changed, so the
	// marks of consecutive documents must follow the sequence of calls.
	tests := []struct {
		name    string
		initial bool
		calls   []bool
	}{
		{"enable disable enable", false, []bool{true, false, true, false}},
		{"disable enable disable", true, []bool{false, true, false, true}},
		{"repeated calls", false, []bool{true, true, false, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := ApplyOptions(WithKnownFields(tt.initial))
			if err != nil {
				t.Fatal(err)
			}
			// input yaml documents, one for each call
			input := []byte(strings.Repeat("---\na: [b]\n", len(tt.calls)))

			c := NewComposer(input, opts)
			defer c.Destroy()

			check := func(i int, doc *Node) {
				count := 0
				var walk func(n *Node)
				walk = func(n *Node) {
					count++
					if got := nodeKnownFields(n); got != tt.calls[i] {
						t.Errorf("document %d, node kind %v: known fields = %v; want %v",
							i, n.Kind, got, tt.calls[i])
					}
					for _, child := range n.Content {
						walk(child)
					}
				}
				walk(doc)
				if count < 5 {
					t.Errorf("document %d: checked %d nodes; want at least 5", i, count)
				}
			}

			var docs []*Node
			for i, enable := range tt.calls {
				c.SetLegacyKnownFields(enable)
				doc := c.Compose()
				if doc == nil {
					t.Fatalf("document %d: Compose returned nil", i)
				}
				check(i, doc)
				docs = append(docs, doc)
			}
			// Later calls must not change the marks of earlier documents.
			for i, doc := range docs {
				check(i, doc)
			}
			// Each call that sets loaderOpts must create new ones.
			for i, a := range docs {
				for j, b := range docs[:i] {
					if a.loaderOpts != nil && a.loaderOpts == b.loaderOpts {
						t.Errorf("documents %d and %d share loaderOpts", j, i)
					}
				}
			}
		})
	}
}

// nodeKnownFields reports the KnownFields setting recorded on n.
func nodeKnownFields(n *Node) bool {
	return n.loaderOpts != nil && n.loaderOpts.KnownFields
}
