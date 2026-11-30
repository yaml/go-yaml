package tui

import (
	"errors"
	"fmt"
	"strings"
)

// splitInputArgs follows flag parsing boundaries and separates the input source.
func splitInputArgs(args []string) ([]string, string, error) {
	var flags []string
	values := map[string]bool{"o": true, "option": true, "C": true, "config": true, "plugin": true, "type": true, "f": true, "from": true}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			args = args[i+1:]
			goto operands
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			args = args[i:]
			goto operands
		}
		flags = append(flags, arg)
		key := strings.TrimLeft(arg, "-")
		if strings.SplitN(key, "=", 2)[0] == "tui" || strings.SplitN(key, "=", 2)[0] == "session" {
			return nil, "", errors.New("session args cannot include --tui or --session")
		}
		if !strings.Contains(key, "=") && values[key] {
			i++
			if i == len(args) {
				return nil, "", fmt.Errorf("%s requires a value", arg)
			}
			flags = append(flags, args[i])
		}
	}
	return flags, "", nil
operands:
	if len(args) > 1 {
		return nil, "", errors.New("expected at most one input file")
	}
	if len(args) == 1 {
		return flags, args[0], nil
	}
	return flags, "", nil
}
