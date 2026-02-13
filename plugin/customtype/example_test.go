// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package customtype_test

import (
	"fmt"
	"reflect"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/customtype"
)

type Shape interface{ Area() int }

type Square struct{ Side int }

type Rectangle struct{ Width, Height int }

func (s *Square) Area() int    { return s.Side * s.Side }
func (r *Rectangle) Area() int { return r.Width * r.Height }

// Load a slice of an interface, whose concrete types are named in the YAML.
func Example() {
	unmarshalShape := func(out any, node *yaml.Node) error {
		var tag struct{ Type string }
		if err := node.Load(&tag); err != nil {
			return err
		}
		switch tag.Type {
		case "square":
			*out.(*Shape) = new(Square)
		case "rectangle":
			*out.(*Shape) = new(Rectangle)
		default:
			return fmt.Errorf("unknown shape %q", tag.Type)
		}
		// Continue loading into the value stored above.
		return &yaml.SubstituteError{Dereference: true}
	}

	input := []byte(`
- {type: square, side: 2}
- {type: rectangle, width: 2, height: 3}
`)
	shapeType := reflect.TypeOf((*Shape)(nil)).Elem()
	plugin := customtype.New(customtype.WithUnmarshaler(shapeType, unmarshalShape))

	var shapes []Shape
	if err := yaml.Load(input, &shapes, yaml.WithPlugin(plugin)); err != nil {
		fmt.Println(err)
		return
	}
	for _, shape := range shapes {
		fmt.Printf("%T %d\n", shape, shape.Area())
	}
	// Output:
	// *customtype_test.Square 4
	// *customtype_test.Rectangle 6
}
