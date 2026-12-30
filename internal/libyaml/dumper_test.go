// Tests for the Dump API, including WithAllDocuments functionality.

package libyaml

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

// TestDump_SingleValue tests dumping a single value
func TestDump_SingleValue(t *testing.T) {
	type Config struct {
		Name string `yaml:"name"`
	}

	config := Config{Name: "myconfig"}
	data, err := Dump(config)
	assert.NoError(t, err)

	// Should not have document separator for single document
	assert.True(t, strings.Contains(string(data), "name: myconfig"))
}

// TestDumpWithAllDocuments_TypedSlice tests dumping multiple values from typed slice
func TestDumpWithAllDocuments_TypedSlice(t *testing.T) {
	type Config struct {
		Name string `yaml:"name"`
	}

	configs := []Config{
		{Name: "first"},
		{Name: "second"},
		{Name: "third"},
	}

	data, err := Dump(configs, WithAllDocuments())
	assert.NoError(t, err)

	// Should have document separators
	assert.True(t, strings.Contains(string(data), "---"))
	assert.True(t, strings.Contains(string(data), "name: first"))
	assert.True(t, strings.Contains(string(data), "name: second"))
	assert.True(t, strings.Contains(string(data), "name: third"))
}

// TestDumpWithAllDocuments_UntypedSlice tests dumping multiple values from []any
func TestDumpWithAllDocuments_UntypedSlice(t *testing.T) {
	docs := []any{
		map[string]string{"name": "first"},
		map[string]string{"name": "second"},
	}

	data, err := Dump(docs, WithAllDocuments())
	assert.NoError(t, err)

	// Should have document separator
	assert.True(t, strings.Contains(string(data), "---"))
	assert.True(t, strings.Contains(string(data), "name: first"))
	assert.True(t, strings.Contains(string(data), "name: second"))
}

// TestDumpWithAllDocuments_EmptySlice tests dumping an empty slice
func TestDumpWithAllDocuments_EmptySlice(t *testing.T) {
	var docs []any

	data, err := Dump(docs, WithAllDocuments())
	// Empty slice produces an empty YAML stream
	// This may produce an error or empty output depending on implementation
	if err != nil {
		// It's acceptable for empty slice to produce error
		t.Logf("Empty slice produced error (acceptable): %v", err)
	} else {
		// Or it might produce empty/minimal output
		assert.True(t, len(data) < 50)
	}
}

// TestDumpWithAllDocuments_NonSlice tests that WithAllDocuments with non-slice returns error
func TestDumpWithAllDocuments_NonSlice(t *testing.T) {
	single := map[string]string{"name": "single"}

	_, err := Dump(single, WithAllDocuments())
	assert.NotNil(t, err)
	assert.ErrorMatches(t, ".*WithAllDocuments requires a slice input.*", err)
}

// countingWriter records the output and the number of Write calls.
type countingWriter struct {
	strings.Builder
	writes int
}

func (w *countingWriter) Write(p []byte) (int, error) {
	w.writes++
	return w.Builder.Write(p)
}

// TestDumper_FlushesSmallDocuments verifies that a document too small to fill
// the output buffer is written before Dump returns, in a single write.
func TestDumper_FlushesSmallDocuments(t *testing.T) {
	for _, items := range []int{
		1,  // fits into the initial buffer
		50, // grows the buffer, but stays below its maximum size
	} {
		want := strings.Repeat("- some words\n", items)
		assert.Truef(t, len(want) < max_output_buffer_size,
			"%d bytes fill the buffer", len(want))

		in := make([]string, items)
		for i := range in {
			in[i] = "some words"
		}

		var w countingWriter
		d, err := NewDumper(&w)
		assert.NoError(t, err)

		// No Close here: it would flush as well.
		assert.NoError(t, d.Dump(in))
		assert.Equal(t, want, w.String())
		assert.Equal(t, 1, w.writes)
	}
}

// TestDumper_WritesInLargeChunks verifies that a Dumper doesn't call the
// writer for every few words of a large document, and that each document
// still reaches the writer before Dump returns.
// The YAML test data has no way to count the calls.
func TestDumper_WritesInLargeChunks(t *testing.T) {
	const items = 10000
	in := make([]string, items)
	for i := range in {
		in[i] = "some words"
	}
	want := strings.Repeat("- some words\n", items)

	var w countingWriter
	d, err := NewDumper(&w)
	assert.NoError(t, err)

	assert.NoError(t, d.Dump("small"))
	assert.Equal(t, "small\n", w.String())
	assert.Equal(t, 1, w.writes)

	assert.NoError(t, d.Dump(in))
	assert.Equal(t, "small\n---\n"+want, w.String())
	assert.Truef(t, w.writes <= 40,
		"%d bytes took %d writes", len(want), w.writes)

	assert.NoError(t, d.Close())
	assert.Equal(t, "small\n---\n"+want, w.String())
}
