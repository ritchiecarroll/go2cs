package main

import (
	"fmt"
	"unsafe"
)

type F struct{ A, B bool }
type In struct{ Promoted, Q int }
type E struct{ In }
type A2 [2]int
type P struct{ A, B int }

func try(n string, fn func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	fn()
}

func main() {
	f := &F{true, true}
	e := &E{In{1, 2}}
	ps := []P{{1, 2}}
	p := &P{1, 2}
	try("bool", func() { fmt.Println("bool", (*[2]bool)(unsafe.Pointer(&f.A))[1]) })
	try("prom", func() { fmt.Println("prom", (*[2]int)(unsafe.Pointer(&e.Promoted))[1]) })
	try("sl", func() { fmt.Println("sl", (*[2]int)(unsafe.Pointer(&ps[0].A))[1]) })
	try("a2", func() { fmt.Println("a2", (*A2)(unsafe.Pointer(&p.A))[1]) })
	try("whole", func() { fmt.Println("whole", (*[2]int)(unsafe.Pointer(p))[1]) })
	try("past", func() { fmt.Println("past", len((*[2]int)(unsafe.Pointer(&p.A)))) })
}
