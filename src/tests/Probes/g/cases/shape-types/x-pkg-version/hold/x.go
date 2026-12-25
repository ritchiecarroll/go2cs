package hold

import (
	"example.test/xpkgversion/api/v2"
	. "example.test/xpkgversion/def"
	meta "example.test/xpkgversion/meta/v1"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(a api.T, b *meta.T) map[api.K]meta.K { return map[api.K]meta.K{"x": meta.K(fmt.Sprint(b.N))} }))
}
