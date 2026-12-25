package hold

import (
	. "example.test/xownfunctype/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) { fmt.Println(h.V.M(func(f F, m MF) F { return m["x"] })) }
