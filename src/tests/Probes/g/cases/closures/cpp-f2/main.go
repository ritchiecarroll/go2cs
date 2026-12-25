package main

import "fmt"

type NF func() int

func (f *NF) Wrap() {
	old := *f
	*f = func() int { return old() + 100 }
}

func (f NF) Peek() int { return f() }

type NC chan int

func (c *NC) Swap() { *c = make(NC, 5) }

func viaParam(f NF) int { f.Wrap(); return f() }

func main() {
	var f NF = func() int { return 1 }
	f.Wrap()
	fmt.Println(f(), f.Peek())
	w := f.Wrap
	w()
	fmt.Println(f())
	p := &f
	p.Wrap()
	fmt.Println((*p)(), viaParam(func() int { return 7 }))
	c := make(NC, 1)
	c.Swap()
	fmt.Println(cap(c))
}
