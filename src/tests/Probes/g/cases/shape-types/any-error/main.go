package main

import (
	"fmt"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(any, error) map[any]error, u func(uintptr, rune, byte, complex128) string) string
}

type impl struct{ calls int }

func (*impl) M(fn func(any, error) map[any]error, u func(uintptr, rune, byte, complex128) string) string { return fmt.Sprint(fn(1, nil)[1]) + u(1, 2, 3, 4i) }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(a any, e error) map[any]error { return map[any]error{a: e} }, func(a uintptr, b rune, c byte, d complex128) string { return fmt.Sprint(a, b, c, d) })) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
