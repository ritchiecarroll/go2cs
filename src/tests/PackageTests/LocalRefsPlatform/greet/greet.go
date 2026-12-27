// Package greet is the fixture's library package: its build output must hold its own assembly alone.
package greet

import (
	"strings"

	"example.com/localrefsplatform/greet/voice"
)

// Loud returns s in upper case.
func Loud(s string) string {
	return strings.ToUpper(s)
}

// Greeting returns voice's words in upper case.
func Greeting() string {
	return Loud(voice.Words())
}
