// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for the emitter stage.
// Verifies YAML output generation from events.

package libyaml

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

func TestEmitter(t *testing.T) {
	RunTestCases(t, "emitter.yaml", map[string]TestHandler{
		"emit":          RunEmitTest,
		"emit-config":   RunEmitTest,
		"roundtrip":     RunRoundTripTest,
		"emit-writer":   runEmitWriterTest,
		"api-new":       runAPINewTest,
		"api-method":    runAPIMethodTest,
		"api-panic":     runAPIPanicTest,
		"api-delete":    runAPIDeleteTest,
		"api-new-event": runAPINewEventTest,
	})
}

func TestEmitKeepChompDocumentEnd(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
	}{
		{"implicit after scalar", "a: |+\n  x\n\n"},
		{"implicit after another key", "a: |+\n  x\n\nb: c\n"},
		{"explicit after scalar", "a: |+\n  x\n\n...\n"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			events, ok := parseEventsDetailed(tc.input)
			assert.True(t, ok)
			output, err := emitEvents(events)
			assert.NoError(t, err)
			assert.Equal(t, tc.input, output)
		})
	}
}

func TestEmitFoldedScalarNoExtraNewline(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "heading then more-indented block",
			value: "Heading:\n\n  * first item\n  * second item\n",
			want:  ">\n  Heading:\n\n    * first item\n    * second item\n",
		},
		{
			name:  "single newline between plain lines",
			value: "one\ntwo\n",
			want:  ">\n  one\n\n  two\n",
		},
		{
			name:  "trailing more-indented block",
			value: "intro\n\n  indented tail\n",
			want:  ">\n  intro\n\n    indented tail\n",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			events := []Event{
				NewStreamStartEvent(UTF8_ENCODING),
				NewDocumentStartEvent(nil, nil, true),
				NewScalarEvent(nil, nil, []byte(tc.value), true, true, FOLDED_SCALAR_STYLE),
				NewDocumentEndEvent(true),
				NewStreamEndEvent(),
			}

			emitter := NewEmitter()
			emitter.SetIndent(2)
			var output []byte
			emitter.SetOutputString(&output)
			for i := range events {
				err := emitter.Emit(&events[i])
				assert.NoErrorf(t, err, "Emit() error: %v", err)
			}
			assert.Equal(t, tc.want, string(output))
		})
	}
}

// TestEmitAlias verifies that emitting an alias only needs the anchor
// data that analyzeEvent extracted from the event: the alias event
// itself carries nothing else the emitter has to consult.
func TestEmitAlias(t *testing.T) {
	emitter := NewEmitter()
	var output []byte
	emitter.SetOutputString(&output)

	event := NewAliasEvent([]byte("anchor"))
	err := emitter.analyzeEvent(&event)
	assert.NoErrorf(t, err, "analyzeEvent() error: %v", err)

	// The state machine reaches emitAlias right after a token separator
	// (an indent or a mapping value indicator), with one state to pop.
	emitter.whitespace = true
	emitter.states = append(emitter.states, EMIT_DOCUMENT_CONTENT_STATE)

	err = emitter.emitAlias()
	assert.NoErrorf(t, err, "emitAlias() error: %v", err)
	err = emitter.flush()
	assert.NoErrorf(t, err, "flush() error: %v", err)

	assert.Equal(t, "*anchor", string(output))
	assert.Equal(t, EMIT_DOCUMENT_CONTENT_STATE, emitter.state)
	assert.Equal(t, 0, len(emitter.states))
}

// TestEmitEventQueueStaysShort verifies that the emitter's event queue
// holds only the events it is waiting on, not every event of the stream.
// The queue never needs more than a few events of lookahead.
// The stream has many documents, long sequences, empty collections, and
// deeply nested mappings and sequences, in which the queue is never empty
// between events.
func TestEmitEventQueueStaysShort(t *testing.T) {
	emitter := NewEmitter()
	var output []byte
	emitter.SetOutputString(&output)

	var want strings.Builder
	emit := func(event Event) {
		t.Helper()
		err := emitter.Emit(&event)
		assert.NoErrorf(t, err, "Emit() error: %v", err)
		assert.Truef(t, cap(emitter.events) <= initial_queue_size,
			"event queue grew to capacity %d", cap(emitter.events))
	}
	scalar := func(value string) {
		t.Helper()
		emit(NewScalarEvent(
			nil, nil, []byte(value), true, false, PLAIN_SCALAR_STYLE))
	}

	emit(NewStreamStartEvent(UTF8_ENCODING))
	for document := 0; document < 100; document++ {
		emit(NewDocumentStartEvent(nil, nil, document == 0))
		if document > 0 {
			want.WriteString("---\n")
		}
		emit(NewMappingStartEvent(nil, nil, true, BLOCK_MAPPING_STYLE))
		scalar("items")
		want.WriteString("items:\n")
		emit(NewSequenceStartEvent(nil, nil, true, BLOCK_SEQUENCE_STYLE))
		for item := 0; item < 100; item++ {
			value := fmt.Sprintf("item-%d", item)
			scalar(value)
			want.WriteString("  - " + value + "\n")
		}
		emit(NewSequenceEndEvent())
		emit(NewMappingEndEvent())
		emit(NewDocumentEndEvent(true))
	}
	emit(NewDocumentStartEvent(nil, nil, false))
	want.WriteString("---\n")
	const depth = 1000
	for level := 0; level < depth; level++ {
		emit(NewMappingStartEvent(nil, nil, true, BLOCK_MAPPING_STYLE))
		scalar("a")
		want.WriteString(strings.Repeat("  ", level) + "a:")
		if level < depth-1 {
			want.WriteString("\n")
		}
	}
	scalar("b")
	want.WriteString(" b\n")
	for level := 0; level < depth; level++ {
		emit(NewMappingEndEvent())
	}
	emit(NewDocumentEndEvent(true))

	emit(NewDocumentStartEvent(nil, nil, false))
	want.WriteString("---\n")
	for level := 0; level < depth; level++ {
		emit(NewSequenceStartEvent(nil, nil, true, BLOCK_SEQUENCE_STYLE))
		want.WriteString("- ")
	}
	scalar("x")
	want.WriteString("x\n")
	for level := 0; level < depth; level++ {
		emit(NewSequenceEndEvent())
	}
	emit(NewDocumentEndEvent(true))

	emit(NewDocumentStartEvent(nil, nil, false))
	want.WriteString("---\n")
	emit(NewMappingStartEvent(nil, nil, true, BLOCK_MAPPING_STYLE))
	for item := 0; item < 100; item++ {
		scalar(fmt.Sprintf("m%d", item))
		emit(NewMappingStartEvent(nil, nil, true, BLOCK_MAPPING_STYLE))
		emit(NewMappingEndEvent())
		scalar(fmt.Sprintf("s%d", item))
		emit(NewSequenceStartEvent(nil, nil, true, BLOCK_SEQUENCE_STYLE))
		emit(NewSequenceEndEvent())
		fmt.Fprintf(&want, "m%d: {}\ns%d: []\n", item, item)
	}
	emit(NewMappingEndEvent())
	emit(NewDocumentEndEvent(true))
	emit(NewStreamEndEvent())

	assert.Equal(t, want.String(), string(output))
}

func runEmitWriterTest(t *testing.T, tc TestCase) {
	t.Helper()

	var events []Event
	for _, eventSpec := range tc.Events {
		events = append(events, CreateEventFromSpec(t, eventSpec))
	}

	emitter := NewEmitter()
	var buf bytes.Buffer
	emitter.SetOutputWriter(&buf)

	for i := range events {
		err := emitter.Emit(&events[i])
		assert.NoErrorf(t, err, "Emit() error: %v", err)
	}

	result := buf.String()
	for _, expected := range tc.WantContains {
		assert.Truef(t, strings.Contains(result, expected),
			"output should contain %q, got %q", expected, result)
	}
}

// TestEmitterInvalidUTF8DoesNotPanic validates emitter behavior when callers
// construct events directly with malformed UTF-8. YAML parsed by this library
// is decoded into Unicode first, so it cannot produce these malformed bytes.
func TestEmitterInvalidUTF8DoesNotPanic(t *testing.T) {
	type testCase struct {
		name              string
		event             Event
		expectedError     string
		unicode           bool
		expectEmptyOutput bool
	}

	var cases []testCase
	for name, malformed := range map[string]struct {
		value         []byte
		expectedError string
	}{
		"invalid continuation octet from 0x80-0xBF block": {[]byte{0x80}, "invalid leading UTF-8 octet"},
		"invalid leading octet from 0xF8-0xFF block":      {[]byte{0xFF}, "invalid leading UTF-8 octet"},
		"Incomplete 2-byte UTF-8 sequence":                {[]byte{0xC2}, "incomplete UTF-8 octet sequence"},
		"Incomplete 3-byte UTF-8 sequence (0xE2)":         {[]byte{0xE2}, "incomplete UTF-8 octet sequence"},
		"Incomplete 3-byte UTF-8 sequence (0xEE)":         {[]byte{0xEE}, "incomplete UTF-8 octet sequence"},
		"Incomplete 3-byte UTF-8 sequence (0xEF)":         {[]byte{0xEF}, "incomplete UTF-8 octet sequence"},
		"Incomplete 4-byte UTF-8 sequence":                {[]byte{0xF0}, "incomplete UTF-8 octet sequence"},
		"truncated BOM sequence":                          {[]byte{0xEF, 0xBB}, "incomplete UTF-8 octet sequence"},
		"invalid continuation byte":                       {[]byte{0xC2, 0x20}, "invalid UTF-8 octet sequence"},
		"overlong encoding":                               {[]byte{0xE0, 0x80, 0x80}, "invalid UTF-8 octet sequence"},
		"UTF-8 encoded surrogate":                         {[]byte{0xED, 0xA0, 0x80}, "invalid UTF-8 octet sequence"},
		"code point above Unicode range":                  {[]byte{0xF4, 0x90, 0x80, 0x80}, "invalid UTF-8 octet sequence"},
	} {
		cases = append(cases, testCase{
			name:              "scalar/" + name,
			event:             NewScalarEvent(nil, nil, malformed.value, true, false, ANY_SCALAR_STYLE),
			expectedError:     malformed.expectedError,
			unicode:           true,
			expectEmptyOutput: true,
		})
	}

	for name, malformed := range map[string]struct {
		value         []byte
		expectedError string
	}{
		"invalid continuation octet from 0x80-0xBF block": {[]byte{0x80}, "invalid leading UTF-8 octet"},
		"invalid leading octet from 0xF8-0xFF block":      {[]byte{0xFF}, "invalid leading UTF-8 octet"},
		"invalid UTF-8 octet sequence":                    {[]byte{0xC2, 0x20}, "invalid UTF-8 octet sequence"},
	} {
		tag := NewScalarEvent(nil, malformed.value, []byte("value"), false, false, PLAIN_SCALAR_STYLE)
		cases = append(cases, testCase{
			name:          "tag/" + name,
			event:         tag,
			expectedError: malformed.expectedError,
		})

		comment := NewScalarEvent(nil, nil, []byte("value"), true, true, PLAIN_SCALAR_STYLE)
		comment.HeadComment = malformed.value
		cases = append(cases, testCase{
			name:          "comment/" + name,
			event:         comment,
			expectedError: malformed.expectedError,
		})
	}

	cases = append(cases, testCase{
		name:          "alias/invalid UTF-8 octet sequence",
		event:         NewAliasEvent([]byte{0xC2, 0x20}),
		expectedError: "invalid UTF-8 octet sequence",
	})

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panic: %v", r)
				}
			}()
			emitter := NewEmitter()
			var output []byte
			emitter.SetOutputString(&output)
			emitter.SetUnicode(tc.unicode)

			streamStart := NewStreamStartEvent(UTF8_ENCODING)
			assert.NoError(t, emitter.Emit(&streamStart))
			documentStart := NewDocumentStartEvent(nil, nil, true)
			assert.NoError(t, emitter.Emit(&documentStart))

			err := emitter.Emit(&tc.event)
			assert.ErrorMatches(t, tc.expectedError, err)
			if tc.expectEmptyOutput {
				assert.Equal(t, "", string(output))
			}
		})
	}
}

func TestAnalyzeTagDirectiveRejectsInvalidUTF8(t *testing.T) {
	emitter := NewEmitter()
	directive := NewTagDirective("!\xC2\x20!", "tag:")

	err := emitter.analyzeTagDirective(&directive)

	assert.ErrorMatches(t, "invalid UTF-8 octet sequence", err)
}
