// The number of a field is made first; then another pointer to the same memory, of another type, is converted and KEPT
// alive, so it is the latest one the struct is known by; then the number is used. On one goroutine, in the order two
// goroutines can produce.
package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type inner struct{ x, y int32 }
type outer struct {
	a   int64
	in  inner
	b   string
	arr [3]inner
}
type view struct {
	a   int64
	in  inner
	b   string
	arr [3]inner
}
type pt struct{ x, y int64 }

var (
	offIn  = unsafe.Offsetof(outer{}.in)
	offY   = unsafe.Offsetof(inner{}.y)
	offB   = unsafe.Offsetof(outer{}.b)
	offArr = unsafe.Offsetof(outer{}.arr)
	szIn   = unsafe.Sizeof(inner{})
	szPt   = unsafe.Sizeof(pt{})
	offPtY = unsafe.Offsetof(pt{}.y)
)

func mk(n int32) *outer {
	return &outer{a: int64(n), in: inner{n + 1, n + 2}, b: fmt.Sprint("s", n), arr: [3]inner{{n + 10, n + 11}, {n + 20, n + 21}, {n + 30, n + 31}}}
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	try("01 a live view of the first field is the latest", func() {
		o := mk(100)
		nB := uintptr(unsafe.Pointer(o)) + offB
		nY := uintptr(unsafe.Pointer(o)) + offIn + offY
		first := (*int64)(unsafe.Pointer(o))
		runtime.GC()
		fmt.Println("01", *(*string)(unsafe.Pointer(nB)), *(*int32)(unsafe.Pointer(nY)), *first, (*int32)(unsafe.Pointer(nY)) == &o.in.y)
		runtime.KeepAlive(first)
	})
	try("02 a live view of another struct type is the latest", func() {
		o := mk(200)
		nB := uintptr(unsafe.Pointer(o)) + offB
		nE := uintptr(unsafe.Pointer(o)) + offArr + 2*szIn + offY
		v := (*view)(unsafe.Pointer(o))
		runtime.GC()
		*(*int32)(unsafe.Pointer(nE)) = 5
		fmt.Println("02", *(*string)(unsafe.Pointer(nB)), o.arr[2].y, v.arr[2].y, (*string)(unsafe.Pointer(nB)) == &o.b)
		runtime.KeepAlive(v)
	})
	try("03 a live view of the struct as its inner type is the latest", func() {
		o := mk(300)
		nY := uintptr(unsafe.Pointer(o)) + offIn + offY
		nB := uintptr(unsafe.Pointer(o)) + offB
		asInner := (*inner)(unsafe.Pointer(o))
		runtime.GC()
		fmt.Println("03", *(*int32)(unsafe.Pointer(nY)), *(*string)(unsafe.Pointer(nB)), asInner.x)
		runtime.KeepAlive(asInner)
	})
	try("04 an array, and a live view of its first element is the latest", func() {
		arr := new([4]pt)
		for i := range arr {
			arr[i] = pt{int64(i), int64(i * 10)}
		}
		n2 := uintptr(unsafe.Pointer(arr)) + 2*szPt + offPtY
		n3 := uintptr(unsafe.Pointer(arr)) + 3*szPt
		e0 := (*pt)(unsafe.Pointer(arr))
		x0 := (*int64)(unsafe.Pointer(arr))
		runtime.GC()
		*(*int64)(unsafe.Pointer(n3)) = 99
		fmt.Println("04", *(*int64)(unsafe.Pointer(n2)), arr[3].x, e0.y, *x0, (*int64)(unsafe.Pointer(n2)) == &arr[2].y)
		runtime.KeepAlive(e0)
		runtime.KeepAlive(x0)
	})
	try("05 the field's own pointer is the latest, and the number is the struct's", func() {
		o := mk(500)
		nB := uintptr(unsafe.Pointer(o)) + offB
		nY := uintptr(unsafe.Pointer(o)) + offIn + offY
		pin := &o.in
		py := &o.in.y
		pa := &o.a
		_ = uintptr(unsafe.Pointer(pin))
		_ = uintptr(unsafe.Pointer(py))
		_ = uintptr(unsafe.Pointer(pa))
		runtime.GC()
		fmt.Println("05", *(*string)(unsafe.Pointer(nB)), *(*int32)(unsafe.Pointer(nY)), (*int32)(unsafe.Pointer(nY)) == py, uintptr(unsafe.Pointer(py)) == nY, uintptr(unsafe.Pointer(pa)) == uintptr(unsafe.Pointer(o)))
		runtime.KeepAlive(pin)
	})
	try("06 two structs, each with a live view, numbers crossed in time", func() {
		a, b := mk(600), mk(700)
		na := uintptr(unsafe.Pointer(a)) + offIn + offY
		nb := uintptr(unsafe.Pointer(b)) + offIn + offY
		va := (*view)(unsafe.Pointer(a))
		vb := (*int64)(unsafe.Pointer(b))
		runtime.GC()
		*(*int32)(unsafe.Pointer(nb)) = 1
		*(*int32)(unsafe.Pointer(na)) = 2
		fmt.Println("06", a.in.y, b.in.y, va.in.y, *vb, nb-na != 0)
		runtime.KeepAlive(va)
		runtime.KeepAlive(vb)
	})
	try("07 a thousand views made and dropped between the number and its use", func() {
		o := mk(800)
		wrong := 0
		for i := 0; i < 1000; i++ {
			n := uintptr(unsafe.Pointer(o)) + offIn + offY
			for j := 0; j < 3; j++ {
				v := (*view)(unsafe.Pointer(o))
				_ = v.a
			}
			if i%100 == 0 {
				runtime.GC()
			}
			if *(*int32)(unsafe.Pointer(n)) != 802 {
				wrong++
			}
		}
		fmt.Println("07 wrong", wrong)
		runtime.KeepAlive(o)
	})
}
