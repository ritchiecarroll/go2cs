// Package lib holds generics with a method constraint; other packages give them value types of a third package.
package lib

import "fmt"

type Keyed interface {
	comparable
	String() string
}

type Box[S fmt.Stringer] struct{ V S }

func (b Box[S]) Label() string { return "box " + b.V.String() }

type Set[K Keyed] struct{ m map[K]int }

func NewSet[K Keyed](ks ...K) *Set[K] {
	s := &Set[K]{m: map[K]int{}}
	for i, k := range ks {
		s.m[k] = i + 1
	}
	return s
}

func (s *Set[K]) Has(k K) bool { return s.m[k] != 0 }

func Wrap[S fmt.Stringer](x S) Box[S] { return Box[S]{x} }

func WrapAny[S fmt.Stringer](x S) any { return Box[S]{x} }

func Pass[S fmt.Stringer](x S) S { _ = x.String(); return x }

func AsAny[S fmt.Stringer](x S) any { _ = x.String(); return x }

func Eq[K Keyed](a, b K) bool { return a == b && a.String() == b.String() }

func Key[K Keyed](k K) any { _ = k.String(); return k }

func Cmp[S fmt.Stringer](x S, y any) bool { _ = x.String(); return any(x) == y }

var Stored fmt.Stringer

func Store[S fmt.Stringer](x S) { Stored = x }

var Kept []any

func Keep[S fmt.Stringer](x S) int { _ = x.String(); Kept = append(Kept, x); return len(Kept) }

func Slice[S fmt.Stringer](xs ...S) []S { _ = xs[0].String(); return append([]S{}, xs...) }

func Swap[S fmt.Stringer](xs []S) string { xs[0], xs[1] = xs[1], xs[0]; return xs[0].String() }

func Head[S fmt.Stringer](xs []S) []S { _ = xs[0].String(); return xs[:1] }

func Map[K Keyed](ks ...K) map[K]string {
	m := map[K]string{}
	for _, k := range ks {
		m[k] = k.String()
	}
	return m
}

func Chan[S fmt.Stringer](x S) chan S { c := make(chan S, 1); c <- x; _ = x.String(); return c }

func Fn[S fmt.Stringer](x S) func() S { _ = x.String(); return func() S { return x } }

func Ptr[S fmt.Stringer](x S) *S { _ = x.String(); return &x }

func Method[S fmt.Stringer](x S) func() string { return x.String }

func Type[S fmt.Stringer](x S) string { return x.String() + fmt.Sprintf(" %T", x) }

func Zero[S fmt.Stringer]() string { var z S; return fmt.Sprintf("%v %T", any(z) == nil, z) }

func Switch[S fmt.Stringer](x S) string {
	switch any(x).(type) {
	case interface{ Hours() float64 }:
		return "hours " + x.String()
	case fmt.Stringer:
		return "stringer " + x.String()
	}
	return "none"
}

func Lit[K Keyed](k K) string {
	f := func(a, b K) bool { return a == b }
	return fmt.Sprint(f(k, k), k.String())
}

func First[K Keyed](ks ...K) (K, int) {
	seen := map[K]int{}
	for _, k := range ks {
		seen[k]++
	}
	return ks[0], seen[ks[0]]
}
