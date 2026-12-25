package main

import "fmt"

type P struct{ X int }

func (p P) Get() int { return p.X }

type G interface{ Get() int }

func main() {
	p := P{1}
	var i interface{} = p
	var g G = p
	p.X = 2
	fmt.Println(i, g.Get(), p)
	a := [2]int{1, 2}
	var j any = a
	a[0] = 9
	fmt.Println(j, a)
	k := j.([2]int)
	k[1] = 7
	fmt.Println(j, k)
	pp := &P{5}
	var h G = pp
	pp.X = 6
	fmt.Println(h.Get())
}
