package main

import "fmt"

type Lesser[T any] interface{ Less(T) bool }

type wrap[E any] struct{ n int }

func (w wrap[E]) Less(o wrap[E]) bool { return w.n < o.n }

func main() {
	var l Lesser[wrap[string]] = wrap[string]{1}
	fmt.Println(l.Less(wrap[string]{2}))
}
