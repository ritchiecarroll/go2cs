// Package next writes the same types, and imports lib.
package next

import "UnnamedTypeHomes/lib"

func Pointer() any { return &struct{ X int }{10} }

func Is(v any) bool {
	_, ok := v.(*struct{ X int })
	return ok
}

func Own() any { return &struct{ Own int }{lib.P{N: 11}.N} }
