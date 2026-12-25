package hold

import (
	. "example.test/xownalias/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) { fmt.Println(h.V.M(func(a A) MA { return MA{"z": a} }, MA{"q": {}})) }
