package main

import "fmt"

type hold[E any] struct{ V E }

func (h hold[E]) show(tag string) { fmt.Println(tag, h) }

func value[E any](x, y hold[E]) {
	f := x.show
	x = y
	f("method value")
}

func later[E any](x, y hold[E]) {
	defer x.show("deferred")
	x = y
}

func main() {
	a, b := hold[[2]int]{[2]int{1, 2}}, hold[[2]int]{[2]int{8, 9}}
	value(a, b)
	later(a, b)
}
