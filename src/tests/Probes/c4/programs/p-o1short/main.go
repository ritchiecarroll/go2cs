package main

import (
	"fmt"
	"unsafe"
)

func try(n string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC", r) } }()
	f()
}

type S struct {
	A [32]byte
	N int
}

func sum(a *[16]byte) (s int) { for _, x := range a { s += int(x) }; return }
func val(a [16]byte) (s int)  { for _, x := range a { s += int(x) }; return }

func main() {
	var k [32]byte
	for i := range k { k[i] = byte(i) }
	hi := func() *[16]byte { return (*[16]byte)(unsafe.Pointer(&k)) }
	try("len", func() { v := (*[16]byte)(unsafe.Pointer(&k)); fmt.Println("len", len(v), len(*v), len(v[:]), cap(v[:])) })
	try("copy", func() { v := (*[16]byte)(unsafe.Pointer(&k)); c := *v; fmt.Println("copy", len(c), c) })
	try("range", func() { v := (*[16]byte)(unsafe.Pointer(&k)); n := 0; for range v { n++ }; m := 0; for _, x := range *v { m += int(x) }; fmt.Println("range", n, m) })
	try("deref", func() { c := *(*[16]byte)(unsafe.Pointer(&k)); n := 0; for range c { n++ }; fmt.Println("deref", n, c == [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}) })
	try("sum", func() { fmt.Println("sum", sum((*[16]byte)(unsafe.Pointer(&k))), sum(hi())) })
	try("val", func() { fmt.Println("val", val(*(*[16]byte)(unsafe.Pointer(&k)))) })
	try("store", func() { v := (*[16]byte)(unsafe.Pointer(&k)); *v = [16]byte{99}; fmt.Println("store", k) })
	try("idx", func() { v := (*[16]byte)(unsafe.Pointer(&k)); i := 20; fmt.Println("idx", v[i]) })
	try("elem", func() { v := (*[16]byte)(unsafe.Pointer(&k[0])); c := *v; fmt.Println("elem", len(c), c) })
	try("elem16", func() { v := (*[16]byte)(unsafe.Pointer(&k[16])); c := *v; fmt.Println("elem16", len(c), c) })
	try("slice", func() { s := k[:]; v := (*[16]byte)(s); c := *v; fmt.Println("slice", len(c), c, [4]byte(s)) })
	try("field", func() { x := S{A: k}; v := (*[16]byte)(unsafe.Pointer(&x.A)); c := *v; fmt.Println("field", len(c), c) })
	try("struct", func() { x := &S{A: k}; v := (*[16]byte)(unsafe.Pointer(x)); c := *v; fmt.Println("struct", len(c), c) })
	try("map", func() { m := map[[16]byte]int{}; m[*(*[16]byte)(unsafe.Pointer(&k))] = 1; for q := range m { fmt.Println("map", len(q), q) } })
	try("longer", func() { var s [16]byte; b := make([]byte, 32); copy(s[:], b); v := (*[8]uint32)(unsafe.Pointer(&k)); w := (*[4]uint32)(unsafe.Pointer(&k)); fmt.Println("longer", *v, *w, len(*w)) })
	try("str", func() { a := [3]string{"a", "b", "c"}; v := (*[2]string)(unsafe.Pointer(&a)); c := *v; fmt.Println("str", len(c), c) })
}
