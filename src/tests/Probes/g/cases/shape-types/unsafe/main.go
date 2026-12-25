package main

import (
	"fmt"
	"unsafe"
)

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(unsafe.Pointer) *Loc, m map[Key]unsafe.Pointer) int
}

type impl struct{ calls int }

func (*impl) M(fn func(unsafe.Pointer) *Loc, m map[Key]unsafe.Pointer) int { return fn(m["p"]).N }

type H[T I] struct{ v T }

func (h *H[T]) held() I { return h.v }

func use[T I](h *H[T]) { fmt.Println(h.v.M(func(p unsafe.Pointer) *Loc { return (*Loc)(p) }, map[Key]unsafe.Pointer{"p": unsafe.Pointer(&Loc{12})})) }

func main() {
	h := &H[*impl]{&impl{}}
	use(h)
	fmt.Println(h.held() != nil)
	var i I = h.v
	use(&H[I]{i})
}
