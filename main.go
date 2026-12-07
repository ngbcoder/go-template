// Package main is the entrypoint for {{PROJECT_NAME}}.
package main

import (
	"fmt"
	"os"

	"{{MODULE_PATH}}/cmd"
)

func main() {
	if err := cmd.Execute(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
