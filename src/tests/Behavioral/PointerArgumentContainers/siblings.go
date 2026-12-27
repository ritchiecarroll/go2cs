package main

import (
	"fmt"

	"PointerArgumentContainers/lib"
)

// A type parameter constrained to a type that holds another one: the argument for S holds the pointers themselves, so
// the one for E is the pointer too.

type v struct{ N string }

func (x v) Name() string  { return x.N }
func (x v) Less(y v) bool { return x.N < y.N }

type ps []*p

func first[S ~[]E, E lib.Named](s S) S    { _ = s[0].Name(); return s[:1] }
func last[S ~[]E, E lib.Named](s S) E     { _ = s[0].Name(); return s[len(s)-1] }
func add[S ~[]E, E lib.Named](s S, x E) S { _ = x.Name(); return append(s, x) }
func boxed[S ~[]E, E lib.Named](s S) any  { _ = s[0].Name(); return s }
func byName[M ~map[string]V, V lib.Named](m M, xs ...V) M {
	for _, x := range xs {
		m[x.Name()] = x
	}
	return m
}
func through[T lib.Named](x T) string         { return lib.Join(lib.First([]T{x, x})) }
func throughAny[T lib.Named](x T) any         { return lib.First(lib.List[T]{x, x}) }
func relay[S ~[]E, E lib.Named](s S) S        { return lib.SortBy(lib.First(s)) }
func relayPlain[S ~[]E, E lib.Named](s S) int { return len(lib.Names(s)) }

func sorted[S ~[]E, E interface{ Less(E) bool }](s S) S {
	for i := range s {
		for j := i; j > 0 && s[j].Less(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
	return s
}
func least[S ~[]E, E equalLesser[E]](s S) E {
	m := s[0]
	for _, x := range s {
		if x.Less(m) {
			m = x
		}
	}
	return m
}
func values[M ~map[K]V, K comparable, V equalLesser[V]](m M, k K, x V) bool { return m[k].Less(x) }
func plain[E equalLesser[E]](x, y E) E {
	if x.Less(y) {
		return x
	}
	return y
}

type equalLesser[T any] interface{ Less(T) bool }

func siblings() {
	a, b, c := &p{"b"}, &p{"a"}, &p{"ab"}
	s := []*p{a, b}
	fmt.Println(len(lib.First(s)), lib.First(s)[0] == a, lib.Names(s), lib.Names(ps{b}), lib.Names([]v{{"v"}}))
	fmt.Println(lib.Keys(map[int]*p{1: a, 2: b}), lib.Keys(map[string]v{"x": {"y"}}))
	t := lib.SortBy(ps{a, b})
	fmt.Printf("%T %v %v\n", t, t[0] == b, t[0].N)
	x, ok := lib.Boxed(ps{a}).(ps)
	fmt.Println(ok, len(x))
	lib.Set(s, b)
	fmt.Println(s[0] == b, s[0].N)
	fmt.Println(lib.Call(func(q *p) string { return q.N + "!" }, a), lib.Two([]ps{{a}}))
	fmt.Println(first(s)[0].N, last(s).N, len(add(s, a)), add(ps{}, a)[0] == a, first([]v{{"v"}}))
	_, ok = boxed(ps{a}).(ps)
	fmt.Println(ok, byName(map[string]*p{}, a, b)["a"] == b)
	fmt.Println(through(a), through(v{"v"}), relay(ps{a, b})[0].N, relayPlain(s))
	l, ok := throughAny(a).(lib.List[*p])
	fmt.Println(ok, len(l))
	fmt.Println(lib.Kept(ps{a})[0] == a)
	f := lib.First[ps]
	fmt.Println(len(f(ps{a, b})), len(first[ps, *p](ps{a, b})))

	// The constraint closed over E itself.
	u := sorted([]*p{a, b, c})
	fmt.Println(u[0] == b, u[1].N, u[2].N, len(u))
	w := sorted(ps{a, b, c})
	fmt.Printf("%T %s\n", w, w[0].N)
	fmt.Println(sorted([]v{{"3"}, {"1"}, {"2"}}), least([]v{{"3"}, {"1"}}))
	fmt.Println(least(ps{a, c}) == c, plain(a, b) == b, values(map[string]*p{"a": a}, "a", b))
	fmt.Println(lib.Min(ps{a, b}) == b, lib.Sort([]*p{a, b, c})[0].N, lib.Sort([]v{{"2"}, {"1"}}))
}
