// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the Representer stage

package libyaml

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"sort"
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
}

// TestKeyListLessExistingCases tests the ordering of keys according to the keyList.Less function.
//
// The purpose of this test is to be a safeguard against ordering regressions in the keyList.Less function.
//
// It doesn't mean that the ordering is the one expected.
func TestKeyListLessExistingCases(t *testing.T) {
	ptr := func(v any) any {
		return &v
	}
	_ = ptr // not used yet

	// this list should be ordered according to the keyList.Less function
	rawKeys := []any{
		nil,
		math.NaN(),
		math.Inf(-1),
		-100,
		-20,
		-11,
		-10,
		-2,
		-1.1,
		-1,
		false,
		math.Copysign(0, -1),
		0.0,
		true,

		int(1),
		ptr(int(1)),
		ptr(ptr(int(1))),
		int8(1),
		uint(1),
		1.1,
		float32(1.5),
		float64(1.5),
		int16(2),
		uint64(2),
		float64(2.25),
		int(5),
		ptr(5),      // pointer to int 5
		ptr(ptr(5)), // pointer to int 5
		int(10),
		int32(10),
		int64(20),
		int32(48),
		int32(97),
		int64(math.MaxInt64),
		math.Inf(1),
		"",

		" ",
		"!",
		")",
		"+Inf",
		"-",
		"-0",
		"-1",
		"-1.1",
		"-2",
		"-10",
		"-20",
		"-100",
		"-9223372036854775807", // math.MinInt64 in decimal string form
		"-Inf",
		"_",
		"0",
		"0.0",
		"00",
		"000",
		"1",
		"1'7",
		"1.1",
		"1_00",
		"01",
		"2",
		"5",
		ptr("5"), // pointer to string "5"
		"7B0aB00",
		"9",
		"10",
		"11",
		"20",
		"20c",
		"90C22",
		"99",
		"99a",
		"099",
		"0099",
		"100",
		"100ABC",
		"100a",
		"1000abc", // alphanumeric string starting with a number

		"1584",
		"١", // 1 in Arabic-Indic digits (considered as numeric value 1585, because of '١' - '0' called on non-ASCII digit)
		"1585",
		"٢", // 2 in Arabic-Indic digits (considered as numeric value 1586, because of '٢' - '0' called on non-ASCII digit)
		"1586",
		"1587",

		"2357",
		"०", // 0 in Devanagari digits (considered as numeric value 2358, because of '०' - '0' called on non-ASCII digit)
		"2358",
		"१", // 1 in Devanagari digits (considered as numeric value 2359, because of '१' - '0' called on non-ASCII digit)
		"2359",
		"२", // 2 in Devanagari digits (considered as numeric value 2360, because of '२' - '0' called on non-ASCII digit)
		"2360",
		"2361",

		"17433",
		"١٠", // 10 in Arabic-Indic digits
		"17434",
		"١١", // 11 in Arabic-Indic digits
		"17435",
		"17436",
		"17443",
		"٢٠", // 20 in Arabic-Indic digits
		"17444",
		"٢١", // 21 in Arabic-Indic digits
		"17445",
		"17446",

		"25947",
		"१०", // 10 in Devanagari digits
		"25948",
		"११", // 11 in Devanagari digits
		"25949",
		"25950",
		"25957",
		"२०", // 20 in Devanagari digits
		"25958",
		"२१", // 21 in Devanagari digits
		"25959",
		"25960",

		"65247",
		"０", // 0 in Unicode Fullwidth
		"65248",
		"１", // 1 in Unicode Fullwidth
		"65249",
		"２", // 2 in Unicode Fullwidth
		"65250",
		"３", // 3 in Unicode Fullwidth
		"65251",
		"４", // 4 in Unicode Fullwidth
		"65252",
		"５", // 5 in Unicode Fullwidth
		"65253",
		"６", // 6 in Unicode Fullwidth
		"65254",
		"７", // 7 in Unicode Fullwidth
		"65255",
		"８", // 8 in Unicode Fullwidth
		"65256",
		"９", // 9 in Unicode Fullwidth
		"65257",
		"65258",

		"175923",
		"١٠٠", // 100 in Arabic-Indic digits
		"175924",
		"175925",
		"175946",
		"١٢٣", // 123 in Arabic-Indic digits
		"175947",
		"175948",
		"261837",
		"१००", // 100 in Devanagari digits
		"261838",
		"261839",
		"261860",
		"१२३", // 123 in Devanagari digits
		"261861",
		"261862",
		"717737",
		"１０", // 10 in Unicode Fullwidth
		"717738",
		"１１", // 11 in Unicode Fullwidth
		"717739",
		"717740",
		"717747",
		"２０", // 20 in Unicode Fullwidth
		"717748",
		"717749",
		"1328084",
		"𝟏𝟏", // 11 in Mathematical bold digits (U+1D7CF)
		"1328085",
		"1328086",
		"1328194",
		"𝟙𝟙", // 11 in Mathematical double-struck digits (U+1D7D9)

		"1328195",
		"1328196",
		"1328304",
		"𝟣𝟣", // 11 in Mathematical sans-serif digits (U+1D7E3)
		"1328305",
		"1328306",
		"1328414",
		"𝟭𝟭", // 11 in Mathematical sans-serif bold digits (U+1D7ED)
		"1328415",
		"1328416",
		"1328524",
		"𝟷𝟷", // 11 in Mathematical monospace digits (U+1D7F7)
		"1328525",
		"1328526",
		"7242627",
		"１００", // 100 in Unicode Fullwidth
		"7242628",
		"7242629",
		"𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡",
		"𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡𝟡", // this one exceeds int64 range
		"9223372036854775807", // math.MaxInt64 in decimal string form

		"9223372036854775808",   // anything larger than math.MaxInt64 in decimal string form
		"09223372036854775808",  // same with zero padding
		"10000000000000000000x", // overflowing digit run with a suffix
		"10000000000000000001",  // overflowing digit run without a suffix
		"22222222222222221129",  // large number beyond int64 range

		"A",
		"A ",
		"A-",
		"A-0",
		"A-1",
		"A-2",
		"A-10",
		"A-11",
		"A-100",
		"A_",
		"A0",
		"A01",
		"A10",
		"A11",
		"AA",
		"Aa",
		"B",
		"NaN",
		"Z",
		"a",
		"a1",
		"a2",
		"a10",
		"b",
		"z",

		// (*int)(nil),
		// (*string)(nil),
	}

	keys := make(keyList, len(rawKeys))
	m := make(map[any]int)
	var failed bool
	for i, k := range rawKeys {
		r := reflect.ValueOf(k)

		keys[i] = r

		if prev, exists := m[r]; exists {
			t.Errorf("duplicate key found: %+#v for key at index %d (previously at index %d, value %+#v)", r, i, prev, rawKeys[prev])
			failed = true
		}

		m[r] = i
	}
	if failed {
		t.FailNow()
	}

	// 1. Strict weak ordering across all currently handled key types and within-int64 strings.
	for x := range keys {
		if keys.Less(x, x) {
			t.Errorf("irreflexivity violated at %d (%#v)", x, rawKeys[x])
		}
		for y := range keys {
			if keys.Less(x, y) && keys.Less(y, x) {
				t.Errorf("asymmetry violated for %#v and %#v", rawKeys[x], rawKeys[y])
			}
			if !keys.Less(x, y) {
				continue
			}
			for z := range keys {
				if keys.Less(y, z) && !keys.Less(x, z) {
					t.Errorf("transitivity violated: %#v < %#v < %#v but !(%#v < %#v)",
						rawKeys[x], rawKeys[y], rawKeys[z], rawKeys[x], rawKeys[z])
				}
			}
		}
	}

	// 2. Initial sort order check.
	initial := formatKeyValues(keys)
	sort.Sort(keys)
	first := formatKeyValues(keys)

	if !reflect.DeepEqual(initial, first) {
		t.Errorf("initial sort order mismatch")

		formatListOrderIssues(t, initial, first)
	}

	// 3. Deterministic sort order across shuffled permutations of the key set.
	rng := rand.New(rand.NewSource(42))
	work := make(keyList, len(rawKeys))
	for iter := 0; iter < 500; iter++ {
		for i, k := range rawKeys {
			work[i] = reflect.ValueOf(k)
		}
		rng.Shuffle(len(work), func(i, j int) {
			work[i], work[j] = work[j], work[i]
		})
		sort.Sort(work)
		got := formatKeyValues(work)
		if reflect.DeepEqual(got, first) {
			continue
		}

		t.Errorf("sort order changed at iteration %d: sort is not stable", iter)
		formatListOrderIssues(t, got, first)
		break
	}
}

func formatKeyValues(kl keyList) []string {
	out := make([]string, len(kl))
	for i, v := range kl {
		cur := v
		var ptrs int
		for (cur.Kind() == reflect.Interface || cur.Kind() == reflect.Pointer) && !cur.IsNil() {
			if cur.Kind() == reflect.Pointer {
				ptrs++
			}
			cur = cur.Elem()
		}

		if !cur.IsValid() {
			out[i] = "<nil>"
			continue
		}

		out[i] = fmt.Sprintf("%s%s(%#v)", strings.Repeat("*", ptrs), cur.Kind().String(), cur.Interface())
	}
	return out
}

func formatListOrderIssues(t *testing.T, got, first []string) {
	t.Helper()

	if len(got) != len(first) {
		t.Fatalf("keys length mismatch after shuffle: got %d, want %d", len(got), len(first))
	}

	var maxStringLen int
	for i := range got {
		if len(got[i]) > maxStringLen {
			maxStringLen = len(got[i])
		}
	}

	for i := range got {
		l := t.Logf
		if got[i] != first[i] {
			l = t.Errorf
		}
		l("%10s %s %s", func() string {
			if got[i] == first[i] {
				return "OK"
			}
			return "MISMATCH"
		}(),
			got[i]+strings.Repeat(" ", maxStringLen-len(got[i])),
			first[i]+strings.Repeat(" ", maxStringLen-len(first[i])),
		)
	}
}

type countingYAMLMarshaler struct {
	calls *int
	value string
}

func (m countingYAMLMarshaler) MarshalYAML() (any, error) {
	*m.calls++
	return m.value, nil
}

func TestMapKeyOrderingCachesFallbackValues(t *testing.T) {
	rawKeys := make(map[any]any)
	calls := make([]int, 5)
	for i := range calls {
		rawKeys[math.NaN()] = countingYAMLMarshaler{
			calls: &calls[i],
			value: fmt.Sprintf("value %d", i),
		}
	}

	if _, err := Dump(rawKeys); err != nil {
		t.Fatalf("failed to dump rawKeys: %v", err)
	}

	for i, count := range calls {
		if count != 2 {
			t.Errorf("value %d was marshaled %d times, want once for sorting and once for output", i, count)
		}
	}
}

func TestMapKeyOrdering(t *testing.T) {
	// This test ensures that map key ordering is consistent and stable.
	// The actual test logic would go here, potentially using the functions defined above.

	ptr := func(i any) any {
		return &i
	}

	rawKeys := map[any]any{
		math.NaN():  "first NaN",
		math.NaN():  "second NaN",
		uint(1):     "uint 1",
		int(1):      "int 1",
		ptr(int(1)): "ptr int 1",
		ptr(int(1)): "ptr int 1 again",
	}

	first, err := Dump(rawKeys)
	if err != nil {
		t.Fatalf("failed to dump rawKeys: %v", err)
	}

	for i := 0; i < 500; i++ {
		out, err := Dump(rawKeys)
		if err != nil {
			t.Fatalf("failed to dump rawKeys at iteration %d: %v", i, err)
		}
		if string(out) != string(first) {
			t.Errorf("Dump output changed at iteration %d:\nGot:\n%s\nWant:\n%s", i, string(out), string(first))
		}
	}
}
