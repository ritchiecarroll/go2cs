package main

import "fmt"

type G[T any] struct{ v T }

func (g G[T]) Get() T { return g.v }

func get[K comparable, V any](m map[K]V, k K) V { return m[k] }
func recv[T any](ch chan T) T                   { return <-ch }
func first[T any](s []T) T {
	var z T
	if len(s) > 0 {
		return s[0]
	}
	return z
}

func is3(label string, v any) {
	a, ok := v.([3]int)
	_, b := v.([4]int)
	fmt.Println(label, ok, b, len(a))
}

func main() {
	ch := make(chan [3]int)
	close(ch)
	v := <-ch
	fmt.Println(len(v), v)
	is3("closed", v)
	select {
	case w := <-ch:
		is3("select", w)
	}
	w, ok := <-ch
	is3("commaok", w)
	fmt.Println(ok)
	is3("generic map miss", get(map[string][3]int{}, "x"))
	is3("generic map hit", get(map[string][3]int{"x": {1}}, "x"))
	is3("generic method", G[[3]int]{}.Get())
	is3("generic first empty", first([][3]int{}))
	is3("generic recv", recv(ch))
	bch := make(chan [3]int, 1)
	bch <- [3]int{1}
	is3("recv value", <-bch)
	var sw any = v
	switch x := sw.(type) {
	case [3]int:
		fmt.Println("switch [3]int", len(x))
	case [4]int:
		fmt.Println("switch [4]int", len(x))
	default:
		fmt.Println("switch default")
	}
	m := map[string]any{"k": v}
	if a, ok := m["k"].([3]int); ok {
		fmt.Println("accepted", a)
	} else {
		fmt.Println("refused", a)
	}
	defer func() { fmt.Println("recovered:", recover()) }()
	fmt.Println(sw.([3]int))
}
