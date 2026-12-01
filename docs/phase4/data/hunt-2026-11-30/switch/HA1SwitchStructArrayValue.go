package main

import (
	"fmt"
	"math"
)

type P struct {
	X int
	A [2]int
}

func main() {
	p := P{1, [2]int{1, 2}}
	switch p {
	case P{1, [2]int{1, 3}}:
		fmt.Println("wrong")
	case P{1, [2]int{1, 2}}:
		fmt.Println("struct ok")
	}
	a := [2]string{"x", "y"}
	switch a {
	case [2]string{"x", "y"}:
		fmt.Println("array ok")
	default:
		fmt.Println("array missed")
	}
	f := [1]float64{math.NaN()}
	switch f {
	case f:
		fmt.Println("nan array matched itself")
	default:
		fmt.Println("nan array default")
	}
	e := struct{ E any }{math.NaN()}
	fmt.Println(e == e)
}
