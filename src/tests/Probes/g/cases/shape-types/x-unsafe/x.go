package main

import (
	. "example.test/xunsafe/def"
	"example.test/xunsafe/hold"
	"fmt"
	"unsafe"
)

type impl struct{ calls int }

func (*impl) M(fn func(unsafe.Pointer) *Loc, m map[Key]unsafe.Pointer) int { return fn(m["p"]).N }

func main() {
	h := &hold.H[*impl]{V: &impl{}}
	hold.Use(h)
	fmt.Println(h.Held() != nil)
	var i I = h.V
	hold.Use(&hold.H[I]{V: i})
}
