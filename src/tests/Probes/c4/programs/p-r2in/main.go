package main

import (
	"fmt"
	"unsafe"
)

type up = unsafe.Pointer

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			fmt.Println(n, "PANIC", s)
		}
	}()
	f()
}

type M [2][4]byte
type K3 [3]byte
type K4 [4]byte

func main() {
	k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}
	t := [3][2]string{{"a", "b"}, {"c", "d"}, {"e", "f"}}
	try("a1", func() { v := (*[1][3]byte)(up(&k)); fmt.Println("a1", len(*v), *v, len(v[0])) })
	try("a2", func() { v := (*[2][3]byte)(up(&k)); v[1][0] = 9; fmt.Println("a2", *v, k, v == &k) })
	try("a3", func() { v := (*[3][2]byte)(up(&k)); fmt.Println("a3", v[1]) })
	try("a4", func() { v := *(*[3][2]byte)(up(&k)); fmt.Println("a4", v) })
	try("a5", func() { fmt.Println("a5", (*[3][2]byte)(up(&k))[1]) })
	try("a6", func() { fmt.Println("a6", (*[3][2]byte)(up(&k))[1][1]) })
	try("a7", func() { fmt.Println("a7", len((*[3][2]byte)(up(&k))[:]), (*[3][2]byte)(up(&k))[:][2]) })
	try("a8", func() { *(*[3][2]byte)(up(&k)) = [3][2]byte{{7, 7}}; fmt.Println("a8", k) })
	try("a9", func() { p := up(&k); v := (*[1][6]byte)(p); fmt.Println("a9", v[0]) })
	try("a10", func() { v := (*M)(up(&k)); fmt.Println("a10", len(v), len(v[0])) })
	try("a11", func() { q := [2]K3{{1, 2, 3}, {4, 5, 6}}; v := (*[1]K3)(up(&q)); fmt.Println("a11", len(*v), *v) })
	try("a12", func() { q := [2]K3{{1, 2, 3}, {4, 5, 6}}; v := (*[3][2]byte)(up(&q)); fmt.Println("a12", v[1]) })
	try("b1", func() { v := (*[2][2]string)(up(&t)); fmt.Println("b1", len(*v), *v) })
	try("b2", func() { v := (*[2][3]string)(up(&t)); fmt.Println("b2", *v) })
	try("b3", func() { c := [2][2][3]byte{{{1}}, {{2}}}; v := (*[1][2][3]byte)(up(&c)); fmt.Println("b3", *v) })
	try("b4", func() { c := [2][2][3]byte{{{1}}, {{2}}}; v := (*[2][3][2]byte)(up(&c)); fmt.Println("b4", *v) })
	try("c1", func() { s := [][3]byte{{1, 2, 3}, {4, 5, 6}}; v := *(*[][2]byte)(up(&s)); fmt.Println("c1", v[1]) })
	try("c2", func() { s := [][3]byte{{1, 2, 3}, {4, 5, 6}}; v := *(*[][3]byte)(up(&s)); v[0][0] = 5; fmt.Println("c2", v, s) })
	try("c3", func() { s := [][3]byte{{1, 2, 3}, {4, 5, 6}}; v := (*[2][3]byte)(up(&s[0])); fmt.Println("c3", *v) })
	try("c4", func() { s := [][3]byte{{1, 2, 3}, {4, 5, 6}}; v := (*[3][2]byte)(up(&s[0])); fmt.Println("c4", *v) })
	try("c5", func() { var s [][3]byte; v := *(*[][2]byte)(up(&s)); fmt.Println("c5", v == nil, len(v)) })
	try("d1", func() { var n *[2][3]byte; v := (*[3][2]byte)(up(n)); fmt.Println("d1", v == nil, len(v), len(v[0])) })
	try("d2", func() { b := [6]byte{1, 2, 3, 4, 5, 6}; v := (*[2][3]byte)(up(&b)); fmt.Println("d2", v[1]) })
	try("d3", func() { v := (*[6]byte)(up(&k)); fmt.Println("d3", v[4]) })
}

func init() {
	k := [2][3]byte{{1, 2, 3}, {4, 5, 6}}
	try("e1", func() { fmt.Println("e1", (*[6]byte)(up(&k))[:]) })
	try("e2", func() { fmt.Println("e2", *(*[6]byte)(up(&k))) })
	try("e3", func() { v := (*[2]byte)(up(&k)); v[1] = 8; fmt.Println("e3", v[:], k) })
	try("e4", func() { v := (*[6]byte)(up(&k)); w := (*[2][3]byte)(up(v)); fmt.Println("e4", w == &k, len(w[0])) })
	try("e5", func() { v := (*[3][2]byte)(up(&k)); w := (*[2][3]byte)(up(v)); w[0][0] = 5; fmt.Println("e5", k) })
	try("e6", func() { v := (*[3][2]byte)(up(&k)); fmt.Println("e6", v != nil, len(v), up(v) == up(&k)) })
	try("e7", func() { var z [4][3]byte; v := (*[2][3]byte)(up(&z)); v[1][2] = 7; fmt.Println("e7", len(v[:]), z) })
	try("e8", func() { q := [6]string{"a", "b", "c", "d", "e", "f"}; v := (*[3][2]string)(up(&q)); fmt.Println("e8", *v) })
	try("e9", func() { q := [2]int64{1, 2}; v := (*[2]struct{ p *int })(up(&q)); fmt.Println("e9", len(v)) })
}
