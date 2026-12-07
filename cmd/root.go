// Package cmd wires command-line input to the application layer.
package cmd

import (
	"fmt"
	"io"

	"{{MODULE_PATH}}/internal/app"
)

// Execute runs the CLI with args and writes its output to out.
func Execute(args []string, out io.Writer) error {
	if len(args) > 1 {
		return fmt.Errorf("expected at most one argument, got %d", len(args))
	}

	name := ""
	if len(args) == 1 {
		name = args[0]
	}

	_, err := fmt.Fprintln(out, app.Greeting(name))
	return err
}
