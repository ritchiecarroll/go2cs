package hold

import (
	. "example.test/xnested/def"
	"fmt"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(g func(map[Key]func(Loc) Key) Loc) map[Key]map[Key]Loc {
		return map[Key]map[Key]Loc{"x": {"y": g(map[Key]func(Loc) Key{"a": func(l Loc) Key { return Key(fmt.Sprint(l.N, "zz")) }})}}
	}))
}
