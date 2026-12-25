package hold

import (
	. "example.test/xdotimport/def"
	"fmt"
	. "time"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(d Duration) Month { return May }, map[Month]Duration{May: Second}))
}
