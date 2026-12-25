package main

import (
	"fmt"

	"github.com/puzpuzpuz/xsync/v3"
)

type key struct{ a, b int }

func try(name string, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("RESULT", name, "panic")
		}
	}()
	fmt.Println("RESULT", name, f())
}

func main() {
	try("int", func() int {
		m := xsync.NewMapOf[int, int]()
		m.Store(7, 1)
		v, _ := m.Load(7)
		return v
	})
	try("string", func() int {
		m := xsync.NewMapOf[string, int]()
		m.Store("x", 2)
		v, _ := m.Load("x")
		return v
	})
	try("struct", func() int {
		m := xsync.NewMapOf[key, int]()
		m.Store(key{1, 2}, 3)
		v, _ := m.Load(key{1, 2})
		return v
	})
	try("iface", func() int {
		m := xsync.NewMapOf[fmt.Stringer, int]()
		m.Store(nil, 4)
		v, _ := m.Load(nil)
		return v
	})
}
