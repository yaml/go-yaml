// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the scanner stage.
// Verifies input stream to token stream transformation, indentation handling,
// and simple keys.

package libyaml

import (
	"bytes"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

func TestScanner(t *testing.T) {
	RunTestCases(t, "scanner.yaml", map[string]TestHandler{
		"scan-tokens":          runScanTokensTest,
		"scan-tokens-detailed": runScanTokensDetailedTest,
		"scan-error":           runScanErrorTest,
		"char-predicate":       runCharPredicateTest,
		"char-convert":         runCharConvertTest,
	})
}

// TestTrailingUTF8LeadByte ensures a truncated multi-byte UTF-8 sequence at EOF
// reports a reader error and does not panic.
// This cannot be represented in scanner.yaml because YAML \x escapes denote
// Unicode code points; they are re-encoded as valid UTF-8 before parsing,
// rather than providing the raw incomplete byte sequence required here.
func TestTrailingUTF8LeadByte(t *testing.T) {
	parser := NewParser()
	parser.SetInputString([]byte{0xEF, 0xBB}) // Incomplete 3-byte UTF-8 sequence (missing third byte)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Scan panicked: %v", r)
		}
	}()

	var token Token
	err := parser.Scan(&token)
	assert.ErrorMatchesf(t, "incomplete UTF-8 octet sequence", err, "trailing UTF-8 lead byte must fail cleanly")
}

// runScanTokensTest tests the scanTokens function.
//
//nolint:thelper // because this function is the real test
func runScanTokensTest(t *testing.T, tc TestCase) {
	types, ok := scanTokens(tc.Yaml)
	assert.Truef(t, ok, "scanTokens() failed")

	// Convert Want from interface{} to []string
	wantSlice, ok := tc.Want.([]any)
	assert.Truef(t, ok, "Want should be []interface{}")

	var expected []TokenType
	for _, item := range wantSlice {
		tokenStr, ok := item.(string)
		assert.Truef(t, ok, "Want item should be string")
		expected = append(expected, ParseTokenType(t, tokenStr))
	}

	assert.Equalf(t, len(expected), len(types), "scanTokens() got %d tokens, want %d", len(types), len(expected))
	for i, tt := range expected {
		assert.Equalf(t, tt, types[i], "token[%d] = %v, want %v", i, types[i], tt)
	}
}

// runScanTokensDetailedTest tests the scanTokensDetailed function.
//
//nolint:thelper // because this function is the real test
func runScanTokensDetailedTest(t *testing.T, tc TestCase) {
	tokens, ok := scanTokensDetailed(tc.Yaml)
	assert.Truef(t, ok, "scanTokensDetailed() failed")

	assert.Equalf(t, len(tc.WantTokens), len(tokens), "scanTokensDetailed() got %d tokens, want %d", len(tokens), len(tc.WantTokens))

	for i, wantSpec := range tc.WantTokens {
		token := tokens[i]
		wantType := ParseTokenType(t, wantSpec.Type)

		assert.Equalf(t, wantType, token.Type, "token[%d].Type = %v, want %v", i, token.Type, wantType)

		// Check specific token properties if specified
		if wantSpec.Value != "" {
			assert.Truef(t, bytes.Equal(token.Value, []byte(wantSpec.Value)),
				"token[%d].Value = %q, want %q", i, token.Value, wantSpec.Value)
		}

		if wantSpec.Style != "" {
			wantStyle := ParseScalarStyle(t, wantSpec.Style)
			assert.Equalf(t, wantStyle, token.Style, "token[%d].Style = %v, want %v", i, token.Style, wantStyle)
		}
	}
}

// runScanErrorTest tests the scanner error handling.
//
//nolint:thelper // because this function is the real test
func runScanErrorTest(t *testing.T, tc TestCase) {
	parser := NewParser()
	if tc.Also == "skip-comments" {
		parser.SetSkipComments(true)
	}
	parser.SetInputString([]byte(tc.Yaml))

	var token Token
	var scanErr error
	for scanErr == nil && token.Type != STREAM_END_TOKEN {
		scanErr = parser.Scan(&token)
	}

	// Convert Want from interface{} to check for error
	// Want can be either a boolean or a single-element sequence
	// Defaults to true if not specified
	wantError := true
	if tc.Want != nil {
		switch v := tc.Want.(type) {
		case bool:
			wantError = v
		case []any:
			if len(v) > 0 {
				if boolVal, ok := v[0].(bool); ok {
					wantError = boolVal
				}
			}
		}
	}
	if wantError {
		assert.Truef(t, scanErr != nil, "Expected scanner error, but got none")
		// Check error message against regex pattern if provided
		if tc.Like != "" {
			assert.ErrorMatchesf(t, tc.Like, scanErr, "")
		}
	} else {
		assert.Truef(t, scanErr == nil, "Expected no scanner error, but got %v", scanErr)
	}
}

// Character classification and conversion tests
// These tests are now part of scanner.yaml and run via TestScanner

func runCharPredicateTest(t *testing.T, tc TestCase) {
	t.Helper()

	input := tc.Input
	index := tc.Index

	// Default want to true if not specified
	want := WantBool(t, tc.Want, true)

	var got bool
	switch tc.Function {
	case "isAlpha":
		got = isAlpha(input, index)
	case "isFlowIndicator":
		got = isFlowIndicator(input, index)
	case "isAnchorChar":
		got = isAnchorChar(input, index)
	case "isColon":
		got = isColon(input, index)
	case "isTagURIChar":
		// Default verbatim to false if not specified
		verbatim := false
		if len(tc.Args) >= 1 {
			v, ok := tc.Args[0].(bool)
			assert.Truef(t, ok, "Args[0] should be bool, got %T", tc.Args[0])
			verbatim = v
		}
		got = isTagURIChar(input, index, verbatim)
	case "isDigit":
		got = isDigit(input, index)
	case "isHex":
		got = isHex(input, index)
	case "isASCII":
		got = isASCII(input, index)
	case "isPrintable":
		got = isPrintable(input, index)
	case "isZeroChar":
		got = isZeroChar(input, index)
	case "isBOM":
		got = isBOM(input, index)
	case "isSpace":
		got = isSpace(input, index)
	case "isTab":
		got = isTab(input, index)
	case "isBlank":
		got = isBlank(input, index)
	case "isLineBreak":
		got = isLineBreak(input, index)
	case "isCRLF":
		got = isCRLF(input, index)
	case "isBreakOrZero":
		got = isBreakOrZero(input, index)
	case "isSpaceOrZero":
		got = isSpaceOrZero(input, index)
	case "isBlankOrZero":
		got = isBlankOrZero(input, index)
	case "isDocumentIndicator":
		got = isDocumentIndicator(input, index)
	default:
		t.Fatalf("unknown function: %s", tc.Function)
	}

	assert.Equalf(t, want, got, "%s(%q, %d) = %v, want %v", tc.Function, input, index, got, want)
}

func runCharConvertTest(t *testing.T, tc TestCase) {
	t.Helper()

	input := tc.Input
	index := tc.Index
	want, ok := tc.Want.(int)
	assert.Truef(t, ok, "Want should be int, got %T", tc.Want)

	var got int
	switch tc.Function {
	case "asDigit":
		got = asDigit(input, index)
	case "asHex":
		got = asHex(input, index)
	case "width":
		// width takes a single byte, not a byte array and index
		got = width(input[index])
	default:
		t.Fatalf("unknown function: %s", tc.Function)
	}

	assert.Equalf(t, want, got, "%s(%q, %d) = %d, want %d", tc.Function, input, index, got, want)
}

func BenchmarkScanQueue(b *testing.B) {
	for _, test := range []struct {
		name  string
		input string
	}{
		{"small", "a: b\nc: [one, two]\n"},
		{"block", strings.Repeat("- a: b\n  c: d\n", 1000)},
		{"flow", "[" + strings.Repeat(`{"a":"b","c":"d"},`, 1000) + "]"},
	} {
		b.Run(test.name, func(b *testing.B) {
			data := []byte(test.input)
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				p := NewParser()
				p.SetInputString(data)
				var token Token
				for token.Type != STREAM_END_TOKEN {
					if err := p.Scan(&token); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// A colon after a long sequence inserts key and block-mapping tokens
// before the already queued sequence, even across block boundaries.
func TestFlowKeyAcrossTokenBlocks(t *testing.T) {
	n := tokenBlockSize + 1
	input := "[" + strings.Repeat("a,", n-1) + "b]: result\n"
	p := NewParser()
	p.SetInputString([]byte(input))
	check := func(want TokenType, value string) {
		t.Helper()
		var tok Token
		if err := p.Scan(&tok); err != nil {
			t.Fatal(err)
		}
		if tok.Type != want || string(tok.Value) != value {
			t.Fatalf("got %v %q, want %v %q",
				tok.Type, tok.Value, want, value)
		}
	}
	check(STREAM_START_TOKEN, "")
	check(BLOCK_MAPPING_START_TOKEN, "")
	check(KEY_TOKEN, "")
	check(FLOW_SEQUENCE_START_TOKEN, "")
	for i := 0; i < n-1; i++ {
		check(SCALAR_TOKEN, "a")
		check(FLOW_ENTRY_TOKEN, "")
	}
	check(SCALAR_TOKEN, "b")
	check(FLOW_SEQUENCE_END_TOKEN, "")
	check(VALUE_TOKEN, "")
	check(SCALAR_TOKEN, "result")
	check(BLOCK_END_TOKEN, "")
	check(STREAM_END_TOKEN, "")
}
