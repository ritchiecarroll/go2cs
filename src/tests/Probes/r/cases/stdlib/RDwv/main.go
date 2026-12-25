// The reviewer's RD9 "word view" arm (a pointer slot read as *uintptr, then that word's storage as **int), over a
// defined pointer PT, over a plain *int as the control, and over a one-field holder of a PT.
package main

import (
	"fmt"
	"unsafe"
)

type PT *int

type holder struct{ p PT }

func arm(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n, m := 7, 8
	arm("word view PT", func() string {
		pt := PT(&n)
		w := (*uintptr)(unsafe.Pointer(&pt))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *pt)
	})
	arm("word view *int", func() string {
		ip := &n
		w := (*uintptr)(unsafe.Pointer(&ip))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *ip)
	})
	arm("word view holder", func() string {
		h := holder{&n}
		w := (*uintptr)(unsafe.Pointer(&h))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *h.p)
	})
	arm("word value *int", func() string {
		ip := &n
		w := *(*uintptr)(unsafe.Pointer(&ip))
		return fmt.Sprint(w == uintptr(unsafe.Pointer(&n)))
	})
	arm("word value PT", func() string {
		pt := PT(&n)
		w := *(*uintptr)(unsafe.Pointer(&pt))
		return fmt.Sprint(w == uintptr(unsafe.Pointer(&n)))
	})
}
