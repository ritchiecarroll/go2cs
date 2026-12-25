package hold

import (
	. "example.test/xpkgdash/def"
	"example.test/xpkgdash/my-lib.go"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(t ...*lib.T) map[lib.K]lib.E { return map[lib.K]lib.E{"a": nil} }))
}
