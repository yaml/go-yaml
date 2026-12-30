// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the parser stage.
// Verifies token stream to event stream transformation and grammar
// implementation.

package libyaml

import (
	"bytes"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

func TestParser(t *testing.T) {
	RunTestCases(t, "parser.yaml", map[string]TestHandler{
		"parse-events":          runParseEventsTest,
		"parse-events-detailed": runParseEventsDetailedTest,
		"parse-error":           runParseErrorTest,
		"api-new":               runAPINewTest,
		"api-method":            runAPIMethodTest,
		"api-panic":             runAPIPanicTest,
		"api-delete":            runAPIDeleteTest,
	})
}

// runParseEventsTest tests the parseEvents function.
//
//nolint:thelper // because this function is the real test
func runParseEventsTest(t *testing.T, tc TestCase) {
	types, ok := parseEvents(tc.Yaml)
	assert.Truef(t, ok, "parseEvents() = %v, want true", ok)

	// Convert Want from interface{} to []string
	wantSlice, ok := tc.Want.([]any)
	assert.Truef(t, ok, "Want should be []interface{}")

	var expected []EventType
	for _, item := range wantSlice {
		eventStr, ok := item.(string)
		assert.Truef(t, ok, "Want item should be string")
		expected = append(expected, ParseEventType(t, eventStr))
	}

	assert.Equalf(t, len(expected), len(types), "parseEvents() types length = %d, want %d", len(types), len(expected))
	for i, et := range expected {
		assert.Equalf(t, et, types[i], "parseEvents() types[%d] = %v, want %v", i, types[i], et)
	}
}

// runParseEventsDetailedTest tests the parseEventsDetailed function.
//
//nolint:thelper // because this function is the real test
func runParseEventsDetailedTest(t *testing.T, tc TestCase) {
	events, ok := parseEventsDetailed(tc.Yaml)
	assert.Truef(t, ok, "parseEventsDetailed() = %v, want true", ok)

	assert.Equalf(t, len(tc.WantSpecs), len(events), "parseEventsDetailed() events length = %d, want %d", len(events), len(tc.WantSpecs))

	for i, wantSpec := range tc.WantSpecs {
		event := events[i]
		wantType := ParseEventType(t, wantSpec.Type)

		assert.Equalf(t, wantType, event.Type, "event[%d].Type = %v, want %v", i, event.Type, wantType)

		// Check specific event properties if specified
		if wantSpec.Anchor != "" {
			assert.Truef(t, bytes.Equal(event.Anchor, []byte(wantSpec.Anchor)),
				"event[%d].Anchor = %q, want %q", i, event.Anchor, wantSpec.Anchor)
		}

		if wantSpec.Tag != "" {
			assert.Truef(t, bytes.Equal(event.Tag, []byte(wantSpec.Tag)),
				"event[%d].Tag = %q, want %q", i, event.Tag, wantSpec.Tag)
		}

		if wantSpec.Value != "" {
			assert.Truef(t, bytes.Equal(event.Value, []byte(wantSpec.Value)),
				"event[%d].Value = %q, want %q", i, event.Value, wantSpec.Value)
		}

		if wantSpec.VersionDirective != nil {
			assert.NotNilf(t, event.versionDirective, "event[%d].versionDirective should not be nil", i)
			assert.Equalf(t, wantSpec.VersionDirective.Major, int(event.versionDirective.major),
				"event[%d].versionDirective.major = %d, want %d", i, event.versionDirective.major, wantSpec.VersionDirective.Major)
			assert.Equalf(t, wantSpec.VersionDirective.Minor, int(event.versionDirective.minor),
				"event[%d].versionDirective.minor = %d, want %d", i, event.versionDirective.minor, wantSpec.VersionDirective.Minor)
		}

		if len(wantSpec.TagDirectives) > 0 {
			assert.Equalf(t, len(wantSpec.TagDirectives), len(event.tagDirectives),
				"event[%d].tagDirectives length = %d, want %d", i, len(event.tagDirectives), len(wantSpec.TagDirectives))
			for j, wantTd := range wantSpec.TagDirectives {
				assert.Truef(t, bytes.Equal(event.tagDirectives[j].handle, []byte(wantTd.Handle)),
					"event[%d].tagDirectives[%d].handle = %q, want %q", i, j, event.tagDirectives[j].handle, wantTd.Handle)
				assert.Truef(t, bytes.Equal(event.tagDirectives[j].prefix, []byte(wantTd.Prefix)),
					"event[%d].tagDirectives[%d].prefix = %q, want %q", i, j, event.tagDirectives[j].prefix, wantTd.Prefix)
			}
		}
	}
}

// runParseErrorTest tests the parser error handling.
//
//nolint:thelper // because this function is the real test
func runParseErrorTest(t *testing.T, tc TestCase) {
	parser := NewParser()
	parser.SetInputString([]byte(tc.Yaml))

	var event Event
	var parserErr error
	for parserErr == nil && event.Type != STREAM_END_EVENT {
		parserErr = parser.Parse(&event)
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
		assert.Truef(t, parserErr != nil, "Expected parser error, but got none")
	} else {
		assert.Truef(t, parserErr == nil, "Expected no parser error, but got %v", parserErr)
	}
}

// TestParseCommentQueueStaysShort verifies that the comment queue holds only
// the comments that wait for their token, not every comment of the stream.
// The queue is internal state, which the YAML test data can't reach.
func TestParseCommentQueueStaysShort(t *testing.T) {
	const documents = 100
	document := "---\n# head\na: 1 # line\n# foot\n\n" +
		"b:\n- c # line\n# dedented\n- {d: 2} # line\n"
	parser := NewParser()
	parser.SetInputString([]byte(strings.Repeat(document, documents)))

	comments := 0
	var event Event
	for event.Type != STREAM_END_EVENT {
		err := parser.Parse(&event)
		assert.NoErrorf(t, err, "Parse() error: %v", err)
		for _, comment := range [][]byte{
			event.HeadComment, event.LineComment, event.FootComment,
		} {
			if len(comment) > 0 {
				comments++
			}
		}
		assert.Truef(t, cap(parser.comments) <= 8,
			"comment queue grew to capacity %d", cap(parser.comments))
	}
	assert.Equal(t, 6*documents, comments)
}
