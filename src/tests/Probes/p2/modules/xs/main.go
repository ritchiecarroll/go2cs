package main

import (
	"fmt"

	"github.com/puzpuzpuz/xsync/v3"
)

type key struct {
	a int
	b string
}

func main() {
	defer more()
	m := xsync.NewMapOf[string, int]()
	for i := range 200 {
		m.Store(fmt.Sprint("k", i), i)
	}
	v, ok := m.Load("k7")
	fmt.Println(v, ok, m.Size())
	m.Delete("k7")
	_, ok = m.Load("k7")
	fmt.Println(ok, m.Size())
	sum := 0
	m.Range(func(_ string, v int) bool { sum += v; return true })
	fmt.Println(sum)
	k := xsync.NewMapOf[key, []int]()
	k.Store(key{1, "a"}, []int{1})
	fmt.Println(k.LoadOrStore(key{1, "a"}, nil))
	n := xsync.NewMap()
	n.Store("x", 1)
	fmt.Println(n.Load("x"))
	c := xsync.NewCounter()
	c.Add(5)
	fmt.Println(c.Value())
}
