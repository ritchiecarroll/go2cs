package main

import "fmt"

type I interface{ foo() }
type C interface {
	comparable
	I
}
type myint int

func (x myint) foo() {}

type S struct{ a, b float64 }

func f[T comparable](t, u T) bool     { return t == u }
func g[T comparable](t T, i any) bool { return t == i }
func h[T C](t T, i I) bool            { return t == i }
func k[T comparable](t T, i any) bool { return struct{ a, b T }{t, t} == i }
func in[T comparable](s []T, i any) int {
	for n, v := range s {
		if v == i {
			return n
		}
	}
	return -1
}

func main() {
	fmt.Println(f(3, 3), f(3, 5), f(S{3, 5}, S{3, 5}), f(S{3, 5}, S{4, 6}))
	fmt.Println(g(3, 3), g(3, 5), g(S{3, 5}, S{3, 5}), g(S{3, 5}, S{4, 6}), g("a", "a"), g(3, int8(3)))
	fmt.Println(h(myint(3), myint(3)), h(myint(3), myint(5)))
	fmt.Println(in([]string{"a", "b"}, "b"), in([]any{1, "b"}, "b"), in([]error{nil}, nil))
	fmt.Println(k(3, struct{ a, b int }{3, 3}), k(3, struct{ a, b int }{3, 4}))
}
