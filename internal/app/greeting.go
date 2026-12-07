// Package app holds {{PROJECT_NAME}}'s core logic, free of CLI concerns.
package app

import "fmt"

// Greeting returns a greeting for name, defaulting to "world".
func Greeting(name string) string {
	if name == "" {
		name = "world"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
