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
	m := [2][4]uint16{{1, 2, 3, 4}, {5, 6, 7, 8}}
	s := [][4]uint16{{1, 2, 3, 4}, {5, 6, 7, 8}}
	i, n := 1, 3
	try("a1", func() { fmt.Println("a1", (*[1 << 16]uint16)(up(&m[i][0]))[:n:n]) })
	try("a2", func() { fmt.Println("a2", (*[1 << 16]uint16)(up(&s[i][0]))[:n:n]) })
	try("a3", func() { fmt.Println("a3", (*[1 << 16]uint16)(up(&s[i][1]))[:n]) })
	try("a4", func() { p := (*[1 << 16]uint16)(up(&m[i][0])); fmt.Println("a4", p[:n:n], p[2]) })
	try("a5", func() { p := (*[1 << 16]uint16)(up(&s[0][0])); fmt.Println("a5", p[:n:n], p[2]) })
	try("a6", func() { p := (*[8]uint16)(up(&m[0][0])); fmt.Println("a6", p[6]) })
	try("a7", func() { p := (*[8]uint16)(up(&s[0][0])); fmt.Println("a7", len(p[:])) })
	try("a8", func() { fmt.Println("a8", (*[8]uint16)(up(&m[0][0]))[:6]) })
	try("a9", func() { fmt.Println("a9", (*[8]uint16)(up(&m[0][0]))[:n]) })
	try("a10", func() { fmt.Println("a10", (*[8]uint16)(up(&m[0][0]))[2]) })
	try("a11", func() { p := (*[8]uint16)(up(&m[0])); fmt.Println("a11", len(p[:])) })
	try("a12", func() { p := (*[1 << 16]uint16)(up(&s[0])); fmt.Println("a12", p[:n:n]) })
	try("a13", func() { p := (*[1 << 16]uint16)(up(&m)); fmt.Println("a13", p[:n:n]) })
}
