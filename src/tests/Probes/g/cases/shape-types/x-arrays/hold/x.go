package hold

import (
	. "example.test/xarrays/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(a [2]Loc) (r [3][]Loc) { r[1] = a[1:]; return }, map[[2]int]Loc{{1, 2}: {40}}))
}
