package main

import "fmt"
import "sync"

type conn struct{ id int }

func (c *conn) Close() error { return nil }

type closer interface{ Close() error }

func main() {
	var m sync.Map
	c := &conn{1}
	m.Store(c, 1)
	var i closer = c
	_, ok := m.Load(i)
	fmt.Println(ok)
	m.Delete(i)
	n := 0
	m.Range(func(k, v any) bool { n++; return true })
	fmt.Println(n)
}
