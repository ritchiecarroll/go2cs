// Package lib makes slices, maps and channels of its type parameters and has functions other packages take as values.
package lib

import "fmt"

func Lit[S fmt.Stringer](x, y S) string {
	ss := []S{x, y}
	return ss[1].String() + ss[0].String() + kind(ss)
}

func kind(v any) string { return fmt.Sprintf("%T", v) }

func pair[S fmt.Stringer](s S) []string {
	out := []string{}
	for _, x := range append([]S(nil), s, s) {
		out = append(out, x.String())
	}
	return out
}

func Outer[S fmt.Stringer](s S) string { return fmt.Sprint(len(pair(s)), pair(s)) }

func OuterTwo[S fmt.Stringer](s S) string { return Outer(s) + "!" }

func Zeros[S fmt.Stringer](x S, n int) any { ss := make([]S, n); ss[n-1] = x; return ss }

func Switch[S fmt.Stringer](x S) string {
	switch v := any([]S{x}).(type) {
	case []fmt.Stringer:
		return "interfaces"
	default:
		return fmt.Sprintf("%T %v", v, v)
	}
}

func Inline[S interface {
	comparable
	String() string
}](x, y S) bool {
	ss := []S{x, y}
	return ss[0] == ss[1] && ss[0].String() == y.String()
}

func Nested[S fmt.Stringer](x S) int { return len([][]S{{x}, {x, x}}[1]) }

func Show[S fmt.Stringer](s S) string { return "<" + s.String() + ">" }

func Same[S fmt.Stringer](s S) S { _ = s.String(); return s }

func Two[S fmt.Stringer](a, b S) (S, string) { return b, a.String() }

func Join[S fmt.Stringer](ss []S) string {
	out := ""
	for _, s := range ss {
		out += s.String()
	}
	return out
}

func Many[S fmt.Stringer](sep string, ss ...S) string {
	out := ""
	for _, s := range ss {
		out += s.String() + sep
	}
	return out
}

func Do[S fmt.Stringer](s S) { fmt.Println("do", s.String()) }

type Server interface{ Serve(int) int }

type HandlerFunc func(int) int

func (h HandlerFunc) Serve(v int) int { return h(v) }

func Run[S Server](s S, v int) int { return s.Serve(v) }

func RunAll[S Server](v int, s S) int {
	n := 0
	for _, x := range []S{s, s} {
		n += x.Serve(v)
	}
	return n
}

func Names[S fmt.Stringer](x S) string {
	ss := []S{x, x}
	return ss[0].String() + ss[1].String() + fmt.Sprintf("%T", ss)
}

type Mapper[T any] interface{ Map(T) T }

func MapAll[S Mapper[T], T any](s S, xs []T) []T {
	ss := []S{s, s}
	out := []T{}
	for _, x := range xs {
		for _, m := range ss {
			x = m.Map(x)
		}
		out = append(out, x)
	}
	return out
}

type MapFunc[T any] func(T) T

func (f MapFunc[T]) Map(v T) T { return f(v) }

func Local[S fmt.Stringer](xs ...S) int {
	var kept []S
	add := func(x S) { kept = append(kept, x) }
	for _, x := range xs {
		if x.String() != "" {
			add(x)
		}
	}
	return len(kept)
}

type Keyed interface {
	comparable
	String() string
}

func Printed[K Keyed](k K) string {
	m := map[K]bool{k: true}
	return k.String() + fmt.Sprintf(" %v %T", m, m)
}

func Cleared[K Keyed](k K) (string, int) {
	m := map[string]K{"k": k}
	clear(m)
	return k.String(), len(m)
}

func Sent[S fmt.Stringer](s S) string {
	c := make(chan S, 1)
	c <- s
	return fmt.Sprintf("%T ", c) + (<-c).String()
}

func wrap[T any](x T) []T { return []T{x} }

func index[T comparable](xs ...T) map[T]int {
	m := map[T]int{}
	for i, x := range xs {
		m[x] = i
	}
	return m
}

// Wrapped and Indexed hand their type parameter to a function that makes the container.
func Wrapped[S fmt.Stringer](s S) string { return s.String() + fmt.Sprintf(" %T", wrap(s)) }

func Indexed[K Keyed](k K) string { return k.String() + fmt.Sprintf(" %T", index(k)) }

func Wrap[T any](x T) []T { return wrap(x) }

type Named[T fmt.Stringer] struct{ V T }

func (n Named[T]) Label() string { return "named " + n.V.String() }

func (n *Named[T]) Put(v T) { n.V = v }
