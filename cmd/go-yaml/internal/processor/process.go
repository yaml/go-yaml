// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package processor

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/internal/libyaml"
)

// Request selects the same processing modes as the CLI.
type Request struct {
	Formats                                  []string
	From                                     string
	DestinationType                          reflect.Type
	Long, Unmarshal, Decode, Marshal, Encode bool
	Options                                  []yaml.Option
}

// Process writes results without accessing process streams or exiting.
func Process(input io.Reader, outputWriter io.Writer, request Request) error {
	outputFormats, opts := request.Formats, request.Options
	destinationType := request.DestinationType
	fromStage, longMode := &request.From, &request.Long
	unmarshalMode, decodeMode := request.Unmarshal, request.Decode
	marshalMode, encodeMode := request.Marshal, request.Encode
	compact := !request.Long
	yamlMode, yamlPreserveMode, jsonMode, jsonPrettyMode := new(bool), new(bool), new(bool), new(bool)
	tokenMode, tokenProfuseMode, eventMode, eventProfuseMode := new(bool), new(bool), new(bool), new(bool)
	nodeMode, nodeProfuseMode := new(bool), new(bool)
	for _, format := range outputFormats {
		switch format {
		case "yaml-preserved":
			*yamlPreserveMode = true
		case "tokens", "tokens-detailed":
			*tokenMode = true
		case "events", "events-detailed":
			*eventMode = true
		}
	}
	configured, optionErr := libyaml.ApplyOptions(opts...)
	if optionErr != nil {
		return optionErr
	}
	if configured.AliasData != nil &&
		(*tokenMode || *tokenProfuseMode || *eventMode || *eventProfuseMode ||
			*yamlPreserveMode || unmarshalMode || decodeMode) {
		return errors.New("explicit alias-data policies are unsupported with token, " +
			"event, preserving, or legacy loading modes")
	}
	if configured.Parser != nil &&
		(*tokenMode || *tokenProfuseMode || unmarshalMode || decodeMode) {
		return errors.New("yaml-parser plugins are not supported with token output " +
			"or legacy loading modes")
	}
	if configured.IndentConfig != nil &&
		(unmarshalMode || decodeMode || marshalMode || encodeMode) {
		return errors.New("tab-indent is not supported with legacy loading or dumping modes")
	}

	inputData, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	structured, err := detectStructuredInput(inputData, *fromStage)
	if err != nil {
		return fmt.Errorf("failed to read input stage: %w", err)
	}
	if destinationType != nil && structured.stage != stageYAML {
		return errors.New("--type requires YAML text input; use --from=yaml to force it")
	}
	// Replay the same input for each selected format in argument order.
	if len(outputFormats) == 0 {
		outputFormats = []string{""}
	}
	modes := map[string]*bool{
		"yaml": yamlMode, "yaml-preserved": yamlPreserveMode,
		"json": jsonMode, "json-pretty": jsonPrettyMode,
		"tokens": tokenMode, "tokens-detailed": tokenProfuseMode,
		"events": eventMode, "events-detailed": eventProfuseMode,
		"nodes": nodeMode, "nodes-detailed": nodeProfuseMode,
	}
	for index, format := range outputFormats {
		if index > 0 {
			fmt.Fprintln(outputWriter)
		}
		if format != "" {
			for name, selected := range modes {
				*selected = name == format
			}
		}
		if structured.stage != stageYAML {
			var target stageKind
			var profuse bool
			switch {
			case *tokenMode, *tokenProfuseMode:
				target, profuse = stageToken, *tokenProfuseMode
			case *eventMode, *eventProfuseMode:
				target, profuse = stageEvent, *eventProfuseMode
			case *nodeMode, *nodeProfuseMode:
				target, profuse = stageNode, *nodeProfuseMode
			case *yamlMode, *yamlPreserveMode:
				target = stageYAML
			case *jsonMode, *jsonPrettyMode:
				return errors.New("JSON output is only supported for YAML text input")
			case *longMode:
				target = stageNode
			default:
				return errors.New("no output stage specified")
			}
			if err := processStructuredInput(outputWriter, structured, target, profuse,
				compact, *yamlPreserveMode, opts); err != nil {
				return fmt.Errorf("failed to process structured input: %w", err)
			}
			continue
		}
		input = bytes.NewReader(inputData)

		// Process YAML input
		if *eventMode {
			// Use event formatting mode (compact by default)
			if err := ProcessEvents(outputWriter, input, false, compact, unmarshalMode, opts...); err != nil {
				return fmt.Errorf("failed to process events: %w", err)
			}
		} else if *eventProfuseMode {
			// Use event formatting mode with profuse output
			if err := ProcessEvents(outputWriter, input, true, compact, unmarshalMode, opts...); err != nil {
				return fmt.Errorf("failed to process events: %w", err)
			}
		} else if *tokenMode {
			// Use token formatting mode (compact by default)
			if err := ProcessTokens(outputWriter,
				input, false, compact, unmarshalMode, opts...); err != nil {
				return fmt.Errorf("failed to process tokens: %w", err)
			}
		} else if *tokenProfuseMode {
			// Use token formatting mode with profuse output
			if err := ProcessTokens(outputWriter,
				input, true, compact, unmarshalMode, opts...); err != nil {
				return fmt.Errorf("failed to process tokens: %w", err)
			}
		} else if *jsonMode {
			// Use JSON formatting mode (compact by default)
			if err := ProcessJSON(outputWriter, destinationType, input, false, unmarshalMode, decodeMode, opts...); err != nil {
				return fmt.Errorf("failed to process JSON: %w", err)
			}
		} else if *jsonPrettyMode {
			// Use pretty JSON formatting mode
			if err := ProcessJSON(outputWriter, destinationType, input, true, unmarshalMode, decodeMode, opts...); err != nil {
				return fmt.Errorf("failed to process JSON: %w", err)
			}
		} else if *yamlMode {
			// Use YAML formatting mode (clean by default)
			if err := ProcessYAML(outputWriter, destinationType, input, false, unmarshalMode, decodeMode, marshalMode, encodeMode, opts); err != nil {
				return fmt.Errorf("failed to process YAML: %w", err)
			}
		} else if *yamlPreserveMode {
			// Use YAML formatting mode with preserve
			if err := ProcessYAML(outputWriter, destinationType, input, true, unmarshalMode, decodeMode, marshalMode, encodeMode, opts); err != nil {
				return fmt.Errorf("failed to process YAML: %w", err)
			}
		} else {
			// Use node formatting mode (default)
			profuse := *nodeProfuseMode
			if unmarshalMode {
				// Use Unmarshal mode
				if err := ProcessNodeUnmarshal(outputWriter, input, profuse); err != nil {
					return fmt.Errorf("failed to process YAML node: %w", err)
				}
			} else {
				// Use Loader mode with options
				loader, err := yaml.NewLoader(input, opts...)
				if err != nil {
					return fmt.Errorf("failed to create loader: %w", err)
				}

				// Collect all documents
				var docs []any

				for {
					var node yaml.Node
					err := loader.Load(&node)
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						return fmt.Errorf("failed to load YAML node: %w", err)
					}

					var info any
					if profuse {
						info = FormatNode(node, profuse)
					} else {
						info = FormatNodeCompact(node)
					}
					docs = append(docs, info)
				}

				// Output as sequence if multiple documents, otherwise output single document
				var output any
				if len(docs) == 1 {
					output = docs[0]
				} else {
					output = docs
				}

				// Use dumper for output
				var buf bytes.Buffer
				enc, err := yaml.NewDumper(&buf)
				if err != nil {
					return fmt.Errorf("failed to create dumper: %w", err)
				}
				if err := enc.Dump(output); err != nil {
					return fmt.Errorf("failed to dump node info: %w", err)
				}
				if err := enc.Close(); err != nil {
					return fmt.Errorf("failed to close dumper: %w", err)
				}
				fmt.Fprint(outputWriter, buf.String())
			}
		}
	}
	return nil
}
