package main

import (
	"fmt"
	"unsafe"
)

type words struct{ lo, hi uint64 }
type D struct {
	a [32]byte
	w words
}

func (d *D) view() *[2]uint64  { return (*[2]uint64)(unsafe.Pointer(&d.a)) }
func (d *D) viewW() *[2]uint64 { return (*[2]uint64)(unsafe.Pointer(&d.w)) }
func f(a *[2]uint64) uint64    { a[0]++; s := uint64(0); for _, v := range a { s += v }; return s }
func g(a *[2]uint64) uint64    { c := *a; c[1] = 7; return c[1] }
func h(a *[2]uint64) *uint64   { return &(*a)[1] }

type T struct{}

func (T) M(a *[2]uint64) uint64 { return a[0] }

type I interface{ M(a *[2]uint64) uint64 }
type H struct{ p *[2]uint64 }

func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	fn()
}

func main() {
	d := &D{w: words{3, 4}}
	d.a[0], d.a[8] = 1, 2
	try("direct", func() { fmt.Println("direct", f((*[2]uint64)(unsafe.Pointer(&d.a))), d.a[0]) })
	try("directW", func() { fmt.Println("directW", f((*[2]uint64)(unsafe.Pointer(&d.w))), d.w) })
	try("var", func() { v := (*[2]uint64)(unsafe.Pointer(&d.a)); fmt.Println("var", f(v)) })
	try("ret", func() { fmt.Println("ret", f(d.view())) })
	try("retW", func() { fmt.Println("retW", f(d.viewW())) })
	try("retvar", func() { v := d.view(); fmt.Println("retvar", f(v)) })
	try("copy", func() { fmt.Println("copy", g((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("elem", func() { fmt.Println("elem", *h((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("fv", func() { ff := f; fmt.Println("fv", ff((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("mv", func() { m := T{}.M; fmt.Println("mv", m((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("if", func() { var i I = T{}; fmt.Println("if", i.M((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("fld", func() { x := H{(*[2]uint64)(unsafe.Pointer(&d.a))}; fmt.Println("fld", f(x.p)) })
	try("wk", func() { p := (*[2]uint64)(unsafe.Pointer(&d.a)); v := *p; f(&v); *p = v; fmt.Println("wk", d.a[0]) })
}
