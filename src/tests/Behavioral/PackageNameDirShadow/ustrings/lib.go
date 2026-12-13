// Package strings repeats the shape of package net beside it with a second standard library
// package: named for what it imports, not for its directory (ustrings), and naming a standard
// library TYPE (strings.Builder) and a function (strings.ToUpper) through that import.
package strings

import "strings"

// Shout joins words in upper case with a standard library strings.Builder.
func Shout(words ...string) string {
	var b strings.Builder

	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}

		b.WriteString(strings.ToUpper(w))
	}

	return b.String()
}
