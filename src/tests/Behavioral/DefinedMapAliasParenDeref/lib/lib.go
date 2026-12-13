// Package lib declares a defined type over an alias of a map, the protobuf internal/impl shape, and
// ranges over a parenthesized dereference of a pointer parameter, the gnostic jsonschema shape.
package lib

import "io/fs"

type Key = int32

// `type weakFields WeakFields` with `WeakFields = map[int32]protoreflect.ProtoMessage`.
type Fields = map[Key]fs.FileMode

type fields Fields

func (f fields) get(n Key) (fs.FileMode, bool) {
	m, ok := f[n]
	return m, ok
}

func (f *fields) set(n Key, m fs.FileMode) {
	if *f == nil {
		*f = make(fields)
	}
	(*f)[n] = m
}

type Export struct{}

func (Export) Has(w Fields, n Key) bool {
	_, ok := w[n]
	return ok
}

func (Export) Set(w *Fields, n Key, m fs.FileMode) {
	if *w == nil {
		*w = make(fields)
	}
	(*w)[n] = m
}

func (Export) Get(w Fields, n Key) fs.FileMode {
	m, _ := fields(w).get(n)
	return m
}

func (Export) Count(n Key, m fs.FileMode) int {
	var f fields
	f.set(n, m)
	f.set(n+1, m)
	return len(f)
}

type Named struct{ Name string }

// writer.go's `for _, pair := range *(array)`, array a pointer parameter.
func Names(array *[]*Named) []string {
	out := make([]string, 0)
	for _, pair := range *(array) {
		out = append(out, pair.Name)
	}
	return out
}

func Total(array *[]*Named) int {
	n := len(*(array))
	for i := range *array {
		n += i
	}
	return n
}
