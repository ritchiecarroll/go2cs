package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type T struct {
	tag byte
	arr [4]int
	n   int
}

func show(name string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(e), ",", 2)[0])
		}
	}()
	fmt.Println(name, f())
}

func sum(p *[2]int) int { return p[0] + p[1] }

func main() {
	a := [4]int{1, 2, 3, 4}
	s := []int{5, 6, 7, 8}
	makers := []struct {
		name string
		mk   func() *[2]int
	}{
		{"element address", func() *[2]int { return (*[2]int)(unsafe.Pointer(&a[2])) }},
		{"unsafe.Add", func() *[2]int { return (*[2]int)(unsafe.Add(unsafe.Pointer(&a[1]), 8)) }},
		{"rounded up", func() *[2]int { return (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[1])) + 9) &^ 7)) }},
		{"rounded down", func() *[2]int { return (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[3])) - 1) &^ 7)) }},
		{"slice element", func() *[2]int { return (*[2]int)(unsafe.Pointer(&s[2])) }},
		{"slice element rounded", func() *[2]int { return (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&s[1])) + 9) &^ 7)) }},
		{"slice conversion", func() *[2]int { return (*[2]int)(a[2:]) }},
	}
	for _, m := range makers {
		show(m.name+": load", func() string { p := m.mk(); return fmt.Sprint(*p) })
		show(m.name+": index", func() string { p := m.mk(); return fmt.Sprint(p[0], p[1]) })
		show(m.name+": range", func() string {
			p := m.mk()
			t := 0
			for _, v := range p {
				t += v
			}
			return fmt.Sprint(t)
		})
		show(m.name+": slice", func() string { p := m.mk(); return fmt.Sprint(p[:]) })
		show(m.name+": param", func() string { p := m.mk(); return fmt.Sprint(sum(p)) })
		show(m.name+": store", func() string { p := m.mk(); p[1]++; r := fmt.Sprint(a, s); p[1]--; return r })
	}
	// direct, the variable assigned the conversion itself
	show("direct element address", func() string {
		p := (*[2]int)(unsafe.Pointer(&a[2]))
		return fmt.Sprint(*p, p[1], len(p))
	})
	show("direct rounded", func() string {
		p := (*[2]int)(unsafe.Pointer((uintptr(unsafe.Pointer(&a[1])) + 9) &^ 7))
		return fmt.Sprint(*p, p[1], len(p))
	})
	// from an array in a struct to the next field, and back from the field into the array
	t := &T{arr: [4]int{1, 2, 3, 4}, n: 9}
	show("next field by rounding", func() string {
		n := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&t.arr[3])) + 9) &^ 7))
		return fmt.Sprint(n == &t.n, *n)
	})
	show("next field by Add", func() string {
		n := (*int)(unsafe.Add(unsafe.Pointer(&t.arr[3]), 8))
		return fmt.Sprint(n == &t.n, *n)
	})
	show("next field by Offsetof", func() string {
		n := (*int)(unsafe.Add(unsafe.Pointer(t), unsafe.Offsetof(t.n)))
		return fmt.Sprint(n == &t.n, *n)
	})
	show("last element from the field", func() string {
		e := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(&t.n)) - 1) &^ 7))
		return fmt.Sprint(e == &t.arr[3], *e)
	})
	show("first element from the struct", func() string {
		e := (*int)(unsafe.Pointer((uintptr(unsafe.Pointer(t)) + 8) &^ 7))
		return fmt.Sprint(e == &t.arr[0], *e)
	})
	show("the struct is whole", func() string { return fmt.Sprint(*t) })
}
