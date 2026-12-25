package hold

import (
	"example.test/xpkgkeyword/base"
	. "example.test/xpkgkeyword/def"
	"example.test/xpkgkeyword/internal/event"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(b base.T, e event.T) map[event.K]base.AL { return map[event.K]base.AL{"e": {N: b.N * e.N}} }))
}
