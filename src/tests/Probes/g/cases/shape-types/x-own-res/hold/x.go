package hold

import (
	. "example.test/xownres/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) { fmt.Println(fmt.Sprint(h.V.M()("abc"))) }
