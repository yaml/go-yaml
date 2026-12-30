// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Tests for cycle detection.
// Verifies that the detector state is restored when leaving deep values.

package libyaml

import (
	"testing"

	"go.yaml.in/yaml/v4/internal/testutil/assert"
)

func TestCycleDetectorLeavesNoState(t *testing.T) {
	var c cycleDetector
	keys := make([]cycleKey, startDetectingCyclesAfter+10)
	for i := range keys {
		keys[i] = cycleKey{ptr: uintptr(i + 1)}
	}

	// Go past the limit and back out, twice.
	// The second pass must not see the first pass's values as cycles.
	for pass := 0; pass < 2; pass++ {
		for _, k := range keys {
			assert.True(t, c.enter(k))
		}
		for i := len(keys) - 1; i >= 0; i-- {
			c.leave(keys[i])
		}
		assert.Equal(t, 0, c.depth)
		assert.Equal(t, 0, len(c.visiting))
	}
}

func TestCycleDetectorFindsRepeatPastLimit(t *testing.T) {
	var c cycleDetector
	for i := 0; i < startDetectingCyclesAfter; i++ {
		assert.True(t, c.enter(cycleKey{ptr: uintptr(i + 1)}))
	}
	self := cycleKey{ptr: 1 << 20}
	assert.True(t, c.enter(self))
	assert.False(t, c.enter(self))
}
