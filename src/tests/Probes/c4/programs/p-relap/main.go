package main

import (
	"fmt"
	"unsafe"
)

func try(n string, f func() any) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "panic") } }()
	fmt.Println(n, f())
}
func nm(v any) bool { _, ok := v.([][][2]int); return ok }
func main() {
	try("strings", func() any { s := [3]string{"a", "b", "c"}; p := (*[2]string)(unsafe.Pointer(&s)); return fmt.Sprint(any(p) == any(&s), len(p[:])) })
	try("arrays", func() any { g := [2][4]int{}; p := (*[1][4]int)(unsafe.Pointer(&g)); return any(p) == any(&g) })
	try("closed chan", func() any { c := make(chan [3]int); close(c); _, ok := any(<-c).([2]int); return ok })
	try("nested nil", func() any { return nm([][][3]int{nil}) })
	try("nil ptr", func() any { var p *[3]int; _, ok := any(p).(*[2]int); return ok })
	try("nil slice", func() any { var p [][3]int; _, ok := any(p).([][2]int); return ok })
	try("K4", func() any { type K4 struct{ K [4]byte }; a := [][4]byte{{1, 2, 3, 4}}; k := *(*[]K4)(unsafe.Pointer(&a)); return k[0].K[1] })
	try("nil pointee", func() any { p := (*[2]string)(unsafe.Pointer(nil)); return len(p) })
}
