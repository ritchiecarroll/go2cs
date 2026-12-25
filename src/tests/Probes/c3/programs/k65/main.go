package main

import "fmt"

func pair[T comparable](x any, t T) bool { return struct{ a, b T }{t, t} == x }
func same[T comparable](t T) bool { return struct{ a, b T }{t, t} == struct{ a, b T }{t, t} }
func boxed[T any](t T) any        { return struct{ V T }{t} }

func main() {
	fmt.Println(pair[int](struct{ a, b int }{1, 1}, 1), same(2))
	fmt.Println(boxed(1) == any(struct{ V int }{1}), boxed(1) == boxed(1))
	_, ok := boxed("s").(struct{ V string })
	fmt.Println(ok)
	fmt.Printf("%T %v\n", boxed(1), boxed(1))
}
