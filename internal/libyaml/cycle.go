// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Cycle detection for the representer stage.
// Stops Marshal from recursing forever on values that contain themselves.

package libyaml

import "reflect"

// startDetectingCyclesAfter is the nesting depth at which cycleDetector
// starts tracking visited values.
// Below it, the only cost of cycle detection is a counter, so ordinary values
// are not slowed down; a cycle still fails, just a little later.
// This is the same approach and limit that encoding/json uses.
const startDetectingCyclesAfter = 1000

// cycleDetector tracks the maps, slices and pointers on the current path of
// a single representer.
// Like the representer that owns it, it is not safe for concurrent use.
type cycleDetector struct {
	depth    int
	visiting map[visitKey]struct{}
}

// visitKey identifies a map, slice or pointer during cycle detection.
// The type is part of the key because a pointer to a struct and a pointer
// to its first field share the same address.
type visitKey struct {
	ptr uintptr
	len int
	typ reflect.Type
}

// cycleKey returns the key that identifies a map, slice or pointer during
// cycle detection.
// It returns false for values that cannot be part of a cycle.
func cycleKey(in reflect.Value) (visitKey, bool) {
	switch in.Kind() {
	case reflect.Map, reflect.Pointer:
		if !in.IsNil() {
			return visitKey{in.Pointer(), 0, in.Type()}, true
		}
	case reflect.Slice:
		if in.Len() > 0 {
			return visitKey{in.Pointer(), in.Len(), in.Type()}, true
		}
	}
	return visitKey{}, false
}

// enter records a value as being on the current path.
// It returns false if the value is already on the path, which means the
// value contains itself.
// Values are only recorded past startDetectingCyclesAfter.
func (c *cycleDetector) enter(key visitKey) bool {
	c.depth++
	if c.depth <= startDetectingCyclesAfter {
		return true
	}
	if _, ok := c.visiting[key]; ok {
		return false
	}
	if c.visiting == nil {
		c.visiting = make(map[visitKey]struct{})
	}
	c.visiting[key] = struct{}{}
	return true
}

// leave removes a value recorded by enter from the current path.
// Deleting a key that was never recorded is a no-op, so it always deletes.
func (c *cycleDetector) leave(key visitKey) {
	delete(c.visiting, key)
	c.depth--
}
