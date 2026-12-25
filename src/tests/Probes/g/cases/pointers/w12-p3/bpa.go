package main

import "fmt"

type BPA *A8

func bpaSlice(bpa BPA) []byte { return (*A8)(bpa)[1:4] }

func bpaWorkaround(bpa BPA) []byte {
	var a *A8 = bpa
	return a[1:4]
}

func bpaProbe() {
	var x A8
	r := bpaSlice(&x)
	r[1] = 2
	fmt.Println("bpa:", x[2], len(r), cap(r))
	var y A8
	w := bpaWorkaround(&y)
	w[1] = 2
	fmt.Println("bpa workaround:", y[2], len(w), cap(w))
}

func bpaOpen(bpa BPA) []byte { return (*A8)(bpa)[:] }

func bpaOpenProbe() {
	var x A8
	r := bpaOpen(&x)
	r[3] = 4
	fmt.Println("bpa open:", x[3], len(r), cap(r))
}

func bpaOpenWorkaround(bpa BPA) []byte {
	var a *A8 = bpa
	return a[:]
}

func bpaOpenWorkaroundProbe() {
	var x A8
	r := bpaOpenWorkaround(&x)
	r[3] = 4
	fmt.Println("bpa open workaround:", x[3], len(r), cap(r))
}
