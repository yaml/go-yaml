// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// Package processor provides YAML formatting utilities for the go-yaml tool.

package processor

import (
	"bytes"
	"fmt"
	"io"
	"reflect"

	"go.yaml.in/yaml/v4"
)

// ProcessYAML reads YAML from reader and outputs formatted YAML
func ProcessYAML(outputWriter io.Writer, destinationType reflect.Type, reader io.Reader, preserve, unmarshalMode, decodeMode, marshalMode, encodeMode bool, opts []yaml.Option) error {
	if unmarshalMode {
		return processYAMLUnmarshal(outputWriter, destinationType, reader, preserve, marshalMode)
	}
	if decodeMode {
		return processYAMLDecode(outputWriter, destinationType, reader, preserve, encodeMode, nil) // Decode API doesn't support options
	}
	// Default: use Load API with options
	return processYAMLLoad(outputWriter, destinationType, reader, preserve, marshalMode, encodeMode, opts)
}

// processYAMLLoad uses Loader.Load for YAML processing with options
func processYAMLLoad(outputWriter io.Writer, destinationType reflect.Type, reader io.Reader, preserve, marshal, encode bool, opts []yaml.Option) error {
	if preserve {
		// Preserve comments and styles by using yaml.Node
		loader, err := yaml.NewLoader(reader, opts...)
		if err != nil {
			return fmt.Errorf("failed to create loader: %w", err)
		}

		// For Dumper mode, create a single Dumper for all documents
		var dumper *yaml.Dumper
		if !marshal && !encode {
			dumper, err = yaml.NewDumper(outputWriter, opts...)
			if err != nil {
				return fmt.Errorf("failed to create dumper: %w", err)
			}
			defer dumper.Close()
		}

		firstDoc := true

		for {
			var node yaml.Node
			err := loader.Load(&node)
			if err != nil {
				if err == io.EOF {
					break
				}
				return fmt.Errorf("failed to decode YAML: %w", err)
			}

			// If the node is not a DocumentNode, wrap it in one
			var outNode *yaml.Node
			if node.Kind == yaml.DocumentNode {
				outNode = &node
			} else {
				outNode = &yaml.Node{
					Kind:    yaml.DocumentNode,
					Content: []*yaml.Node{&node},
				}
			}

			if marshal {
				// Add document separator for all documents except the first
				if !firstDoc {
					fmt.Fprintln(outputWriter, "---")
				}
				firstDoc = false

				// Use Marshal for output (no options)
				output, err := yaml.Marshal(outNode)
				if err != nil {
					return fmt.Errorf("failed to marshal YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			} else if encode {
				// Add document separator for all documents except the first
				if !firstDoc {
					fmt.Fprintln(outputWriter, "---")
				}
				firstDoc = false

				// Use Encoder for output (no options)
				enc := yaml.NewEncoder(outputWriter)
				if err := enc.Encode(outNode); err != nil {
					enc.Close()
					return fmt.Errorf("failed to encode YAML: %w", err)
				}
				if err := enc.Close(); err != nil {
					return fmt.Errorf("failed to close encoder: %w", err)
				}
			} else {
				// Use Dumper for output with options
				// Dumper handles document separators automatically
				if err := dumper.Dump(outNode); err != nil {
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
			}
		}

	} else {
		// Construct values for output without node comments and styles.
		loader, err := yaml.NewLoader(reader, opts...)
		if err != nil {
			return fmt.Errorf("failed to create loader: %w", err)
		}

		// For Dumper mode, create a single Dumper for all documents
		var dumper *yaml.Dumper
		if !marshal && !encode {
			dumper, err = yaml.NewDumper(outputWriter, opts...)
			if err != nil {
				return fmt.Errorf("failed to create dumper: %w", err)
			}
			defer dumper.Close()
		}

		firstDoc := true

		for {
			data := newDestination(destinationType)
			err := loader.Load(data)
			if err != nil {
				if err == io.EOF || err.Error() == "EOF" {
					break
				}
				return fmt.Errorf("failed to decode YAML: %w", err)
			}

			if marshal {
				// Add document separator for all documents except the first
				if !firstDoc {
					fmt.Fprintln(outputWriter, "---")
				}
				firstDoc = false

				// Use Marshal for output (no options)
				output, err := yaml.Marshal(data)
				if err != nil {
					return fmt.Errorf("failed to marshal YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			} else if encode {
				// Add document separator for all documents except the first
				if !firstDoc {
					fmt.Fprintln(outputWriter, "---")
				}
				firstDoc = false

				// Use Encoder for output (no options)
				enc := yaml.NewEncoder(outputWriter)
				if err := enc.Encode(data); err != nil {
					enc.Close()
					return fmt.Errorf("failed to encode YAML: %w", err)
				}
				if err := enc.Close(); err != nil {
					return fmt.Errorf("failed to close encoder: %w", err)
				}
			} else {
				// Use Dumper for output with options
				// Dumper handles document separators automatically
				if err := dumper.Dump(data); err != nil {
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
			}
		}

	}

	return nil
}

// processYAMLDecode uses classic Decoder.Decode for YAML processing (no options support)
func processYAMLDecode(outputWriter io.Writer, destinationType reflect.Type, reader io.Reader, preserve, encode bool, opts []yaml.Option) error {
	decoder := yaml.NewDecoder(reader)
	firstDoc := true

	for {
		if preserve {
			var node yaml.Node
			err := decoder.Decode(&node)
			if err != nil {
				if err == io.EOF {
					break
				}
				return fmt.Errorf("failed to decode YAML: %w", err)
			}

			// Add document separator for all documents except the first
			if !firstDoc {
				fmt.Fprintln(outputWriter, "---")
			}
			firstDoc = false

			// If the node is not a DocumentNode, wrap it in one
			var outNode *yaml.Node
			if node.Kind == yaml.DocumentNode {
				outNode = &node
			} else {
				outNode = &yaml.Node{
					Kind:    yaml.DocumentNode,
					Content: []*yaml.Node{&node},
				}
			}

			if encode {
				// Use Encoder for output
				enc := yaml.NewEncoder(outputWriter)
				if err := enc.Encode(outNode); err != nil {
					enc.Close()
					return fmt.Errorf("failed to encode YAML: %w", err)
				}
				if err := enc.Close(); err != nil {
					return fmt.Errorf("failed to close encoder: %w", err)
				}
			} else {
				// Default output (no options for classic Decode API)
				output, err := yaml.Marshal(outNode)
				if err != nil {
					return fmt.Errorf("failed to marshal YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			}
		} else {
			data := newDestination(destinationType)
			err := decoder.Decode(data)
			if err != nil {
				if err == io.EOF || err.Error() == "EOF" {
					break
				}
				return fmt.Errorf("failed to decode YAML: %w", err)
			}

			// Add document separator for all documents except the first
			if !firstDoc {
				fmt.Fprintln(outputWriter, "---")
			}
			firstDoc = false

			if encode {
				// Use Encoder for output
				enc := yaml.NewEncoder(outputWriter)
				if err := enc.Encode(data); err != nil {
					enc.Close()
					return fmt.Errorf("failed to encode YAML: %w", err)
				}
				if err := enc.Close(); err != nil {
					return fmt.Errorf("failed to close encoder: %w", err)
				}
			} else {
				// Default output (no options for classic Decode API)
				output, err := yaml.Marshal(data)
				if err != nil {
					return fmt.Errorf("failed to marshal YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			}
		}
	}

	return nil
}

// processYAMLUnmarshal uses yaml.Unmarshal for YAML processing
func processYAMLUnmarshal(outputWriter io.Writer, destinationType reflect.Type, reader io.Reader, preserve, marshal bool) error {
	// Read all input from reader
	input, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}

	// Split input into documents
	documents := bytes.Split(input, []byte("---"))
	if destinationType != nil {
		documents, err = splitTypedDocuments(input)
		if err != nil {
			return err
		}
	}
	firstDoc := true

	for _, doc := range documents {
		// Skip empty documents
		if len(bytes.TrimSpace(doc)) == 0 {
			continue
		}

		// Add document separator for all documents except the first
		if !firstDoc {
			fmt.Fprintln(outputWriter, "---")
		}
		firstDoc = false

		if preserve {
			// Preserve comments and styles by using yaml.Node
			var node yaml.Node
			if err := yaml.Load(doc, &node); err != nil {
				return fmt.Errorf("failed to load YAML: %w", err)
			}

			// If the node is not a DocumentNode, wrap it in one
			var outNode *yaml.Node
			if node.Kind == yaml.DocumentNode {
				outNode = &node
			} else {
				outNode = &yaml.Node{
					Kind:    yaml.DocumentNode,
					Content: []*yaml.Node{&node},
				}
			}

			if marshal {
				// Use Dump for output
				output, err := yaml.Dump(outNode)
				if err != nil {
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			} else {
				// Use Dumper for output
				dumper, err := yaml.NewDumper(outputWriter)
				if err != nil {
					return fmt.Errorf("failed to create dumper: %w", err)
				}
				if err := dumper.Dump(outNode); err != nil {
					dumper.Close()
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
				if err := dumper.Close(); err != nil {
					return fmt.Errorf("failed to close dumper: %w", err)
				}
			}
		} else {
			// Construct a value without preserving node comments.
			data := newDestination(destinationType)
			if err := loadDestination(destinationType, doc, data); err != nil {
				return fmt.Errorf("failed to load YAML: %w", err)
			}

			if marshal {
				// Use Dump for output
				output, err := yaml.Dump(data)
				if err != nil {
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
				fmt.Fprint(outputWriter, string(output))
			} else {
				// Use Dumper for output
				dumper, err := yaml.NewDumper(outputWriter)
				if err != nil {
					return fmt.Errorf("failed to create dumper: %w", err)
				}
				if err := dumper.Dump(data); err != nil {
					dumper.Close()
					return fmt.Errorf("failed to dump YAML: %w", err)
				}
				if err := dumper.Close(); err != nil {
					return fmt.Errorf("failed to close dumper: %w", err)
				}
			}
		}
	}

	return nil
}
