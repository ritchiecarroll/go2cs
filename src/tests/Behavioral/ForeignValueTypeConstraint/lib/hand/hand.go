// Package hand hands its type parameters to lib, whose constraint is fmt.Stringer. Each spells its own constraint another
// way: a pointer term, a method written out, an interface that is not lib's, a number's term.
package hand

import (
	"fmt"

	"ForeignValueTypeConstraint/lib"
	"ForeignValueTypeConstraint/lib/named"
)

type stringish interface{ String() string }

type wide interface {
	fmt.Stringer
	Extra() int
}

func Pointer[T any, PT interface {
	*T
	fmt.Stringer
}](v T) string {
	return lib.Name(PT(&v))
}

func Nil[T any, PT interface {
	*T
	fmt.Stringer
}]() string {
	return lib.Name(PT(nil))
}

func Pointers[T any, PT interface {
	*T
	String() string
}](vs ...T) (string, PT) {
	ps := []PT{}

	for i := range vs {
		ps = append(ps, &vs[i])
	}

	n, last := lib.Last(ps)

	return fmt.Sprint(n, lib.Variadic(ps...), lib.Variadic(ps[0], ps[1])), last
}

func Written[S interface{ String() string }](s S) string { return lib.Name(s) }

func Local[S stringish](s S) string { return lib.Name(s) + lib.Variadic(s, s) }

func Wide[S wide](s S) string { return fmt.Sprint(lib.Name(s), s.Extra()) }

func Number[S interface {
	~int | ~int64
	String() string
}](s S) string {
	return fmt.Sprint(lib.Name(s), s+1)
}

func Back[S stringish](ss []S) S { return lib.First(ss) }

func Value[S stringish]() func(S) string { return lib.Name[S] }

type Holder[S stringish] struct{ V S }

func (h Holder[S]) Name() string { return lib.Name(h.V) }

// renamed is fmt.Stringer itself in C#, and nested leads to it.
type renamed fmt.Stringer

type nested interface{ renamed }

func Renamed[S renamed](s S) string { return lib.Name(s) }

func Nested[S nested](s S) string { return lib.Name(s) }

// big has the methods of fmt.Stringer and of named.Namer, and is only one of them in C#.
type big interface {
	String() string
	Extra() int
}

func Big[S big](s S) string { return lib.Name(s) + " " + named.Own(s) }

// BigAs converts to the interface that is not big's C# base.
func BigAs[S big](s S) named.Namer { return s }
