package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type M23 struct{ K [2][3]byte }
type M24 struct{ K [2][4]byte }
type M32 struct{ K [3][2]byte }
type M42 struct{ K [4][2]byte }

type G[T any] struct {
	K T
	N string
}

type A3 [3]byte
type D3 struct {
	K A3
	N string
}
type P3 struct {
	K [3]byte
	N string
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if strings.Contains(s, "index out of range") {
				s = "index out of range"
			} else {
				s = "refused"
			}
			fmt.Println(name, s)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	m := M23{K: [2][3]byte{{1, 2, 3}, {5, 6, 7}}}
	try("multi inner len", func() string { v := (*M24)(unsafe.Pointer(&m)); return fmt.Sprint(len(v.K[0][:])) })
	try("multi [1][0]", func() string { v := (*M24)(unsafe.Pointer(&m)); return fmt.Sprint(v.K[1][0]) })
	n := M32{K: [3][2]byte{{1, 2}, {3, 4}, {5, 6}}}
	try("multi outer len", func() string { v := (*M42)(unsafe.Pointer(&n)); return fmt.Sprint(len(v.K[:])) })
	g := G[[3]byte]{K: [3]byte{1, 2, 3}, N: "x"}
	try("generic len", func() string { v := (*G[[4]byte])(unsafe.Pointer(&g)); return fmt.Sprint(len(v.K[:])) })
	d := D3{K: A3{1, 2, 3}, N: "x"}
	try("defined write", func() string { v := (*P3)(unsafe.Pointer(&d)); v.K[0] = 5; return fmt.Sprint(d.K[0], len(v.K[:])) })
	p := P3{K: [3]byte{1, 2, 3}, N: "x"}
	try("defined read", func() string { v := (*D3)(unsafe.Pointer(&p)); return fmt.Sprint(v.K[2], len(v.K[:])) })
}
