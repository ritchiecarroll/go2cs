package main

import (
	"errors"
	"fmt"
)

type E struct{ m string }

func (e E) String() string { return "S:" + e.m }
func (e E) Error() string  { return "E:" + e.m }

type gen[K any] interface{ Key() K }

type G struct{ k int }

func (g G) Key() int    { return g.k }
func (g G) Tag() string { return "g" }

func use(s fmt.Stringer) string { return s.String() }

func all[T interface {
	String() string
	Error() string
}](v T) {
	var s fmt.Stringer = v
	var e error = v
	xs := []fmt.Stringer{v}
	m := map[string]error{"a": v}
	var an interface{ String() string } = v
	ch := make(chan fmt.Stringer, 1)
	ch <- v
	st := struct{ f error }{f: v}
	fmt.Println(s, e, xs[0], m["a"], an.String(), (<-ch).String(), use(v), st.f, errors.Unwrap(v) == nil)
	var target E
	fmt.Println(errors.As(v, &target), target.m)
}

func two[T interface {
	String() string
	Error() string
}](v T) (fmt.Stringer, error) {
	return v, v
}

func keyed[T interface {
	Key() int
	Tag() string
}](v T) gen[int] {
	return v
}

func main() {
	all(E{"x"})
	s, e := two(E{"y"})
	fmt.Println(s, e)
	fmt.Println(keyed(G{9}).Key())
}
