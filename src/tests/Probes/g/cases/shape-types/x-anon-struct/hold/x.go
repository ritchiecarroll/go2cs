package hold

import (
	. "example.test/xanonstruct/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(s struct{ A Loc }) int { return s.A.N }, map[Key]struct{}{"a": {}}))
}
