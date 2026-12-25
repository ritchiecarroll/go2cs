package main

import (
	"fmt"
	"slices"
	"unsafe"
)

type word struct{ p unsafe.Pointer }
type Enum int32
type T struct {
	e *Enum
	s []*T
}

func local(p **int32) { *p = new(int32) }

func main() {
	t := &T{s: []*T{nil}}
	vp := (**int32)(unsafe.Pointer(&t.e))
	local(vp)
	fmt.Println(vp != nil)
	for _, *vp = range []*int32{nil} {
	}
	sp := *(*[]word)(unsafe.Pointer(&t.s))
	sp[0] = word{unsafe.Pointer(t)}
	copy(sp, []word{{}})
	n := new(int32)
	fmt.Sscan("4", &n, **vp)
	slices.Reverse(sp)
}
