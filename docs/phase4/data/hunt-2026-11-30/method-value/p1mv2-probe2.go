package main

import "fmt"

type C struct{ n int }

func (c *C) Inc() int { c.n++; return c.n }
func (c C) Get() int  { return c.n }

type W struct{ C }

var pc C

func bump() int { pc.n += 10; return 0 }
func mkw() W    { fmt.Println("mkw"); return W{C{6}} }
func h() int    { fmt.Println("h"); return 0 }

func use(a int, fn func() int) int { fmt.Println("use"); return fn() }

func main() {
	var c C
	fmt.Println("local ident:", use(c.Inc(), c.Get))
	fmt.Println("package ident:", use(bump(), pc.Get))
	a, fn := c.Inc(), c.Get
	fmt.Println("tuple:", a, fn())
	var w W
	fmt.Println("promoted ident:", use(w.Inc(), w.Get))
	fmt.Println("promoted call:", use(h(), mkw().Get))
	fv := mkw().Get
	fmt.Println("bound once:", fv(), fv())
}
