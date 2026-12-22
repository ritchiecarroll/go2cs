// Package managedtest names managed/internal's types without importing that package.
package managedtest

import (
	"ForeignAliasSpelling/managed"
	"ForeignAliasSpelling/managed/internal/deep"
)

func Run(c managed.Converter, words ...string) (string, int) {
	m := deep.New(c)
	out := ""
	for _, w := range words {
		out += m.Apply(w)
	}
	return out, m.Calls
}
