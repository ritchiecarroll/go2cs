package main

import "fmt"

type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Val) }

type Opt[T any] struct {
	v  T
	ok bool
}

func Some[T any](v T) Opt[T] { return Opt[T]{v, true} }
func None[T any]() Opt[T]     { return Opt[T]{} }
func (o Opt[T]) Get() (T, bool) { return o.v, o.ok }
func (o Opt[T]) OrElse(d T) T {
	if o.ok {
		return o.v
	}
	return d
}

func main() {
	p := Pair[string, int]{"a", 1}
	fmt.Println(p)
	fmt.Printf("%v %s %+v\n", p, p, []Pair[int, bool]{{1, true}})
	var s fmt.Stringer = Pair[int, []string]{2, []string{"x"}}
	fmt.Println(s.String())
	fmt.Println(Some(3).OrElse(9), None[int]().OrElse(9), None[string]().OrElse("d"))
	v, ok := None[*int]().Get()
	fmt.Println(v == nil, ok)
	fmt.Printf("%T %T\n", p, Some(1.5))
}
