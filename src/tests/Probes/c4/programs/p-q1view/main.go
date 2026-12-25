package main

import (
	"fmt"
	"q1view/lib"
	"unsafe"
)

type words struct{ lo, hi uint64 }
type D struct {
	a [32]byte
	w words
	s string
}

func (d *D) view() *[2]uint64 { return (*[2]uint64)(unsafe.Pointer(&d.a)) }
func f1(a *[2]uint64) uint64  { return a[1] }
func f2(a *[2]uint64) uint64  { return a[1] }
func f3(a *[2]uint64) uint64  { return a[1] }
func f4(a *[2]uint64) uint64  { return a[1] }
func f5(a *[2]uint64) uint64  { c := a; c[1] = 7; return a[1] }
func f6(a *[2]uint64) uint64  { return a[1] }
func f7(a *[2]uint64) uint64  { s := a[:]; p := &a[1]; return s[1] + *p }
func f8(a *[2]uint64) uint64  { c := *a; c[1] = 7; return a[1] }

type H struct{ p *[2]uint64 }

func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC") } }()
	fn()
}

func main() {
	d := &D{w: words{3, 4}}
	d.a[0], d.a[8] = 1, 2
	try("ret", func() { fmt.Println("ret", f1(d.view())) })
	try("retvar", func() { v := d.view(); fmt.Println("retvar", f2(v)) })
	try("fv", func() { ff := f3; fmt.Println("fv", ff((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("fld", func() { x := H{(*[2]uint64)(unsafe.Pointer(&d.a))}; fmt.Println("fld", f4(x.p)) })
	try("alias", func() { fmt.Println("alias", f5((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("clo", func() { var v *[2]uint64; func() { v = (*[2]uint64)(unsafe.Pointer(&d.a)) }(); fmt.Println("clo", f6(v)) })
	try("refw", func() { fmt.Println("refw", f7((*[2]uint64)(unsafe.Pointer(&d.w)))) })
	try("copy", func() { fmt.Println("copy", f8((*[2]uint64)(unsafe.Pointer(&d.a)))) })
	try("pkg", func() { fmt.Println("pkg", lib.F((*[2]uint64)(unsafe.Pointer(&d.a)))) })
}
