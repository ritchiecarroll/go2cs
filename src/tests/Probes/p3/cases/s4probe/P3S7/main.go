package main

import "fmt"

type cell struct{ x int }

func (c *cell) inc() { c.x++ }

// The Known issues workaround: copy the parameter into a variable of the plain pointer type.
func elemIndexAddrW[P *[3]int](p P, i int) int {
	var a *[3]int = p
	q := &a[1]
	*q = 41
	r := &a[i]
	*r += 1
	return a[1] + a[i]
}

func elemFieldAddrW[P *[2]cell](p P) int {
	var a *[2]cell = p
	q := &a[1].x
	*q = 7
	c := &a[0]
	c.inc()
	return a[1].x + a[0].x
}

// The entry's own failing forms, for the base reading.
func elemIndexAddrExact[P *[3]int](p P, i int) int {
	q := &p[1]
	*q = 41
	r := &p[i]
	*r += 1
	return p[1] + p[i]
}

func elemFieldAddrExact[P *[2]cell](p P) int {
	q := &p[1].x
	*q = 7
	c := &p[0]
	c.inc()
	return p[1].x + p[0].x
}

func main() {
	ka, kc := [3]int{1, 2, 3}, [2]cell{{1}, {2}}
	fmt.Println(elemIndexAddrW(&ka, 2), ka, elemFieldAddrW(&kc), kc)
	ja, jc := [3]int{1, 2, 3}, [2]cell{{1}, {2}}
	fmt.Println(elemIndexAddrExact(&ja, 2), ja, elemFieldAddrExact(&jc), jc)
}
