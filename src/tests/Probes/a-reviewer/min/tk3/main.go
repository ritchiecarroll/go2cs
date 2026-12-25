// A million offset walks on one goroutine, three ways, with the time of each.
package main

import (
	"fmt"
	"time"
	"unsafe"
)

type inner struct{ x, y int32 }
type msg struct {
	a  int64
	in inner
	b  string
}
type pointer struct{ p unsafe.Pointer }

func (p pointer) apply(off uintptr) pointer { return pointer{unsafe.Pointer(uintptr(p.p) + off)} }

func main() {
	const n = 1000000
	offY := unsafe.Offsetof(msg{}.in) + unsafe.Offsetof(inner{}.y)
	offB := unsafe.Offsetof(msg{}.b)
	msgs := make([]*msg, 16)
	for i := range msgs {
		msgs[i] = &msg{a: int64(i), in: inner{int32(i), int32(i * 2)}, b: "sixteen"}
	}
	for round := 0; round < 3; round++ {
		sum := int64(0)
		t := time.Now()
		for i := 0; i < n; i++ {
			m := msgs[i&15]
			sum += int64(*(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(m)) + offY)))
		}
		d1 := time.Since(t)
		t = time.Now()
		for i := 0; i < n; i++ {
			p := pointer{unsafe.Pointer(msgs[i&15])}
			sum += int64(*(*int32)(p.apply(offY).p)) + int64(len(*(*string)(p.apply(offB).p)))
		}
		d2 := time.Since(t)
		t = time.Now()
		for i := 0; i < n; i++ {
			sum += int64(*(*int32)(unsafe.Add(unsafe.Pointer(msgs[i&15]), offY)))
		}
		d3 := time.Since(t)
		t = time.Now()
		for i := 0; i < n; i++ {
			m := msgs[i&15]
			sum += int64(m.in.y)
		}
		d4 := time.Since(t)
		fmt.Println("sum", sum)
		println("TIME ms: inline", d1.Milliseconds(), "pointer.apply x2", d2.Milliseconds(), "unsafe.Add", d3.Milliseconds(), "plain field", d4.Milliseconds())
	}
}
