package main

import "fmt"

func show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

func a() {
	type local struct{ A int }
	fmt.Println(show(&struct{ local }{local{1}}))
}

func main() {
	a()
	fmt.Println(show(&struct{ A int }{2}))
	var v any = struct{ A int }{3}
	_, same := v.(struct{ A int })
	fmt.Printf("%T %v\n", v, same)
}
