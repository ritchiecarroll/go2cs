package main

import "fmt"

type base [4]uint64
type one base
type two one

func main() {
	a := new(base)
	a[:][1] = 5
	b := new(one)
	b[:][2] = 6
	c := new(two)
	c[:][3] = 7
	var d two
	d[:][0] = 8
	s := c[:]
	s[0] = 9
	t := c[1:3]
	t[0] = 10
	n := 2
	u := a[n:]
	u[1] = 11
	w := c[:2:3]
	w[1] = 12
	x := d[1:2:4]
	x[0] = 13
	fmt.Println(a[1], b[2], c[3], d[0], len(s), c[0], c[1], a[3], cap(w), c[1], d[1], cap(x))
}
