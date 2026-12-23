// Package hand hands its type parameters to lib, whose constraint is fmt.Stringer. Each spells its own constraint another
// way: a pointer term, a method written out, an interface that is not lib's, a number's term.
package hand

import (
	"fmt"

	"ForeignValueTypeConstraint/lib"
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
