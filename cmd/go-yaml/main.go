// Copyright 2025 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

// This binary provides a YAML node inspection tool that reads YAML from stdin
// and outputs a detailed analysis of its node structure, including comments
// and content organization.

package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"reflect"

	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/tui"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/cmd/go-yaml/internal/processor"
	"go.yaml.in/yaml/v4/internal/libyaml"
	"go.yaml.in/yaml/v4/plugin/tabindent"
)

// defaultConfig is populated only in a configured CLI build.
var defaultConfig string

// compiledPluginRegistrations contains built-in and configured CLI plugins.
var compiledPluginRegistrations = []func() error{tabindent.Register}

func registerCompiledPlugins() error {
	for _, register := range compiledPluginRegistrations {
		if err := register(); err != nil {
			return err
		}
	}
	return nil
}

// stringSlice is a custom flag type for collecting multiple -o flags
type stringSlice []string

// String returns the string representation of the slice for [flag.Value] interface.
func (s *stringSlice) String() string {
	if s == nil {
		return ""
	}
	return fmt.Sprint(*s)
}

// Set appends a value to the slice for [flag.Value] interface.
func (s *stringSlice) Set(value string) error {
	// Special case: empty value or explicit help request
	if value == "" || value == "help" || value == "?" {
		printAvailableOptions()
		os.Exit(0)
	}
	*s = append(*s, value)
	return nil
}

// printAvailableOptions prints the list of available options for -o flag
func printAvailableOptions() {
	fmt.Print(`Available options for -o/--option:

Version presets:
  v2                    V2 defaults (indent:2, no compact-seq-indent)
  v3                    V3 defaults (indent:4, no compact-seq-indent)
  v4                    V4 defaults (indent:2, compact-seq-indent) [default]

Formatting options:
  indent=NUM            Indentation spaces (2-9)
  compact-seq-indent    '- ' counts as indentation (short: compact)
  line-width=NUM        Preferred line width, -1=unlimited (short: width)
  unicode               Allow non-ASCII in output
  canonical             Canonical YAML output format
  line-break=TYPE       Line ending: ln, cr, or crln
  explicit-start        Always emit '---' marker
  explicit-end          Always emit '...' marker
  explicit              Both explicit-start and explicit-end
  flow-simple-coll      Flow style for simple collections

Loading options:
  unique-keys           Duplicate key detection (short: unique)
  known-fields          Strict field checking
  single-document       Only process first document (short: single)
  all-documents         Multi-document mode (short: all)
  stream-nodes          Enable stream boundary nodes (short: stream)

Boolean options: use 'name' for true, 'no-name' for false
Multiple options: comma-separated or repeat -o flag

Examples:
  go-yaml -y -o indent=4,canonical
  go-yaml -y -o v3,width=120,explicit
  go-yaml -y -o no-unicode,no-compact
`)
}

// buildOptions loads native configuration before shared option parsing.
func buildOptions(configFile string, flags []string, plugins ...string) ([]yaml.Option, error) {
	data := []byte(defaultConfig)
	if configFile != "" {
		var err error
		data, err = os.ReadFile(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}
	return processor.BuildOptions(data, flags, plugins...)
}

// main reads YAML from stdin, parses it, and outputs the node structure
func main() {
	share := flag.String("share", "", "Create share URL from session file or -")
	unshare := flag.String("unshare", "", "Decode share URL or - to session YAML")
	shareBase := flag.String("share-base-url", "", "Override share site address")
	showVersion := flag.Bool("version", false, "Show CLI and library versions")
	useTUI := flag.Bool("tui", false, "Open interactive workbench")

	sessionFile := flag.String("session", "", "Open and save a named TUI session")

	// Register plugins compiled into this CLI
	if err := registerCompiledPlugins(); err != nil {
		log.Fatal(err)
	}

	// Parse command line flags
	typeName := flag.String("type", "", "Go destination type for -y, -j, or -J")
	showHelp := flag.Bool("h", false, "Show this help information")

	// YAML modes
	yamlMode := flag.Bool("y", false, "YAML encoding output")
	yamlPreserveMode := flag.Bool("Y", false, "YAML style and comments preserved")

	// JSON modes
	jsonMode := flag.Bool("j", false, "JSON compact output")
	jsonPrettyMode := flag.Bool("J", false, "JSON pretty output")

	// Token modes
	tokenMode := flag.Bool("t", false, "Token output")
	tokenProfuseMode := flag.Bool("T", false, "Token with line info")

	// Event modes
	eventMode := flag.Bool("e", false, "Event output")
	eventProfuseMode := flag.Bool("E", false, "Event with line info")

	// Node modes
	nodeMode := flag.Bool("n", false, "Node representation output")
	nodeProfuseMode := flag.Bool("N", false, "Node with tag and style for all scalars")

	// Shared flags
	longMode := flag.Bool("l", false, "Long (block) formatted output")
	fromStage := flag.String("f", "", "Force input stage: t, e, n, or y")

	// Config file flag
	configFile := flag.String("C", "", "Load options from YAML config file (replaces embedded defaults)")

	var pluginSpecs pluginFlags
	flag.Var(&pluginSpecs, "plugin",
		"Select plugins with API[=NAME][@VERSION] or a YAML mapping; omit value to list")

	// Option flags (-o/--option)
	var optionFlags stringSlice
	flag.Var(&optionFlags, "o", "Set option (name=value, name, no-name)")
	flag.Var(&optionFlags, "option", "Set option (name=value, name, no-name)")

	// API selection flags (long form only)
	var unmarshalMode bool
	var decodeMode bool
	var marshalMode bool
	var encodeMode bool

	// Long flag aliases
	flag.BoolVar(showHelp, "help", false, "Show this help information")
	flag.BoolVar(yamlMode, "yaml", false, "YAML encoding output")
	flag.BoolVar(yamlPreserveMode, "YAML", false, "YAML style and comments preserved")
	flag.BoolVar(jsonMode, "json", false, "JSON compact output")
	flag.BoolVar(jsonPrettyMode, "JSON", false, "JSON pretty output")
	flag.BoolVar(tokenMode, "token", false, "Token output")
	flag.BoolVar(tokenProfuseMode, "TOKEN", false, "Token with line info")
	flag.BoolVar(eventMode, "event", false, "Event output")
	flag.BoolVar(eventProfuseMode, "EVENT", false, "Event with line info")
	flag.BoolVar(nodeMode, "node", false, "Node representation output")
	flag.BoolVar(nodeProfuseMode, "NODE", false, "Node with tag and style for all scalars")
	flag.BoolVar(longMode, "long", false, "Long (block) formatted output")
	flag.StringVar(fromStage, "from", "", "Force input stage: token, event, node, or yaml")
	flag.StringVar(configFile, "config", "", "Load options from YAML config file (replaces embedded defaults)")

	// API selection flags (long form only)
	flag.BoolVar(&unmarshalMode, "unmarshal", false, "Use Unmarshal API for input")
	flag.BoolVar(&decodeMode, "decode", false, "Use Decode API for input")
	flag.BoolVar(&marshalMode, "marshal", false, "Use Marshal API for output")
	flag.BoolVar(&encodeMode, "encode", false, "Use Encode API for output")

	// Custom usage function to provide helpful message when -o is used without value
	flag.Usage = func() {
		// Check if the error is about -o needing an argument
		if len(os.Args) > 1 {
			for i, arg := range os.Args[1:] {
				if (arg == "-o" || arg == "--option") && (i+2 >= len(os.Args) || os.Args[i+2][0] == '-') {
					fmt.Fprintf(os.Stderr, "The -o flag requires a value.\n")
					fmt.Fprintf(os.Stderr, "Use '-o help' or '-o ?' to see available options.\n\n")
					printAvailableOptions()
					return
				}
			}
		}
		// Default usage
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}

	var outputFormats []string
	trackOutputFlags(flag.CommandLine, &outputFormats)
	if barePluginFlag(os.Args[1:], flag.CommandLine) {
		printAvailablePlugins()
		return
	}
	flag.CommandLine.Parse(optionalSessionArgs(os.Args[1:], flag.CommandLine))
	if *shareBase != "" {
		tui.ShareBaseURL = *shareBase
	}
	if *share != "" || *unshare != "" {
		flag.Visit(func(f *flag.Flag) {
			if f.Name != "share" && f.Name != "unshare" && f.Name != "share-base-url" {
				log.Fatal("conversion flags cannot be combined with other options")
			}
		})
		if (*share != "" && *unshare != "") || flag.NArg() != 0 {
			log.Fatal("conflicting conversion arguments")
		}
		var data []byte
		var err error
		if *share != "" {
			if *share == "-" {
				data, err = io.ReadAll(io.LimitReader(os.Stdin, (8<<20)+1))
			} else {
				data, err = os.ReadFile(*share)
			}
			if err != nil {
				log.Fatal(err)
			}
			link, e := tui.ShareSession(data, tui.ShareBaseURL)
			if e != nil {
				log.Fatal(e)
			}
			fmt.Println(link)
		} else {
			link := *unshare
			if link == "-" {
				data, err = io.ReadAll(io.LimitReader(os.Stdin, 2<<20))
				if err != nil {
					log.Fatal(err)
				}
				link = string(data)
			}
			data, err = tui.UnshareSession(link)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Print(string(data))
		}
		return
	}
	sessionSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "session" {
			sessionSet = true
		}
	})
	if *showVersion {
		fmt.Println(versionText())
		return
	}

	if *showHelp && (*useTUI || sessionSet) {
		printHelp()
		return
	}
	if *useTUI || sessionSet || len(os.Args) == 1 {
		if len(outputFormats) > 6 {
			log.Fatal("TUI accepts at most six output format flags")
		}
		var args []string
		flag.Visit(func(f *flag.Flag) {
			if _, ok := tuiOutputFormats[f.Name]; ok {
				return
			}
			if f.Name == "share-base-url" || f.Name == "session" || f.Name == "tui" || f.Name == "help" || f.Name == "h" {
				return
			}
			if f.Name == "plugin" {
				for _, value := range pluginSpecs {
					args = append(args, "--plugin", value)
				}
				return
			}
			if values, ok := f.Value.(*stringSlice); ok {
				for _, value := range *values {
					args = append(args, "-"+f.Name, value)
				}
			} else if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() && f.Value.String() == "true" {
				args = append(args, "-"+f.Name)
			} else {
				args = append(args, "-"+f.Name+"="+f.Value.String())
			}
		})
		if flag.NArg() > 0 {
			args = append(args, "--")
			args = append(args, flag.Args()...)
		}
		_, version := currentVersions()
		if err := tui.Start(args, tui.StartOptions{
			Session: *sessionFile, DefaultInput: sessionSet && *sessionFile == "", Version: version, UseHomeTemplate: *useTUI, OutputFormats: outputFormats,
		}); err != nil {
			log.Fatal(err)
		}
		return
	}
	var destinationType reflect.Type
	typeSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "type" {
			typeSet = true
		}
	})
	if typeSet {
		if *yamlPreserveMode || *tokenMode || *tokenProfuseMode ||
			*eventMode || *eventProfuseMode || *nodeMode || *nodeProfuseMode ||
			!(*yamlMode || *jsonMode || *jsonPrettyMode) {
			log.Fatal("--type requires -y, -j, or -J and cannot inspect tokens, events, or nodes")
		}
		var err error
		destinationType, err = processor.ResolveType(*typeName)
		if err != nil {
			log.Fatal(err)
		}
	}

	// Validate flag combinations

	// Check that marshal/encode flags only work with YAML output modes
	if (marshalMode || encodeMode) && !*yamlMode && !*yamlPreserveMode {
		fmt.Fprintf(os.Stderr, "Error: --marshal/--encode flags only make sense with YAML output modes (-y/--yaml or -Y/--YAML)\n")
		os.Exit(1)
	}

	// Check that unmarshal doesn't work with preserve mode
	if unmarshalMode && *yamlPreserveMode {
		fmt.Fprintf(os.Stderr, "Error: --unmarshal flag doesn't make sense with preserving mode (-Y/--YAML) since unmarshal mode strips comments and styles\n")
		os.Exit(1)
	}

	// Build options before checking modes so plugins cannot be silently ignored.
	opts, err := buildOptions(*configFile, optionFlags, pluginSpecs...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		printAvailableOptions()
		os.Exit(1)
	}

	configured, optionErr := libyaml.ApplyOptions(opts...)
	if optionErr != nil {
		log.Fatal(optionErr)
	}
	if configured.AliasData != nil &&
		(*tokenMode || *tokenProfuseMode || *eventMode || *eventProfuseMode ||
			*yamlPreserveMode || unmarshalMode || decodeMode) {
		log.Fatal("explicit alias-data policies are unsupported with token, " +
			"event, preserving, or legacy loading modes")
	}
	if configured.Parser != nil &&
		(*tokenMode || *tokenProfuseMode || unmarshalMode || decodeMode) {
		log.Fatal("yaml-parser plugins are not supported with token output " +
			"or legacy loading modes")
	}
	if configured.IndentConfig != nil &&
		(unmarshalMode || decodeMode || marshalMode || encodeMode) {
		log.Fatal("tab-indent is not supported with legacy loading or dumping modes")
	}

	// Show help and exit
	if *showHelp {
		printHelp()
		return
	}

	// Get file argument (if any)
	args := flag.Args()
	var input io.Reader
	var inputFile *os.File

	if len(args) == 0 || (len(args) == 1 && args[0] == "-") {
		// No file argument or explicit stdin ("-")
		input = os.Stdin

		// Check if stdin has data
		stat, err := os.Stdin.Stat()
		if err != nil {
			log.Fatal("Failed to stat stdin:", err)
		}

		// If no stdin and no flags, show help
		if (stat.Mode()&os.ModeCharDevice) != 0 && !*nodeMode && !*nodeProfuseMode && !*eventMode && !*eventProfuseMode && !*tokenMode && !*tokenProfuseMode && !*jsonMode && !*jsonPrettyMode && !*yamlMode && !*yamlPreserveMode && !*longMode {
			printHelp()
			return
		}

		// Error if stdin has data but no mode flags are provided
		if (stat.Mode()&os.ModeCharDevice) == 0 && !*nodeMode && !*nodeProfuseMode && !*eventMode && !*eventProfuseMode && !*tokenMode && !*tokenProfuseMode && !*jsonMode && !*jsonPrettyMode && !*yamlMode && !*yamlPreserveMode && !*longMode {
			fmt.Fprintf(os.Stderr, "Error: stdin has data but no mode specified. Use -n/--node, -N/--NODE, -e/--event, -E/--EVENT, -t/--token, -T/--TOKEN, -j/--json, -J/--JSON, -y/--yaml, -Y/--YAML flag.\n")
			os.Exit(1)
		}
	} else if len(args) == 1 {
		// File argument provided
		var err error
		inputFile, err = os.Open(args[0])
		if err != nil {
			log.Fatal("Failed to open file:", err)
		}
		defer inputFile.Close()
		input = inputFile
	} else {
		// Multiple files not supported
		fmt.Fprintf(os.Stderr, "Error: only one file argument supported\n")
		os.Exit(1)
	}

	if err := processor.Process(input, os.Stdout, processor.Request{
		Formats: outputFormats, From: *fromStage, DestinationType: destinationType,
		Long: *longMode, Unmarshal: unmarshalMode, Decode: decodeMode,
		Marshal: marshalMode, Encode: encodeMode, Options: opts,
	}); err != nil {
		log.Fatal(err)
	}
}

// printHelp displays the help information for the program
func printHelp() {
	fmt.Printf(`%s

The 'go-yaml' tool shows how the go.yaml.in/yaml/v4 library handles YAML both
internally and externally. It is a tool for testing and debugging the library.

It reads YAML input text from stdin or a file and writes results to stdout.

The go-yaml API has three sets of functions for reading/writing YAML:
  - Load/Dump (default, new API with options support - v4 defaults)
  - Decode/Encode (classic, no options)
  - Unmarshal/Marshal (classic, no options)


Usage:
  go-yaml [options] [file]

Input Options:
  -f, --from STAGE  Force input stage when auto-detection is ambiguous
                    Values: token (t), event (e), node (n), yaml (y)

Output Mode Options:
  -y, --yaml       YAML encoding output
  -Y, --YAML       YAML w/ style and comments preserved

  -j, --json       JSON compact output
  -J, --JSON       JSON pretty output

  -t, --token      Token output
  -T, --TOKEN      Token with line info

  -e, --event      Event output
  -E, --EVENT      Event with line info

  -n, --node       Node representation output
  -N, --NODE       Node with tag and style for all scalars

  -l, --long       Long (block) formatted output

Formatting Options:
  -o, --option OPT Set option (use without value to see all options)
                   Multiple: -o opt1,opt2 or -o opt1 -o opt2
                   Booleans: name (true) or no-name (false)
                   Presets: v2, v3, v4 (default: v4)

API Selection Options:
  --plugin SPEC    Select plugins with API[=NAME][@VERSION] or a YAML mapping
  --type TYPE      Load into a Go type (primitives, slices, arrays, maps, pointers)
  --unmarshal      Use Unmarshal API for input (classic, v3 defaults)
  --decode         Use Decode API for input (classic)
  --marshal        Use Marshal API for output (classic)
  --encode         Use Encode API for output (classic)

Configuration:
  -C, --config     Load options from YAML config file

Other Options:
  --version       Show CLI and library versions
  --tui           Open interactive workbench (also the default with no args)
  --share FILE    Print a share URL from session YAML (- for stdin)
  --unshare URL   Print session YAML from a share URL (- for stdin)
  --share-base-url URL  Override the browser address for sharing
  --session [FILE] Open a named session; omit FILE for default input
  --tui -Y -J     Open TUI with up to six ordered output format flags
  -h, --help       Show this help information

`, versionText())
}
