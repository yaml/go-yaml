// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the Representer stage

package libyaml

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type failingFlowMarshaler struct{}

func (failingFlowMarshaler) MarshalYAML() (any, error) {
	return nil, errors.New("marshal failed")
}

// checkNode recursively validates a node against expected structure
func checkNode(t *testing.T, node *Node, wantMap map[string]any, path string) {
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

	// Check content (for collections)
	if wantContent, ok := wantMap["content"].([]any); ok {
		if len(node.Content) != len(wantContent) {
			t.Fatalf("%s: got %d children; want %d", path, len(node.Content), len(wantContent))
		}
		for i, wantChild := range wantContent {
			if wantChildMap, ok := wantChild.(map[string]any); ok {
				childPath := fmt.Sprintf("%s[%d]", path, i)
				checkNode(t, node.Content[i], wantChildMap, childPath)
			}
		}
	}
}

func TestRepresenter(t *testing.T) {
	RunTestCases(t, "representer.yaml", map[string]TestHandler{
		"represent-scalar": func(t *testing.T, tc TestCase) {
			t.Helper()

			r := NewRepresenter(DefaultOptions)
			doc := r.Represent("", reflect.ValueOf(tc.From))

			if doc == nil || doc.Kind != DocumentNode {
				t.Fatal("expected DocumentNode")
			}
			if len(doc.Content) == 0 {
				t.Fatal("expected content in document")
			}
			node := doc.Content[0]

			// Check node against want spec
			wantMap := tc.Want.(map[string]any)
			checkNode(t, node, wantMap, "root")
		},

		"represent-collection": func(t *testing.T, tc TestCase) {
			t.Helper()

			r := NewRepresenter(DefaultOptions)
			doc := r.Represent("", reflect.ValueOf(tc.From))

			if doc == nil || doc.Kind != DocumentNode {
				t.Fatal("expected DocumentNode")
			}
			if len(doc.Content) == 0 {
				t.Fatal("expected content in document")
			}
			node := doc.Content[0]

			// Check node against want spec
			wantMap := tc.Want.(map[string]any)
			checkNode(t, node, wantMap, "root")
		},
	})
}

func TestRepresenterFlowDoesNotLeakFromScalarField(t *testing.T) {
	type flowScalar struct {
		X int `yaml:"x,flow"`
	}

	t.Run("sibling in slice", func(t *testing.T) {
		out, err := Dump([]any{flowScalar{X: 1}, []int{1, 2}})
		if err != nil {
			t.Fatalf("Dump failed: %v", err)
		}
		want := "- x: 1\n- - 1\n  - 2\n"
		if string(out) != want {
			t.Fatalf("got:\n%s\nwant:\n%s", out, want)
		}
	})

	t.Run("sibling in map", func(t *testing.T) {
		out, err := Dump(map[string]any{
			"a": flowScalar{X: 1},
			"b": []int{1, 2},
		})
		if err != nil {
			t.Fatalf("Dump failed: %v", err)
		}
		want := "a:\n  x: 1\nb:\n- 1\n- 2\n"
		if string(out) != want {
			t.Fatalf("got:\n%s\nwant:\n%s", out, want)
		}
	})

	t.Run("subsequent document in Dumper", func(t *testing.T) {
		var buf bytes.Buffer
		d, err := NewDumper(&buf)
		if err != nil {
			t.Fatalf("NewDumper failed: %v", err)
		}
		if err := d.Dump(flowScalar{X: 1}); err != nil {
			t.Fatalf("Dump first doc failed: %v", err)
		}
		if err := d.Dump([]int{1, 2}); err != nil {
			t.Fatalf("Dump second doc failed: %v", err)
		}
		if err := d.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		want := "x: 1\n---\n- 1\n- 2\n"
		if buf.String() != want {
			t.Fatalf("got:\n%s\nwant:\n%s", buf.String(), want)
		}
	})

	t.Run("subsequent document in Dumper after marshaler error", func(t *testing.T) {
		type flowErrStruct struct {
			X failingFlowMarshaler `yaml:"x,flow"`
		}
		var buf bytes.Buffer
		d, err := NewDumper(&buf)
		if err != nil {
			t.Fatalf("NewDumper failed: %v", err)
		}
		if err := d.Dump(flowErrStruct{}); err == nil {
			t.Fatal("expected Dump to return marshaler error")
		}
		if err := d.Dump([]int{1, 2}); err != nil {
			t.Fatalf("Dump second doc failed: %v", err)
		}
		if err := d.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
		want := "- 1\n- 2\n"
		if buf.String() != want {
			t.Fatalf("got:\n%s\nwant:\n%s", buf.String(), want)
		}
	})

	t.Run("next field multiline key", func(t *testing.T) {
		type multiKey struct {
			A int    `yaml:"a,flow"`
			B string `yaml:"line1\nline2"`
		}
		r := NewRepresenter(DefaultOptions)
		doc := r.Represent("", reflect.ValueOf(multiKey{A: 1, B: "v"}))
		keyNode := doc.Content[0].Content[2]
		if keyNode.Style&DoubleQuotedStyle != 0 {
			t.Fatalf("expected block literal style for multiline key, got style %v", keyNode.Style)
		}
	})

	t.Run("inline map self cycle", func(t *testing.T) {
		type config struct {
			Name  string
			Extra map[string]any `yaml:",inline"`
		}
		c := config{Name: "a", Extra: map[string]any{}}
		c.Extra["self"] = c

		var buf bytes.Buffer
		d, err := NewDumper(&buf)
		if err != nil {
			t.Fatalf("NewDumper failed: %v", err)
		}
		err = d.Dump(c)
		if err == nil {
			t.Fatal("expected cycle error, got nil")
		}
		if !strings.Contains(err.Error(), "encountered a cycle") {
			t.Fatalf("expected cycle error, got: %v", err)
		}
	})

	t.Run("shared non-cyclic inline map", func(t *testing.T) {
		type config struct {
			Name  string
			Extra map[string]any `yaml:",inline"`
		}
		shared := map[string]any{"k": "v"}
		pair := []config{
			{Name: "a", Extra: shared},
			{Name: "b", Extra: shared},
		}

		var buf bytes.Buffer
		d, err := NewDumper(&buf)
		if err != nil {
			t.Fatalf("NewDumper failed: %v", err)
		}
		if err := d.Dump(pair); err != nil {
			t.Fatalf("expected shared non-cyclic inline map to succeed, got: %v", err)
		}
	})
}
