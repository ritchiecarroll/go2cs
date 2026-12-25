package main

import "fmt"

func as[T any](x any) (T, bool) {
	r, ok := x.(struct{ V T })
	return r.V, ok
}

func main() {
	fmt.Println(as[int](struct{ V int }{8}))
	fmt.Println(as[string](struct{ V int }{8}))
}
