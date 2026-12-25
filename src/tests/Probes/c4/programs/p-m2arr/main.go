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

type R struct{ A [3][2]byte }

func main() {
	try("a", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("a", v[0], len(v[0]), len(v), *v) })
	try("a1", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("a1", v[1]) })
	try("a2", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("a2", v[0][1]) })
	try("a3", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("a3", v[1][0]) })
	try("a4", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k)); fmt.Println("a4", v[0][2]) })
	try("b", func() { k := [2][4]byte{{1, 2, 3, 4}}; v := (*[2][3]byte)(up(&k)); fmt.Println("b", v[0], v[1]) })
	try("b1", func() { k := [2][4]byte{{1, 2, 3, 4}, {5}}; v := (*[2][3]byte)(up(&k)); fmt.Println("b1", v[1][0], len(v[1])) })
	try("b2", func() { k := [4][2]byte{{1, 2}, {3, 4}, {5}}; v := (*[3][2]byte)(up(&k)); fmt.Println("b2", v[1], len(*v), *v) })
	try("b3", func() { k := &[2][2][3]byte{{{1, 2, 3}}}; v := (*[2][4]byte)(up(k)); fmt.Println("b3", v[0], *v) })
	try("c", func() { k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}; v := (*[2][3]int8)(up(&k)); fmt.Println("c", v[1]) })
	try("d", func() { k := [][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]byte)(up(&k[0])); fmt.Println("d", v[0], *v) })
	try("e", func() { r := R{[3][2]byte{{1, 2}, {3, 4}, {5, 6}}}; v := (*[2][3]byte)(up(&r.A)); fmt.Println("e", v[0], *v) })
	try("f", func() { k := [6]byte{1, 2, 3, 4, 5, 6}; v := (*[2][3]byte)(up(&k)); fmt.Println("f", v[1], *v) })
	try("g", func() { k := [3][2]byte{{1, 2}, {3, 4}, {5, 6}}; v := (*[6]byte)(up(&k)); fmt.Println("g", v[3], *v) })
	try("h", func() { k := [][4]byte{{1, 2, 3, 4}, {5}}; v := *(*[]struct{ K [4]byte })(up(&k)); v[1].K[0] = 9; fmt.Println("h", v[0].K, k) })
	try("i", func() { k := [][4]byte{{1, 2, 3, 4}, {5}}; v := *(*[]struct{ K [3]byte })(up(&k)); fmt.Println("i", v[0].K, len(v[0].K)) })
	try("j", func() { k := [3][2]int32{{1, 2}, {3, 4}, {5, 6}}; v := (*[2][3]int32)(up(&k)); s := 0; for _, r := range v { for _, x := range r { s += int(x) } }; fmt.Println("j", s) })
}
