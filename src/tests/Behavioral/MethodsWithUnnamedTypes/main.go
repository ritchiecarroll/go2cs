// A method takes and returns structs and interfaces that have no name: a method of another package's interface, called through the
// interface, through a type parameter that it constrains and on the type itself, with literals that the caller writes. And one is the
// type argument of another package's generic type, in a field, a result and a parameter.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"MethodsWithUnnamedTypes/lib"
)

type Box[T lib.Backend] struct{ V T }

func (b Box[T]) Run() {
	n := b.V.Each(func(s struct {
		W io.Writer
		F func(io.Writer) error
	}) int {
		if err := s.F(os.Stdout); err != nil || s.W != nil {
			return -1
		}
		return len(b.V.Name())
	})
	rows, m := b.V.Rows(3)
	rows = append(rows, struct{ N int }{9})
	g := b.V.Grow(lib.List{1, 2})
	fmt.Println(n, rows, m["k"].K, b.V.Add(struct{ K int }{1}, struct{ K int }{2}, *m["k"]), g.Len(), g.Cap(), b.V.Nest(lib.List{}))
}

func through(b lib.Backend) {
	fmt.Println(b.Each(func(s struct {
		W io.Writer
		F func(io.Writer) error
	}) int {
		s.W = os.Stdout
		if s.F(s.W) != nil {
			return -1
		}
		return 1
	}), b.Add(struct{ K int }{4}))
}

// Local is this package's own interface, and own has its methods.
type Local interface {
	Take(x interface{ Len() int }, s struct{ A, B int }) interface{ Len() int }
}
type own int

func (o own) Take(x interface{ Len() int }, s struct{ A, B int }) interface{ Len() int } {
	return make(lib.List, x.Len()*int(o)+s.A-s.B)
}

// files has lib.Walker's method, whose body makes values of the interface without a name: of another package's interface and of a
// type of this package, before the method's own parameter list is converted.
type files struct{ closed int }
type file struct{ in *files }

func (f *file) Close() error { f.in.closed++; return nil }

func (f *files) Walk(fn func(interface{ Close() error }) error) error {
	if err := fn(io.NopCloser(strings.NewReader("x"))); err != nil {
		return err
	}
	return fn(&file{f})
}

func main() {
	i := &lib.Impl{N: "impl"}
	Box[*lib.Impl]{i}.Run()
	through(i)
	rows, _ := i.Rows(1)
	fmt.Println(rows[1].N, i.Add(struct{ K int }{5}), i.Grow(lib.List{1}).Cap())
	t := lib.NewTable()
	t.P.B["z"] = struct{ X int }{6}
	ps := append(lib.Pairs(), lib.Pair[struct{ X int }, interface{ Len() int }]{A: struct{ X int }{2}, B: lib.List{1}})
	ps[0].A = t.P.A
	fmt.Println(t.P.First().X, t.P.B["k"].X, t.P.B["z"].X, ps[0].First().X, ps[1].A.X, ps[0].B.Len(), ps[1].B.Len(), lib.Take(lib.Pair[struct{ X int }, int]{A: ps[1].A, B: 5}))
	var l Local = own(2)
	fmt.Println(l.Take(lib.List{1, 2}, struct{ A, B int }{3, 1}).Len())
	f := &files{}
	fmt.Println(lib.Walk(f), f.closed)
}
