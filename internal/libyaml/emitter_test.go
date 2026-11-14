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

func TestEmitCompactSeqInSeqMapping(t *testing.T) {
	events := []Event{
		NewStreamStartEvent(UTF8_ENCODING),
		NewDocumentStartEvent(nil, nil, true),
		NewSequenceStartEvent(nil, nil, true, BLOCK_SEQUENCE_STYLE),
		NewMappingStartEvent(nil, nil, true, BLOCK_MAPPING_STYLE),
		NewScalarEvent(
			nil, nil, []byte("a"), true, true, PLAIN_SCALAR_STYLE,
		),
		NewSequenceStartEvent(nil, nil, true, BLOCK_SEQUENCE_STYLE),
		NewScalarEvent(
			nil, nil, []byte("null"), true, false,
			PLAIN_SCALAR_STYLE,
		),
		NewSequenceEndEvent(),
		NewMappingEndEvent(),
		NewSequenceEndEvent(),
		NewDocumentEndEvent(true),
		NewStreamEndEvent(),
	}

	emitter := NewEmitter()
	emitter.CompactSequenceIndent = true
	emitter.SetIndent(3)
	var output []byte
	emitter.SetOutputString(&output)
	for i := range events {
		err := emitter.Emit(&events[i])
		assert.NoErrorf(t, err, "Emit() error: %v", err)
	}
	assert.Equal(t, "- a:\n  - null\n", string(output))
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
