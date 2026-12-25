// A pointer parameter stored through a pointer of the viewed type, in a function and in a method.
package main

import (
	"fmt"
	"unsafe"
)

type Enum int32
type msg struct{ e *Enum }

func plain(p **int32, v *int32) { *p = v }

type setter struct{ vp **int32 }

func (s setter) set(v *int32) { *s.vp = v }

func local(p **int32, v *int32) {
	w := v
	*p = w
}

func main() {
	a, b, c := int32(1), int32(2), int32(3)
	x := &msg{}
	vp := (**int32)(unsafe.Pointer(&x.e))
	plain(vp, &a)
	fmt.Println(*x.e)
	setter{vp}.set(&b)
	fmt.Println(*x.e)
	local(vp, &c)
	fmt.Println(*x.e)
	var own *int32
	plain(&own, &a)
	fmt.Println(*own)
}
