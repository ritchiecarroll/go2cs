package main

import (
	"fmt"
	"math"
)

type K struct {
	A string
	B [2]int
}

func main() {
	m := map[K]int{}
	m[K{"a", [2]int{1, 2}}] = 1
	m[K{"a", [2]int{1, 2}}]++
	m[K{"a", [2]int{1, 3}}] = 5
	fmt.Println(len(m), m[K{"a", [2]int{1, 2}}])
	mi := map[any]string{}
	mi[1] = "int"
	mi[int64(1)] = "int64"
	mi["1"] = "string"
	mi[1.0] = "float"
	mi[[2]int{1, 1}] = "array"
	fmt.Println(len(mi), mi[1], mi[int64(1)], mi[1.0], mi[[2]int{1, 1}])
	mf := map[float64]int{}
	mf[0] = 1
	mf[math.Copysign(0, -1)] = 2
	fmt.Println(len(mf), mf[0])
	ma := map[[2]float64]int{}
	ma[[2]float64{math.NaN(), 0}] = 1
	ma[[2]float64{math.NaN(), 0}] = 2
	fmt.Println(len(ma))
}
