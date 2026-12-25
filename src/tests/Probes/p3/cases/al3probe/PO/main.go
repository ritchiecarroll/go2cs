package main

import "fmt"

type point struct{ x, y int }

func (p point) Sum() int { return p.x + p.y }

type named func(int) int

type MyInt int

func double(v int) int { return v * 2 }
func gen[T any](v T) T { return v }

func conv[T ~int](v int) T { return (T)(v) }

var pkgPoint = point{1, 2}

func main() {
	fs := []func() int{func() int { return 1 }}
	pf := &fs[0]
	var x any = func() int { return 3 }
	ch := make(chan func() int, 1)
	ch <- func() int { return 4 }
	a := (fs[0])()
	b := (*pf)()
	c := (x.(func() int))()
	d := (<-ch)()
	e := (func() int { return 5 })()
	f := (MyInt)(6)
	g := (named)(double)(7)
	h := ([]byte)("hi")
	i := (*point)(&pkgPoint).Sum()
	j := (func(int) int)(double)(8)
	k := (gen[int])(9)
	l := conv[MyInt](10)
	m := (int)(f) + (int)(l)
	n := (any)(m)
	fmt.Println(a, b, c, d, e, f, g, string(h), i, j, k, l, m, n)
}
