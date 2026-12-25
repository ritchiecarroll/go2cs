package hold

import (
	. "example.test/xiter/def"
	"fmt"
	"maps"
	"slices"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(len(slices.Collect(maps.Keys(maps.Collect(h.V.M(map[Key]Loc{"a": {1}, "b": {2}}))))))
}
