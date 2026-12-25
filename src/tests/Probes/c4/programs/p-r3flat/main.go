package main

import (
	"fmt"
	"unsafe"
)

type up = unsafe.Pointer

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

func main() {
	m := [2][3]float32{{1, 2, 3}, {4, 5, 6}}
	try("h1", func() { v := (*[6]float32)(up(&m[0][0])); fmt.Println("h1", *v) })
	try("h2", func() { v := (*[6]float32)(up(&m[0][0])); fmt.Println("h2", v[4]) })
	try("h3", func() { fmt.Println("h3", (*[6]float32)(up(&m[0][0]))[:]) })
	try("h4", func() { fmt.Println("h4", unsafe.Slice(&m[0][0], 6)) })
	try("h5", func() { fmt.Println("h5", *(*[6]float32)(up(&m[0][0]))) })
	try("h6", func() { fmt.Println("h6", *(*[6]float32)(up(&m))) })
	try("h7", func() { v := (*[2]float32)(up(&m[1][1])); fmt.Println("h7", *v) })
	try("h8", func() { c := [3][2]int32{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][2]int32)(up(&c[1])); fmt.Println("h8", *v) })
	try("h9", func() { c := [3]int32{1, 2, 3}; v := (*[1 << 10]int32)(up(&c)); v[2] = 8; fmt.Println("h9", c, v[:3:3]) })
	try("i1", func() { var i any = (*[16]byte)(nil); _, bad := i.(*[32]byte); fmt.Println("i1", bad) })
	try("i2", func() { a := [16]byte{}; var i any = &a; _, bad := i.(*[32]byte); fmt.Println("i2", bad) })
	try("i3", func() { a := [32]byte{}; var i any = (*[16]byte)(up(&a[0])); _, bad := i.(*[32]byte); fmt.Println("i3", bad) })
	try("i4", func() { type H [32]byte; a := H{}; var i any = (*[32]byte)(&a); _, ok := i.(*[32]byte); _, bad := i.(*[16]byte); fmt.Println("i4", ok, bad) })
}
