package main

import "fmt"

func main() {
	x, k := 1, 0
	get := func() int { return x }
	next := func() int { k++; return k }
	x, y := next(), get()
	fmt.Println(x, y)
	p := &x
	x, z := next(), *p
	fmt.Println(x, z)
	var a [2]int
	q := &a[0]
	a[0], a[1] = 7, *q
	fmt.Println(a)
}
