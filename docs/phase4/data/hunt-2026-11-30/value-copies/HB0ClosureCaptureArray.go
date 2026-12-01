package main

import "fmt"

type S struct{ A [2]int }

func main() {
	a := [2]int{1, 2}
	f := func() [2]int { return a }
	a[0] = 9
	fmt.Println(f())
	s := S{[2]int{1, 2}}
	g := func() { s.A[1] = 8 }
	g()
	fmt.Println(s)
	var fs []func() [2]int
	for _, v := range [][2]int{{1, 1}, {2, 2}} {
		fs = append(fs, func() [2]int { return v })
	}
	for _, h := range fs {
		fmt.Println(h())
	}
	b := [2]int{5, 6}
	k := func(x [2]int) func() [2]int { return func() [2]int { return x } }(b)
	b[0] = 0
	fmt.Println(k(), b)
	c := S{[2]int{3, 4}}
	snap := c
	m := func() S { return snap }
	c.A[0] = 0
	fmt.Println(m(), c)
}
