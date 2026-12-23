// Package mid stands between the program and lib. Each function hands its S to lib.Size, which reads the value's memory,
// and to a function of lib that keeps its constraint.
package mid

import (
	"fmt"

	"ForeignValueTypeConstraint/lib"
)

func Report[S fmt.Stringer](s S) string { return fmt.Sprint(lib.Size(s), " ", lib.Name(s)) }

func All[S fmt.Stringer](ss ...S) string {
	return fmt.Sprint(lib.Size(ss[0]), " ", lib.Variadic(ss...), lib.Variadic(ss[0], ss[1]), lib.Join(ss))
}

func Pick[S fmt.Stringer](ss []S) S { _ = lib.Size(ss[0]); return lib.First(ss) }

func Tail[S fmt.Stringer](ss []S) (int, S) { _ = lib.Size(ss[0]); return lib.Last(ss) }

func Keep[S fmt.Stringer](ss []S) S {
	_ = lib.Size(ss[0])
	_, s := lib.Last(ss)

	return s
}

func Funcs[S fmt.Stringer](s S) (func(S) string, func(...S) string, func([]S) (int, S)) {
	_ = lib.Size(s)
	return lib.Name[S], lib.Variadic[S], lib.Last
}
