package main

import "fmt"

type one interface {
	A() string
	B() int
}
type two interface {
	A() string
	C() int
}
type narrow interface {
	one
	two
	A() string
}
type obj struct{ n int }

func (t *obj) A() string { return fmt.Sprint("a", t.n) }
func (t *obj) B() int    { return t.n }
func (t *obj) C() int    { return t.n }

type holder[S narrow] struct{ v S }

func (h holder[S]) Say() string { return h.v.A() }

func main() { fmt.Println(holder[*obj]{&obj{3}}.Say()) }
