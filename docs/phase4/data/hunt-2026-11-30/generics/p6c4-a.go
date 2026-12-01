package main

import "fmt"

// 3: range variables.
func ranged[K comparable, V any](m map[K]V) (n int) {
	for K := range 3 {
		n += K
	}
	for _, V := range []int{10, 20} {
		n += V
	}
	for K, V := 0, 1; K < 2; K++ {
		n += V
	}
	return n + len(m)
}

// 4: a type switch binding and a comma-ok.
func switched[T any](x any, m map[string]int) string {
	s := ""
	switch T := x.(type) {
	case int:
		s += fmt.Sprint("int ", T+1)
	case string:
		s += "string " + T
	}
	if T, ok := m["a"]; ok {
		s += fmt.Sprint(" ", T)
	}
	return s
}

// 5: a func literal's parameter and result.
func lit[T, E any](v T) string {
	f := func(T int) (E int) {
		E = T * 3
		return
	}
	return fmt.Sprint(v, f(2))
}

// 6: in a block, with a closure and an address.
func top[T any]() int {
	{
		T := 5
		p := &T
		g := func() { T++ }
		g()
		*p += 10
		return T
	}
}

// 7: a local type and a local func value.
func localType[T any](v T) string {
	{
		type T struct{ n int }
		t := T{4}
		return fmt.Sprint(v, t.n)
	}
}

func callable[T any](v T) string {
	{
		T := func() string { return "called" }
		return fmt.Sprint(v, T())
	}
}

// 10: a method whose receiver names the parameter differently from the type.
type Box[V comparable] struct{ v V }

func (b Box[W]) Other() string {
	V := "v"
	{
		W := "w"
		return fmt.Sprint(b.v, V, W)
	}
}

func (b *Box[V]) Ptr() string {
	{
		V := 1
		b.v = b.v
		return fmt.Sprint(V)
	}
}

// 12: a const, a select and a multi-define.
func consts[E any](ch chan int) int {
	n := 0
	{
		const E = 7
		n = E
	}
	select {
	case E := <-ch:
		n += E
	default:
	}
	{
		E2, E := 1, 2
		_ = E2
		return n + E
	}
}

// 13: a generic call inside, with the local as its argument.
func id[T any](v T) T { return v }

func inner[T any](v T) string {
	{
		T := 3
		return fmt.Sprint(id[int](T), id(T), v)
	}
}

// 14: a var declaration, and a use before the block in the same function.
func decl[T any](v T) string {
	var zero T
	{
		var T, U = 1, 2
		return fmt.Sprint(zero, T+U, v)
	}
}

func main() {
	fmt.Println(ranged(map[string]int{"a": 1}))
	fmt.Println(switched[bool](3, map[string]int{"a": 9}), switched[bool]("s", nil))
	fmt.Println(lit[string, bool]("x"), top[int]())
	fmt.Println(localType("t"), callable("c"))
	b := Box[int]{4}
	fmt.Println(b.Other(), b.Ptr())
	ch := make(chan int, 1)
	ch <- 5
	fmt.Println(consts[bool](ch), inner("z"), decl(1.5))
}
