// Package greet is the fixture's library package: its build output must hold its own assembly alone.
package greet

import "strings"

// Loud returns s in upper case.
func Loud(s string) string {
	return strings.ToUpper(s)
}
