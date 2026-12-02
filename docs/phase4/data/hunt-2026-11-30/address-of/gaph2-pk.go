package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type V struct{ c C }

// A field named Value beside a field the Value field's type also has.
type T struct {
	Value V
	c     C
}

func (r *T) field() { p := &(*(r)).c; p.Inc() }
func (r *T) plain() { p := &(*r).c; p.Inc() }

func main() {
	t := &T{}
	t.field()
	t.plain()
	fmt.Println(t.c.n, t.Value.c.n)
}
