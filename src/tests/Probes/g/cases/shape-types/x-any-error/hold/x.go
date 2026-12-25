package hold

import (
	. "example.test/xanyerror/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(a any, e error) map[any]error { return map[any]error{a: e} }, func(a uintptr, b rune, c byte, d complex128) string { return fmt.Sprint(a, b, c, d) }))
}
