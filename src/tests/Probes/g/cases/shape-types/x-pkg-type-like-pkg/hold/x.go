package hold

import (
	. "example.test/xpkgtypelikepkg/def"
	"example.test/xpkgtypelikepkg/store"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(s store.Store) map[Store]store.Store { return map[Store]store.Store{{1}: s} }))
}
