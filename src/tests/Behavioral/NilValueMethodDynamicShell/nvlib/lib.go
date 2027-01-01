// Package nilvaluelib is the library half of the NilValueMethodDynamicShell guard: types whose value methods the
// importer reaches through an interface it converts a nil *T to, so go2cs-gen builds the pointer adapter for a struct
// of ANOTHER package, from metadata. T is a plain struct, FG a generic one, and D promotes T's Show.
package nilvaluelib

import "fmt"

type T struct{ n int }

func (t T) Show() string { return fmt.Sprint("T ", t.n) }

func NewT(n int) *T { return &T{n} }

type D struct{ T }

func NewD(n int) *D { return &D{T{n}} }

type FG[E any] struct{ v E }

func (f FG[E]) Show() string { return fmt.Sprint("FG ", f.v) }

func NewFG[E any](v E) *FG[E] { return &FG[E]{v} }

// P has a pointer method, which a nil *P may call.
type P struct{ n int }

func (p *P) Show() string {
	if p == nil {
		return "P nil"
	}
	return fmt.Sprint("P ", p.n)
}

type Shower interface{ Show() string }

// ShowAny is this package's generic function over the importer's types.
func ShowAny[S Shower](s S) string { return s.Show() }
