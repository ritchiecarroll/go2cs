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
	
}
type obj struct{ n int }

func (t *obj) A() string { return fmt.Sprint("a", t.n) }
func (t *obj) B() int    { return t.n }
func (t *obj) C() int    { return t.n }

type holder[S narrow] struct{ v S }

func (h holder[S]) Say() string { return h.v.A() }

func say[S narrow](v S) string { return v.A() + holder[S]{v}.Say() }

func main() {
	var n narrow = &obj{4}
	fmt.Println(n.A(), say[narrow](n))
	fmt.Println(say(&obj{3}))
}
