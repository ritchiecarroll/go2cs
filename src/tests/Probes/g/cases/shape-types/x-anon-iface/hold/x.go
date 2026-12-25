package hold

import (
	. "example.test/xanoniface/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(s interface{ Show(Key) string }) string { return s.Show("k") }))
}
