package hold

import (
	. "example.test/xshadowmethod/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(n Name) Data { return n.Data }, map[Data]Name{{1}: {Data{8}}}))
}
