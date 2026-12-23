# Custom-Type Plugin

The custom-type plugin loads and dumps Go types with functions registered from
outside of those types.
Use it for types which cannot have `UnmarshalYAML` and `MarshalYAML` methods,
such as interfaces and types from other packages.

## Loading Interfaces

An unmarshaler for an interface type can select the concrete type from the
content of the node:

```go
import (
    "go.yaml.in/yaml/v4"
    "go.yaml.in/yaml/v4/plugin/customtype"
)

func unmarshalShape(out any, node *yaml.Node) error {
    var tag struct{ Type string }
    if err := node.Load(&tag); err != nil {
        return err
    }
    switch tag.Type {
    case "circle":
        *out.(*Shape) = new(Circle)
    case "square":
        *out.(*Shape) = new(Square)
    default:
        return fmt.Errorf("unknown shape %q", tag.Type)
    }
    return &yaml.SubstituteError{Dereference: true}
}

shapeType := reflect.TypeOf((*Shape)(nil)).Elem()
plugin := customtype.New(
    customtype.WithUnmarshaler(shapeType, unmarshalShape))

var shapes []Shape
err := yaml.Load(input, &shapes, yaml.WithPlugin(plugin))
```

See the [package example](../../plugin/customtype/example_test.go) for a complete
program.

## Unmarshalers

`customtype.WithUnmarshaler(typ, fn)` registers a function which receives a
pointer to the target and the node to load.
It can set the target itself, or return a `*yaml.SubstituteError` to continue
loading:

| Field | Effect |
|---|---|
| `Node` | Replace the node, for example with one of its values |
| `Dereference` | Continue with the pointer stored in the target interface |
| `Once` | Continue with the target's usual behavior |

At least one of `Dereference` and `Once` is required.
The substituted node may be of any kind, including an alias.
Other errors are reported with the position of the node.

The plugin does not apply to `node.Decode` and `node.Load` calls made by the
function, unless it is passed to `node.Load` again.

## Marshalers

`customtype.WithMarshaler(typ, fn)` registers a function which receives the
value and returns the value to dump in its place.
The result may have the same type, which is then dumped as usual.
The function is not called for inlined struct fields.

When wrapping an interface value, give the field which holds it the type `any`:

```go
func marshalShape(v any) (any, error) {
    return struct {
        Type   string
        Config any // Not Shape, which would call this function again
    }{v.(Shape).Type(), v}, nil
}
```

`yaml.Dump(v)` receives the concrete value, so the function for an interface
type is not called for `v` itself.
Pass a pointer to a variable of the interface type instead.

## Rules

- The functions take precedence over the type's own methods and the built-in
  behavior.
- The type may be an interface type, but not a pointer type.
  Pointers to a registered type are followed.
- The functions for an interface type apply to values declared with that type,
  such as struct fields and slice elements.
- Null nodes, nil pointers and nil interfaces do not reach the functions.
- Functions for `string` do not apply to the names of struct fields.
- `yaml.Node` cannot be registered.
- Several plugins can be combined.
  The last function registered for a type wins.
- The option returned by `yaml.WithPlugin` can be reused, which is faster than
  creating it for every call.
- In mappings with merge keys, functions can be called twice for a map key.
- Functions for map types do not apply to inlined maps.
- The functions must support concurrent calls if the plugin is shared.

Functions cannot be written in YAML, so this plugin is not available through
`yaml.OptsYAML` or the CLI.

## Other Implementations

Any type which implements `yaml.CustomTypePlugin` can be used:

```go
type CustomTypePlugin interface {
    CustomTypes() []CustomType
}
```

Each `yaml.CustomType` holds a type with its `Marshal` and `Unmarshal`
functions, one of which may be nil.
