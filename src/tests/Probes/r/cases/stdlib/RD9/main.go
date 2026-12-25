// Reinterprets that read a defined pointer's storage as its underlying pointer without naming the defined pointer
// as the source pointee: through a one-field holder, through an intermediate word view, and through reflect.NewAt.
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type PT *int

type H struct{ p PT }

type HH struct{ h H }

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
	arm("holder read", func() string {
		h := H{&n}
		q := (**int)(unsafe.Pointer(&h))
		return fmt.Sprint(**q)
	})
	arm("holder write", func() string {
		h := H{&n}
		q := (**int)(unsafe.Pointer(&h))
		*q = &m
		return fmt.Sprint(*h.p)
	})
	arm("nested holder", func() string {
		hh := HH{H{&n}}
		q := (**int)(unsafe.Pointer(&hh))
		r := **q
		*q = &m
		return fmt.Sprint(r, *hh.h.p)
	})
	arm("word view", func() string {
		pt := PT(&n)
		w := (*uintptr)(unsafe.Pointer(&pt))
		q := (**int)(unsafe.Pointer(w))
		r := **q
		*q = &m
		return fmt.Sprint(r, *pt)
	})
	arm("reflect NewAt", func() string {
		pt := PT(&n)
		v := reflect.NewAt(reflect.TypeOf((*int)(nil)), unsafe.Pointer(&pt))
		r := v.Elem().Elem().Int()
		v.Elem().Set(reflect.ValueOf(&m))
		return fmt.Sprint(r, *pt)
	})
	arm("reflect NewAt holder", func() string {
		h := H{&n}
		v := reflect.NewAt(reflect.TypeOf((*int)(nil)), unsafe.Pointer(&h))
		r := v.Elem().Elem().Int()
		v.Elem().Set(reflect.ValueOf(&m))
		return fmt.Sprint(r, *h.p)
	})
}
