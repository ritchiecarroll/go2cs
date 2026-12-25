package hold

import (
	. "example.test/xowngeneric/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(b Box[Loc]) Box[map[Key]int] { return Box[map[Key]int]{map[Key]int{"k": b.V.N}} }))
}
