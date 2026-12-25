package hold

import (
	. "example.test/xownmap/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) { fmt.Println(h.V.M(map[Key]Loc{"a": {4}})) }
