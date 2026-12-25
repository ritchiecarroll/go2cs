package main

import "fmt"

type point struct{ x, y int }

type box struct{ cells [2]int }

func arr(v [2]int) (*[2]int, [2]int) {
	p := new([2]int)
	*p = v
	v[0] = 9
	return p, v
}

func ptr[T any](v T) *T {
	p := new(T)
	*p = v
	return p
}

func main() {
	p, v := arr([2]int{1, 2})
	fmt.Println(*p, v)
	a := [2]int{1, 2}
	q := new([2]int)
	*q = a
	a[0] = 9
	fmt.Println(*q, a)
	b := box{[2]int{1, 2}}
	r := new(box)
	*r = b
	b.cells[0] = 9
	fmt.Println(r.cells, b.cells)
	s := ptr(a)
	a[1] = 7
	fmt.Println(*s, a)
	c := point{1, 2}
	t := new(point)
	*t = c
	c.x = 9
	fmt.Println(*t, c)
}
