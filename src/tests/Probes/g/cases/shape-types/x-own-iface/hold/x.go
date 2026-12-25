package hold

import (
	. "example.test/xowniface/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(s Shower) string { return s.Show() }, map[Shower]int{Loc{2}: 9}))
}
