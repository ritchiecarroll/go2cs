package hold

import (
	. "example.test/xunsafe/def"
	"fmt"
	"unsafe"
)

type H[T I] struct{ V T }

func (h *H[T]) Held() I { return h.V }

func Use[T I](h *H[T]) {
	fmt.Println(h.V.M(func(p unsafe.Pointer) *Loc { return (*Loc)(p) }, map[Key]unsafe.Pointer{"p": unsafe.Pointer(&Loc{12})}))
}
