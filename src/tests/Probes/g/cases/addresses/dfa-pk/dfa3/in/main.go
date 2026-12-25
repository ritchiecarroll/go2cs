package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() { c.n++ }

type V struct{ c C }

type T struct {
	Value V
	c     C
}

func (r *T) m()  { p := &(*(r)).c; p.Inc() }
func (r *T) m2() { p := &(*r).Value.c; p.Inc() }

func main() {
	t := &T{}
	t.m()
	t.m2()
	fmt.Println(t.c.n, t.Value.c.n)
}
