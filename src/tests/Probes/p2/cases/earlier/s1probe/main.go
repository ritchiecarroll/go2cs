package main

import "fmt"

type A struct{ Arr [2]int }

func (a A) First() int { return a.Arr[0] }

type E struct{ A }

type F interface{ First() int }

func take(f F) int { return f.First() }

func ret(a A) F { return a }

func main() {
	var j any = [2]int{1, 2}
	k := j.([2]int)
	k2, ok := j.([2]int)
	switch v := j.(type) {
	case [2]int:
		_ = v
	}
	a := A{[2]int{1, 2}}
	f := a.First
	e := E{a}
	g := e.First
	pa := &a
	h := pa.First
	var fi F = a
	take(a)
	_ = []F{a}
	defer fmt.Println(a.Arr)
	defer a.First()
	c := make(chan [2]int, 1)
	c <- a.Arr
	x := <-c
	fmt.Println(k, k2, ok, f(), g(), h(), fi, x, ret(a))
}
