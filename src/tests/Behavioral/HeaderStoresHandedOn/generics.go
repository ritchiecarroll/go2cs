package main

import (
	"fmt"
	"go2cs/HeaderStoresHandedOn/generic"
	"reflect"
	"unsafe"
)

type Enum int32
type msg struct {
	e    *Enum
	name string
}
type sliceHeader struct {
	Data     unsafe.Pointer
	Len, Cap int
}

func set[T any](p *T, v T) { *p = v }

func over[P ~**int32](p P, v *int32) { *p = v }

type pointerTo[T any] interface{ *T }

func through[P pointerTo[T], T any](p P, v T) { *p = v }

// own stores a pointer parameter, of a type parameter that stands for the pointer, into the variable another one is.
func own[P *[3]int](p, o P) int {
	pp := &p
	*pp = o
	return p[0]
}

func field(m *msg) **int32 { return (**int32)(unsafe.Pointer(m)) }

// Stores that generic code makes through a pointer that views a variable of another type: a *Enum read as a *int32, a
// slice read as its header.
func generics() {
	try := func(name string, f func(vp **int32, n *int32)) {
		x := Enum(1)
		m := msg{e: &x, name: "m"}
		n := int32(7)
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(name, "panic", r)
				}
			}()
			f(field(&m), &n)
		}()
		if m.e == nil {
			fmt.Println(name, "nil", x)
			return
		}
		fmt.Println(name, *m.e, x)
	}
	try("own", func(vp **int32, n *int32) { set(vp, n) })
	try("own pointer", func(vp **int32, n *int32) { over(vp, n) })
	try("pointer constraint", func(vp **int32, n *int32) { through(vp, n) })
	try("set", func(vp **int32, n *int32) { generic.Set(vp, n) })
	try("set if", func(vp **int32, n *int32) { fmt.Println(*generic.SetIf(vp, n, true)) })
	try("swap", func(vp **int32, n *int32) { generic.Swap(vp, &n); fmt.Println(*n) })
	try("zero", func(vp **int32, n *int32) { generic.Zero(vp) })
	try("holder", func(vp **int32, n *int32) { generic.Holder[*int32]{P: vp}.Set(n) })
	try("holder pointer", func(vp **int32, n *int32) { h := generic.Holder[*int32]{P: vp}; h.Put(n) })
	try("each", func(vp **int32, n *int32) { generic.Each([]**int32{vp}, n) })
	try("later", func(vp **int32, n *int32) { generic.Later(vp, n)() })
	try("slot", func(vp **int32, n *int32) { fmt.Println(generic.Slot(vp, n)) })
	try("ptr", func(vp **int32, n *int32) { generic.Ptr(vp, n) })
	try("cloned", func(vp **int32, n *int32) { generic.Cloned(vp, &n) })

	b, c := []byte("hello"), []byte("bye")
	generic.Set((*sliceHeader)(unsafe.Pointer(&b)), *(*sliceHeader)(unsafe.Pointer(&c)))
	fmt.Println(string(b))
	b = []byte("hello")
	h := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	o := *h
	o.Len = 2
	generic.Set(h, o)
	fmt.Println(string(b))

	k, f := 1, 2.5
	generic.Add(&k, 2)
	generic.Add(&f, 2)
	arr, brr := [3]int{1, 2, 3}, [3]int{4, 5, 6}
	generic.Set(&arr, brr)
	brr[0] = 9
	fmt.Println(k, f, arr)
	generic.Swap(&arr, &brr)
	s, t := "a", "b"
	generic.Swap(&s, &t)
	var i any = 1
	generic.Set(&i, any("x"))
	generic.Zero(&t)
	fmt.Println(arr, brr, s, t == "", i)
	var e error
	generic.Set(&e, fmt.Errorf("e"))
	var sl []int
	generic.Set(&sl, []int{1})
	generic.Zero(&sl)
	fmt.Println(e, sl == nil)
	fmt.Println(own(&arr, &brr), arr, brr)
}
