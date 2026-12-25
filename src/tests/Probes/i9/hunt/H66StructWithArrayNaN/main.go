package main

import (
	"fmt"
	"math"
)

type S struct {
	A [1]float64
	N string
}

type T struct {
	F float64
	X [2]int
}

func main() {
	nan := math.NaN()
	s := S{[1]float64{nan}, "x"}
	fmt.Println(s == s)
	t := T{nan, [2]int{1, 2}}
	fmt.Println(t == t)
	var i any = s
	fmt.Println(i == i)
	var j any = t
	fmt.Println(j == j)
	m := map[S]int{}
	m[s] = 1
	m[s] = 2
	fmt.Println(len(m))
	ia := [1]any{nan}
	fmt.Println(ia == ia)
}
