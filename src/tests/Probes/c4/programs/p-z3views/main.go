package main

import (
	"fmt"
	"unsafe"
)

type D struct{ a [4]uint64 }

func (d *D) view() *[2]uint64 { return (*[2]uint64)(unsafe.Pointer(&d.a)) }
func f(a *[2]uint64) uint64   { a[0]++; s := uint64(0); for _, v := range a { s += v }; return s }
func g(a *[2]uint64) uint64   { c := *a; c[1] = 7; return c[1] }
func h(a *[2]uint64) *uint64  { return &(*a)[1] }

func try(n string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fn()
}

func main() {
	d := &D{[4]uint64{1, 2, 3, 4}}
	try("direct", func() { fmt.Println("direct", f((*[2]uint64)(unsafe.Pointer(&d.a))), d.a) })
	try("var", func() { v := (*[2]uint64)(unsafe.Pointer(&d.a)); fmt.Println("var", f(v)) })
	try("ret", func() { fmt.Println("ret", f(d.view())) })
	try("retvar", func() { v := d.view(); fmt.Println("retvar", f(v)) })
	try("copy", func() { fmt.Println("copy", g((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("elem", func() { fmt.Println("elem", *h((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("fv", func() { ff := f; fmt.Println("fv", ff((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("wk", func() { p := (*[2]uint64)(unsafe.Pointer(&d.a)); v := *p; f(&v); *p = v; fmt.Println("wk", d.a) })
}
