package hold

import (
	. "example.test/xownvariadic/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) { fmt.Println(h.V.M(func(l ...Loc) int { return len(l) + l[1].N })) }
