package hold

import (
	. "example.test/xchans/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(c <-chan Loc, k chan<- Key) chan func(Loc) int {
		l := <-c
		k <- "four"
		r := make(chan func(Loc) int, 1)
		r <- func(x Loc) int { return x.N * l.N }
		return r
	}))
}
