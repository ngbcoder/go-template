package app

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "default", input: "", want: "Hello, world!"},
		{name: "named", input: "Ada", want: "Hello, Ada!"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Greeting(tt.input); got != tt.want {
				t.Errorf("Greeting(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
