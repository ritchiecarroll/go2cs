package main

import "fmt"

type Box[T any] struct{ Value T }

func show[T any](v T) string { return fmt.Sprintf("%T", v) }

func a() {
	type local struct{ A int }
	fmt.Println(show(local{1}))
}

func main() {
	a()
	fmt.Println(show(struct{ A int }{2}))
	fmt.Println(show(&struct{ A int }{3}))
	fmt.Println(show(Box[struct{ A int }]{struct{ A int }{4}}))
	var v any = struct{ A int }{5}
	_, isAnon := v.(struct{ A int })
	fmt.Println(isAnon)
}
