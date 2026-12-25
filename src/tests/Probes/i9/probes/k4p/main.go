package main

import (
	"fmt"
	"unsafe"
)

type K3 struct{ K [3]byte }
type K4 struct{ K [4]byte }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "panic:", r)
		}
	}()
	f()
}

func main() {
	k3 := K3{K: [3]byte{1, 2, 3}}
	v := (*K4)(unsafe.Pointer(&k3))
	try("print", func() { fmt.Println("print", v.K) })
	try("slice len", func() { fmt.Println("slice len", len(v.K[:])) })
	try("index 3", func() { i := 3; fmt.Println("index 3", v.K[i]) })
	try("copy", func() { a := v.K; fmt.Println("copy", len(a[:]), a) })
	try("range idx", func() {
		n := 0
		for i := range v.K[:] {
			n = i + 1
		}
		fmt.Println("range idx", n)
	})
	try("value", func() { w := *v; fmt.Println("value", w.K) })
}
