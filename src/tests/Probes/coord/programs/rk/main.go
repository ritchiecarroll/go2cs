package main

import (
	"fmt"

	"example.com/rk/lib2"
)

type K1 struct{ lib2.Open }

type K2 struct{ *lib2.Open }

type K3[T any] struct {
	lib2.Open
	V T
}

type K4 struct{ lib2.Open2 }

type K5 struct{ lib2.Wrap }

type K6 struct{ lib2.Shown }

func main() {
	a, b, c, d := lib2.New()
	k1, k2, k3 := K1{a}, K2{&a}, K3[int]{a, 1}
	fmt.Printf("%T %T %T\n", k1, k2, k3)
	k4, k5, k6 := K4{b}, K5{c}, K6{d}
	fmt.Println(k4.Error(), k5.Error(), k6.Error())
	var e error = k5
	fmt.Println(e)
}
