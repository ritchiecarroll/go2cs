package main

import "fmt"

type Box[T any] struct{ Value T }

func show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

var pkgv = show(&struct{ A int }{21})

func g22() {
	type local struct{ A int }
	fmt.Println(22, show(&local{22}), show(&struct{ local }{local{22}}))
}

func g23() { fmt.Println(23, show(&Box[struct{ A int }]{struct{ A int }{23}})) }

func g24() { fmt.Println(24, show(&struct{ A int }{24})) }

func main() {
	fmt.Println(21, pkgv)
	g22()
	g23()
	g24()
}
