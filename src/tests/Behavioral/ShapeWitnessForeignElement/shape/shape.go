// Package shape owns the constraint and the generics; every element it is
// instantiated at below lives in another package or is reached from one.
package shape

import "strings"

// Named is satisfied by a pointer (elem.Item, Own) or a value (elem.Tag).
type Named interface {
	Name() string
	Rename(s string) Named
}

// Box is the generic type whose instantiations two assemblies must agree on.
type Box[T Named] struct {
	V T
}

func Wrap[T Named](v T) Box[T] { return Box[T]{V: v} }

func (b Box[T]) Label() string { return "box(" + b.V.Name() + ")" }

// Describe forwards into an unexported generic under the same constraint.
func Describe[T Named](v T) string { return describe(v) }

func describe[T Named](v T) string { return "describe " + v.Rename("~").Name() }

// Names carries an inline constraint.
func Names[T interface{ Name() string }](xs ...T) string {
	parts := make([]string, 0, len(xs))
	for _, x := range xs {
		parts = append(parts, x.Name())
	}
	return strings.Join(parts, ",")
}

// PtrTo is a generic constraint: the witness cannot be enumerated eagerly.
type PtrTo[S any] interface {
	*S
	Name() string
}

func Ident[S any, P PtrTo[S]](s S) string { return "ident " + P(&s).Name() }

// Own is an element declared beside the constraint.
type Own struct{ N string }

func (o *Own) Name() string { return "own:" + o.N }

func (o *Own) Rename(s string) Named { o.N += s; return o }
