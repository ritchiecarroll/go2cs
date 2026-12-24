// Package lib exports an alias of the empty struct, the element of its sets.
package lib

type None = struct{}

type Set = map[string]None

// Empty is a defined type, and stays one.
type Empty struct{}

func New(names ...string) Set {
	s := Set{}
	for _, name := range names {
		s[name] = None{}
	}
	return s
}
