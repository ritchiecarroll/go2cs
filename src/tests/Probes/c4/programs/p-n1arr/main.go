package main

import (
	"fmt"
	"unsafe"
)

type up = unsafe.Pointer

func try(n string, f func()) {
	defer func() { if r := recover(); r != nil { fmt.Println(n, "PANIC") } }()
	f()
}

type KA struct{ K [2][3]byte }
type KB struct{ K [2][4]byte }

func main() {
	try("p1", func() { k := &[2][2][3]byte{{{1, 2, 3}, {4, 5, 6}}, {{7, 8, 9}}}; v := (*[2][4]byte)(up(&k[0])); fmt.Println("p1", len(v[0]), *v) })
	try("p1b", func() { k := &[2][2][3]byte{{{1, 2, 3}, {4, 5, 6}}, {{7, 8, 9}}}; v := (*[2][4]byte)(up(&k[0])); fmt.Println("p1b", v[1][0]) })
	try("p2", func() { k := &[2][3][2]byte{{{1, 2}, {3, 4}, {5, 6}}, {{7, 8}}}; v := (*[4][2]byte)(up(&k[0])); fmt.Println("p2", len(*v), *v) })
	try("p2b", func() { k := &[2][3][2]byte{{{1, 2}, {3, 4}, {5, 6}}, {{7, 8}}}; v := (*[4][2]byte)(up(&k[0])); i := 3; fmt.Println("p2b", v[i]) })
	try("p2c", func() { k := &[2][3][2]byte{{{1, 2}, {3, 4}, {5, 6}}, {{7, 8}}}; v := (*[4][2]byte)(up(&k[0])); n := 0; for _, r := range v { n += int(r[0]) }; fmt.Println("p2c", n) })
	try("p3", func() { k := &[2]KA{{[2][3]byte{{1, 2, 3}, {4, 5, 6}}}, {}}; v := (*KB)(up(&k[0])); fmt.Println("p3", v.K[1]) })
	try("p4", func() { k := [2][3]int8{{1, 2, 3}, {4, 5, 6}}; v := (*[2][3]uint8)(up(&k)); fmt.Println("p4", v[1]) })
	try("p5", func() { k := struct{ K [2][3]byte }{[2][3]byte{{1, 2, 3}, {4, 5, 6}}}; v := (*struct{ K [3][2]byte })(up(&k)); fmt.Println("p5", v.K) })
	try("p6", func() { k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}; v := *(*[3][2]byte)(up(&k)); fmt.Println("p6", v) })
	try("p7", func() { k := [2][2]float32{{1, 2}, {3, 4}}; v := (*[1][4]float32)(up(&k)); fmt.Println("p7", v[0]) })
	try("p8", func() { k := [4]float32{1, 2, 3, 4}; v := (*[2]float32)(up(&k)); fmt.Println("p8", *v, len(v)) })
	try("p9", func() { k := [][3]byte{{1, 2, 3}, {4, 5, 6}}; v := *(*[][2]byte)(up(&k)); fmt.Println("p9", v[1], len(v[1])) })
	try("p10", func() { k := [][4]byte{{1, 2, 3, 4}}; type A [4]byte; v := *(*[]A)(up(&k)); fmt.Println("p10", v[0]) })
}
