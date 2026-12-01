package main

import "fmt"

type C struct{ n int }

func (c C) Get() int { return c.n }

type W struct{ *C }
type V struct{ C }
type L2 struct{ W }

func main() {
	w := W{&C{1}}
	c := *w.C
	pv := &V{C{1}}
	c2 := pv.C
	l := L2{w}
	c3 := *l.C
	f := c.Get
	fmt.Println(c, c2, c3, f())
}
