package main

import "fmt"

type holder struct {
	a, b A8
}

func bpaDeref(bpa BPA) A8 { return *(*A8)(bpa) }

func derefProbe() {
	var x A8
	x[2] = 5
	var bpa BPA = &x
	w := *(*A8)(bpa)
	w[2] = 9
	w[3] = 7
	fmt.Println("deref:", x[2], x[3], w[2], w[3])

	v := bpaDeref(&x)
	v[1] = 1
	fmt.Println("deref fn:", x[1], v[1], v[2])

	var h holder
	h.b[4] = 6
	var fp BPA = &h.b
	f := *(*A8)(fp)
	f[4] = 8
	fmt.Println("deref field:", h.b[4], f[4], h.a[4])

	s := make([]A8, 3)
	s[1][0] = 3
	var ep BPA = &s[1]
	e := *(*A8)(ep)
	e[0] = 4
	fmt.Println("deref elem:", s[1][0], e[0], s[0][0], s[2][0])

	*(*A8)(bpa) = A8{1, 2}
	fmt.Println("store through:", x[0], x[1], x[2])
}
